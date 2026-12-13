package main

import (
	"strings"
	"testing"
)

func TestAccessibleSearch(t *testing.T) {
	for _, r := range []Request{{Query: "(", Value: "regex"}, {Query: " "}, {Query: "x", Value: "bad"}} {
		if _, err := treePattern(r); err == nil {
			t.Fatal(r)
		}
	}
	p, err := treePattern(Request{Query: "[áa]rbol [0-9]+", Value: "regex"})
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Repeat("🧭", 500) + "ÁRBOL 21\n"
	m := searchTree(strings.Repeat(s, 27), p, 24)
	rows := m["matches"].([]M)
	if len(rows) != 3 || rows[0]["line"] != 25 || rows[0]["start"] != 500 || rows[0]["end"] != 508 || m["more"] != false || !strings.Contains(rows[0]["text"].(string), "ÁRBOL 21") {
		t.Fatal(m)
	}
	p, _ = treePattern(Request{Query: ".x", Exact: true})
	if searchTree(".X\nyx\n.x", p, 0)["total"] != 1 {
		t.Fatal("literal")
	}
}
