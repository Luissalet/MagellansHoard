package main

import (
	"fmt"
	"time"
)

// Re-run passage selection against exactly the requested temporary versions.
// Keep this path separate from discovery and fresh reads, including on errors.
func (e *Engine) recall(r Request) (any, error) {
	if err := r.domainRules(); err != nil {
		return nil, err
	}
	if err := r.dateLimits(); err != nil {
		return nil, err
	}
	if err := validateContext(r.ContextChars); err != nil {
		return nil, err
	}
	if len(r.URLs) == 0 || len(r.URLs) > 12 || len(r.Revisions) != len(r.URLs) || len(r.Queries) == 0 || len(r.Queries) > 5 {
		return nil, fmt.Errorf("use 1–12 URLs with matching snapshot revisions and 1–5 local queries")
	}
	for _, q := range r.Queries {
		if clean(q) == "" || len(q) > 3000 {
			return nil, fmt.Errorf("invalid local query")
		}
	}
	seen := map[string]bool{}
	for i, u := range r.URLs {
		if _, ok := valid(u); !ok || !r.allowsSource(u) || r.Revisions[i] == "" || seen[r.Revisions[i]] {
			return nil, fmt.Errorf("check URL and distinct snapshot at position %d", i+1)
		}
		seen[r.Revisions[i]] = true
	}
	pages := make([]Page, len(r.URLs))
	hits := make([]Hit, len(pages))
	positions := make([][]int, len(pages))
	states := map[string]int{}
	for i, raw := range r.URLs {
		u, _ := valid(raw)
		p, err := e.snapshot(r.Revisions[i], raw)
		if err != nil || p.State != "readable" || p.TextSHA != digest(p.Text) {
			p = Page{URL: raw, State: "unavailable", Error: "snapshot unavailable for this address"}
		}
		r.checkSource(&p)
		r.checkDate(&p)
		p.find(r.Queries, r.Exact)
		p.Links = nil
		p.Image = ""
		p.Occurrence = nil
		p.tableSummary()
		p.window(0, 2400)
		pages[i] = p
		hits[i] = Hit{URL: raw, Host: u.Hostname(), Engine: "snapshot", Rank: i + 1, Title: p.Title}
		positions[i] = []int{i + 1}
		states[p.State]++
	}
	result := M{"local": true, "hits": hits, "pages": pages, "queries": r.Queries, "input_positions": positions, "states": states, "at": time.Now().Unix()}
	if r.ContextChars > 0 {
		result["context"] = compactResearch(pages, hits, len(r.Queries), r.ContextChars)
	}
	r.dateSummary(result, pages, hits)
	return result, nil
}
