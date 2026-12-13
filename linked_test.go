package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestFollowSources(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if r.URL.Path != "/api/web/fetch" || json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("unexpected request")
			return
		}
		count.Add(1)
		body := "Salinity readings, 2025."
		html := "<a href='/depth/more'>depth records</a>"
		switch strings.Split(req.URL, "#")[0] {
		case "https://sea.example/home":
			html = strings.Repeat("<a href='/noop'>ignore</a>", 4) +
				"<a href='/home#depth'>depth</a><a href='https://other.example/depth'>depth</a>" +
				"<a href='http://sea.example/depth'>depth</a><a href='https://sea.example:8000/depth'>depth</a>" +
				"<a href='/depth?x=y'>depth</a><a href='/depth#ice'>depth</a><a href='/depth2'>depth</a><a href='/sea#overview'>ocean chemistry</a><a href='/sea'>salinity</a>"
			body = "Survey overview"
		case "https://sea.example/depth":
			body = "📚 Depth records for December."
		case "https://sea.example/sea":
			send(w, 200, M{"status": 403, "blocked": true})
			return
		default:
			t.Error(req.URL)
		}
		send(w, 200, M{"ok": true, "status": 200, "text": html, "extract": M{"text": body, "title": "Report"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	req := Request{URLs: sourceURLs{"https://sea.example/home#1", "https://sea.example/home#2"}, Queries: []string{"depth records", "salinity"}, FollowLinks: 2}
	out, err := e.research(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	v := out.(M)
	pages, hits, pos := v["pages"].([]Page), v["hits"].([]Hit), v["input_positions"].([][]int)
	if count.Load() != 3 || len(pages) != 3 || len(hits) != 3 || len(pos[0]) != 2 || len(pos[1]) != 0 || len(pos[2]) != 0 {
		t.Fatal(v)
	}
	if hits[1].Rank != 2 || hits[1].Via.Parent != 1 || hits[1].Via.Label != "depth" || hits[2].Via.Query != 2 || pages[2].State != "blocked" || len(pages[2].Passages) > 0 {
		t.Fatal(hits, pages)
	}
	if pages[1].Snapshot == "" || len(pages[1].Passages) == 0 || !strings.Contains(pages[1].Passages[0].Text, "Depth records") || len(pages[1].Links) != 0 {
		t.Fatal(pages[1])
	}
	req.FollowLinks = 0
	if _, err = e.research(t.Context(), req); err != nil || count.Load() != 4 {
		t.Fatal("default changed")
	}
	for _, bad := range []Request{
		{FollowLinks: 1, Query: "depth"}, {URLs: req.URLs, FollowLinks: 1}, {URLs: req.URLs, FollowLinks: 7, Query: "depth"},
		{URLs: req.URLs, FollowLinks: -1, Query: "depth"}, {URLs: make(sourceURLs, 8), FollowLinks: 5, Query: "depth"},
	} {
		if _, err = e.research(t.Context(), bad); err == nil {
			t.Fatal("invalid follow", bad)
		}
	}
	if count.Load() != 4 {
		t.Error(count.Load())
	}
}
