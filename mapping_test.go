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

func TestMapWindows(t *testing.T) {
	var calls atomic.Int32
	var changed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req Request
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("empty request")
			return
		}
		if !strings.HasPrefix(req.URL, "https://www.example.org/docs/") {
			t.Error("outside section", req.URL)
		}
		body := `<a href="/docs/a">Alpha</a><a href="/docs/b">Beta</a><a href="/docs/a#section">duplicate</a><a href="/extra">Excluded</a><a href="https://other.example.org/docs/a">Excluded</a>`
		if req.URL == "https://www.example.org/docs/b" {
			body = `<a href="/docs/detail">Manual Beta</a>`
			if changed.Load() {
				body = `<a href="/docs/new">Nuevo</a>`
			}
		}
		send(w, 200, M{"ok": true, "status": 200, "text": body, "final_url": req.URL, "extract": M{"text": ""}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	root := "https://www.example.org/docs/"
	invoke := func(r Request) M {
		t.Helper()
		v, err := e.siteMap(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return v.(M)
	}
	m := invoke(Request{URL: root, Value: "/docs/", Depth: 2, Budget: 2, Limit: 1, Query: "beta"})
	links := m["links"].([]mapLink)
	if len(links) != 1 || m["total"] != 3 || m["stop_reason"] != "budget" || !m["truncated"].(bool) || links[0].URL != root+"b" {
		t.Fatal(m)
	}
	rev := m["revision"].(string)
	changed.Store(true)
	window := invoke(Request{URL: root, Offset: 1, Revision: rev})
	if calls.Load() != 2 || window["links"].([]mapLink)[0].URL != root+"detail" || window["links"].([]mapLink)[0].Via != 1 {
		t.Fatal(window)
	}
	if _, err := e.siteMap(t.Context(), Request{URL: root + "different", Revision: rev}); err == nil {
		t.Fatal("wrong root")
	}
	next := invoke(Request{URL: root, Revision: rev, Op: "refresh"})
	changes := next["changes"].(M)
	if urls := changes["changed_pages"].([]string); len(urls) != 1 || urls[0] != root+"b" {
		t.Fatal("href change", urls)
	}
	data, _ := json.Marshal(changes)
	if !strings.Contains(string(data), "/docs/detail") || !strings.Contains(string(data), "/docs/new") || calls.Load() != 4 {
		t.Fatal(string(data))
	}
	prev := invoke(Request{URL: root, Revision: rev, Offset: 1})
	if prev["links"].([]mapLink)[0].URL != root+"detail" {
		t.Fatal("snapshot changed")
	}
	for range 12 {
		e.maps.keep(&siteIndex{rev: randomID()})
	}
	if _, err := e.siteMap(t.Context(), Request{URL: root, Revision: rev}); err == nil || calls.Load() != 4 {
		t.Fatal("expired map")
	}
}
func TestMapXML(t *testing.T) {
	found, xml, partial := xmlLinks(`<urlset><url><loc>https://example.org/a</loc></url><url><loc>https://example.org/b</loc></url><url><loc>https://example.org/c`)
	if !xml || !partial || len(found) != 2 {
		t.Fatal("partial XML", found)
	}
	rows, ok, _ := xmlLinks(`<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://www.example.org/p?a=1&amp;b=2</loc><lastmod>2026-05-01</lastmod></url><url><loc>data:,x</loc></url></urlset>`)
	if !ok || len(rows) != 1 || rows[0].Published != "2026-05-01" || !strings.Contains(rows[0].URL, "&b=2") {
		t.Fatal(rows)
	}
	rows, ok, _ = xmlLinks(`<sitemapindex><sitemap><loc>https://www.example.org/news.xml</loc></sitemap></sitemapindex>`)
	if !ok || len(rows) != 1 {
		t.Fatal("invalid index")
	}
	if _, ok, _ := xmlLinks("<html></html>"); ok {
		t.Fatal("unexpected XML")
	}
}
func TestLiveMap(t *testing.T) {
	file := os.Getenv("MAGELLAN_LIVE_TOKEN_FILE")
	if file == "" {
		t.Skip("requires registered local service")
	}
	token, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(Config{Hub: "http://127.0.0.1:8810"})
	e.token = strings.TrimSpace(string(token))
	r := Request{URL: "https://docs.python.org/3/", Query: "standard library operator", Budget: 2, Depth: 1, Limit: 100}
	v, err := e.siteMap(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	m := v.(M)
	t.Log(m["total"], m["stop_reason"], len(m["pages"].([]mapPage)))
	for i, l := range m["links"].([]mapLink) {
		if strings.HasSuffix(l.URL, "/library/operator.html") {
			t.Log("operator", i+1, l.Via)
			return
		}
	}
	t.Error("operator page not found")
}
