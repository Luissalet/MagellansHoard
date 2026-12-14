package main

import (
	"context"
	"math/bits"
	"sync"
)

type researchAttempt struct {
	PreferredPick int    `json:"preferred_pick,omitempty"`
	SeedIndex     int    `json:"seed_index,omitempty"`
	URL           string `json:"url"`
	State         string `json:"state"`
	Partial       []int  `json:"partial_indices,omitempty"`
	Queries       []int  `json:"query_indices"`
	Rank          int    `json:"selected_rank,omitempty"`
}

type researchSelection struct {
	ByQuery   [][]int           `json:"query_ranks"`
	Missing   []int             `json:"missing_indices"`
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
	var best []int
	covered := 0
	defer report.summarize(len(queries))
	for {
		switch {
		case report.Matched >= report.Target && (!r.CoverQueries || covered == len(queries)):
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
		to := min(from+max(1, report.Target-report.Matched), len(hits), report.Budget)
		batch := e.readRound(ctx, r, queries, hits[from:to])
		for i, p := range batch {
			a := researchAttempt{PreferredPick: hits[from+i].PreferredPick, SeedIndex: hits[from+i].SeedIndex, URL: hits[from+i].URL, State: p.State, Queries: []int{}}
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
		if r.CoverQueries {
			best, covered = bestQuerySet(groups[0], report.Attempts, r.Limit)
		}
	}
	if r.CoverQueries {
		groups[0] = best
		report.Matched = len(best)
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
			p, err := e.read(ctx, Request{URL: h.URL, Tier: r.Tier, Fresh: r.Fresh, OCR: r.OCR, Format: r.Format, ResolveDOI: r.ResolveDOI})
			if err != nil {
				p = Page{URL: h.URL, State: "unavailable", Error: err.Error()}
			}
			if newsHit(r, h) && p.State == "readable" && len(words(p.Text)) < 35 {
				p.State = "suspect"
				p.Warning = "Too little text to establish article content"
			}
			r.checkSource(&p)
			if h.Copy != nil {
				checkPaper(&p, h.Title)
			}
			r.checkDate(&p)
			e.preview(&p, queries, r.Exact)
			p.Links = nil
			pages[i] = p
		})
	}
	wg.Wait()
	return pages
}

// At most twelve pages and five queries. Enumerate fixed-size subsets of
// full matches to maximize distinct queries, breaking ties in discovery order.
func bestQuerySet(ids []int, attempts []researchAttempt, limit int) ([]int, int) {
	size := min(len(ids), limit)
	best := []int{}
	score := -1
	path := make([]int, 0, size)
	var visit func(int, uint)
	visit = func(start int, mask uint) {
		if len(path) == size {
			if n := bits.OnesCount(mask); n > score {
				best = append(best[:0], path...)
				score = n
			}
			return
		}
		for i := start; i <= len(ids)-(size-len(path)); i++ {
			id := ids[i]
			next := mask
			for _, q := range attempts[id].Queries {
				next |= 1 << (q - 1)
			}
			path = append(path, id)
			visit(i+1, next)
			path = path[:len(path)-1]
		}
	}
	visit(0, 0)
	return best, score
}

func (s *researchSelection) summarize(count int) {
	s.ByQuery = make([][]int, count)
	s.Missing = []int{}
	for i := range s.ByQuery {
		s.ByQuery[i] = []int{}
	}
	for _, a := range s.Attempts {
		if a.Rank == 0 {
			continue
		}
		for _, q := range a.Queries {
			s.ByQuery[q-1] = append(s.ByQuery[q-1], a.Rank)
		}
	}
	for i, ranks := range s.ByQuery {
		if len(ranks) == 0 {
			s.Missing = append(s.Missing, i+1)
		}
	}
}
