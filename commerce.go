package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// A fresh worker for every quote. Never accept a session, a script or a checkout action.
func (e *Engine) quote(ctx context.Context, r Request) (any, error) {
	u, ok := valid(r.URL)
	if !ok || u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") || !regexp.MustCompile("^[0-9]{5}$").MatchString(r.Postcode) {
		return nil, fmt.Errorf("expected product HTTPS URL and Spanish five-digit postcode")
	}
	if len(r.Province) > 70 || len(r.City) > 90 || len(r.Variant) > 100 {
		return nil, fmt.Errorf("invalid destination or variant")
	}
	res, err := e.browsers.run(ctx, Request{Op: "guest_quote", URL: r.URL, Postcode: r.Postcode, Province: r.Province, City: r.City, Variant: r.Variant, guest: true})
	if err != nil {
		return nil, err
	}
	res["checked_at"] = time.Now().UTC().Format(time.RFC3339)
	return res, nil
}

// Preserve each query's provider failures and interleave results so a single
// verbose source cannot crowd out a foreign language or specialist market.
func (e *Engine) multiSearch(ctx context.Context, r Request) (any, error) {
	qs := []string{}
	for _, q := range append([]string{r.Query}, r.Queries...) {
		q = clean(q)
		if q != "" {
			qs = append(qs, q)
		}
	}
	if len(qs) == 0 || len(qs) > 5 {
		return nil, fmt.Errorf("use one to five queries")
	}
	if _, err := routes(r); err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	sets := make([]Results, len(qs))
	report := make([]M, len(qs))
	for i, q := range qs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub := r
			sub.Query = q
			sub.Limit = 15
			v, err := e.search(ctx, sub)
			sets[i] = v
			report[i] = M{"query": q, "count": len(v.Hits), "engines": v.Engines, "errors": v.Errors, "cached": v.Cached}
			if err != nil {
				report[i]["error"] = err.Error()
			}
		}()
	}
	wg.Wait()
	limit := r.Limit
	if limit < 1 {
		limit = 30
	}
	hits := []Hit{}
	matches := map[string][]int{}
	positions := map[string]int{}
	credited := map[string]map[int]bool{}
	excluded := combinedExclusions(sets)
	canonical := videoAliases(sets)
	for j := 0; j < 15; j++ {
		for i, s := range sets {
			if j >= len(s.Hits) {
				continue
			}
			h := s.Hits[j]
			if excluded.rejects(h) {
				continue
			}
			h = canonical(h)
			id := identity(h.URL)
			key := strings.SplitN(h.URL, "#", 2)[0]
			if pos, ok := positions[id]; ok {
				key = hits[pos].URL
				mergeHit(&hits[pos], h)
			}
			if len(matches[key]) == 0 {
				if len(hits) >= limit {
					continue
				}
				h.Rank = len(hits) + 1
				h.URL = key
				positions[id] = len(hits)
				hits = append(hits, h)
			}
			if credited[key] == nil {
				credited[key] = map[int]bool{}
			}
			if !credited[key][i+1] {
				credited[key][i+1] = true
				matches[key] = append(matches[key], i+1)
			}
		}
	}
	return M{"hits": hits, "searches": report, "matched_queries": matches}, nil
}
