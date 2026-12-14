package main

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Both ranges refer to the unmodified reader text. Never join separate
// pages to create a match. Keep the ordinal of the main phrase even if
// earlier occurrences did not have a neighbour.
type nearbyMatch struct {
	Start     int `json:"start"`
	End       int `json:"end"`
	NearStart int `json:"near_start"`
	NearEnd   int `json:"near_end"`
	Gap       int `json:"gap"`
}

// Main phrase ordinals use the reader's non-overlapping convention.
// For the neighbour any distinct start may yield a closer valid pair.
func literalStarts(lower, phrase string, base int, allStarts bool) []int {
	var offsets []int
	if phrase == "" {
		return nil
	}
	width := utf8.RuneCountInString(phrase)
	step := len(phrase)
	if allStarts {
		_, step = utf8.DecodeRuneInString(phrase)
		width = 1
	}
	for {
		pos := strings.Index(lower, phrase)
		if pos < 0 {
			return offsets
		}
		start := base + utf8.RuneCountInString(lower[:pos])
		offsets = append(offsets, start)
		base = start + width
		lower = lower[pos+step:]
	}
}

type unitPositions struct {
	Unit
	primary, secondary []int
}

func (p *Page) nearbyPhrases(queries []string, near string, limit int) {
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
	near = strings.TrimSpace(near)
	second := strings.ToLower(near)
	n := utf8.RuneCountInString(second)
	for qi, q := range queries {
		q = strings.TrimSpace(q)
		first := strings.ToLower(q)
		m := utf8.RuneCountInString(first)
		total := 0
		var positions []unitPositions
		for _, u := range units {
			if u.Start < 0 || u.End > len(text) || u.Start >= u.End {
				continue
			}
			raw := strings.ToLower(string(text[u.Start:u.End]))
			hits := literalStarts(raw, first, u.Start, false)
			if len(hits) == 0 {
				continue
			}
			total += len(hits)
			positions = append(positions, unitPositions{u, hits, literalStarts(raw, second, u.Start, true)})
		}
		var kept []Passage
		// At most five passes, each linear. Avoid one allocation per matching
		// pair when both terms appear throughout a long reading.
		for len(kept) < limit {
			best := Passage{}
			bestGap, ordinal := 481, 0
			for _, u := range positions {
				left, right := -1, 0
				for _, a := range u.primary {
					ordinal++
					for left+1 < len(u.secondary) && u.secondary[left+1]+n <= a {
						left++
					}
					for right < len(u.secondary) && u.secondary[right] < a+m {
						right++
					}
					for _, k := range []int{left, right} {
						if k < 0 || k >= len(u.secondary) {
							continue
						}
						b := u.secondary[k]
						lo, hi := min(a, b), max(a+m, b+n)
						gap := hi - lo - m - n
						if hi-lo > 480 || gap >= bestGap {
							continue
						}
						start := max(u.Start, lo-(480-(hi-lo))/2)
						end := min(u.End, start+480)
						overlap := false
						for _, prev := range kept {
							if hi <= prev.Start {
								end = min(end, prev.Start)
							} else if lo >= prev.End {
								start = max(start, prev.End)
							} else {
								overlap = true
								break
							}
						}
						if overlap {
							continue
						}
						bestGap = gap
						best = Passage{Query: qi + 1, Kind: "phrase", Page: u.Number, Start: start, End: end, Ordinal: ordinal, Total: total,
							focusStart: lo, focusEnd: hi, Matched: []string{q, near}, Nearby: &nearbyMatch{a, a + m, b, b + n, gap}}
					}
				}
			}
			if best.Nearby == nil {
				break
			}
			best.Text = string(text[best.Start:best.End])
			p.timePassage(&best, text)
			kept = append(kept, best)
		}
		c := Coverage{Index: qi + 1, Match: "none"}
		if len(kept) > 0 {
			sort.Slice(kept, func(i, j int) bool { return kept[i].Start < kept[j].Start })
			p.Passages = append(p.Passages, kept...)
			c.Match = "phrase"
		}
		p.Coverage = append(p.Coverage, c)
	}
}
