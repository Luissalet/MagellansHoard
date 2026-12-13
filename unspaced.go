package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

func foldDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return r
	}, s)
}

// Match complete requested sequences inside unsegmented text. Use only
// one-to-one digit folding so all positions still point at the original runes.
func passageWords(words []word, query string) []word {
	if strings.IndexFunc(query, unspaced) < 0 {
		return words
	}
	type pattern struct {
		spelling string
		key      string
	}
	starts := map[rune][]pattern{}
	for _, term := range tokenize([]rune(query)) {
		if len(term.key) > 320 || utf8.RuneCountInString(term.key) < 2 || strings.IndexFunc(term.key, unspaced) < 0 {
			continue
		}
		spelling := foldDigits(term.key)
		r, _ := utf8.DecodeRuneInString(spelling)
		starts[r] = append(starts[r], pattern{spelling, term.key})
	}
	if len(starts) == 0 {
		return words
	}
	var matches []word
	for _, w := range words {
		if strings.IndexFunc(w.key, unspaced) < 0 {
			matches = append(matches, w)
			continue
		}
		s := foldDigits(w.key)
		start := w.start
		prev := rune(0)
		found := false
		for len(s) > 0 {
			r, n := utf8.DecodeRuneInString(s)
			best := pattern{}
			for _, p := range starts[r] {
				if len(p.spelling) <= len(best.spelling) || !strings.HasPrefix(s, p.spelling) {
					continue
				}
				// Avoid matching part of a number, including a different model or year.
				last, _ := utf8.DecodeLastRuneInString(p.spelling)
				next, _ := utf8.DecodeRuneInString(s[len(p.spelling):])
				if (unicode.IsDigit(r) && unicode.IsDigit(prev)) || (unicode.IsDigit(last) && unicode.IsDigit(next)) {
					continue
				}
				best = p
			}
			if best.key == "" {
				s = s[n:]
				start++
				prev = r
				continue
			}
			end := start + utf8.RuneCountInString(best.spelling)
			matches = append(matches, word{key: best.key, start: start, end: end})
			found = true
			prev, _ = utf8.DecodeLastRuneInString(best.spelling)
			start = end
			s = s[len(best.spelling):]
		}
		if !found {
			matches = append(matches, w)
		}
	}
	return matches
}
