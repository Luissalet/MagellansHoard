package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPinnedRound(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/link/chat" {
			t.Error("unexpected browsing")
		}
		calls.Add(1)
		send(w, 200, M{"ok": true, "model": "test", "json": M{"leads": []M{
			{"id": 1, "query": "PreVia", "quote": "prueba literal", "reason": "repeat"},
			{"id": 1, "query": "falsa", "quote": "prueba inventada", "reason": "bad"},
			{"id": 1, "query": "nueva", "phrase": "event date", "quote": "prueba literal", "reason": "check"},
			{"id": 1, "query": "otra", "phrase": "site:example.org", "quote": "prueba literal", "reason": "check"},
			{"id": 1, "query": "otra vez", "quote": "aaaaaa", "reason": "ambiguous"},
		}}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	p := Page{URL: "https://example.org/a", Final: "https://example.org/a", State: "readable", Text: "🌍 Una prueba literal aaaaaaa"}
	e.remember(&p)
	start, end := 2, len([]rune(p.Text))
	x := pinnedPassage{p.URL, p.Snapshot, p.TextSHA, &start, &end}
	r := Request{Query: "¿fecha?", Queries: []string{"previa"}, Pinned: []pinnedPassage{x}, IncludeDomains: allowedDomains{"example.org"}}
	raw, err := e.planSearch(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	out := raw.(M)
	leads := out["leads"].([]researchLead)
	if len(leads) != 2 || leads[0].Evidence.Start != 6 || leads[0].Evidence.Text != "prueba literal" || leads[1].Phrase != "" || out["discarded"] != 3 {
		t.Fatal(out)
	}
	plan := out["plan"].(M)
	if plan["include_domains"] == nil || plan["passage_queries"].([]string)[0] != "event date" {
		t.Fatal(plan)
	}
	bad := x
	bad.Hash = strings.Repeat("0", 64)
	large := end + 1
	outside := x
	outside.End = &large
	for _, req := range []Request{{Pinned: []pinnedPassage{}}, {Pinned: []pinnedPassage{bad}}, {Pinned: []pinnedPassage{outside}}, {Pinned: []pinnedPassage{{}}}, {Pinned: r.Pinned, ID: "a"}, {Pinned: r.Pinned, ExcludeDomains: []string{"example.org"}}} {
		req.Query = "goal"
		if _, err = e.planSearch(t.Context(), req); err == nil {
			t.Error(req)
		}
	}
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}
