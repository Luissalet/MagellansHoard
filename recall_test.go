package main

import (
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
