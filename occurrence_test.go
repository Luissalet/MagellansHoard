package main

import (
	"context"
	"strings"
	"testing"
)

func TestOccurrenceSnapshot(t *testing.T) {
	e := newEngine(Config{})
	src := "😄 İce iCE\n\nIce and ICE"
	p := Page{State: "readable", URL: "https://example.org/doc", Text: src, Units: []Unit{{1, 0, 9}, {2, 11, 22}}, Trimmed: true}
	e.remember(&p)
	index := 3
	r := Request{URL: p.URL, Revision: p.Snapshot, Query: "ICE", Exact: true, Occurrence: &index}
	got, err := e.readWindow(context.Background(), r)
	if err != nil || got.Occurrence == nil || *got.Occurrence != (occurrenceResult{4, 3, 11, 14}) || !got.Trimmed || got.Text != "" || len(got.Passages) != 1 || got.Passages[0].Page != 2 || got.Passages[0].Text != "Ice and ICE" {
		t.Fatal(got, err)
	}
	index = 5
	got, err = e.readWindow(context.Background(), r)
	if err != nil || got.Occurrence.Total != 4 || got.Occurrence.Index != 0 || len(got.Passages) != 0 {
		t.Fatal(got, err)
	}
	r.Query = "ice\n\nice"
	got, err = e.readWindow(context.Background(), r)
	if err != nil || got.Occurrence.Total != 0 {
		t.Fatal(got, err)
	}
	index = 0
	if _, err = e.readWindow(context.Background(), r); err == nil {
		t.Fatal("zero ordinal")
	}
	index = 1
	r.Exact = false
	if _, err = e.readWindow(context.Background(), r); err == nil {
		t.Fatal("requires exact")
	}
	r.Exact = true
	r.Query = strings.Repeat("x", 481)
	if _, err = e.readWindow(context.Background(), r); err == nil {
		t.Fatal("oversized")
	}
	r.Occurrence = nil
	r.Query = "ICE"
	got, err = e.readWindow(context.Background(), r)
	if err != nil || got.Occurrence != nil || got.Passages[0].Page != 1 {
		t.Fatal(got, err)
	}
}
func TestOccurrenceTimingAndBounds(t *testing.T) {
	p := Page{State: "readable", Text: "aaaaa\n😀 aaaa", Cues: []cue{{0, 5, interval{0, 800}}, {6, 12, interval{1340, 1820}}}}
	p.occurrence("aa", 4)
	if *p.Occurrence != (occurrenceResult{4, 4, 10, 12}) || len(p.Passages) != 1 || p.Passages[0].Time.Start != 1340 || p.Passages[0].Text != "😀 aaaa" {
		t.Fatal(p)
	}
	p = Page{State: "readable", Text: strings.Repeat("🙂", maxReader)}
	p.occurrence("🙂", maxReader)
	if p.Occurrence.Total != maxReader || p.Occurrence.End != maxReader || len(p.Passages) != 1 {
		t.Fatal(p.Occurrence)
	}
}
