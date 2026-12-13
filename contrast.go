package main

import (
	"fmt"
	"strings"
)

type Finding struct {
	Groups   [][]int `json:"source_groups"`
	Kind     string  `json:"kind"`
	Question string  `json:"question"`
	Status   string  `json:"status"`
	Matches  []int   `json:"sources"`
	Leads    []int   `json:"leads,omitempty"`
	Domains  int     `json:"distinct_domains"`
	Excerpts int     `json:"distinct_excerpts"`
}
type Delta struct {
	OldRef     string   `json:"old_ref,omitempty"`
	NewRef     string   `json:"new_ref,omitempty"`
	Field      string   `json:"field"`
	Before     string   `json:"before"`
	After      string   `json:"after"`
	Old        string   `json:"old_snapshot"`
	New        string   `json:"new_snapshot"`
	URL        string   `json:"url"`
	Deliveries []string `json:"deliveries,omitempty"`
}

// These counts describe the returned text. Independent authorship, agreement
// and factual support require checking each excerpt in context.
func (c *dossier) contrast() []Finding {
	var rows []Finding
	for _, kind := range []string{"query", "field"} {
		names := c.Plan.Queries
		if kind == "field" {
			names = c.Plan.Fields
		}
		for i, q := range names {
			r := Finding{Kind: kind, Question: q, Status: "missing", Matches: []int{}}
			bySource := map[int]string{}
			domains, quotes := map[string]bool{}, map[string]bool{}
			for j, s := range c.Sources {
				if s.State != "readable" {
					continue
				}
				var quote string
				if kind == "field" {
					quote = value(s.Facts, q)
				} else {
					for _, p := range s.Passages {
						if p.Query != i+1 {
							continue
						}
						if p.Kind == "partial" {
							r.Leads = append(r.Leads, j)
						} else {
							quote = p.Text
						}
					}
				}
				if quote == "" {
					continue
				}
				r.Matches = append(r.Matches, j)
				bySource[j] = quote
				if s.Duplicate == "" {
					domains[s.Publisher] = true
				}
				quotes[strings.ToLower(clean(quote))] = true
			}
			r.Groups = c.groups(r.Matches, bySource)
			r.Domains = len(domains)
			r.Excerpts = len(quotes)
			if len(r.Leads) > 0 {
				r.Status = "partial"
			}
			if len(r.Matches) > 0 {
				r.Status = "matched"
			}
			if kind == "field" && r.Excerpts > 1 {
				r.Status = "review"
			}
			rows = append(rows, r)
		}
	}
	return rows
}

func (c *dossier) changed(old, s source, label, before, after string) {
	if clean(before) == clean(after) {
		return
	}
	d := Delta{Field: label, Before: before, After: after, Old: old.Snapshot, New: s.Snapshot, URL: s.URL}
	if start, end, ok := old.rangeOf(label, before); ok {
		prior := dossier{ID: c.ID, Version: c.Version - 1}
		d.OldRef = prior.reference(old.Snapshot, start, end)
	}
	if start, end, ok := s.rangeOf(label, after); ok {
		d.NewRef = c.reference(s.Snapshot, start, end)
	}
	for _, dest := range c.Deliveries {
		if dest.URL == s.URL && (dest.Field == label || label == "texto" || label == "estado") {
			d.Deliveries = append(d.Deliveries, fmt.Sprintf("%s · %s · v%d", dest.Target, dest.Project, dest.Version))
		}
	}
	c.Deltas = append(c.Deltas, d)
	c.Changes = append(c.Changes, s.URL+" · "+label)
}

type Destination struct {
	Version int    `json:"version"`
	Target  string `json:"target"`
	Project string `json:"project"`
	URL     string `json:"url"`
	Field   string `json:"field"`
	Receipt string `json:"receipt"`
}
