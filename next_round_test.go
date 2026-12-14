package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFollowUpPlan(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.URL.Path != "/api/link/chat" {
			t.Error("unexpected discovery", r.URL.Path)
		}
		leads := []nextQuestion{
			{"", "nueva consulta", "Verificar condiciones", 1, "20 EUR con envío."},
			{"", "NUEVA consulta", "Duplicado", 1, "20 EUR con envío."},
			{"", "anterior", "Repetición", 1, "20 EUR con envío."},
			{"", "otras tiendas", "Otro precio", 1, "35 EUR con envío."},
			{"", "site:example.org", "No usar operadores", 2, "35 EUR con envío."},
			{"", "extraviada", "Origen inventado", 99, "35 EUR con envío."},
			{"", "otras condiciones", "Cita distinta", 2, "35 EUR con envío."},
		}
		if count.Load() > 1 {
			leads = leads[3:6]
		}
		send(w, 200, M{"ok": true, "model": "test", "json": M{"leads": leads}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	c := reviewFixture(t, e, nil)
	c.Plan = Request{Queries: []string{"anterior"}, Budget: 4, URLs: sourceURLs{"https://one.org"}, IncludeDomains: allowedDomains{"one.org", "two.org"}, ExcludeDomains: []string{"blog.one.org"}, Days: 7, Languages: []string{"es"}, Channels: []string{"web"}, Exact: true, Depth: 2, Page: 2}
	if err := e.saveCase(&c); err != nil {
		t.Fatal(err)
	}
	r := Request{ID: c.ID, Scope: c.Scope, Version: 1, Query: "Precio final"}
	for _, bad := range []Request{{ID: c.ID, Query: "test"}, {ID: c.ID, Query: "test", Scope: "other", Version: 1}, {ID: c.ID, Query: "test", Version: 2}} {
		if _, err := e.planSearch(t.Context(), bad); err == nil {
			t.Fatal(bad)
		}
	}
	if count.Load() != 0 {
		t.Fatal("model call on invalid edition")
	}
	out, err := e.planSearch(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	v := out.(M)
	leads := v["leads"].([]researchLead)
	if len(leads) != 2 || v["discarded"] != 5 || v["from_direct"] != true {
		t.Fatal(v)
	}
	for i, lead := range leads {
		q := lead.Evidence
		var p Page
		if e.loadRecord("evidence", q.Snapshot, &p) != nil || p.TextSHA != q.Hash || q.Source != i || string([]rune(p.Text)[q.Start:q.End]) != q.Text {
			t.Fatal(q)
		}
	}
	raw, _ := json.Marshal(v["plan"])
	var plan Request
	if json.Unmarshal(raw, &plan) != nil || len(plan.Queries) != 2 || len(plan.IncludeDomains) != 2 || len(plan.ExcludeDomains) != 1 || plan.Budget != 4 || plan.Days != 7 || plan.Page != 0 || plan.Depth != 0 || !plan.Exact || plan.URLs != nil || len(plan.Languages) != 1 {
		t.Fatal(string(raw))
	}
	out, err = e.planSearch(t.Context(), r)
	if err != nil || out.(M)["plan"] != nil {
		t.Fatal("unverified suggestion", out, err)
	}
	if len(e.cases(c.Scope)) != 1 || count.Load() != 2 {
		t.Fatal("side effect")
	}
}
