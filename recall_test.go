package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecallVersions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected fetch") }))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	url := "https://example.org/doc"
	a := Page{URL: url, Final: url, At: 10, Text: "東京の旅 🌐 Some text", State: "readable"}
	b := Page{URL: url, Final: url, At: 20, Text: strings.Repeat("x ", 2000) + "Binary search the container.", State: "readable"}
	e.remember(&a)
	e.remember(&b)
	r := Request{URLs: sourceURLs{url, url, url}, Revisions: []string{a.Snapshot, "missing", b.Snapshot}, Queries: []string{"東京", "binary search"}, Exact: true}
	raw, err := e.recall(r)
	if err != nil {
		t.Fatal(err)
	}
	out := raw.(M)
	pages := out["pages"].([]Page)
	if out["local"] != true || pages[0].Snapshot != a.Snapshot || pages[0].Passages[0].Text != a.Text || pages[1].State != "unavailable" ||
		pages[2].Snapshot != b.Snapshot || pages[2].Passages[0].Query != 2 || pages[2].TextSHA != b.TextSHA {
		t.Fatal(pages)
	}
	span := pages[2].Passages[0]
	if span.Text != string([]rune(b.Text)[span.Start:span.End]) {
		t.Fatal(span)
	}
	r.ContextChars = 480
	raw, err = e.recall(r)
	if err != nil || raw.(M)["pages"].([]Page)[0].Text != "" {
		t.Fatal(err)
	}
	r.PublishedFrom = "2022-01-01"
	raw, err = e.recall(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range raw.(M)["pages"].([]Page) {
		if p.Text != "" || len(p.Passages) > 0 || p.Snapshot != "" {
			t.Fatal(p)
		}
	}
	r.PublishedFrom = ""
	r.ExcludeDomains = []string{"example.org"}
	if _, err = e.recall(r); err == nil {
		t.Fatal("domain ignored")
	}
	r.ExcludeDomains = nil
	for _, ids := range [][]string{nil, {""}, {a.Snapshot, a.Snapshot, b.Snapshot}} {
		r.Revisions = ids
		if _, err = e.recall(r); err == nil {
			t.Fatal(ids)
		}
	}
}
func TestRecallFinalDomain(t *testing.T) {
	e := newEngine(Config{})
	p := Page{URL: "https://example.org/doc", Final: "https://other.example/doc", Text: "value", State: "readable"}
	e.remember(&p)
	raw, err := e.recall(Request{URLs: sourceURLs{p.URL}, Revisions: []string{p.Snapshot}, Queries: []string{"value"}, IncludeDomains: allowedDomains{"example.org"}})
	if err != nil {
		t.Fatal(err)
	}
	x := raw.(M)["pages"].([]Page)[0]
	if x.State != "outside_domains" || len(x.Passages) > 0 || x.Text != "" || x.Snapshot != "" {
		t.Fatal(x)
	}
}

func TestRecallSample(t *testing.T) {
	e := newEngine(Config{})
	part := "🌐 AB ab " + strings.Repeat("x ", 300)
	p := Page{State: "readable", URL: "https://example.org/doc", Final: "https://example.org/doc", Text: strings.Repeat(part, 7)}
	e.remember(&p)
	r := Request{URLs: sourceURLs{p.URL}, Revisions: []string{p.Snapshot}, Queries: []string{"ab", "missing"}, Exact: true, Limit: 3}
	raw, err := e.recall(r)
	if err != nil {
		t.Fatal(err)
	}
	page := raw.(M)["pages"].([]Page)[0]
	if len(page.Passages) != 3 || page.Coverage[1].Match != "none" {
		t.Fatal(page.Passages)
	}
	for i, s := range page.Passages {
		if s.Ordinal != 1+i*6 || s.Total != 14 || s.Query != 1 || s.Text != string([]rune(p.Text)[s.Start:s.End]) {
			t.Fatal(i, s)
		}
		if i > 0 && s.Start < page.Passages[i-1].End {
			t.Fatal("overlap")
		}
	}
	r.Limit = 6
	if _, err = e.recall(r); err == nil {
		t.Fatal("unbounded sample")
	}
	r.Limit = 3
	r.Exact = false
	if _, err = e.recall(r); err == nil {
		t.Fatal("sample requires exact")
	}
}

func TestSampleUnitBoundaries(t *testing.T) {
	p := Page{State: "readable", Text: "👋abAbcAB", Units: []Unit{{1, 0, 4}, {2, 4, 8}}}
	p.samplePhrases([]string{"ab"}, 4)
	if len(p.Passages) != 2 || p.Passages[1].Total != 2 || p.Passages[1].Page != 2 || p.Passages[1].Text != "bcAB" {
		t.Fatal(p.Passages)
	}
	p = Page{State: "readable", Text: "abc " + strings.Repeat("m", 500) + " abc", Cues: []cue{{0, 3, interval{0, 800}}, {505, 508, interval{1100, 1500}}}}
	p.samplePhrases([]string{"abc"}, 2)
	if len(p.Passages) != 2 || p.Passages[1].Time == nil || p.Passages[1].Time.Start != 1100 || p.Passages[1].Text != "abc" {
		t.Fatal(p.Passages)
	}
}

func TestAdjacentCueSample(t *testing.T) {
	p := Page{State: "readable"}
	if !webVTT("WEBVTT\n\n00:01.000 --> 00:02.000\nuno 🌐 dato\n\n00:07.000 --> 00:08.000\notro dato\n", false, &p) {
		t.Fatal("track")
	}
	p.samplePhrases([]string{"dato"}, 5)
	if len(p.Passages) != 2 || p.Passages[0].Text != "uno 🌐 dato" || p.Passages[1].Text != "otro dato" || p.Passages[1].Ordinal != 2 || p.Passages[1].Time.Start != 7000 {
		t.Fatal(p.Passages)
	}
}

func TestRecallCaseEdition(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	c := dossier{ID: randomID(), Scope: "saved", Version: 1, Status: "done"}
	url := "https://example.org/doc"
	p := Page{URL: url, Final: "https://example.com/doc", Text: "🌍 東京 " + strings.Repeat("x ", 800) + "東京", State: "readable"}
	if err := e.addSource(&c, candidate{URL: url}, p); err != nil {
		t.Fatal(err)
	}
	if err := e.store("history", versionKey(c.ID, 1), c); err != nil {
		t.Fatal(err)
	}
	current := c
	current.Sources = nil
	current.Version++
	if err := e.saveCase(&current); err != nil {
		t.Fatal(err)
	}
	r := Request{Op: "recall", Scope: c.Scope, ID: c.ID, Version: 1, Exact: true, Limit: 3, Queries: []string{"東京"}}
	get := func(r Request) Page {
		t.Helper()
		result, err := e.caseAction(context.Background(), r)
		if err != nil {
			t.Fatal(err)
		}
		return result.(M)["pages"].([]Page)[0]
	}
	a := get(r)
	if len(a.Passages) != 2 || a.Text != "" || a.Snapshot == "" {
		t.Fatal(a)
	}
	for _, v := range a.Passages {
		result, err := e.resolveEvidence(Request{Scope: c.Scope, Ref: v.Ref, Revision: a.TextSHA})
		if err != nil || result.(M)["quote"] != v.Text || result.(M)["version"] != 1 {
			t.Fatal(result, err)
		}
	}
	for _, key := range []string{"scope", "version", "missing", "invalid", "queries"} {
		x := r
		switch key {
		case "scope":
			x.Scope = "elsewhere"
		case "version":
			x.Version = 0
		case "missing":
			x.Version = 3
		case "invalid":
			x.Exact = false
		case "queries":
			x.Queries = nil
		}
		if _, err := e.caseAction(context.Background(), x); err == nil {
			t.Fatal(key)
		}
	}
	x := r
	x.ContextChars = 480
	if len(get(x).Passages) != 1 {
		t.Fatal("budget")
	}
	x = r
	x.PublishedFrom = "2024-01-01"
	if p := get(x); p.State != "date_unconfirmed" || len(p.Passages) != 0 || p.Snapshot != "" {
		t.Fatal(p)
	}
	for _, host := range []string{"example.org", "example.com"} {
		x = r
		x.ExcludeDomains = []string{host}
		if p := get(x); p.State != "outside_domains" || len(p.Passages) != 0 || p.Snapshot != "" || p.URL != "" {
			t.Fatal(p)
		}
	}
	p.Snapshot = a.Snapshot
	p.TextSHA = a.TextSHA
	p.Text = "changed"
	if err := e.store("evidence", p.Snapshot, p); err != nil {
		t.Fatal(err)
	}
	if p := get(r); p.State != "unavailable" || p.Snapshot != "" || len(p.Passages) > 0 {
		t.Fatal(p)
	}
}

func TestNearbyPassages(t *testing.T) {
	gap := strings.Repeat("x", 700)
	p := Page{State: "readable", Text: "🌐 α  東京" + gap + "東京🌞α" + gap + "α" + gap + "東京"}
	r := Request{Queries: []string{"α", "missing"}, Exact: true, Near: "東京"}
	if err := r.validateRecall(); err != nil {
		t.Fatal(err)
	}
	p.recallPassages(r)
	if len(p.Passages) != 1 || p.Coverage[1].Match != "none" {
		t.Fatal(p.Passages)
	}
	v := p.Passages[0]
	if v.Nearby.Gap != 1 || v.Ordinal != 2 || v.Total != 3 || v.Nearby.NearStart >= v.Nearby.Start {
		t.Fatal(v)
	}
	r.Limit = 3
	p.recallPassages(r)
	if len(p.Passages) != 2 || p.Passages[0].Nearby.Gap != 2 || p.Passages[0].End > p.Passages[1].Start {
		t.Fatal(p.Passages)
	}
	for _, v := range p.Passages {
		pair := v.Nearby
		if string([]rune(p.Text)[pair.Start:pair.End]) != "α" || string([]rune(p.Text)[pair.NearStart:pair.NearEnd]) != "東京" || v.Text != string([]rune(p.Text)[v.Start:v.End]) {
			t.Fatal(v)
		}
	}
	r.Exact = false
	if r.validateRecall() == nil {
		t.Fatal("requires exact")
	}
	r.Exact = true
	r.Near = strings.Repeat("i", 241)
	if r.validateRecall() == nil {
		t.Fatal("long phrase")
	}
	r.Near = "  "
	if r.validateRecall() == nil {
		t.Fatal("blank")
	}
}
func TestNearbyBoundaries(t *testing.T) {
	p := Page{State: "readable", Text: "one two ONE", Units: []Unit{{1, 0, 4}, {2, 4, 11}}}
	p.nearbyPhrases([]string{"one"}, "two", 1)
	if len(p.Passages) != 1 || p.Passages[0].Page != 2 || p.Passages[0].Ordinal != 2 || p.Passages[0].Text != "two ONE" {
		t.Fatal(p.Passages)
	}
	p.Units = nil
	p.Cues = []cue{{0, 3, interval{0, 500}}, {4, 7, interval{600, 900}}, {8, 11, interval{1200, 1600}}}
	p.nearbyPhrases([]string{"one"}, "two", 1)
	if len(p.Passages) != 1 || p.Passages[0].Time == nil || *p.Passages[0].Time != (interval{0, 900}) || p.Passages[0].Text != "one two" {
		t.Fatal(p.Passages)
	}
	p = Page{State: "readable", Text: "AlphaBeta"}
	p.nearbyPhrases([]string{"Alpha"}, "aBe", 1)
	if len(p.Passages) != 0 {
		t.Fatal("overlapping ranges")
	}
	p.nearbyPhrases([]string{"Alpha"}, "Beta", 1)
	if len(p.Passages) != 1 || p.Passages[0].Nearby.Gap != 0 {
		t.Fatal("adjacent ranges")
	}
}

func TestNearbyRepeatedNeighbour(t *testing.T) {
	for _, tc := range []struct {
		text, primary, near string
		gap, offset         int
	}{
		{"1000", "10", "00", 0, 2},
		{"東京京京", "東京", "京京", 0, 2},
		{"2000 kg", "kg", "00", 1, 2},
		{"x🌐🌐🌐", "x🌐", "🌐🌐", 0, 2},
	} {
		p := Page{State: "readable", Text: tc.text}
		p.nearbyPhrases([]string{tc.primary}, tc.near, 1)
		if len(p.Passages) != 1 || p.Passages[0].Nearby.NearStart != tc.offset || p.Passages[0].Nearby.Gap != tc.gap {
			t.Fatal(tc.text, p.Passages)
		}
	}
	if hits := literalStarts("aaaaa", "aa", 0, false); len(hits) != 2 || hits[1] != 2 {
		t.Fatal(hits)
	}
}
