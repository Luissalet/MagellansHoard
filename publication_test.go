package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicationOrigins(t *testing.T) {
	raw := `<head><meta property="article:published_time" content="2026-03-08T23:59:12-08:00">
 <script type="application/ld+json">{"@graph":[{"@type":"NewsArticle","url":"https://paper.example/reports/other","datePublished":"2022-01-01"},
 {"@id":"#article","@type":["Article","NewsArticle"],"datePublished":"2026-03-08","dateModified":"2026-03-14","review":{"datePublished":"2011-01-01"}}]}</script>
 </head><body><meta property="article:published_time" content="2024-01-01"><time>2021-01-01</time></body>`
	p := publicationOf(raw, "https://paper.example/reports/1", "")
	if p == nil || p.Published != "2026-03-08" || p.Modified != "2026-03-14" || len(p.Signals) != 3 || p.Conflict {
		t.Fatal(p)
	}
	raw = strings.Replace(raw, "2026-03-08T", "2026-03-09T", 1)
	p = publicationOf(raw, "https://paper.example/reports/1", "")
	if !p.Conflict || p.Published != "" || p.Modified != "2026-03-14" {
		t.Fatal(p)
	}
	if publisherDay("2025-02-29") != "" || publisherDay("01/02/2026") != "" {
		t.Fatal("invalid day")
	}
}
func TestDateWindow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if r.URL.Path != "/api/web/fetch" || json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("unexpected request")
		}
		day := "2026-02-01"
		if strings.HasSuffix(req.URL, "2") {
			day = "2025-02-01"
		}
		if strings.HasSuffix(req.URL, "3") {
			day = ""
		}
		html := `<meta property="article:published_time" content="` + day + `"><meta property="article:modified_time" content="2026-02-01">`
		send(w, 200, M{"ok": true, "text": html, "status": 200, "extract": M{"text": "Winter report about birds.", "title": "Report"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	r := Request{Query: "birds", URLs: sourceURLs{"https://paper.example/1", "https://paper.example/2", "https://paper.example/3"}, PublishedFrom: "2026-02-01", PublishedThrough: "2026-02-01"}
	v, err := e.research(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	pages := v.(M)["pages"].([]Page)
	if len(pages) != 3 || pages[0].State != "readable" || pages[1].State != "outside_dates" || pages[2].State != "date_unconfirmed" || len(pages[0].Passages) != 1 {
		t.Fatal(pages)
	}
	for _, p := range pages[1:] {
		if p.Text != "" || len(p.Passages) > 0 || p.Snapshot != "" || p.Publication.Modified == "" {
			t.Fatal(p)
		}
	}
	r.PublishedFrom = "2026-02-03"
	if _, err := e.research(t.Context(), r); err == nil {
		t.Fatal("reversed range")
	}
	r.PublishedFrom = "2026-02-30"
	if _, err := e.research(t.Context(), r); err == nil {
		t.Fatal("invalid date")
	}
}

func TestPublisherScheme(t *testing.T) {
	raw := `<script type="application/ld+json">{"@type":"NewsArticle","url":"http://paper.example/reports/1","headline":"Northern lights in the Arctic","datePublished":"2026-03-08"}</script>`
	if p := publicationOf(raw, "https://paper.example/reports/1", "Northern lights in the Arctic"); p == nil || p.Published != "2026-03-08" {
		t.Fatal(p)
	}
	if p := publicationOf(raw, "https://paper.example/reports/1", "Something else in the Arctic"); p != nil {
		t.Fatal(p)
	}
	if p := publicationOf(raw, "https://paper.example/reports/2", "Northern lights in the Arctic"); p != nil {
		t.Fatal(p)
	}
}
