package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Match line by line with Go's linear-time regular expressions. Always cut
// long lines around the match, keeping offsets relative to the original.
func treePattern(r Request) (*regexp.Regexp, error) {
	if strings.TrimSpace(r.Query) == "" || len(r.Query) > 384 {
		return nil, fmt.Errorf("use a non-empty query up to 384 bytes")
	}
	pattern := regexp.QuoteMeta(r.Query)
	if r.Value == "regex" {
		pattern = r.Query
	} else if r.Value != "" && r.Value != "literal" {
		return nil, fmt.Errorf("use literal or regex")
	}
	if !r.Exact {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}
func searchTree(tree string, pattern *regexp.Regexp, offset int) M {
	total := 0
	rows := []M{}
	for i, line := range strings.Split(tree, "\n") {
		loc := pattern.FindStringIndex(line)
		if loc == nil {
			continue
		}
		total++
		if total <= offset || len(rows) >= 24 {
			continue
		}
		start := utf8.RuneCountInString(line[:loc[0]])
		raw := []rune(line)
		a := max(0, start-96)
		b := min(len(raw), a+400)
		rows = append(rows, M{"line": i + 1, "text": string(raw[a:b]), "start": start, "end": start + utf8.RuneCountInString(line[loc[0]:loc[1]]), "text_offset": a, "clipped": a > 0 || b < len(raw), "trailing": b < len(raw)})
	}
	return M{"matches": rows, "total": total, "offset": offset, "more": offset+len(rows) < total}
}
