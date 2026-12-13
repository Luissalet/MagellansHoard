package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDomainLists(t *testing.T) {
	r := Request{IncludeDomains: allowedDomains{"WWW.Example.org."}, ExcludeDomains: []string{"forum.example.org"}}
	if err := r.domainRules(); err != nil {
		t.Fatal(err)
	}
	for host, want := range map[string]bool{"example.org": true, "www.Example.org.": true, "a.example.org": true, "example.org.attacker.org": false, "myexample.org": false, "forum.example.org": false, "a.forum.example.org.": false, "a..example.org": false, "example.org@bad.example": false} {
		if r.allowsSource("https://"+host+"/url") != want {
			t.Fatal(host)
		}
	}
	for _, raw := range []string{"[]", "null", `["*.example.org"]`, `["a..org"]`, `["example.org:443"]`, `["https://example.org"]`, `[".com"]`, `["localhost"]`, `["127.0.0.1"]`, `["-a.com"]`} {
		var x Request
		if json.Unmarshal([]byte(`{"include_domains":`+raw+"}"), &x) == nil && x.domainRules() == nil {
			t.Fatal(raw)
		}
	}
	r.Domain = "other.org"
	if _, err := routes(r); err == nil {
		t.Fatal("mixed restrictions")
	}
	r = Request{IncludeDomains: allowedDomains{"a.org", "b.org", "c.org", "d.org"}, Languages: []string{"en", "es"}}
	if _, err := routes(r); err == nil {
		t.Fatal("too many searches")
	}
}

func TestScopedWebSearch(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query().Get("q")
		if !strings.HasSuffix(q, " site:example.org") && !strings.HasSuffix(q, " site:docs.net") {
			t.Error(q)
		}
		send(w, 200, M{"results": []M{
			{"title": "Wrong", "url": "https://example.org.other.net/"},
			{"title": "Blocked", "url": "https://sub.forum.example.org/"},
			{"title": "One", "url": "https://blog.example.org/"},
			{"title": "Two", "url": "https://docs.net/q"},
		}})
	}))
	defer srv.Close()
	e := newEngine(Config{Searx: srv.URL})
	r := Request{Query: "catalogue", IncludeDomains: allowedDomains{"example.org", "www.Example.org", "docs.net"}, ExcludeDomains: []string{"forum.example.org"}, Prefer: []string{"wrong.example", "docs.net"}}
	v, err := e.search(t.Context(), r)
	if err != nil || calls.Load() != 2 || len(v.Hits) != 2 || v.Hits[0].Host != "docs.net" || v.Hits[1].Host != "blog.example.org" || v.Hits[0].Routes[0].Route != "web/es-ES/docs.net" {
		t.Fatal(v, err, calls.Load())
	}
	r.Prefer = nil
	r.ExcludeDomains = nil
	v, err = e.search(t.Context(), r)
	if err != nil || !v.Cached || len(v.Hits) != 3 || v.Hits[0].Preferred {
		t.Fatal(v, err)
	}
	r.ExcludeDomains = []string{"forum.example.org", "docs.net"}
	r.Queries = []string{"topic"}
	out, err := e.multiSearch(t.Context(), r)
	if err != nil || len(out.(M)["hits"].([]Hit)) != 1 || calls.Load() != 3 {
		t.Fatal(out, err)
	}
}

func TestDomainsOnEvidence(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/web/fetch" {
			t.Error("unexpected discovery")
		}
		send(w, 200, M{"ok": true, "final_url": "https://blocked.org/target", "status": 200, "text": "offsite", "extract": M{"text": "offsite", "title": "outside"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	req := Request{IncludeDomains: allowedDomains{"example.org"}, URL: "https://example.org/", Query: "offsite"}
	p, err := e.readWindow(t.Context(), req)
	if err != nil || p.State != "outside_domains" || p.Text != "" || p.Final != "" || len(p.Passages) > 0 || p.Title != "" || p.Snapshot != "" {
		t.Fatal(p, err)
	}
	req.URLs = sourceURLs{req.URL, "https://outside.org"}
	if _, err := e.research(t.Context(), req); err == nil || calls.Load() != 1 {
		t.Fatal("should check before reading")
	}
	req.URLs = req.URLs[:1]
	v, err := e.research(t.Context(), req)
	if err != nil || v.(M)["pages"].([]Page)[0].State != "outside_domains" {
		t.Fatal(v, err)
	}
	c := dossier{Plan: req}
	c.enqueue(candidate{"https://outside.org/", "link", 1})
	c.enqueue(candidate{req.URL, "direct", 0})
	if len(c.Queue) != 1 || c.Queue[0].URL != req.URL {
		t.Fatal(c.Queue)
	}
}

func TestExcludedResultsDoNotChangeSnapshots(t *testing.T) {
	p := Page{State: "readable", URL: "https://source.example/a", Final: "https://source.example/a", Text: "Title", Links: []Hit{{URL: "https://excluded.example/"}}, Tracks: []mediaTrack{{URL: "https://excluded.example/a.vtt"}}}
	e := newEngine(Config{})
	e.remember(&p)
	r := Request{URL: p.URL, Revision: p.Snapshot, ExcludeDomains: []string{"excluded.example"}}
	v, err := e.readWindow(t.Context(), r)
	if err != nil || len(v.Links) != 0 || len(v.Tracks) != 0 {
		t.Fatal(v, err)
	}
	r.ExcludeDomains = nil
	v, err = e.readWindow(t.Context(), r)
	if err != nil || len(v.Links) != 1 || len(v.Tracks) != 1 {
		t.Fatal(v, err)
	}
}

func TestSaveFromScopedSnapshot(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	if err := os.Mkdir(filepath.Join(e.dir, "pages"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := e.load(); err != nil {
		t.Fatal(err)
	}
	p := Page{State: "readable", URL: "https://site.example/one", Final: "https://site.example/one", Text: "version one", At: 123}
	e.remember(&p)
	args := Request{Action: "save", URL: "https://site.example/two", Revision: p.Snapshot}
	if _, err := e.shelf(t.Context(), args); err == nil || len(e.library.cards) > 0 {
		t.Fatal("mismatched capture saved")
	}
	args.URL = p.URL
	out, err := e.shelf(t.Context(), args)
	if err != nil {
		t.Fatal(err)
	}
	card := out.(Card)
	if len(card.Versions) != 1 || card.Versions[0].Text != p.Text || card.Checked != p.At {
		t.Fatal(card)
	}
}
