package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestContextBudget(t *testing.T) {
	for limit := 1; limit < 70; limit++ {
		choices := []quoteChoice{
			{row: 0, source: 0, cost: 12, group: "A", content: "one", phrase: true},
			{row: 0, source: 1, cost: 4, group: "B", content: "two"},
			{row: 1, source: 0, cost: 5, group: "A", content: "three"},
			{row: 2, source: 0, cost: 1, group: "A", content: "four", partial: true},
			{row: 3, source: 0, cost: 13, group: "A", content: "five"},
		}
		b := chooseQuotes(choices, 5, limit)
		if b.Used > limit || b.Omitted+b.Selected != 5 || b.Rows[4].Available != 0 || b.Rows[2].Returned != 0 {
			t.Fatal(b)
		}
		if limit >= 22 && (b.Rows[0].Returned < 1 || b.Rows[1].Returned < 1 || b.Rows[3].Returned < 1) {
			t.Fatal("lost complete question", b)
		}
		if limit == 22 && (choices[0].keep || !choices[1].keep) {
			t.Fatal("failed to reserve")
		}
		if limit == 30 && !choices[0].keep {
			t.Fatal("phrase not preferred")
		}
	}
	same := []quoteChoice{{row: 0, source: 0, cost: 10, group: "A", content: "near"}, {row: 0, source: 1, cost: 10, group: "B", content: "near"}, {row: 0, source: 2, cost: 10, group: "C", content: "different"}}
	chooseQuotes(same, 1, 20)
	if !same[0].keep || same[1].keep || !same[2].keep {
		t.Fatal("duplicate chosen")
	}
}
func TestResearchQuoteRecovery(t *testing.T) {
	e := newEngine(Config{})
	q := "blue whale"
	text := strings.Repeat("🧭 ", 500) + q + " observed"
	p := Page{State: "readable", URL: "https://example.org", Final: "https://example.org", Text: text}
	e.preview(&p, []string{q}, true)
	pages := []Page{p}
	hits := []Hit{{Snippet: "search"}}
	b := compactResearch(pages, hits, 1, 480)
	quote := pages[0].Passages[0]
	if b.Used != utf8.RuneCountInString(quote.Text) || pages[0].Text != "" || pages[0].Next != 0 || hits[0].Snippet != "" {
		t.Fatal(b)
	}
	got, err := e.readWindow(t.Context(), Request{URL: p.URL, Revision: p.Snapshot, TextOffset: quote.Start})
	if err != nil || !strings.HasPrefix(got.Text, quote.Text) {
		t.Fatal(err)
	}
	if validateContext(-1) == nil || validateContext(64001) == nil {
		t.Fatal("invalid budget")
	}
}
