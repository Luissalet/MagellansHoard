package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestDependentClaims(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	c := dossier{ID: randomID(), Version: 1, Scope: "test", Plan: Request{Fields: []string{"Precio", "Entrega"}, Queries: []string{"comparar modelos", "superficie lunar", "lectura", "kilómetros", "precio especial"}}}
	var text strings.Builder
	for i := range 160 {
		fmt.Fprintf(&text, "lectura%d ", i)
	}
	for i := range 7 {
		host := fmt.Sprintf("https://site%d.org/news", i)
		body := fmt.Sprintf("🧭 Edición %d\n%s\nComparar modelos en la superficie\nPrecio 20 EUR\nLocal %d", i, text.String(), i)
		if i == 5 {
			body = strings.Replace(body, "20 EUR", "35 EUR", 1)
		}
		if i == 6 {
			body = "Lectura del catálogo a pie de calle\nPrecio 20 EUR"
		}
		if err := e.addSource(&c, candidate{}, Page{URL: host, Final: host, State: "readable", Text: body}); err != nil {
			t.Fatal(err)
		}
	}
	e.compareSources(&c)
	if err := e.saveCase(&c); err != nil {
		t.Fatal(err)
	}
	rows := c.report()["rows"].([]M)
	if len(rows) != 7 || rows[0]["status"] != "matched" || rows[1]["status"] != "partial" || rows[3]["status"] != "missing" || rows[4]["status"] != "partial" {
		t.Fatalf("incorrect coverage %+v", c.Findings)
	}
	if rows[5]["group_count"] != 2 || rows[5]["status"] != "review" || rows[6]["status"] != "missing" {
		t.Fatal(rows[5], rows[6])
	}
	cites := rows[5]["citations"].([]excerpt)
	if len(cites) != 3 || len(cites[0].Also) != 4 || cites[1].Group != 1 || cites[1].Quote != "Precio 35 EUR" || cites[2].Group != 2 {
		t.Fatal(cites)
	}
	for _, r := range rows {
		for _, q := range r["citations"].([]excerpt) {
			v, err := e.resolveEvidence(Request{Ref: q.Ref})
			if err != nil || v.(M)["quote"] != q.Quote {
				t.Fatal("unresolvable citation", q, err)
			}
		}
	}
}
func TestSourceGrouping(t *testing.T) {
	c := dossier{Sources: []source{{Publisher: "a"}, {Publisher: "b"}, {Publisher: "b"}, {Publisher: "c"}}}
	ids := []int{2, 1, 3, 0}
	short := "Precio 20 EUR"
	long := "Los precios de esta oferta se mantienen hasta el mes de diciembre incluido."
	groups := c.groups(ids, map[int]string{0: long, 1: long, 2: short, 3: short})
	if len(groups) != 2 || len(groups[0]) != 3 {
		t.Fatal(groups)
	}
	if similarity(signature(strings.Repeat("common header ", 200)), signature(strings.Repeat("common header ", 200))) != 0 {
		t.Fatal("repeated navigation")
	}
	var b strings.Builder
	for i := range 9000 {
		fmt.Fprintf(&b, "muestra%d ", i)
	}
	body := b.String()
	if len(signature(body)) != sampleSize || similarity(signature(body), signature(body+" extra")) < 99 || similarity(signature(body), signature(body[:3000])) >= 80 {
		t.Fatal("sample thresholds")
	}
}
func TestCaseSensitiveUnits(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	c := dossier{ID: randomID(), Version: 1, Plan: Request{Fields: []string{"Power"}}}
	for _, unit := range []string{"MW", "mW"} {
		u := "https://site.org/" + unit
		if err := e.addSource(&c, candidate{}, Page{URL: u, Final: u, State: "readable", Text: "Power 1 " + unit}); err != nil {
			t.Fatal(err)
		}
	}
	f := c.contrast()[0]
	if f.Excerpts != 2 || f.Status != "review" || len(f.Groups) != 1 {
		t.Fatal(f)
	}
	quotes := c.report()["rows"].([]M)[0]["citations"].([]excerpt)
	if len(quotes) != 2 || quotes[0].Quote != "Power 1 MW" || quotes[1].Quote != "Power 1 mW" {
		t.Fatal(quotes)
	}
}
