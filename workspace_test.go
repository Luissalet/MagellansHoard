package main

import (
	"strings"
	"testing"
)

func TestWorkspaceRecord(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	w := workspace{Title: "Public", Scope: "research", Tabs: []savedTab{{URL: "https://example.org/", Active: true, Width: 1280, Height: 840, Hash: strings.Repeat("a", 64)}}}
	rev, err := w.fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	w.Revision = rev
	w.ID = rev[:48]
	if err := e.store("workspaces", w.ID, w); err != nil {
		t.Fatal(err)
	}
	q := Request{Op: "list", Scope: w.Scope}
	v, err := e.workspace(t.Context(), q)
	if err != nil || len(v.(M)["items"].([]workspace)) != 1 {
		t.Fatal(v, err)
	}
	if _, err := e.workspace(t.Context(), Request{Scope: "other", Op: "delete", ID: w.ID}); err == nil {
		t.Fatal("wrong collection")
	}
	w.Tabs[0].Y = 270
	if next, _ := w.fingerprint(); next == rev {
		t.Fatal("scroll change discarded")
	}
	if err := e.store("workspaces", w.ID, w); err != nil {
		t.Fatal(err)
	}
	if _, err := e.workspace(t.Context(), Request{Scope: w.Scope, Op: "restore", ID: w.ID}); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatal("tampered record", err)
	}
	for _, url := range []string{"http://example.org", "https://127.0.0.1/", "https://user@example.org/", "https://example.org:9000/"} {
		w.Tabs[0].URL = url
		if _, err := w.fingerprint(); err == nil {
			t.Fatal(url)
		}
	}
	for _, op := range []string{"collect_tabs", "resume_tabs"} {
		if _, err := e.browse(t.Context(), Request{Op: op}); err == nil {
			t.Fatal(op)
		}
	}
}
