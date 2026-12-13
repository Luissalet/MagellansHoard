package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// An explicit empty or null list must never turn local passage selectors
// into external search queries. Only an omitted field enables discovery.
type sourceURLs []string

func (u *sourceURLs) UnmarshalJSON(b []byte) error {
	var values []string
	if err := json.Unmarshal(b, &values); err != nil {
		return err
	}
	if values == nil {
		values = []string{}
	}
	*u = values
	return nil
}

// Read caller-selected sources without issuing a search. Keep the first URL
// for a fragment group and return the input positions for every source.
func (e *Engine) readSources(ctx context.Context, r Request, queries []string) (any, error) {
	if len(r.URLs) == 0 {
		return nil, fmt.Errorf("provide at least one source URL")
	}
	if len(r.URLs) > 12 || len(queries) > 5 {
		return nil, fmt.Errorf("up to twelve URLs and five passage queries")
	}
	if len(queries) == 0 && r.ContextChars > 0 {
		return nil, fmt.Errorf("context_chars requires a passage query")
	}
	if r.Tier != "" && r.Tier != "auto" && r.Tier != "http" && r.Tier != "browser" {
		return nil, fmt.Errorf("invalid tier")
	}
	for _, q := range queries {
		if clean(q) == "" || len(q) > 3000 {
			return nil, fmt.Errorf("invalid passage query")
		}
	}
	hits := []Hit{}
	ids := map[string]int{}
	positions := [][]int{}
	for i, raw := range r.URLs {
		raw = strings.TrimSpace(raw)
		u, ok := valid(raw)
		if !r.allowsSource(raw) {
			return nil, fmt.Errorf("URL at position %d outside allowed domains", i+1)
		}
		if !ok {
			return nil, fmt.Errorf("expected a public HTTP(S) URL at position %d", i+1)
		}
		// Preserve the original query and parameter order, including signed URLs.
		key, _, _ := strings.Cut(raw, "#")
		if n, seen := ids[key]; seen {
			positions[n] = append(positions[n], i+1)
			continue
		}
		ids[key] = len(hits)
		positions = append(positions, []int{i + 1})
		hits = append(hits, Hit{URL: raw, Host: u.Hostname(), Engine: "direct", Rank: len(hits) + 1})
	}
	pages := make([]Page, len(hits))
	outbound := make([][]Hit, len(hits))
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i, h := range hits {
		wg.Go(func() {
			p, err := e.read(ctx, Request{exploring: r.FollowLinks > 0, URL: h.URL, Tier: r.Tier, Fresh: r.Fresh, OCR: r.OCR, Format: r.Format, ResolveDOI: r.ResolveDOI})
			if err != nil {
				p = Page{URL: h.URL, State: "unavailable", Error: clip(err.Error(), 200)}
			}
			if ctx.Err() != nil && p.State == "unavailable" {
				p.Error = "batch deadline exceeded"
			}
			r.checkSource(&p)
			checkPaper(&p, r.PaperTitle)
			r.checkDate(&p)
			if r.FollowLinks > 0 {
				outbound[i] = p.Links[:min(len(p.Links), 1000)]
				p.Links = append([]Hit(nil), p.Links[:min(len(p.Links), 60)]...)
			}
			e.preview(&p, queries, r.Exact)
			p.Links = nil
			p.Image = ""
			pages[i] = p
			hits[i].Title = p.Title
			if hits[i].Title == "" {
				hits[i].Title = h.Host
			}
		})
	}
	wg.Wait()
	if r.FollowLinks > 0 {
		extra := r.linkedSources(pages, outbound, queries)
		children := e.readRound(ctx, r, queries, extra)
		for i := range children {
			children[i].Image = ""
			if children[i].Title != "" {
				extra[i].Title = children[i].Title
			}
			positions = append(positions, []int{})
		}
		hits = append(hits, extra...)
		pages = append(pages, children...)
	}
	states := map[string]int{}
	for _, p := range pages {
		states[p.State]++
	}
	result := M{"hits": hits, "pages": pages, "queries": queries, "input_positions": positions, "states": states, "at": time.Now().Unix()}
	if r.ContextChars > 0 {
		result["context"] = compactResearch(pages, hits, len(queries), r.ContextChars)
	}
	r.dateSummary(result, pages, hits)
	return result, nil
}
