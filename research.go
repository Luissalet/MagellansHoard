package main

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type Page struct {
	URL    string `json:"url"`
	Final  string `json:"final_url"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	State  string `json:"state"`
	Tier   string `json:"tier"`
	Text   string `json:"text"`
	Error  string `json:"error,omitempty"`
	At     int64  `json:"at"`
	Links  []Hit  `json:"links,omitempty"`
}

func links(src, base string) []Hit {
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return nil
	}
	u, ok := valid(base)
	if !ok {
		return nil
	}
	var result []Hit
	seen := map[string]bool{}
	for a := range root.Descendants() {
		if a.Type != html.ElementNode || a.Data != "a" {
			continue
		}
		var dest string
		for _, attr := range a.Attr {
			if attr.Key == "href" {
				dest = attr.Val
				break
			}
		}
		if dest == "" || strings.HasPrefix(dest, "#") {
			continue
		}
		v, err := u.Parse(dest)
		if err != nil {
			continue
		}
		key := identity(v.String())
		if key == "" || seen[key] {
			continue
		}
		label := ""
		for x := range a.Descendants() {
			if x.Type == html.TextNode {
				label += x.Data + " "
			}
		}
		if label = clean(label); label == "" {
			continue
		}
		seen[key] = true
		result = append(result, Hit{URL: v.String(), Title: clip(label, 130), Host: v.Hostname(), Rank: len(result) + 1})
		if len(result) == 60 {
			break
		}
	}
	return result
}
func pageState(p Page, blocked, ok bool) string {
	if blocked || p.Status == 401 || p.Status == 403 || p.Status == 429 {
		return "blocked"
	}
	if p.Status == 404 || p.Status == 410 {
		return "missing"
	}
	if !ok || p.Status >= 400 || identity(p.Final) == "" {
		return "unavailable"
	}
	a, _ := url.Parse(p.URL)
	b, _ := url.Parse(p.Final)
	if !strings.EqualFold(strings.TrimPrefix(a.Hostname(), "www."), strings.TrimPrefix(b.Hostname(), "www.")) ||
		(strings.Trim(a.Path, "/") != strings.Trim(b.Path, "/") && strings.HasPrefix(strings.Trim(a.Path, "/")+"/", strings.Trim(b.Path, "/")+"/")) ||
		(b.Path != a.Path && (b.Path == "/" || b.Path == "")) {
		return "redirect"
	}
	low := strings.ToLower(p.Title + " " + clip(p.Text, 280))
	for _, phrase := range []string{"han volado los anuncios", "anuncio ya no está disponible", "page not found", "página no encontrada", "anuncio ha sido eliminado", "anuncio ha caducado"} {
		if strings.Contains(low, phrase) {
			return "suspect"
		}
	}
	if strings.TrimSpace(p.Text) == "" {
		return "empty"
	}
	if identity(p.Final) != identity(p.URL) {
		return "redirect"
	}
	return "readable"
}
func (e *Engine) read(ctx context.Context, r Request) (Page, error) {
	if _, ok := valid(r.URL); !ok {
		return Page{}, fmt.Errorf("public HTTP(S) URL required")
	}
	if r.Tier == "" {
		r.Tier = "auto"
	}
	if r.Tier != "auto" && r.Tier != "http" && r.Tier != "browser" {
		return Page{}, fmt.Errorf("invalid tier")
	}
	select {
	case e.jobs <- struct{}{}:
		defer func() { <-e.jobs }()
	case <-ctx.Done():
		return Page{}, ctx.Err()
	}
	req := M{"url": r.URL, "extract": "readable", "profile": "public", "tier": r.Tier, "timeout": 18, "max_bytes": 2000000, "respect_robots": true}
	if r.Fresh {
		req["cache_ttl_s"] = 0
	}
	body, _ := json.Marshal(req)
	var raw struct {
		Status             int
		OK, Blocked, Stale bool
		Final              string `json:"final_url"`
		Error, Text, Tier  string
		Extract            struct{ Title, Text string }
	}
	err := e.json(ctx, e.cfg.Hub+"/api/web/fetch", string(body), e.token, &raw)
	p := Page{URL: r.URL, Final: raw.Final, Status: raw.Status, Error: clip(raw.Error, 200), At: time.Now().Unix(), Tier: raw.Tier}
	if err != nil {
		p.Error = "Hub: " + err.Error()
	}
	if p.Final == "" {
		p.Final = p.URL
	}
	if _, ok := valid(p.Final); !ok {
		p.Final = ""
		raw.OK = false
	}
	if raw.OK {
		p.Title = clip(clean(raw.Extract.Title), 300)
		p.Text = clip(strings.TrimSpace(raw.Extract.Text), 48000)
		p.Links = links(raw.Text, p.Final)
	}
	p.State = pageState(p, raw.Blocked, raw.OK)
	if raw.Stale {
		p.State = "stale"
	}
	return p, nil
}
func (e *Engine) explore(ctx context.Context, r Request) (any, error) {
	words := strings.Fields(strings.ToLower(r.Query))
	if len(words) == 0 {
		return nil, fmt.Errorf("query is required")
	}
	p, err := e.read(ctx, r)
	if err != nil {
		return nil, err
	}
	if p.State != "readable" {
		return nil, fmt.Errorf("cannot follow links: %s", p.State)
	}
	base, _ := valid(p.Final)
	picks := []Hit{}
	for _, h := range p.Links {
		if !strings.EqualFold(h.Host, base.Hostname()) || identity(h.URL) == identity(p.Final) {
			continue
		}
		score := 0
		for _, w := range words {
			if strings.Contains(strings.ToLower(h.Title), w) {
				score += 2
			} else if strings.Contains(strings.ToLower(h.URL), w) {
				score++
			}
		}
		if score > 0 {
			h.Rank = score
			h.Engine = "links"
			picks = append(picks, h)
		}
	}
	sort.SliceStable(picks, func(i, j int) bool { return picks[i].Rank > picks[j].Rank })
	if r.Limit < 1 {
		r.Limit = 3
	}
	picks = picks[:min(len(picks), min(6, r.Limit))]
	pages := []Page{}
	for i, h := range picks {
		if ctx.Err() != nil {
			break
		}
		picks[i].Rank = i + 1
		child, err := e.read(ctx, Request{URL: h.URL, Tier: r.Tier, Fresh: r.Fresh})
		if err != nil {
			return nil, err
		}
		child.Links = nil
		child.Text = clip(child.Text, 2400)
		pages = append(pages, child)
	}
	return M{"hits": picks[:len(pages)], "pages": pages, "parent": p.Final}, nil
}

func (e *Engine) research(ctx context.Context, r Request) (any, error) {
	queries := append([]string{}, r.Queries...)
	if r.Query != "" {
		queries = append([]string{r.Query}, queries...)
	}
	if len(queries) == 0 || len(queries) > 5 {
		return nil, fmt.Errorf("provide one to five queries")
	}
	if r.Limit < 1 {
		r.Limit = 5
	}
	r.Limit = min(12, r.Limit)
	rows := make([]Results, len(queries))
	var wg sync.WaitGroup
	for i, q := range queries {
		wg.Go(func() {
			sub := r
			sub.Query = q
			sub.Limit = 24
			v, err := e.search(ctx, sub)
			if err != nil {
				v.Errors = map[string]string{"search": err.Error()}
			}
			rows[i] = v
		})
	}
	wg.Wait()
	var all []Hit
	issues := map[string]string{}
	for j := 0; j < 24; j++ {
		for i, row := range rows {
			if j == 0 {
				for k, v := range row.Errors {
					issues[fmt.Sprintf("%d/%s", i+1, k)] = v
				}
			}
			if j < len(row.Hits) {
				all = append(all, row.Hits[j])
			}
		}
	}
	merged := rank(all, r, issues)
	// Read distinct hosts first, then additional pages from the same host.
	var picks, extra []Hit
	hosts := map[string]bool{}
	for _, h := range merged.Hits {
		if hosts[h.Host] {
			extra = append(extra, h)
		} else {
			picks = append(picks, h)
			hosts[h.Host] = true
		}
	}
	picks = append(picks, extra...)
	picks = picks[:min(len(picks), r.Limit)]
	pages := make([]Page, len(picks))
	for i, h := range picks {
		wg.Go(func() {
			p, err := e.read(ctx, Request{URL: h.URL, Tier: r.Tier, Fresh: r.Fresh})
			if err != nil {
				p = Page{URL: h.URL, State: "unavailable", Error: err.Error()}
			}
			p.Text = clip(p.Text, 2400)
			p.Links = nil
			pages[i] = p
		})
	}
	wg.Wait()
	merged.Hits = picks
	return M{"hits": picks, "pages": pages, "errors": issues, "at": merged.At, "engines": merged.Engines, "queries": queries}, nil
}
