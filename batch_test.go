package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"
)

func TestDirectSources(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/web/fetch" {
			t.Error("unexpected discovery", r.URL.Path)
		}
		var row Request
		if err := json.NewDecoder(r.Body).Decode(&row); err != nil {
			t.Error(err)
		}
		n.Add(1)
		if strings.Contains(row.URL, "denied") {
			send(w, 200, M{"blocked": true, "status": 403})
			return
		}
		send(w, 200, M{"ok": true, "status": 200, "text": "<main><h1>🌍</h1><p>Oceans and ice</p>" + strings.Repeat("🧭", 50000) + "</main>", "extract": M{"text": "Oceans", "title": "World"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL, Searx: srv.URL})
	urls := []string{"https://test.example/world", "https://test.example/denied", "https://test.example/world#x"}
	req := Request{URLs: urls, Query: "Oceans", Format: "markdown"}
	out, err := e.research(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	v := out.(M)
	pages := v["pages"].([]Page)
	if n.Load() != 2 || len(pages) != 2 || pages[1].State != "blocked" || v["input_positions"].([][]int)[0][1] != 3 {
		t.Fatal(v["states"])
	}
	p := pages[0]
	if p.Format != "markdown" || p.Next != 2400 || len(p.Passages) == 0 || p.Snapshot == "" {
		t.Fatal(p.Format, p.Next, p.Snapshot)
	}
	q := Request{URL: p.URL, Revision: p.Snapshot}
	one, err := e.readWindow(t.Context(), q)
	if err != nil || one.Next != 48000 {
		t.Fatal(err)
	}
	q.TextOffset = one.Next
	two, err := e.readWindow(t.Context(), q)
	if err != nil || two.Next != 0 || digest(one.Text+two.Text) != p.TextSHA || utf8.RuneCountInString(one.Text+two.Text) != p.TextLength || n.Load() != 2 {
		t.Fatal(err, n.Load())
	}
	q.Format = "text"
	if _, err = e.readWindow(t.Context(), q); err == nil {
		t.Fatal("mismatched format")
	}
	req.ContextChars = 100
	out, err = e.research(t.Context(), req)
	if err != nil || out.(M)["pages"].([]Page)[0].Text != "" {
		t.Fatal("compact failed")
	}
	for _, bad := range []Request{{URLs: urls, Format: "bad"}, {URLs: urls, ContextChars: 10}, {URLs: append(urls, "file:///private")}, {URLs: make([]string, 13)}} {
		if _, err = e.research(t.Context(), bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, raw := range []string{"[]", "null"} {
		var v Request
		if err := json.Unmarshal([]byte("{\"urls\":"+raw+",\"query\":\"private passage\"}"), &v); err != nil {
			t.Fatal(err)
		}
		if _, err = e.research(t.Context(), v); err == nil {
			t.Fatal("empty list started discovery")
		}
	}
	if n.Load() != 4 {
		t.Fatal("invalid batch made requests")
	}
}

func TestMarkdown(t *testing.T) {
	md, cut := markdownPage(`<nav>drop</nav><main><h2>Guide</h2><p>Read <a href="../page?q=1">here</a>. <b>News</b></p>
 <a href="javascript:bad()">label</a><script>drop</script><img src="https://drop.example" alt="Alt">
 <form><textarea>drop</textarea></form><pre>if x:
    return x</pre><ul><li>Map</li></ul></main>`, "https://source.example/a/b")
	for _, s := range []string{"## Guide", "[here](<https://source.example/page?q=1>)", "**News**", "if x:\n    return x", "- Map", "Alt"} {
		if cut || !strings.Contains(md, s) {
			t.Fatal(md)
		}
	}
	if strings.Contains(md, "drop") || strings.Contains(md, "javascript:") {
		t.Fatal(md)
	}
}

func TestMarkdownLandmarks(t *testing.T) {
	md, cut := markdownPage("<div>skip</div><div role='main'><p>!<a href='https://good.example/img'>link</a></p><pre>visible<span hidden>skip</span><script>skip</script></pre><table><tr><th>A</th><th>B</th></tr><tr><td>12</td><td>42</td></tr></table></div>", "https://good.example/")
	if cut || strings.Contains(md, "skip") || !strings.Contains(md, "| A | B |\n| --- | --- |\n| 12 | 42 |") || !strings.Contains(md, "\\![link]") {
		t.Fatal(md)
	}
}
