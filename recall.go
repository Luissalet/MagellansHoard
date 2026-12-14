package main

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Re-run passage selection against exactly the requested temporary versions.
// Keep this path separate from discovery and fresh reads, including on errors.
func (e *Engine) recall(r Request) (any, error) {
	if err := r.validateRecall(); err != nil {
		return nil, err
	}
	if len(r.URLs) == 0 || len(r.URLs) > 12 || len(r.Revisions) != len(r.URLs) {
		return nil, fmt.Errorf("use 1–12 URLs with matching snapshot revisions")
	}
	return e.recallRecent(r)
}
func (r Request) validateRecall() error {
	if err := r.domainRules(); err != nil {
		return err
	}
	if err := r.dateLimits(); err != nil {
		return err
	}
	if err := validateContext(r.ContextChars); err != nil {
		return err
	}
	if len(r.Queries) == 0 || len(r.Queries) > 5 {
		return fmt.Errorf("use 1–5 local queries")
	}
	for _, q := range r.Queries {
		if clean(q) == "" || len(q) > 3000 {
			return fmt.Errorf("invalid local query")
		}
	}
	if r.Near != "" {
		size := utf8.RuneCountInString(strings.TrimSpace(r.Near))
		if !r.Exact || size == 0 || size > 240 {
			return fmt.Errorf("near requires exact and a second phrase up to 240 characters")
		}
		for _, q := range r.Queries {
			if utf8.RuneCountInString(strings.TrimSpace(q))+size > 480 {
				return fmt.Errorf("both phrases must fit in 480 characters")
			}
		}
	}
	if r.Limit < 0 || r.Limit > 5 || r.Limit > 1 && !r.Exact {
		return fmt.Errorf("use exact with a passage limit of 2 to 5")
	}
	return nil
}
func (p *Page) recallPassages(r Request) {
	if r.Near != "" {
		p.nearbyPhrases(r.Queries, r.Near, max(1, r.Limit))
	} else if r.Limit > 1 {
		p.samplePhrases(r.Queries, r.Limit)
	} else {
		p.find(r.Queries, r.Exact)
	}
}
func (e *Engine) recallRecent(r Request) (any, error) {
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
		p.recallPassages(r)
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

// Sample across the whole reading, including its end. Never build one
// passage per occurrence: small needles can hit every character.
func (p *Page) samplePhrases(queries []string, limit int) {
	p.Passages = nil
	p.Coverage = nil
	if p.State != "readable" || p.Text == "" {
		return
	}
	text := []rune(p.Text)
	units := p.Units
	if len(units) == 0 {
		units = []Unit{{0, 0, len(text)}}
	}
	for i, query := range queries {
		q := strings.TrimSpace(query)
		needle := strings.ToLower(q)
		size := utf8.RuneCountInString(needle)
		c := Coverage{Index: i + 1, Match: "none"}
		if size == 0 || size > 480 {
			p.Coverage = append(p.Coverage, c)
			continue
		}
		var candidates []Passage
		count, after, cueIndex := 0, 0, 0
		for _, unit := range units {
			if unit.Start < 0 || unit.End > len(text) || unit.Start >= unit.End {
				continue
			}
			remaining := strings.ToLower(string(text[unit.Start:unit.End]))
			offset := unit.Start
			for {
				pos := strings.Index(remaining, needle)
				if pos < 0 {
					break
				}
				first := offset + utf8.RuneCountInString(remaining[:pos])
				last := first + size
				count++
				if first >= after {
					start := max(unit.Start, after, first-(480-size)/2)
					end := min(unit.End, start+480)
					// The displayed passage ends at the last matching cue.
					// Advance once across ordered cue offsets so a later
					// subtitle inside this raw window can still be sampled.
					for cueIndex < len(p.Cues) && p.Cues[cueIndex].End < last {
						cueIndex++
					}
					if cueIndex < len(p.Cues) && p.Cues[cueIndex].Start < last {
						end = min(end, p.Cues[cueIndex].End)
					}
					candidates = append(candidates, Passage{focusStart: first, focusEnd: last, Page: unit.Number, Start: start, End: end, Query: i + 1, Kind: "phrase", Ordinal: count})
					after = end
				}
				remaining = remaining[pos+len(needle):]
				offset = last
			}
		}
		n := min(limit, len(candidates))
		for j := 0; j < n; j++ {
			span := candidates[j*(len(candidates)-1)/max(1, n-1)]
			span.Total = count
			span.Matched = []string{q}
			span.Text = string(text[span.Start:span.End])
			p.timePassage(&span, text)
			p.Passages = append(p.Passages, span)
			c.Match = "phrase"
		}
		p.Coverage = append(p.Coverage, c)
	}
}

// Search one saved edition. Read each full archived page separately, keeping
// only its matches. No temporary snapshots, live reads or edited source text.
func (e *Engine) recallCase(ctx context.Context, r Request) (any, error) {
	if err := r.validateRecall(); err != nil {
		return nil, err
	}
	if !alias.MatchString(r.Scope) || r.Version < 1 {
		return nil, fmt.Errorf("provide scope, id and version")
	}
	var c dossier
	if e.loadRecord("cases", r.ID, &c) != nil || c.Scope != r.Scope || c.ID != r.ID || r.Version > c.Version {
		return nil, fmt.Errorf("edition unavailable")
	}
	if r.Version < c.Version {
		var old dossier
		if e.loadRecord("history", versionKey(r.ID, r.Version), &old) != nil || old.Scope != r.Scope || old.ID != r.ID || old.Version != r.Version {
			return nil, fmt.Errorf("edition unavailable")
		}
		c = old
	}
	if c.Status == "running" {
		return nil, fmt.Errorf("wait for a checkpoint")
	}
	pages := make([]Page, len(c.Sources))
	states := map[string]int{}
	for i, s := range c.Sources {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var p Page
		switch {
		case !r.allowsSource(s.URL) || s.Final != "" && !r.allowsSource(s.Final):
			p.State = "outside_domains"
		case s.State != "readable":
			p.State = s.State
		case s.Snapshot == "" || e.loadRecord("evidence", s.Snapshot, &p) != nil || p.Snapshot != s.Snapshot || p.URL != s.URL || p.Final != s.Final || p.State != "readable" || p.TextSHA != s.TextSHA || digest(p.Text) != s.TextSHA:
			p = Page{State: "unavailable"}
		default:
			r.checkDate(&p)
			if p.State == "readable" {
				p.recallPassages(r)
				for j, v := range p.Passages {
					p.Passages[j].Ref = c.reference(p.Snapshot, v.Start, v.End)
				}
				pages[i] = Page{URL: p.URL, Final: p.Final, Title: p.Title, TextSHA: p.TextSHA, Snapshot: p.Snapshot, Passages: p.Passages, Coverage: p.Coverage, Trimmed: p.Trimmed, TextLength: p.TextLength, FileSHA: p.FileSHA, CaptionSHA: p.CaptionSHA, At: p.At, Status: p.Status, Tier: p.Tier, Publication: p.Publication}
			}
		}
		pages[i].State = p.State
		states[p.State]++
	}
	result := M{"scope": r.Scope, "id": r.ID, "version": r.Version, "queries": r.Queries, "local": true, "states": states, "pages": pages}
	if r.ContextChars > 0 {
		result["context"] = compactResearch(pages, make([]Hit, len(pages)), len(r.Queries), r.ContextChars)
	}
	return result, nil
}
