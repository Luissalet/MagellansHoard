package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Retain only the lowest hashes of distinct five-word runs. Compare both
// samples up to their common cutoff so a longer document cannot look like
// a copy merely by embedding a short quote. These are hints, not identity.
const sampleSize = 2048

type overlap struct {
	Source  int `json:"source"`
	Percent int `json:"percent"`
}

func signature(text string) []uint64 {
	words := strings.FieldsFunc(searchText(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r) })
	if len(words) < 29 {
		return nil
	}
	hashes := make([]uint64, 0, len(words))
	var ring [5]uint64
	for i, w := range words {
		h := uint64(14695981039346656037)
		for j := 0; j < len(w); j++ {
			h = (h ^ uint64(w[j])) * 1099511628211
		}
		ring[i%5] = h
		if i < 4 {
			continue
		}
		h = 14695981039346656037
		for k := 1; k <= 5; k++ {
			h = (h ^ ring[(i+k)%5]) * 1099511628211
		}
		hashes = append(hashes, h)
	}
	slices.Sort(hashes)
	hashes = slices.Compact(hashes)
	return slices.Clone(hashes[:min(len(hashes), sampleSize)])
}
func similarity(a, b []uint64) int {
	if min(len(a), len(b)) < 25 {
		return 0
	}
	var i, j, common int
	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			i++
		} else if a[i] > b[j] {
			j++
		} else {
			common++
			i++
			j++
		}
	}
	if len(a) < sampleSize && len(b) < sampleSize {
		i = len(a)
		j = len(b)
	}
	if common < 25 {
		return 0
	}
	return 100 * common / max(i, j)
}

func (e *Engine) compareSources(c *dossier) {
	sets := make([][]uint64, len(c.Sources))
	for i, s := range c.Sources {
		if s.State != "readable" || s.Snapshot == "" {
			continue
		}
		var p struct{ Text, Snapshot string }
		if e.loadRecord("evidence", s.Snapshot, &p) != nil || p.Snapshot != s.Snapshot || digest(p.Text) != s.TextSHA {
			c.Issues = append(c.Issues, fmt.Sprintf("No se pudo comparar la fuente %d", i+1))
			continue
		}
		c.Sources[i].Related = nil
		sets[i] = signature(p.Text)
		for j := 0; j < i; j++ {
			if s.TextSHA == c.Sources[j].TextSHA {
				continue
			}
			if percent := similarity(sets[i], sets[j]); percent >= 80 {
				c.Sources[i].Related = append(c.Sources[i].Related, overlap{j, percent})
			}
		}
	}
}

// Group only sources cited for this question. A shared publisher, a copy
// or a long identical quotation signals possible dependence. Keep divergent
// wording and short values even when the pages otherwise look alike.
func (c *dossier) groups(indices []int, quotes map[int]string) [][]int {
	roots := map[int]int{}
	join := func(i, j int) {
		a, b := roots[i], roots[j]
		if a == b {
			return
		}
		for k, v := range roots {
			if v == a {
				roots[k] = b
			}
		}
	}
	first := map[string]int{}
	for _, i := range indices {
		s := c.Sources[i]
		roots[i] = i
		link := func(kind, key string) {
			if key == "" {
				return
			}
			k := kind + ":" + key
			if j, ok := first[k]; ok {
				join(i, j)
			} else {
				first[k] = i
			}
		}
		link("publisher", s.Publisher)
		link("url", s.URL)
		link("url", s.Duplicate)
		link("text", s.TextSHA)
		if q := strings.ToLower(clean(quotes[i])); len(strings.Fields(q)) >= 12 {
			link("quote", q)
		}
	}
	for _, i := range indices {
		for _, rel := range c.Sources[i].Related {
			if _, ok := roots[rel.Source]; ok {
				join(i, rel.Source)
			}
		}
	}
	seen := map[int]int{}
	out := [][]int{}
	for _, i := range indices {
		n, ok := seen[roots[i]]
		if !ok {
			n = len(out)
			seen[roots[i]] = n
			out = append(out, []int{})
		}
		out[n] = append(out[n], i)
	}
	return out
}

func (s source) rangeOf(label, quote string) (int, int, bool) {
	if quote == "" || s.Snapshot == "" {
		return 0, 0, false
	}
	for _, f := range s.Facts {
		if f.Field == label && f.Quote == quote {
			return f.Start, f.End, true
		}
	}
	for _, p := range s.Passages {
		if p.Text == quote {
			return p.Start, p.End, true
		}
	}
	return 0, 0, false
}

type excerpt struct {
	Source int    `json:"source"`
	Group  int    `json:"group"`
	Quote  string `json:"quote"`
	Ref    string `json:"ref"`
	Also   []int  `json:"also,omitempty"`
}

func (c *dossier) report() M {
	rows := []M{}
	urls := []string{}
	for _, s := range c.Sources {
		urls = append(urls, s.URL)
	}
	if len(c.Plan.Queries)+len(c.Plan.Fields) == 0 {
		for i, s := range c.Sources {
			citations := []excerpt{}
			if s.Snapshot != "" && s.Text != "" && s.State == "readable" {
				q := clip(s.Text, 320)
				citations = append(citations, excerpt{i, 1, q, c.reference(s.Snapshot, 0, len([]rune(q))), nil})
			}
			rows = append(rows, M{"kind": "page", "question": s.URL, "status": s.State, "citations": citations})
		}
	}
	for n, f := range c.contrast() {
		citations := []excerpt{}
		for k, group := range f.Groups {
			seen := map[string]int{}
			for _, i := range group {
				s := c.Sources[i]
				var q string
				if f.Kind == "field" {
					q = value(s.Facts, f.Question)
				} else {
					for _, p := range s.Passages {
						if p.Query == n+1 && p.Kind != "partial" {
							q = p.Text
							break
						}
					}
				}
				start, end, ok := s.rangeOf(f.Question, q)
				if !ok || end <= start || end-start > 480 {
					continue
				}
				if j, ok := seen[q]; ok {
					citations[j].Also = append(citations[j].Also, i)
					continue
				}
				seen[q] = len(citations)
				citations = append(citations, excerpt{i, k + 1, q, c.reference(s.Snapshot, start, end), nil})
			}
		}
		row := M{"kind": f.Kind, "question": f.Question, "status": f.Status, "group_count": len(f.Groups), "citations": citations}
		if len(f.Leads) > 0 {
			row["leads"] = f.Leads
		}
		rows = append(rows, row)
	}
	return M{"id": c.ID, "version": c.Version, "title": c.Title, "status": c.Status, "stop_reason": c.Stop, "urls": urls, "rows": rows, "issues": c.Issues, "deltas": c.Deltas, "notice": "Las coincidencias no prueban una afirmación. Agrupar por dominio o texto compartido no garantiza autoría independiente."}
}
