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
