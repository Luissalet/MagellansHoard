package main

import (
	"strings"
	"testing"
)

func TestProductDiscovery(t *testing.T) {
	for _, r := range []Request{{Country: "Spain"}, {Source: "news"}, {Channels: []string{"web", "images"}}} {
		if _, err := productQueries([]string{"Island"}, r); err == nil {
			t.Fatal(r)
		}
	}
	if _, err := productQueries([]string{"one", "two"}, Request{}); err == nil {
		t.Fatal("multiple")
	}
	for _, r := range []Request{{Country: "ES"}, {Country: "ES", Domain: "shop.example"}} {
		q, err := productQueries([]string{"Island"}, r)
		if err != nil || len(q) != 5 || q[0] != "Island" || strings.Contains(q[4], "site:*.es") != (r.Domain == "") {
			t.Fatal(q, err)
		}
	}
}
func TestProductPaths(t *testing.T) {
	hits := []Hit{{URL: "https://first.example/?x=/product/island", Title: "Island"},
		{URL: "https://foo.example/products/island"}, {URL: "https://www.foo.example/products/island-b"},
		{URL: "https://bar.example/ES/producto/Island"}, {URL: "http://odd.example/product/island"},
		{URL: "https://x.example/product/other"}, {URL: "https://first.example/products/", Title: "Island"}}
	h, paths := productRank(hits, "Island", 4)
	if len(h) != 4 || len(paths) != 3 || h[0].URL != hits[1].URL || h[1].URL != hits[3].URL || h[2].URL != hits[0].URL || h[3].URL != hits[2].URL {
		t.Fatal(h, paths)
	}
	for i, v := range h {
		if v.Rank != i+1 {
			t.Fatal(h)
		}
	}
}

func TestManualBehindStore(t *testing.T) {
	hits := []Hit{{URL: "https://manuals.example/products/model", Title: "Model user guide"}, {URL: "https://shop.example/model", Title: "Model"}}
	h, _ := productRank(hits, "Model", 1)
	if len(h) != 1 || h[0].URL != hits[1].URL {
		t.Fatal(h)
	}
}
