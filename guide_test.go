package main

import (
	"os"
	"strings"
	"testing"
)

func TestLiveGuide(t *testing.T) {
	file := os.Getenv("MAGELLAN_LIVE_TOKEN_FILE")
	if file == "" {
		t.Skip("requires registered service and browser worker")
	}
	token, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(Config{Hub: "http://127.0.0.1:8810"})
	e.token = strings.TrimSpace(string(token))
	ctx := t.Context()
	open, err := e.browse(ctx, Request{Op: "open", URL: "https://docs.python.org/3/"})
	if err != nil {
		t.Fatal(err)
	}
	sid := open.(M)["session"].(string)
	defer e.browse(ctx, Request{Op: "close", Session: sid})
	for _, mode := range []string{"", "vision"} {
		v, err := e.browse(ctx, Request{Op: "guide", Session: sid, Target: mode, Query: "Abre el índice de la biblioteca estándar de Python (Library reference)."})
		if err != nil {
			t.Fatal(err)
		}
		s := v.(M)["suggestion"].(M)
		t.Log(mode, s["model"], s["action"], s["name"], s["destination"], s["considered"])
		if s["action"] != "click" || s["destination"] != "https://docs.python.org/3/library/index.html" {
			t.Fatalf("incorrect suggestion %v", s["reason"])
		}
		if mode == "" {
			continue
		}
		request := Request{Op: "apply", Session: sid, Ref: s["ref"].(string), Revision: s["revision"].(string), Value: "click"}
		out, err := e.browse(ctx, request)
		if err != nil || out.(M)["url"] != s["destination"] {
			t.Fatal("destination mismatch", err)
		}
		if _, err = e.browse(ctx, request); err == nil {
			t.Fatal("repeated acceptance")
		}
	}
}
