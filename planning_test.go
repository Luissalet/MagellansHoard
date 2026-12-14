package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFusedResults(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if r.URL.Query().Get("pageno") != "2" {
			t.Error("wrong page")
		}
		site := "https://" + r.URL.Query().Get("language") + ".example.org/"
		send(w, 200, M{"results": []M{{"title": "regional", "url": site}, {"title": "common", "url": "https://common.org"}}})
	}))
	defer srv.Close()
	e := newEngine(Config{Searx: srv.URL})
	q := Request{Query: "catalog", Page: 2, Languages: []string{"en", "fr", "en"}}
	v, err := e.search(t.Context(), q)
	if err != nil || len(v.Hits) != 3 || v.Hits[0].Host != "common.org" || len(v.Hits[0].Routes) != 2 {
		t.Fatal(v, err)
	}
	q.Prefer = []string{"fr.example.org"}
	u, err := e.search(t.Context(), q)
	if err != nil || !u.Hits[0].Preferred || !u.Cached || n.Load() != 2 {
		t.Fatal(u, err)
	}
	q.Languages = []string{"en"}
	q.Prefer = nil
	single, _ := e.search(t.Context(), q)
	if single.Hits[0].Preferred || single.Hits[0].Host != "en.example.org" || len(single.Hits[0].Routes) > 0 {
		t.Fatal("cache contaminated")
	}
	q.Languages = []string{"en&extra"}
	if _, err := e.search(t.Context(), q); err == nil {
		t.Fatal("invalid language")
	}
}
func TestTypedExtraction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"ok": true, "model": "test", "json": M{"cells": []answer{
			{1, 1, "20", "20 EUR con envío."}, {2, 1, "0", "20 EUR"}, {3, 1, "35", "35 EUR"}, {4, 1, "A", "modelo A"}, {4, 1, "A", "modelo A"}}}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	c := reviewFixture(t, e, nil)
	q := Request{ID: c.ID, Op: "extract", Query: "Precio", Schema: []fieldSpec{{"Precio", "integer"}, {"Otro", "number"}, {"Entrega", "number"}, {"Producto", "text"}, {"Fecha", "date"}}}
	for range 2 {
		out, err := e.analyze(t.Context(), q)
		if err != nil {
			t.Fatal(err)
		}
		cells := out.(assessment).Result.Cells
		if len(cells) != 5 || cells[0].Value == nil || string(*cells[0].Value) != "20" || cells[3].Status != "ambiguous" || cells[4].Status != "missing" {
			t.Fatal(cells)
		}
		for _, v := range cells[1:] {
			if v.Value != nil || v.Citation != nil || v.Ref != "" {
				t.Fatal("unsupported value", v)
			}
		}
		ref, err := e.resolveEvidence(Request{Ref: cells[0].Ref, Revision: cells[0].Citation.Hash})
		if err != nil || ref.(M)["quote"] != "20 EUR con envío." {
			t.Fatal(ref, err)
		}
	}
}
func TestLivePlan(t *testing.T) {
	file := os.Getenv("MAGELLAN_LIVE_TOKEN_FILE")
	if file == "" {
		t.Skip("requires registered service")
	}
	token, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(Config{Hub: "http://127.0.0.1:8810"})
	e.token = strings.TrimSpace(string(token))
	v, err := e.planSearch(t.Context(), Request{Query: "¿Cómo se comporta Array.prototype.reduce sin valor inicial en un array vacío según el estándar ECMAScript?"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v)
	t.Log(string(b))
	c := reviewFixture(t, e, nil)
	out, err := e.analyze(t.Context(), Request{ID: c.ID, Op: "extract", Query: "Ficha del modelo A en enero de 2026", Schema: []fieldSpec{{"Precio final en euros", "integer"}, {"Moneda", "text"}, {"Peso en gramos", "number"}}})
	if err != nil {
		t.Fatal(err)
	}
	cells := out.(assessment).Result.Cells
	b, _ = json.Marshal(cells)
	t.Log(string(b))
	if cells[0].Value == nil || string(*cells[0].Value) != "20" || cells[1].Literal != "EUR" || cells[2].Value != nil {
		t.Error("unexpected extraction")
	}
}

func TestTypedBoundaries(t *testing.T) {
	for _, test := range []struct {
		text, literal, kind string
		valid               bool
	}{
		{"En 2026 el precio es 20 EUR", "20", "integer", true},
		{"En 2026", "20", "integer", false},
		{"Cambio de -20", "20", "integer", false},
		{"Cambio de -20", "-20", "integer", true},
		{"Precio 20,5", "20", "integer", false},
		{"Precio 1 200 EUR", "200", "number", false},
		{"Índice 1.25", "1.25", "number", true},
		{"Índice 1e-3", "1", "number", false},
		{"Price .25 EUR", "25", "number", false},
		{"Price ,25 EUR", "25", "integer", false},
		{"Constant 1e3", "3", "number", false},
		{"Length 1e-4", "-4", "integer", false},
		{"Length 8.5E+4", "4", "integer", false},
		{"Length .23E-4", "-4", "integer", false},
		{"Ratio 5/10", "5", "integer", false},
		{"Cambio − 2", "2", "integer", false},
		{"Cambio 20.", "20", "integer", true},
		{"Hora 19:59", "19", "integer", false},
		{"Fecha 2026-02-29", "2026-02-29", "date", false},
		{"Fecha 2024-02-29", "2024-02-29", "date", true},
	} {
		v := checkedCell(dossier{}, fieldSpec{"campo", test.kind}, answer{1, 1, test.literal, test.text}, []evidenceSpan{{Text: test.text}}, []rune(test.text))
		if (v.Value != nil) != test.valid {
			t.Error(test)
		}
	}
	if checkedCell(dossier{}, fieldSpec{"campo", "integer"}, answer{1, 1, "20", "20"}, []evidenceSpan{{Text: "20", Start: 1}}, []rune("120")).Value != nil {
		t.Error("clipped number")
	}
}
func TestMissingPublisher(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if strings.Contains(r.URL.Query().Get("q"), "site:primary.org") {
			send(w, 200, M{"results": []M{{"title": "first", "url": "https://primary.org/a"}, {"title": "second", "url": "https://primary.org/b"}}})
		} else {
			send(w, 200, M{"results": []M{{"title": "independent", "url": "https://review.org"}}})
		}
	}))
	defer srv.Close()
	e := newEngine(Config{Searx: srv.URL})
	q := Request{Query: "catalog", Prefer: []string{"primary.org"}}
	v, err := e.search(t.Context(), q)
	if err != nil || len(v.Hits) != 3 || v.Hits[0].Host != "primary.org" || v.Hits[1].Host != "review.org" || n.Load() != 2 {
		t.Fatal(v, err)
	}
	q.Domain = "review.org"
	v, err = e.search(t.Context(), q)
	if err != nil || len(v.Hits) != 1 || v.Hits[0].Host != "review.org" || n.Load() != 3 {
		t.Fatal(v, err)
	}
}

func TestPlanPassages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"ok": true, "model": "test", "json": M{
			"prefer": []string{"docs.example.org", "example.org", "api.docs.example.org", "api.test.org"}, "answer_parts": []string{" Día  de apertura ", "開業"}, "title": "Title", "queries": []string{"public search"}, "schema": []fieldSpec{{"field", "text"}},
			"passage_queries": []string{" ", " local   phrase ", "Local phrase", "!x", "https://example.org", "site:a.example", strings.Repeat("á", 181), "開業", "初日", "extra"},
		}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	e.token = "test"
	v, err := e.planSearch(t.Context(), Request{Query: "Question"})
	if err != nil {
		t.Fatal(err)
	}
	p := v.(M)["plan"].(plan)
	if strings.Join(p.Prefer, "/") != "docs.example.org/api.test.org" {
		t.Fatal(p.Prefer)
	}
	if p.AnswerParts != nil {
		t.Fatal("unsolicited parts")
	}
	withParts, err := e.planSearch(t.Context(), Request{Query: "Question", SuggestParts: true})
	if err != nil {
		t.Fatal(err)
	}
	draft := withParts.(M)["plan"].(plan)
	if strings.Join(draft.AnswerParts, "/") != "Día de apertura/開業" || strings.Join(draft.Queries, "/") != "public search" {
		t.Fatal(draft)
	}
	if strings.Join(p.PassageQueries, "/") != "local phrase/開業/初日" || strings.Join(p.Queries, "/") != "public search" || localPhrases(nil) != nil {
		t.Fatal(p)
	}
}

func TestRejectPartialBreakdown(t *testing.T) {
	for _, items := range [][]string{{"one", "  "}, {"First", " first "}, {"!abc"}, {"SITE:test"}, {"https://example.org"}, {strings.Repeat("x", 141)}, {"a", "b", "c", "d", "e"}} {
		if answerParts(items) != nil {
			t.Fatal(items)
		}
	}
	e := newEngine(Config{})
	for _, r := range []Request{{Query: "q", ID: "test", SuggestParts: true}, {Query: "q", Pinned: []pinnedPassage{}, SuggestParts: true}} {
		if _, err := e.planSearch(t.Context(), r); err == nil || !strings.Contains(err.Error(), "suggest_parts") {
			t.Fatal(err)
		}
	}
}
