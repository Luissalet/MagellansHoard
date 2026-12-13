package main

import (
	"context"
	"sync"
)

type researchAttempt struct {
	URL     string `json:"url"`
	State   string `json:"state"`
	Partial []int  `json:"partial_indices,omitempty"`
	Queries []int  `json:"query_indices"`
	Rank    int    `json:"selected_rank,omitempty"`
}

type researchSelection struct {
	Target    int               `json:"target"`
	Budget    int               `json:"read_budget"`
	Available int               `json:"available"`
	Matched   int               `json:"matched_pages"`
	Stop      string            `json:"stop_reason"`
	Attempts  []researchAttempt `json:"attempts"`
}

// Only extend discovery on request. Start each round with at most the
// unfilled slots so that no more pages are opened once the target is met.
func (e *Engine) selectSources(ctx context.Context, r Request, queries []string, hits []Hit) ([]Hit, []Page, *researchSelection) {
	report := &researchSelection{Target: r.Limit, Budget: max(r.Limit, r.ReadBudget), Available: len(hits), Attempts: []researchAttempt{}}
	tried := []Page{}
	var groups [4][]int
	for {
		switch {
		case report.Matched >= report.Target:
			report.Stop = "target"
		case ctx.Err() != nil:
			report.Stop = "cancelled"
		case len(tried) == len(hits):
			report.Stop = "exhausted"
		case len(tried) == report.Budget:
			report.Stop = "budget"
		}
		if report.Stop != "" {
			break
		}
		from := len(tried)
		to := min(from+report.Target-report.Matched, len(hits), report.Budget)
		batch := e.readRound(ctx, r, queries, hits[from:to])
		for i, p := range batch {
			a := researchAttempt{URL: hits[from+i].URL, State: p.State, Queries: []int{}}
			group := 3
			if p.State == "readable" {
				group = 2
				if len(p.Passages) > 0 {
					group = 1
					seen := map[int]bool{}
					for _, quote := range p.Passages {
						if quote.Kind == "partial" {
							a.Partial = append(a.Partial, quote.Query)
							continue
						}
						if !seen[quote.Query] {
							a.Queries = append(a.Queries, quote.Query)
							seen[quote.Query] = true
						}
					}
					if len(a.Queries) > 0 {
						group = 0
						report.Matched++
					}
				}
			}
			groups[group] = append(groups[group], from+i)
			report.Attempts = append(report.Attempts, a)
		}
		tried = append(tried, batch...)
	}
	picks, pages := []Hit{}, []Page{}
	// If nothing was replaced, preserve the original ranking, including errors.
	if len(tried) <= r.Limit {
		for i := range tried {
			report.Attempts[i].Rank = i + 1
		}
		return hits[:len(tried)], tried, report
	}
	for _, ids := range groups {
		for _, i := range ids {
			if len(picks) == r.Limit {
				break
			}
			picks = append(picks, hits[i])
			pages = append(pages, tried[i])
			report.Attempts[i].Rank = len(picks)
		}
	}
	return picks, pages, report
}

func (e *Engine) readRound(ctx context.Context, r Request, queries []string, picks []Hit) []Page {
	var wg sync.WaitGroup
	pages := make([]Page, len(picks))
	for i := range picks {
		h := picks[i]
		if newsHit(r, h) && fromNewsIndex(h.URL) {
			pages[i] = Page{URL: h.URL, State: "unavailable", Error: "Index entry only. No unambiguous publisher link."}
			continue
		}
		wg.Go(func() {
			p, err := e.read(ctx, Request{URL: h.URL, Tier: r.Tier, Fresh: r.Fresh, OCR: r.OCR, Format: r.Format})
			if err != nil {
				p = Page{URL: h.URL, State: "unavailable", Error: err.Error()}
			}
			if newsHit(r, h) && p.State == "readable" && len(words(p.Text)) < 35 {
				p.State = "suspect"
				p.Warning = "Too little text to establish article content"
			}
			r.checkSource(&p)
			r.checkDate(&p)
			e.preview(&p, queries, r.Exact)
			p.Links = nil
			pages[i] = p
		})
	}
	wg.Wait()
	return pages
}
