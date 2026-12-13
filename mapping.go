package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// XML indexes are treated like a page of links. The caller still enforces
// host, path, budget and depth before reading a child document.
func xmlLinks(body string) ([]Hit, bool, bool) {
	if !strings.HasPrefix(strings.TrimSpace(body), "<") {
		return nil, false, false
	}
	d := xml.NewDecoder(strings.NewReader(body))
	var root string
	rows := []Hit{}
	for {
		t, err := d.Token()
		if err != nil {
			if root != "" {
				return rows, true, true
			}
			return nil, false, false
		}
		switch tag := t.(type) {
		case xml.StartElement:
			if root == "" {
				root = tag.Name.Local
				if root != "urlset" && root != "sitemapindex" {
					return nil, false, false
				}
				continue
			}
			if tag.Name.Local != "url" && tag.Name.Local != "sitemap" {
				return rows, true, true
			}
			var node struct {
				URL  string `xml:"loc"`
				Last string `xml:"lastmod"`
			}
			if d.DecodeElement(&node, &tag) != nil {
				return rows, true, true
			}
			u, ok := valid(strings.TrimSpace(node.URL))
			if !ok {
				continue
			}
			rows = append(rows, Hit{URL: u.String(), Host: u.Hostname(), Published: clip(clean(node.Last), 42), Title: clip(u.Path, 130), Engine: "sitemap"})
			if len(rows) > 5000 {
				return rows, true, true
			}
		case xml.EndElement:
			if tag.Name.Local == root {
				return rows, true, false
			}
		}
	}
}

type mapConfig struct {
	URL    string `json:"url"`
	Tier   string `json:"tier"`
	Query  string `json:"query"`
	Prefix string `json:"prefix"`
	Depth  int    `json:"depth"`
	Budget int    `json:"budget"`
}
type mapPage struct {
	LinkHash string `json:"links_sha256,omitempty"`
	URL      string `json:"url"`
	Depth    int    `json:"depth"`
	State    string `json:"state"`
	Count    int    `json:"links"`
	Partial  bool   `json:"partial,omitempty"`
	Hash     string `json:"text_sha256,omitempty"`
}
type mapLink struct {
	Hit
	Via int `json:"via"`
}
type siteIndex struct {
	config    mapConfig
	pages     []mapPage
	links     []mapLink
	rev, stop string
	changes   M
	partial   bool
}
type mapHistory struct {
	sync.Mutex
	items []*siteIndex
}

func (m *mapHistory) lookup(key string) *siteIndex {
	m.Lock()
	defer m.Unlock()
	for _, v := range m.items {
		if v.rev == key {
			return v
		}
	}
	return nil
}
func (m *mapHistory) keep(v *siteIndex) {
	m.Lock()
	defer m.Unlock()
	m.items = append([]*siteIndex{v}, m.items[:min(len(m.items), 11)]...)
}
func (m *siteIndex) window(start, size int) M {
	start = max(0, min(start, len(m.links)))
	if size <= 0 {
		size = 40
	}
	end := min(len(m.links), start+min(size, 100))
	return M{"url": m.config.URL, "revision": m.rev, "config": m.config, "pages": m.pages, "total": len(m.links), "links": m.links[start:end], "offset": start, "more": end < len(m.links), "truncated": m.partial, "stop_reason": m.stop, "changes": m.changes}
}
func (m *siteIndex) compare(old *siteIndex) {
	type diff struct {
		Count    int      `json:"count"`
		Examples []string `json:"examples,omitempty"`
	}
	difference := func(a, b []mapLink) diff {
		exists := map[string]bool{}
		for _, l := range b {
			exists[identity(l.URL)] = true
		}
		var v diff
		for _, l := range a {
			if !exists[identity(l.URL)] {
				v.Count++
				if len(v.Examples) < 12 {
					v.Examples = append(v.Examples, l.URL)
				}
			}
		}
		return v
	}
	changed := []string{}
	for _, p := range m.pages {
		for _, q := range old.pages {
			if identity(p.URL) == identity(q.URL) && (p.Hash != q.Hash || p.LinkHash != q.LinkHash || p.State != q.State || p.Partial != q.Partial) {
				changed = append(changed, p.URL)
			}
		}
	}
	m.changes = M{"previous": old.rev, "added": difference(m.links, old.links), "not_seen": difference(old.links, m.links), "changed_pages": changed}
}
func inSection(u *url.URL, host, prefix string) bool {
	if !strings.EqualFold(host, u.Hostname()) {
		return false
	}
	return prefix == "" || strings.HasPrefix(u.Path, prefix)
}
func (e *Engine) siteMap(ctx context.Context, r Request) (any, error) {
	u, ok := valid(r.URL)
	if !ok {
		return nil, fmt.Errorf("public address required")
	}
	if r.Op != "" && r.Op != "refresh" {
		return nil, fmt.Errorf("use refresh to compare a previous map")
	}
	cfg := mapConfig{URL: r.URL, Tier: r.Tier, Query: r.Query, Prefix: r.Value, Depth: r.Depth, Budget: r.Budget}
	var old *siteIndex
	if r.Revision != "" {
		old = e.maps.lookup(r.Revision)
		if old == nil || old.config.URL != r.URL {
			return nil, fmt.Errorf("map unavailable, start another map")
		}
		if r.Op == "" {
			return old.window(r.Offset, r.Limit), nil
		}
		cfg = old.config
	} else if r.Op == "refresh" {
		return nil, fmt.Errorf("provide the previous map revision")
	}
	if cfg.Budget == 0 {
		cfg.Budget = 1
		if cfg.Depth > 0 {
			cfg.Budget = 4
		}
	}
	if cfg.Depth < 0 || cfg.Depth > 3 || cfg.Budget < 1 || cfg.Budget > 12 {
		return nil, fmt.Errorf("use depth 0–3 and a page budget of 1–12")
	}
	if cfg.Prefix != "" && (!strings.HasPrefix(cfg.Prefix, "/") || len(cfg.Prefix) > 1000) {
		return nil, fmt.Errorf("start the path with /")
	}
	words := strings.Fields(searchText(cfg.Query))
	if len(words) > 50 || len(cfg.Query) > 3000 {
		return nil, fmt.Errorf("use at most 50 terms")
	}
	m := &siteIndex{config: cfg, rev: randomID(), links: []mapLink{}, stop: "exhausted"}
	ctx, cancel := context.WithTimeout(ctx, 65*time.Second)
	defer cancel()
	type pageTask struct {
		url   string
		depth int
	}
	queue := []pageTask{{cfg.URL, 0}}
	seen := map[string]bool{}
	size := 0
	for len(queue) > 0 {
		if len(m.pages) >= cfg.Budget {
			m.stop = "budget"
			m.partial = true
			break
		}
		if ctx.Err() != nil {
			m.stop = "timeout"
			m.partial = true
			break
		}
		n := min(3, cfg.Budget-len(m.pages), len(queue))
		pages := make([]Page, n)
		var wg sync.WaitGroup
		for i, t := range queue[:n] {
			wg.Go(func() {
				p, err := e.read(ctx, Request{URL: t.url, Tier: cfg.Tier, Fresh: r.Fresh || old != nil, exploring: true, mapping: true})
				if err != nil {
					p = Page{URL: t.url, State: "unavailable"}
				}
				pages[i] = p
			})
		}
		wg.Wait()
		for i, p := range pages {
			if len(m.pages) == 0 && p.State != "readable" {
				return nil, fmt.Errorf("cannot map: %s", p.State)
			}
			task := queue[i]
			idx := len(m.pages)
			meta := mapPage{URL: p.URL, Depth: task.depth, State: p.State, Partial: p.Trimmed || p.State != "readable"}
			if p.State == "readable" {
				meta.Hash = digest(p.Text)
				candidates := []Hit{}
				for _, h := range p.Links {
					v, ok := valid(h.URL)
					if !ok || !inSection(v, u.Hostname(), cfg.Prefix) {
						continue
					}
					h.Rank = scoreLink(h, words)
					candidates = append(candidates, h)
				}
				data, _ := json.Marshal(candidates)
				meta.LinkHash = digest(string(data))
				sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Rank > candidates[j].Rank })
				meta.Count = len(candidates)
				for _, h := range candidates {
					key := identity(h.URL)
					if seen[key] {
						continue
					}
					size += len(h.URL) + len(h.Title)
					if len(m.links) >= 5000 || size > 2<<20 {
						meta.Partial = true
						m.stop = "limit"
						break
					}
					seen[key] = true
					m.links = append(m.links, mapLink{h, idx})
					if task.depth < cfg.Depth && key != identity(cfg.URL) {
						queue = append(queue, pageTask{h.URL, task.depth + 1})
					}
				}
			}
			m.pages = append(m.pages, meta)
			m.partial = m.partial || meta.Partial
		}
		if m.stop == "limit" {
			break
		}
		queue = queue[n:]
	}
	if ctx.Err() != nil {
		m.stop = "timeout"
		m.partial = true
	}
	sort.SliceStable(m.links, func(i, j int) bool { return m.links[i].Rank > m.links[j].Rank })
	if old != nil {
		m.compare(old)
	}
	e.maps.keep(m)
	return m.window(r.Offset, r.Limit), nil
}
