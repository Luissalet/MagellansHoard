package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarketTargets(t *testing.T) {
	for _, raw := range []string{"https://www.game.es@bad.test/a/123456", "http://www.game.es/a/123456", "https://www.game.es/a/123456?buy=1", "https://www.cardmarket.com/account", "https://www.tcggo.com/a/../cart"} {
		if _, err := marketTarget(Request{URL: raw}); err == nil {
			t.Fatal(raw)
		}
	}
	if target, err := marketTarget(Request{Query: "a&b"}); err != nil || target != "https://www.google.es/search?udm=28&hl=es&gl=es&q=a%26b" {
		t.Fatal(target)
	}
	if _, err := newEngine(Config{}).browsers.run(context.Background(), Request{Op: "guest_market"}); err == nil {
		t.Fatal("shared session")
	}
}

func TestCommerceLimits(t *testing.T) {
	e := newEngine(Config{})
	for _, r := range []Request{{URL: "https://shop.example", Postcode: "x"}, {URL: "http://example.org", Postcode: "12345"}, {URL: "https://127.0.0.1", Postcode: "12345"}} {
		if _, err := e.quote(context.Background(), r); err == nil {
			t.Fatal(r)
		}
	}
	if _, err := e.browsers.run(context.Background(), Request{Op: "guest_quote"}); err == nil {
		t.Fatal("session reuse")
	}
	if _, err := e.multiSearch(context.Background(), Request{}); err == nil {
		t.Fatal("missing query")
	}
}
func TestMultiSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"results":[{"url":"https://shop.example/p","title":"shared example","engine":"example"}]}`)
	}))
	defer srv.Close()
	out, err := newEngine(Config{Searx: srv.URL}).multiSearch(context.Background(), Request{Queries: []string{"shared", "example"}})
	if err != nil {
		t.Fatal(err)
	}
	x := out.(M)
	if len(x["hits"].([]Hit)) != 1 || len(x["matched_queries"].(map[string][]int)["https://shop.example/p"]) != 2 {
		t.Fatal(x)
	}
}
