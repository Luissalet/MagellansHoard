package main

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBrowserDestinations(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "169.254.169.254", "100.64.10.20", "10.0.0.1", "192.168.10.2", "::1", "fc00::1", "::ffff:127.0.0.1", "0.1.2.3", "192.0.2.3"} {
		if publicIP(netip.MustParseAddr(host)) {
			t.Fatal(host)
		}
	}
	if !publicIP(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public")
	}
	var f fleet
	for _, u := range []string{"http://example.org", "https://example.org:8080", "https://localhost", "file:///local", "https://user@example.org"} {
		if _, err := f.run(t.Context(), Request{Op: "open", URL: u}); err == nil {
			t.Fatal(u)
		}
	}
	if _, err := f.run(t.Context(), Request{Session: "missing", Op: "click"}); err == nil {
		t.Fatal("expired session")
	}
}

func TestExplorePastNavigation(t *testing.T) {
	var doc strings.Builder
	for i := 0; i < 80; i++ {
		doc.WriteString(`<a href="/` + strings.Repeat("x", i+1) + `">Menu</a>`)
	}
	doc.WriteString(`<a href="/map">Mapa</a>`)
	if len(links(doc.String(), "https://example.org")) != 60 {
		t.Fatal("reader budget")
	}
	all := pageLinks(doc.String(), "https://example.org", 0)
	if len(all) != 81 || scoreLink(all[80], []string{"mapas"}) == 0 || scoreLink(Hit{Title: "Cartografía"}, []string{"cartografia"}) == 0 {
		t.Fatal("missed body link")
	}
}

func TestSearchSingleFlight(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "maps" || r.URL.Query().Get("time_range") != "week" {
			t.Error("wrong query")
		}
		n.Add(1)
		time.Sleep(60 * time.Millisecond)
		send(w, 200, M{"results": []M{
			{"title": "First", "url": "https://one.org/a?utm_source=a", "engine": "engine1"},
			{"title": "Other", "url": "https://two.org/b", "engine": "engine2"},
			{"title": "Dup", "url": "https://one.org/a#top", "engine": "engine2"},
			{"title": "Unsafe", "url": "http://127.0.0.1/", "engine": "engine2"},
		}})
	}))
	defer srv.Close()
	e := newEngine(Config{Searx: srv.URL})
	r := Request{Query: " maps ", Days: 4}
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			v, err := e.search(t.Context(), r)
			if err != nil || len(v.Hits) != 2 || v.Hits[0].Engine != "engine1+engine2" {
				t.Error(v, err)
			}
		})
	}
	wg.Wait()
	r.Limit = 1
	v, _ := e.search(t.Context(), r)
	if n.Load() != 1 || !v.Cached || len(v.Hits) != 1 {
		t.Fatal(v, n.Load())
	}
	r.Fresh = true
	_, _ = e.search(t.Context(), r)
	if n.Load() != 2 {
		t.Fatal("fresh returned cache")
	}
}
func TestNoCachePoisoning(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n.Add(1); w.WriteHeader(503) }))
	defer srv.Close()
	e := newEngine(Config{Searx: srv.URL})
	for range 2 {
		v, _ := e.search(t.Context(), Request{Query: "maps"})
		if len(v.Errors) == 0 || v.Cached {
			t.Fatal(v)
		}
	}
	if n.Load() != 2 {
		t.Fatal("cached failed request")
	}
}
func TestResearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/search" {
			send(w, 200, M{"results": []M{{"title": "A", "url": "https://a.org/1"}, {"title": "B", "url": "https://a.org/2"}, {"title": "C", "url": "https://b.org/1"}}})
			return
		}
		if r.Header.Get("Authorization") != "Bearer local-token" {
			t.Error("missing app token")
		}
		send(w, 200, M{"ok": true, "text": "<a href='/next'>Other</a>", "status": 200, "extract": M{"text": "Body"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	e.token = "local-token"
	raw, err := e.research(t.Context(), Request{Queries: []string{"q", "t"}, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	pages := raw.(M)["pages"].([]Page)
	if len(pages) != 2 || pages[1].URL != "https://b.org/1" || pages[0].Text != "Body" {
		t.Fatal(pages)
	}
}
func TestDomainAndExclusions(t *testing.T) {
	items := []Hit{{Title: "topic", URL: "https://sub.example.org/index"}, {Title: "topic", URL: "https://badexample.org"}, {Title: "sponsored", URL: "https://example.org/ad"}}
	v := rank(items, Request{Domain: " WWW.Example.ORG ", Exclude: "sponsored"}, nil)
	if len(v.Hits) != 1 || v.Hits[0].Host != "sub.example.org" {
		t.Fatal(v)
	}
}
func TestEvidence(t *testing.T) {
	if pageState(Page{URL: "https://example.org", Final: "https://example.org/", Status: 200, Text: "home"}, false, true) != "readable" {
		t.Fatal("root slash")
	}
	p := Page{URL: "https://example.org/items/1", Final: "https://example.org/items", Status: 200, Text: "all"}
	if pageState(p, false, true) != "redirect" {
		t.Fatal("listing redirect")
	}
	p.Final = p.URL
	p.Text = "¡Vaya! Han volado los anuncios"
	if pageState(p, false, true) != "suspect" {
		t.Fatal("soft removal")
	}
	p.Status = 410
	if pageState(p, false, false) != "missing" || pageState(p, true, false) != "blocked" {
		t.Fatal("HTTP status")
	}
	for _, state := range []string{"blocked", "empty", "unavailable", "stale"} {
		c := observe(Card{}, Page{Text: "before", State: "readable"})
		c = observe(c, Page{State: state})
		if len(c.Versions) != 1 || c.Unread {
			t.Fatal(c)
		}
		c = observe(c, Page{Text: "before", State: "readable"})
		if c.Unread {
			t.Fatal("duplicate")
		}
		c = observe(c, Page{Text: "after", State: "readable"})
		if !c.Unread || c.Versions[0].Added[0] != "after" || c.Versions[0].Removed[0] != "before" {
			t.Fatal(c)
		}
	}
}
func TestLibrary(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	os.Mkdir(filepath.Join(e.dir, "pages"), 0700)
	if err := e.load(); err != nil {
		t.Fatal(err)
	}
	call := func(r Request) Card {
		v, err := e.shelf(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return v.(Card)
	}
	r := Request{Scope: "one", Action: "save", URL: "https://example.org/a"}
	c := call(r)
	if c.ID != call(r).ID {
		t.Fatal("duplicate")
	}
	r.Scope = "two"
	if c.ID == call(r).ID {
		t.Fatal("crossed scopes")
	}
	if _, err := e.shelf(t.Context(), Request{Scope: "two", Action: "get", ID: c.ID}); err == nil {
		t.Fatal("wrong collection")
	}
	a := Request{ID: c.ID, Scope: "one", Action: "watch", Minutes: 60}
	call(a)
	if err := e.load(); err != nil {
		t.Fatal(err)
	}
	a.Action = "get"
	if call(a).Minutes != 60 {
		t.Fatal("lost watch")
	}
}
func TestPublicLinks(t *testing.T) {
	rows := links(`<a href="/abc">valid</a><a href="/abc#x">dup</a><a href="javascript:alert(1)">bad</a><a href="http://10.1.1.1/">bad</a>`, "https://abc.org")
	if len(rows) != 1 || rows[0].URL != "https://abc.org/abc" {
		t.Fatal(rows)
	}
}
func TestExplore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"ok": true, "text": "<a href='/rare'>maps</a><a href='https://other.example/maps'>maps</a><a href='/note'>menu</a>", "status": 200, "extract": M{"text": "Body"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	got, err := e.explore(t.Context(), Request{URL: "https://abc.org/", Query: "maps"})
	if err != nil {
		t.Fatal(err)
	}
	pages := got.(M)["pages"].([]Page)
	if len(pages) != 1 || pages[0].URL != "https://abc.org/rare" {
		t.Fatal(pages)
	}
}
func TestAPIBoundaries(t *testing.T) {
	e := newEngine(Config{Port: 5297})
	e.token = "test"
	for _, tc := range []struct {
		path, host, origin, token string
		want                      int
	}{
		{"agent", "127.0.0.1:5297", "", "", 401}, {"agent", "127.0.0.1:5297", "", "test", 200},
		{"ui", "127.0.0.1:5297", "https://unrelated.org", "", 403},
		{"ui", "other.example", "http://other.example", "", 403},
		{"ui", "127.0.0.1:5297", "http://127.0.0.1:5297", "", 200},
	} {
		req := httptest.NewRequest("POST", "/api/"+tc.path+"/call", strings.NewReader(`{"name":"magellan_status"}`))
		req.Host = tc.host
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		w := httptest.NewRecorder()
		e.handler().ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatal(tc, w.Code)
		}
	}
}
func TestPassages(t *testing.T) {
	body := strings.Repeat("mapa 🧭 ", 500) + "En el océano la cartografía abisal mide profundidades. " + strings.Repeat("🌊 ", 500) + "Rumbo al norte en 2025."
	p := Page{State: "readable", Text: body}
	p.locate([]string{"mapa cartografia abisal", "norte 2025", "map", "que es el"})
	if len(p.Passages) != 2 || p.TextLength != len([]rune(body)) || len(p.TextSHA) != 64 {
		t.Fatal(p.Passages)
	}
	for i, s := range p.Passages {
		if s.Start < 2400 || s.End-s.Start > 480 || s.Text != string([]rune(body)[s.Start:s.End]) || s.Query != i+1 || len(s.Matched) < 2 {
			t.Fatal(s)
		}
	}
	if !strings.Contains(p.Passages[0].Text, "cartografía abisal") || !strings.Contains(p.Passages[1].Text, "2025") {
		t.Fatal(p.Passages)
	}
	for _, state := range []string{"redirect", "blocked", "stale", "missing", "suspect", "unavailable", "empty"} {
		x := Page{State: state, Text: body}
		x.locate([]string{"mapa"})
		if len(x.Passages) != 0 || x.TextSHA != "" {
			t.Fatal(state)
		}
	}
}
func TestDiversityAndEngineCredit(t *testing.T) {
	a := Hit{Title: "A", URL: "https://abc.org/a", Engine: "one+two"}
	b := a
	b.Engine = "two+three+two"
	if got := rank([]Hit{b}, Request{}, nil); got.Hits[0].Engine != "two+three" {
		t.Fatal(got)
	}
	got := rank([]Hit{a, b, a, b}, Request{}, nil)
	if len(got.Hits) != 1 || got.Hits[0].Engine != "one+two+three" {
		t.Fatal(got)
	}
}
func TestPassageBoundary(t *testing.T) {
	for _, body := range []string{"🔍 inicio", "inicio" + strings.Repeat(" 🌐", 1000), strings.Repeat("x", 700) + " inicio " + strings.Repeat("y", 700)} {
		p := Page{State: "readable", Text: body}
		p.locate([]string{"inicio"})
		if len(p.Passages) != 1 || !strings.Contains(p.Passages[0].Text, "inicio") {
			t.Fatal(p)
		}
	}
}
