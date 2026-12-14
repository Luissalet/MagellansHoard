package main

import (
	"strings"
	"unicode/utf8"
)

// Count non-overlapping literal matches per document unit. Keep only the
// requested context even when a short term appears thousands of times.
type occurrenceResult struct {
	Total int `json:"total"`
	Index int `json:"index,omitempty"`
	Start int `json:"start"`
	End   int `json:"end"`
}

func (p *Page) occurrence(query string, wanted int) {
	p.Passages = nil
	p.Coverage = nil
	p.Occurrence = nil
	if p.State != "readable" {
		return
	}
	query = strings.TrimSpace(query)
	needle := strings.ToLower(query)
	size := utf8.RuneCountInString(needle)
	if size == 0 || size > 480 || wanted < 1 {
		return
	}
	result := &occurrenceResult{}
	p.Occurrence = result
	text := []rune(p.Text)
	units := p.Units
	if len(units) == 0 {
		units = []Unit{{0, 0, len(text)}}
	}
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
			result.Total++
			if result.Total == wanted {
				result.Index, result.Start, result.End = wanted, first, last
				start := max(unit.Start, first-(480-size)/2)
				end := min(unit.End, start+480)
				span := Passage{focusStart: first, focusEnd: last, Page: unit.Number, Start: start, End: end, Text: string(text[start:end]), Query: 1, Matched: []string{query}, Kind: "phrase"}
				p.timePassage(&span, text)
				p.Passages = []Passage{span}
			}
			remaining = remaining[pos+len(needle):]
			offset = last
		}
	}
	kind := "none"
	if result.Index > 0 {
		kind = "phrase"
	}
	p.Coverage = []Coverage{{Index: 1, Match: kind}}
}
