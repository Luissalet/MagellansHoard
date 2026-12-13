package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDeclaredTracks(t *testing.T) {
	body := `<head><base href="/media/"></head><video src="secret.mp4"><track kind="captions" label="EN" srclang="en" src="clip.vtt#time"><track src="http://example.org/insecure"><track src="https://user@example.org/path"><track kind="metadata" src="data.json"><track src="signed.vtt?token=drop"></video><audio><track src="transcript.vtt"></audio><track src="outside">`
	a := tracksOf(body, "https://www.example.org/home")
	if len(a) != 2 || a[0].Media != 1 || a[0].Kind != "captions" || a[0].Language != "en" || a[0].URL != "https://www.example.org/media/clip.vtt" || a[1].Media != 2 || a[1].Kind != "subtitles" {
		t.Fatal(a)
	}
}

func TestWebVTT(t *testing.T) {
	body := "\ufeffWEBVTT Title\n\nNOTE\n00:04.100 --> 00:08.000\nIgnore\n\nSTYLE\n::cue{color:lime}\n\n1\n00:04.100 --> 00:07.000 align:left\n<v Speaker>🌳 Árbol &amp; sol</v>\n\n00:00:06.100 --> 00:00:08.000\n<b>Bright</b>\nlight\n\n00:09.000 --> 00:10.000\nnight"
	p := Page{State: "readable"}
	if !webVTT(strings.ReplaceAll(body, "\n", "\r\n"), false, &p) || p.Trimmed || len(p.Cues) != 3 || p.Text != "🌳 Árbol & sol Bright light night" {
		t.Fatal(p)
	}
	p.find([]string{"sol Bright", "Árbol", "night", "none"}, true)
	if len(p.Passages) != 3 || p.Passages[0].Text != "🌳 Árbol & sol Bright light" || *p.Passages[0].Time != (interval{4100, 8000}) {
		t.Fatal(p.Passages)
	}
	for _, x := range p.Passages {
		if string([]rune(p.Text)[x.Start:x.End]) != x.Text {
			t.Fatal(x)
		}
	}
	if *p.Passages[1].Time != (interval{4100, 7000}) || *p.Passages[2].Time != (interval{9000, 10000}) {
		t.Fatal(p.Passages)
	}
	p.find([]string{"arbol light"}, false)
	if len(p.Passages) != 1 || p.Passages[0].Kind != "terms" || p.Passages[0].Time.End != 8000 {
		t.Fatal(p.Passages)
	}
	if cueMillis("11:09:07.033") != 40147033 || cueMillis("1:00.000") != -1 || cueMillis("61:22.000") != -1 || webVTT("WEBVTTOther", false, &Page{}) {
		t.Fatal("format")
	}
}

func TestWebVTTInvalidAndIncomplete(t *testing.T) {
	body := "WEBVTT\n\n00:04.123 --> 00:03.513\nBackwards\n\n00:06.000 --> 00:07.000\nKeep\n\n00:08.000 --> 00:10.000\nIncomplete"
	p := Page{}
	if !webVTT(body, true, &p) || !p.Trimmed || p.Text != "Keep" || len(p.Cues) != 1 {
		t.Fatal(p)
	}
}

func TestCaptionSnapshots(t *testing.T) {
	var long strings.Builder
	long.WriteString("WEBVTT\n\n")
	for i := range 550 {
		fmt.Fprintf(&long, "%02d:%02d.000 --> %02d:%02d.999\nline%d\n\n", i/60, i%60, i/60, i%60, i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var args M
		if json.NewDecoder(r.Body).Decode(&args) != nil || r.URL.Path != "/api/web/fetch" || args["respect_robots"] != true || args["profile"] != "public" {
			t.Error("expected guarded Hub request")
		}
		content := long.String()
		url := args["url"].(string)
		if strings.HasSuffix(url, "parent") {
			content = `<video><track src="subs.vtt"></video>`
		}
		send(w, 200, M{"ok": true, "text": content, "status": 200, "blocked": strings.HasSuffix(url, "blocked"), "extract": M{"text": ""}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	read := func(r Request) Page {
		p, err := e.readWindow(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	parent := read(Request{URL: "https://site.example/parent"})
	if len(parent.Tracks) != 1 {
		t.Fatal(parent)
	}
	url := parent.Tracks[0].URL
	p := read(Request{URL: url})
	if p.Reader != "webvtt" || p.Next == 0 || len(p.Cues) != 500 || p.CaptionSHA != digest(long.String()) {
		t.Fatal(p.Reader, p.Next, len(p.Cues))
	}
	second := read(Request{URL: url, Revision: p.Snapshot, TextOffset: p.Next})
	if second.Next != 0 || len(second.Cues) != 50 || digest(p.Text+second.Text) != p.TextSHA {
		t.Fatal(second.Next, len(second.Cues))
	}
	q := read(Request{URL: url, Revision: p.Snapshot, Query: "line535"})
	if len(q.Cues) > 0 || q.Text != "" || len(q.Passages) != 1 || q.Passages[0].Time.Start != 535000 || q.Passages[0].Text != "line535" {
		t.Fatal(q)
	}
	blocked := read(Request{URL: "https://site.example/blocked"})
	if blocked.State != "blocked" || blocked.Reader != "" || len(blocked.Cues) > 0 {
		t.Fatal(blocked)
	}
	out, err := e.research(t.Context(), Request{URLs: []string{url}, Query: "line535", ContextChars: 25})
	if err != nil {
		t.Fatal(err)
	}
	result := out.(M)["pages"].([]Page)[0]
	if len(result.Cues) > 0 || len(result.Passages) != 1 || result.Passages[0].Time.Start != 535000 {
		t.Fatal(len(result.Cues), result.Passages)
	}
}
