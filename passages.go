package main

import (
	"strings"
	"unicode"
)

// Offsets count Unicode code points in the complete, bounded reader text.
// Query numbers are one-based, in the order supplied to research.
type Passage struct {
	Nearby               *nearbyMatch `json:"nearby,omitempty"`
	Ref                  string       `json:"ref,omitempty"`
	Ordinal              int          `json:"occurrence_index,omitempty"`
	Total                int          `json:"occurrence_total,omitempty"`
	Time                 *interval    `json:"time_range,omitempty"`
	focusStart, focusEnd int
	Page                 int    `json:"page,omitempty"`
	Kind                 string `json:"match,omitempty"`

	Start   int      `json:"start"`
	End     int      `json:"end"`
	Text    string   `json:"text"`
	Query   int      `json:"query_index"`
	Matched []string `json:"matched_terms"`
}

type word struct {
	key        string
	start, end int
}

func tokenize(text []rune) []word {
	var words []word
	for i := 0; i < len(text); {
		if !unicode.IsLetter(text[i]) && !unicode.IsNumber(text[i]) {
			i++
			continue
		}
		start := i
		for i < len(text) && (unicode.IsLetter(text[i]) || unicode.IsNumber(text[i]) || unicode.IsMark(text[i])) {
			i++
		}
		words = append(words, word{searchText(string(text[start:i])), start, i})
	}
	return words
}

// Find the shortest span covering the most distinct terms in a 320-rune
// window. Repeating one word cannot outrank a second matching term.
func bestPassage(text []rune, words []word, query string, index int) (Passage, bool) {

	counts := map[string]int{}
	for _, w := range tokenize([]rune(query)) {
		if len(w.key) <= 320 && !filler(w.key) {
			counts[w.key] = 0
		}
	}
	if len(counts) == 0 {
		return Passage{}, false
	}
	best, left, distinct, start, end := 0, 0, 0, 0, 0
	for right, w := range words {
		if _, ok := counts[w.key]; !ok || w.end-w.start > 320 {
			continue
		}
		if counts[w.key] == 0 {
			distinct++
		}
		counts[w.key]++
		for left < right {
			first := words[left]
			count := counts[first.key]
			if count == 1 && w.end-first.start <= 320 {
				break
			}
			if count > 0 {
				counts[first.key]--
				if count == 1 {
					distinct--
				}
			}
			left++
		}
		width := w.end - words[left].start
		if distinct > best || (distinct == best && width < end-start) {
			start, end, best = words[left].start, w.end, distinct
		}
	}
	if best == 0 {
		return Passage{}, false
	}
	// Leave context on both sides, aligning to word boundaries when possible.
	lo := max(0, min(start-(480-(end-start))/2, len(text)-480))
	hi := min(len(text), lo+480)
	for lo > 0 && lo < start && !unicode.IsSpace(text[lo-1]) && !unspaced(text[lo-1]) {
		lo++
	}
	for hi < len(text) && hi > end && !unicode.IsSpace(text[hi]) && !unspaced(text[hi]) {
		hi--
	}
	for lo < start && unicode.IsSpace(text[lo]) {
		lo++
	}
	for hi > end && unicode.IsSpace(text[hi-1]) {
		hi--
	}
	p := Passage{focusStart: start, focusEnd: end, Start: lo, End: hi, Text: string(text[lo:hi]), Query: index}
	for _, w := range words {
		if w.start >= hi {
			break
		}
		if _, ok := counts[w.key]; ok && w.start >= lo && w.end <= hi {
			p.Matched = append(p.Matched, w.key)
			delete(counts, w.key)
		}
	}
	return p, true
}

func filler(key string) bool {
	const stop = " a al and are by con cual de del el en es for from how in is la las los of on or para por que the to un una what y "
	return strings.Contains(stop, " "+key+" ")
}
