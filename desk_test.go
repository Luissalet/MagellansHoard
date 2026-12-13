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
	"time"
)

func TestCaseLifecycle(t *testing.T) {
	var calls, revision atomic.Int32
	entry := make(chan bool, 1)
	ready := make(chan bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/apps/writer/call" {
			calls.Add(1)
			send(w, 200, M{"ok": true, "result": M{"ok": true, "id": "record"}})
			return
		}
		var req Request
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("no body")
			return
		}
		select {
		case entry <- true:
		default:
		}
		select {
		case <-ready:
		case <-r.Context().Done():
			return
		}
		text := "Modelo Azul\nCapacidad 8GB\nPrecio 20 EUR"
		if strings.Contains(req.URL, "two") && revision.Load() > 0 {
			text = strings.Replace(text, "20", "30", 1)
		}
		if revision.Load() > 1 {
			text += "\nPie diferente"
		}
		send(w, 200, M{"ok": true, "status": 200, "final_url": req.URL, "extract": M{"title": "Test", "text": text}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	e.dir = t.TempDir()
	invoke := func(r Request) any {
		t.Helper()
		v, err := e.caseAction(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	id := invoke(Request{Op: "start", URLs: []string{"https://one.org", "https://two.org"}, Fields: []string{"Precio", "Modelo"}}).(M)["id"].(string)
	select {
	case <-entry:
	case <-time.After(4 * time.Second):
		close(ready)
		t.Fatal("did not start")
	}
	invoke(Request{Op: "pause", ID: id})
	close(ready)
	await := func() dossier {
		for range 500 {
			c := invoke(Request{Op: "get", ID: id}).(dossier)
			if c.Status != "running" {
				return c
			}
			time.Sleep(time.Millisecond * 10)
		}
		t.Fatal("job timed out")
		return dossier{}
	}
	c := await()
	if c.Status != "paused" || len(c.Queue) != 2 {
		t.Fatal("lost checkpoint", c.Status)
	}
	invoke(Request{Op: "resume", ID: id})
	c = await()
	if c.Status != "complete" || len(c.Sources) != 2 || c.Sources[1].Duplicate == "" || c.Findings[0].Domains != 1 {
		t.Fatalf("duplicates %+v", c.Findings)
	}
	if _, err := e.caseAction(t.Context(), Request{Op: "get", ID: id, Scope: "other"}); err == nil {
		t.Fatal("scope")
	}
	for _, target := range []string{"writer", "mopple", "coase", "atlas", "nightingale", "hermes", "jobhunter", "hypatia", "darwin"} {
		r := Request{Op: "preview", ID: id, Index: 1, Target: target, Project: "hoard://" + target + "/project/test", Value: "v1"}
		out := invoke(r).(M)
		if dir := os.Getenv("MAGELLAN_TEST_PACKS"); dir != "" {
			b, _ := json.Marshal(out["preview"])
			if err := os.WriteFile(filepath.Join(dir, target+"-preview.json"), b, 0600); err != nil {
				t.Fatal(err)
			}
		}
		if target != "writer" {
			continue
		}
		r.Op = "send"
		if _, err := e.caseAction(t.Context(), r); err == nil {
			t.Fatal("missing confirmation")
		}
		r.Revision = out["revision"].(string)
		for range 2 {
			if invoke(r).(M)["status"] != "sent" {
				t.Fatal("delivery failed")
			}
		}
		r.Note = "different"
		if _, err := e.caseAction(t.Context(), r); err == nil {
			t.Fatal("changed delivery")
		}
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate external write")
	}
	old := c.Sources[1].Snapshot
	fact := c.Sources[1].Facts[0]
	ref := c.reference(old, fact.Start, fact.End)
	if strings.Count(strings.TrimPrefix(ref, "hoard://"), "/") != 2 {
		t.Fatal("not a family URI")
	}
	revision.Add(1)
	invoke(Request{Op: "refresh", ID: id})
	c = await()
	if len(c.Deltas) != 1 || len(c.Deltas[0].Deliveries) != 1 || c.Findings[0].Status != "review" || c.Status != "partial" {
		t.Fatalf("missing conflict %+v", c)
	}
	if c.Deltas[0].OldRef != ref {
		t.Fatal("old quote not preserved")
	}
	delta, err := e.resolveEvidence(Request{Ref: c.Deltas[0].NewRef})
	if err != nil || delta.(M)["version"] != 2 || delta.(M)["quote"] != "Precio 30 EUR" {
		t.Fatal("new quote", err)
	}
	report := invoke(Request{Op: "report", ID: id, Version: 1}).(M)
	if report["version"] != 1 || report["rows"].([]M)[0]["status"] != "matched" {
		t.Fatal("historic report")
	}
	page := invoke(Request{Op: "source", ID: id, Index: 1, Revision: old}).(Page)
	if !strings.Contains(page.Text, "20 EUR") {
		t.Fatal("historic source changed")
	}
	record, err := e.resolveEvidence(Request{Ref: ref})
	if err != nil || record.(M)["version"] != 1 || record.(M)["quote"] != fact.Quote {
		t.Fatal("incorrect reference", err)
	}
	for _, bad := range []Request{{Ref: ref, Revision: "other"}, {Ref: ref, Scope: "other"}, {Ref: ref + "0"}, {Ref: ref + "#"}} {
		if _, err = e.resolveEvidence(bad); err == nil {
			t.Fatal("wrong citation", bad.Ref)
		}
	}
	revision.Add(1)
	invoke(Request{Op: "refresh", ID: id})
	if len(await().Deltas) != 0 {
		t.Fatal("irrelevant change triggered")
	}
}

func TestSnapshotWindows(t *testing.T) {
	e := newEngine(Config{})
	p := Page{State: "readable", URL: "https://example.org", Text: strings.Repeat("🧭", 49000) + " azul profundo"}
	e.remember(&p)
	window := func(offset int, q string) Page {
		v, err := e.readWindow(t.Context(), Request{Revision: p.Snapshot, URL: p.URL, TextOffset: offset, Query: q, Exact: true})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	first := window(0, "")
	if first.Next != 48000 || first.Text+window(first.Next, "").Text != p.Text {
		t.Fatal("unicode pagination")
	}
	if len(window(0, "azul profundo").Passages) != 1 || window(0, "azul clara").Coverage[0].Match != "none" {
		t.Fatal("phrase")
	}
	if _, err := e.snapshot(p.Snapshot, "https://other.org"); err == nil {
		t.Fatal("mismatched source")
	}
}
func TestDocumentQuoteStaysInUnit(t *testing.T) {
	first := "mapping " + strings.Repeat("abc ", 200)
	second := "New map of continents. " + strings.Repeat("def ", 200)
	body := first + "\n\n" + second
	p := Page{Text: body, State: "readable", Units: []Unit{{1, 0, len(first)}, {2, len(first) + 2, len(body)}}}
	p.find([]string{"map", "abc continents", "new map"}, false)
	if len(p.Passages) != 3 || p.Passages[0].Page != 2 || !strings.Contains(p.Passages[0].Text, "New map") || p.Coverage[1].Match != "partial" || p.Passages[2].Page != 2 {
		t.Fatalf("wrong page or cross-page match: %+v", p.Coverage)
	}
	for _, s := range p.Passages {
		u := p.Units[s.Page-1]
		if s.Start < u.Start || s.End > u.End || body[s.Start:s.End] != s.Text {
			t.Fatal("incorrect quote bounds")
		}
	}
	p.find([]string{"abc \n\nNew"}, true)
	if len(p.Passages) > 0 {
		t.Fatal("literal crosses the page boundary")
	}
}
