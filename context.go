package main

import (
	"fmt"
	"sort"
	"unicode/utf8"
)

type quoteChoice struct {
	phrase                   bool
	row, source, index, cost int
	group, content           string
	partial                  bool
	keep                     bool
}
type questionBudget struct {
	Index     int `json:"index"`
	Available int `json:"available"`
	Selected  int `json:"selected"`
	Complete  int `json:"full_available"`
	Returned  int `json:"full_selected"`
}
type quoteBudget struct {
	Limit    int              `json:"limit_chars"`
	Used     int              `json:"used_chars"`
	Selected int              `json:"selected"`
	Omitted  int              `json:"omitted"`
	Rows     []questionBudget `json:"questions"`
}

func validateContext(n int) error {
	if n < 0 || n > 64000 {
		return fmt.Errorf("use up to 64000 quote characters")
	}
	return nil
}

// Preserve entire quotes, including units and qualifications. First cover
// as many questions as possible with complete matches. Use the remaining
// space for different wording and origins before retaining repeated copies.
func chooseQuotes(choices []quoteChoice, rows, limit int) quoteBudget {
	b := quoteBudget{Limit: limit, Omitted: len(choices), Rows: make([]questionBudget, rows)}
	minimum := make([]int, rows)
	order := make([]int, rows)
	for i := range rows {
		b.Rows[i].Index = i + 1
		minimum[i] = -1
		order[i] = i
	}
	for j, q := range choices {
		row := &b.Rows[q.row]
		row.Available++
		if q.partial {
			continue
		}
		row.Complete++
		if k := minimum[q.row]; k == -1 || choices[k].cost > q.cost {
			minimum[q.row] = j
		}
	}
	used := map[int]map[string]bool{}
	sources := map[int]int{}
	use := func(j int) {
		q := &choices[j]
		q.keep = true
		b.Selected++
		b.Omitted--
		b.Used += q.cost
		b.Rows[q.row].Selected++
		if !q.partial {
			b.Rows[q.row].Returned++
		}
		if used[q.row] == nil {
			used[q.row] = map[string]bool{}
		}
		used[q.row]["g"+q.group] = true
		used[q.row]["q"+q.content] = true
		sources[q.source]++
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, c := minimum[order[i]], minimum[order[j]]
		return a >= 0 && (c < 0 || choices[a].cost < choices[c].cost)
	})
	reserve := 0
	var covered []int
	for _, r := range order {
		if j := minimum[r]; j >= 0 && reserve+choices[j].cost <= limit {
			reserve += choices[j].cost
			covered = append(covered, r)
		}
	}
	// Reserve room for each later question before taking a longer quote
	// from a better match or a different source.
	for _, r := range covered {
		best := -1
		reserve -= choices[minimum[r]].cost
		quality := func(q quoteChoice) int {
			if q.phrase {
				return sources[q.source]
			}
			return 100 + sources[q.source]
		}
		for j, q := range choices {
			if q.row != r || q.partial || q.cost > limit-b.Used-reserve {
				continue
			}
			if best < 0 || quality(q) < quality(choices[best]) {
				best = j
			}
		}
		use(best)
	}
	score := func(q quoteChoice) int {
		n := b.Rows[q.row].Selected*1000 + sources[q.source]
		if q.partial {
			n += 1000000
		}
		if used[q.row]["q"+q.content] {
			n += 300
		}
		if used[q.row]["g"+q.group] {
			n += 100
		}
		return n
	}
	for b.Used < limit {
		best := -1
		for j, q := range choices {
			if q.keep || q.cost > limit-b.Used {
				continue
			}
			if best < 0 || score(q) < score(choices[best]) {
				best = j
			}
		}
		if best < 0 {
			break
		}
		use(best)
	}
	return b
}
func compactResearch(pages []Page, hits []Hit, n, limit int) quoteBudget {
	choices := []quoteChoice{}
	for i, p := range pages {
		for j, v := range p.Passages {
			choices = append(choices, quoteChoice{row: v.Query - 1, source: i, index: j, cost: utf8.RuneCountInString(v.Text), content: digest(clean(v.Text)), group: publisher(p.Final), phrase: v.Kind == "phrase", partial: v.Kind == "partial"})
		}
	}
	b := chooseQuotes(choices, n, limit)
	kept := make([][]Passage, len(pages))
	for _, q := range choices {
		if q.keep {
			kept[q.source] = append(kept[q.source], pages[q.source].Passages[q.index])
		}
	}
	for i := range pages {
		p := &pages[i]
		p.Text = ""
		p.Cues = nil
		p.Next = 0
		p.Links = nil
		p.Passages = kept[i]
		hits[i].Snippet = ""
	}
	return b
}

func compactReport(report M, limit int) {
	rows := report["rows"].([]M)
	var choices []quoteChoice
	for i, r := range rows {
		for j, v := range r["citations"].([]excerpt) {
			choices = append(choices, quoteChoice{row: i, index: j, source: v.Source, group: fmt.Sprint(v.Group), cost: utf8.RuneCountInString(v.Quote), content: digest(clean(v.Quote))})
		}
	}
	report["context"] = chooseQuotes(choices, len(rows), limit)
	kept := make([][]excerpt, len(rows))
	for i := range rows {
		kept[i] = []excerpt{}
	}
	for _, q := range choices {
		if q.keep {
			kept[q.row] = append(kept[q.row], rows[q.row]["citations"].([]excerpt)[q.index])
		}
	}
	for i, r := range rows {
		r["citations"] = kept[i]
	}
}
