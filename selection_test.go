package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestVerifiedDOISource(t *testing.T) {
	const doi = "10.1234/abcd"
	const resolver = "https://doi.org/" + doi
	const final = "https://journal.example/articles/1"
	const validMeta = `<meta name="citation_doi" content="10.1234/ABCD"><meta name="prism.doi" content="doi:10.1234/abcd">`
	for _, tc := range []struct {
		url, dest, markup string
		valid             bool
	}{
		{resolver, final, validMeta, true},
		{resolver, final, `<meta name="dc.identifier" content="https://doi.org/10.1234/abcd">`, true},
		{resolver, "http://journal.example", validMeta, false},
		{"https://doi.org.example/" + doi, final, validMeta, false},
		{resolver + "?id=another", final, validMeta, false},
		{resolver, final, "<body>" + validMeta, false},
		{resolver, final, `<meta name="citation_reference" content="10.1234/abcd">`, false},
		{resolver, final, validMeta + `<meta name="doi" content="10.1234/different">`, false},
	} {
		if got := landingDOI(Page{URL: tc.url, Final: tc.dest, Status: 200}, tc.markup); (got == doi) != tc.valid {
			t.Fatal(tc, got)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"ok": true, "status": 200, "final_url": final, "text": validMeta + `<meta name="citation_publication_date" content="2025-03-01">`, "extract": M{"text": "Recycling: a study", "title": "Recycling"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	for _, tc := range []struct {
		enabled    bool
		exclude    []string
		from, want string
	}{
		{false, nil, "", "redirect"}, {true, nil, "2025-03-01", "readable"}, {true, nil, "2026-03-01", "outside_dates"}, {true, []string{"journal.example"}, "", "outside_domains"},
	} {
		r := Request{URLs: []string{resolver}, Query: "recycling", ResolveDOI: tc.enabled, ExcludeDomains: tc.exclude, PublishedFrom: tc.from}
		raw, err := e.research(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		p := raw.(M)["pages"].([]Page)[0]
		if p.State != tc.want {
			t.Fatal(tc, p)
		}
		if tc.want == "readable" {
			saved, err := e.snapshot(p.Snapshot, resolver)
			if err != nil || len(p.Passages) != 1 || saved.ResolvedDOI != doi || saved.Final != final {
				t.Fatal(err, p)
			}
		} else if len(p.Passages) > 0 || p.Snapshot != "" || p.ResolvedDOI != "" {
			t.Fatal(p)
		}
	}
}

func TestQuerySelection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		txt := "beans"
		if strings.HasSuffix(req.URL, "3") {
			txt = "peas"
		}
		if strings.HasSuffix(req.URL, "4") {
			txt = "beans lentils"
		}
		send(w, 200, M{"ok": true, "status": 200, "extract": M{"text": txt, "title": "Food"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	var hits []Hit
	for _, s := range []string{"1", "2", "3", "4", "5"} {
		hits = append(hits, Hit{URL: "https://food.example/" + s})
	}
	for _, tc := range []struct {
		cover                bool
		limit, budget, tried int
		ids, missing         []int
		stop                 string
	}{
		{false, 2, 5, 2, []int{1, 2}, []int{2, 3}, "target"},
		{true, 2, 3, 3, []int{1, 3}, []int{3}, "budget"},
		{true, 2, 5, 4, []int{3, 4}, []int{}, "target"},
		{true, 1, 5, 5, []int{4}, []int{2}, "exhausted"},
	} {
		r := Request{Limit: tc.limit, ReadBudget: tc.budget, CoverQueries: tc.cover, Exact: true}
		picks, pages, s := e.selectSources(t.Context(), r, []string{"beans", "peas", "lentils"}, hits)
		if len(s.Attempts) != tc.tried || s.Stop != tc.stop || !slices.Equal(s.Missing, tc.missing) || s.Matched != tc.limit || len(picks) != tc.limit {
			t.Fatal(tc, s)
		}
		for i, id := range tc.ids {
			if pages[i].URL != hits[id-1].URL || picks[i].URL != pages[i].URL || s.Attempts[id-1].Rank != i+1 {
				t.Fatal(tc, s)
			}
			for _, quote := range pages[i].Passages {
				if !slices.Contains(s.ByQuery[quote.Query-1], i+1) {
					t.Fatal(tc, s)
				}
			}
		}
	}
	if _, err := e.research(t.Context(), Request{Query: "beans", CoverQueries: true}); err == nil {
		t.Fatal("unbounded coverage")
	}
}
