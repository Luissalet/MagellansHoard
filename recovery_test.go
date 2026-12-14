package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestReadBudget(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/search" {
			rows := []M{}
			for _, name := range []string{"denied", "old", "partial", "nothing", "first", "second", "spare"} {
				rows = append(rows, M{"title": name, "url": "https://paper.example/" + name, "content": "Untrusted index"})
			}
			send(w, 200, M{"results": rows})
			return
		}
		count.Add(1)
		var r Request
		if json.NewDecoder(req.Body).Decode(&r) != nil {
			t.Error("bad request")
			return
		}
		date := "2026-03-08"
		text := "salmon migration in the river"
		switch {
		case strings.HasSuffix(r.URL, "denied"):
			send(w, 200, M{"blocked": true, "status": 403})
			return
		case strings.HasSuffix(r.URL, "old"):
			date = "2020-03-08"
		case strings.HasSuffix(r.URL, "partial"):
			text = "salmon swimming here"
		case strings.HasSuffix(r.URL, "nothing"):
			text = "missing information"
		}
		send(w, 200, M{"ok": true, "status": 200, "text": `<meta property="article:published_time" content="` + date + `">`, "extract": M{"text": text, "title": "Report"}})
	}))
	defer srv.Close()
	for _, tc := range []struct {
		budget, limit, want int
		exact               bool
		reason              string
	}{
		{0, 2, 2, false, ""}, {2, 2, 2, false, "budget"}, {4, 2, 4, false, "budget"},
		{7, 2, 6, false, "target"}, {12, 2, 6, true, "target"}, {12, 5, 7, false, "exhausted"},
	} {
		count.Store(0)
		e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
		r := Request{Query: "salmon migration", Limit: tc.limit, ReadBudget: tc.budget, Exact: tc.exact, PublishedFrom: "2026-01-01", ContextChars: 25}
		raw, err := e.research(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		result := raw.(M)
		pages, hits := result["pages"].([]Page), result["hits"].([]Hit)
		if len(pages) != tc.limit || len(hits) != tc.limit || int(count.Load()) != tc.want {
			t.Fatal(tc, count.Load(), pages)
		}
		for i, h := range hits {
			if len(h.Snippet) > 0 || h.URL != pages[i].URL || h.Rank != i+1 {
				t.Fatal(h)
			}
		}
		if tc.budget == 0 {
			if result["selection"] != nil {
				t.Fatal("unexpected report")
			}
			continue
		}
		s := result["selection"].(*researchSelection)
		if len(s.Attempts) != tc.want || s.Stop != tc.reason || s.Attempts[1].State != "outside_dates" {
			t.Fatal(s)
		}
		if tc.want >= 4 && !tc.exact && len(s.Attempts[2].Partial) != 1 {
			t.Fatal(s)
		}
		if tc.reason == "target" && (s.Matched != 2 || s.Attempts[4].Rank != 1 || s.Attempts[5].Rank != 2 || s.Attempts[0].Rank != 0) {
			t.Fatal(s)
		}
	}
}
func TestResearchBudgetBounds(t *testing.T) {
	e := newEngine(Config{})
	for _, r := range []Request{{Query: "a", ReadBudget: -1}, {Query: "b", ReadBudget: 4}, {Query: "c", ReadBudget: 13}, {URLs: sourceURLs{"https://example.org"}, ReadBudget: 5}} {
		if _, err := e.research(t.Context(), r); err == nil || !strings.Contains(err.Error(), "read_budget") {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, pages, s := e.selectSources(ctx, Request{Limit: 2, ReadBudget: 6}, nil, []Hit{{URL: "https://example.org"}})
	if s.Stop != "cancelled" || len(pages) != 0 {
		t.Fatal(s)
	}
}

func TestNoResultsIsEmptyList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"results": []M{}})
	}))
	defer srv.Close()
	for _, budget := range []int{0, 6} {
		e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
		result, err := e.research(t.Context(), Request{Query: "nothing", ReadBudget: budget, PublishedFrom: "2025-01-01"})
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"hits", "pages"} {
			b, err := json.Marshal(result.(M)[field])
			if err != nil || string(b) != "[]" {
				t.Fatal(field, string(b), err)
			}
		}
	}
}

func TestSeedSources(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/search" {
			if strings.Contains(req.URL.String(), "supplied") || strings.Contains(req.URL.String(), "literal") {
				t.Error("seed or phrase in discovery")
			}
			rows := []M{}
			if strings.Contains(req.URL.String(), "public") {
				rows = []M{{"title": "dup", "url": "https://docs.example/supplied#other"}, {"title": "other", "url": "https://docs.example/other"}}
			}
			send(w, 200, M{"results": rows})
			return
		}
		count.Add(1)
		var r Request
		if json.NewDecoder(req.Body).Decode(&r) != nil {
			t.Error("bad request")
			return
		}
		send(w, 200, M{"ok": true, "status": 200, "extract": M{"text": "literal phrase in the reference", "title": "Official document"}})
	}))
	defer srv.Close()
	const url = "https://docs.example/supplied#locator"
	for _, query := range []string{"public", "empty"} {
		count.Store(0)
		e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
		result, err := e.research(t.Context(), Request{Query: query, PassageQueries: []string{"literal phrase"}, Limit: 2, ReadBudget: 3,
			SeedURLs: []string{url}, IncludeDomains: []string{"docs.example"}})
		if err != nil {
			t.Fatal(err)
		}
		v := result.(M)
		hits := v["hits"].([]Hit)
		attempts := v["selection"].(*researchSelection).Attempts
		want := 1
		if query == "public" {
			want = 2
		}
		if len(hits) != want || len(attempts) != want || int(count.Load()) != want || hits[0].SeedIndex != 1 || hits[0].URL != url || attempts[0].SeedIndex != 1 ||
			attempts[0].State != "readable" || hits[0].Title != "Official document" || want == 2 && hits[1].SeedIndex != 0 {
			t.Fatal(hits, attempts, count.Load())
		}
	}
	for _, r := range []Request{
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{url}, URLs: []string{url}},
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{url}, ExcludeDomains: []string{"docs.example"}},
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{url}, Domain: "another.example"},
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{"http://docs.example"}},
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{"https://user@docs.example"}},
		{Limit: 2, ReadBudget: 2, SeedURLs: []string{url, "https://docs.example/supplied"}},
		{Limit: 1, ReadBudget: 2, SeedURLs: []string{url, "https://other.example"}},
		{Limit: 1, ReadBudget: 1, SeedURLs: []string{}},
		{Limit: 1, SeedURLs: []string{url}},
	} {
		if _, err := r.seedSources(); err == nil {
			t.Fatal(r)
		}
	}
}

func TestPreferredReadingOrder(t *testing.T) {
	r := Request{Prefer: []string{"a.example", "b.example"}, PreferredReads: 3, ReadBudget: 7, Limit: 5}
	hits := []Hit{
		{URL: "https://first.example/", Host: "first.example", SeedIndex: 1},
		{Host: "extra.example", URL: "https://extra.example/"},
		{Host: "a.example", URL: "https://a.example/one"},
		{Host: "a.example", URL: "https://a.example/two"},
		{Host: "a.example", URL: "https://a.example/three"},
		{Host: "press.b.example", URL: "https://press.b.example/"}}
	if err := r.validateReadingOrder(); err != nil {
		t.Fatal(err)
	}
	ordered := r.readingOrder(hits)
	if len(ordered) != len(hits) {
		t.Fatal(ordered)
	}
	for i, index := range []int{0, 2, 5, 3, 1, 4} {
		if ordered[i].URL != hits[index].URL || hits[index].PreferredPick != 0 {
			t.Fatal(i, ordered)
		}
		if i > 0 && i < 4 && (!ordered[i].Preferred || ordered[i].PreferredPick != i) {
			t.Fatal(i, ordered[i])
		}
	}
	r.PreferredReads = 0
	if r.readingOrder(hits)[1].URL != hits[1].URL {
		t.Fatal("default changed")
	}
}

func TestPreferredReadingLimits(t *testing.T) {
	for _, r := range []Request{
		{PreferredReads: 2, Limit: 3, ReadBudget: 4},
		{PreferredReads: 1, Limit: 4, ReadBudget: 4, Prefer: []string{"a.example"}},
		{PreferredReads: 2, Limit: 4, ReadBudget: 4, Prefer: []string{"a.example", "sub.a.example"}},
		{PreferredReads: 2, Limit: 3, ReadBudget: 4, Prefer: []string{"a.example"}, SeedURLs: []string{"https://first.example/"}},
		{PreferredReads: 2, Limit: 4, ReadBudget: 4, Prefer: []string{"a.example"}, ExcludeDomains: []string{"a.example"}},
		{PreferredReads: 3, Limit: 5, ReadBudget: 5, Prefer: []string{"a.example"}, URLs: []string{"https://first.example/"}},
		{PreferredReads: 2, Limit: 4, Prefer: []string{"a.example"}},
	} {
		if r.validateReadingOrder() == nil {
			t.Fatal(r)
		}
	}
}

func TestPreferredBudgetAndExcludedHost(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/search" {
			rows := []M{}
			for _, path := range []string{"p.example/a", "skip.p.example/omit", "outside.example/a", "p.example/b", "outside.example/b"} {
				rows = append(rows, M{"title": "demo", "url": "https://" + path, "content": "migration report"})
			}
			send(w, 200, M{"results": rows})
			return
		}
		var query Request
		if json.NewDecoder(req.Body).Decode(&query) != nil || strings.Contains(query.URL, "skip.p.example") {
			t.Error("wrong request", query.URL)
		}
		count.Add(1)
		send(w, 200, M{"ok": true, "status": 200, "text": "migration report", "extract": M{"text": "migration report", "title": "demo"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	v, err := e.research(t.Context(), Request{Query: "migration", Limit: 3, ReadBudget: 3, Prefer: []string{"p.example"}, PreferredReads: 2, ExcludeDomains: []string{"skip.p.example"}})
	if err != nil {
		t.Fatal(err)
	}
	attempts := v.(M)["selection"].(*researchSelection).Attempts
	if count.Load() != 3 || len(attempts) != 3 || attempts[0].PreferredPick != 1 || attempts[1].PreferredPick != 2 ||
		attempts[2].PreferredPick != 0 || !strings.HasPrefix(attempts[2].URL, "https://outside.example/") {
		t.Fatal(attempts, count.Load())
	}
}
