package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestHeadlinePublisher(t *testing.T) {
	title := "Las costas de España reciben seis aves nuevas"
	host := "paper.example"
	origin := newsOrigin{PublisherHost: host, FeedTitle: title + " - Daily"}
	link := "https://paper.example/ciencia/las-costas-de-espana-reciben-seis-aves-nuevas"
	h := Hit{URL: link, Title: "Las costas de España reciben seis ..."}
	if storyMatch(title, origin, h) != "headline_path" {
		t.Fatal("missing full path")
	}
	h.Title = title + " | Daily"
	if storyMatch(title, origin, h) != "headline" {
		t.Fatal("missing headline")
	}
	for _, bad := range []Hit{
		{URL: link, Title: title + " - un bulo"},
		{URL: link, Title: "Las costas de España no reciben seis aves nuevas"},
		{URL: link, Title: "Las costas de España reciben siete aves nuevas"},
		{URL: "https://paper.example.evil.example/news", Title: title},
		{URL: "https://paper.example/", Title: title},
		{URL: "https://paper.example/ciencia", Title: "Las costas de España reciben seis ..."},
	} {
		if storyMatch(title, origin, bad) != "" {
			t.Fatal(bad)
		}
	}
	if _, ok := resolveStory(origin, title, []Hit{h, {URL: link + "-other", Title: title}}); ok {
		t.Fatal("ambiguous")
	}
	if _, _, ok := newsDetails(Hit{URL: "https://news.google.com/rss/1", Title: title, Snippet: "News [https://127.0.0.1]"}); ok {
		t.Fatal("private domain")
	}
}
func TestNewsDiscovery(t *testing.T) {
	var n atomic.Int32
	headline := "New public report on the effects of winter storms"
	article := "https://paper.example/reports/123"
	feed := "https://news.google.com/rss/articles/1"
	var mismatch atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/web/search":
			send(w, 200, M{"hits": []Hit{{Title: headline + " - Paper", Engine: "gnews", URL: feed, Published: "2026-01-03", Snippet: "Paper [https://paper.example]"}}})
		case "/search":
			if !strings.HasSuffix(r.URL.Query().Get("q"), " site:paper.example") {
				t.Error("wrong publisher")
			}
			send(w, 200, M{"results": []Hit{{URL: article, Title: "New public report on the effects ..."}}})
		case "/api/web/fetch":
			n.Add(1)
			title := headline + " - Paper"
			if mismatch.Load() {
				title = "New public report on the effects of hurricanes"
			}
			send(w, 200, M{"ok": true, "status": 200, "extract": M{"title": title, "text": "Full public report"}})
		default:
			t.Error("unexpected request")
		}
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	r := Request{Source: "news", Query: "storms", Fresh: true}
	v, err := e.search(context.Background(), r)
	if err != nil || len(v.Hits) != 1 || n.Load() != 1 {
		t.Fatal(v, err)
	}
	h := v.Hits[0]
	if h.URL != article || h.Published != "" || h.News == nil || h.News.FeedURL != feed || h.News.Match != "page_headline" || h.News.FeedPublished != "2026-01-03" {
		t.Fatal(h)
	}
	mismatch.Store(true)
	v, err = e.search(context.Background(), r)
	if err != nil || len(v.Hits) != 1 || v.Hits[0].URL != feed || v.Hits[0].News.Match != "unresolved" {
		t.Fatal(v)
	}
	r.Domain = "other.example"
	v, err = e.search(context.Background(), r)
	if err != nil || len(v.Hits) != 0 || n.Load() != 2 {
		t.Fatal(v, n.Load())
	}
}

func TestNewsResearchRoutes(t *testing.T) {
	if newsHit(Request{Source: "news", Channels: []string{"web"}}, Hit{}) || !newsHit(Request{Channels: []string{"news", "code"}}, Hit{Routes: []pathRank{{"news", 1}}}) {
		t.Fatal("route")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/web/search":
			send(w, 200, M{"hits": []Hit{{URL: "https://news.google.com/rss/articles/unknown", Title: "Unresolved entry"}, {URL: "https://paper.example/reports/1", Title: "A report"}, {URL: "https://paper.example/reports/2", Title: "Another report"}}})
		case "/api/web/fetch":
			var arg Request
			if err := json.NewDecoder(r.Body).Decode(&arg); err != nil || fromNewsIndex(arg.URL) {
				t.Error("unexpected index read")
			}
			send(w, 200, M{"ok": true, "status": 200, "extract": M{"text": "subscribe"}})
		default:
			t.Error("unexpected request")
		}
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	raw, err := e.research(t.Context(), Request{Channels: []string{"news"}, Query: "reports", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	pages := raw.(M)["pages"].([]Page)
	if len(pages) != 3 || pages[0].State != "suspect" || pages[1].State != "suspect" || pages[2].State != "unavailable" || !strings.Contains(pages[2].Error, "Index entry") {
		t.Fatal(pages)
	}
}
