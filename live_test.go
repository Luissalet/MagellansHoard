package main

import (
	"os"
	"strings"
	"testing"
)

func TestLiveReader(t *testing.T) {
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
	for _, sample := range []struct{ url, query string }{
		{"https://go.dev/doc/effective_go", "share memory by communicating"},
		{"https://pip.raspberrypi.com/documents/RP-008348-DS-raspberry-pi-5-product-brief.pdf", "8GB"},
	} {
		p, err := e.readWindow(t.Context(), Request{URL: sample.url, Query: sample.query, Tier: "http", Exact: true})
		t.Log(p.State, p.Status, p.Final, p.Error, p.TextLength, len(p.Units), len(p.Passages), p.Coverage, p.Warning)
		if err != nil || len(p.Passages) != 1 {
			t.Error("missing", sample.query, err)
			continue
		}
		s := p.Passages[0]
		t.Log(s.Start, s.End, s.Page)
		page, err := e.readWindow(t.Context(), Request{URL: sample.url, Revision: p.Snapshot, TextOffset: s.Start})
		if err != nil || !strings.HasPrefix(page.Text, s.Text) {
			t.Fatal("snapshot mismatch")
		}
	}
}
