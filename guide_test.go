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

func TestGuideChoices(t *testing.T) {
	input := []suggestedControl{{4, "click", "invalid"}, {1, "fill", "invalid"}, {3, "hover", "menu"}, {3, "click", "repeat"}, {1, "click", "page"}, {2, "reveal", "more"}}
	got := guideChoices(input, 3, 2)
	if len(got) != 2 || got[0].ID != 3 || got[1].ID != 1 {
		t.Fatal(got)
	}
	for _, limit := range []int{-1, 6} {
		if _, err := newEngine(Config{}).guide(t.Context(), Request{Query: "options", Limit: limit}); err == nil {
			t.Fatal(limit)
		}
	}
}

func TestGuideAlternativeLabels(t *testing.T) {
	opts := []M{{"name": "index"}, {"name": "duplicado"}, {"name": "Tutorial"}, {"name": "duplicado"}}
	choices := []namedChoice{{"Tutorial", "click", "learn"}, {"duplicado", "hover", "ambiguous"}, {"tutorial", "click", "case"}, {"unknown", "click", "missing"}}
	if got := namedChoices(opts, choices); len(got) != 1 || got[0].ID != 3 {
		t.Fatal(got)
	}
}

func TestGuideTerms(t *testing.T) {
	for input, want := range map[string]string{
		"Open the Data Sources section of DATA.":    "data sources section",
		"Abre en España y busca 日本語":                "españa 日本語",
		"The de a !":                                "",
		"aa bb cc dd ee ff gg hh ii jj kk ll mm nn": "aa bb cc dd ee ff ii jj kk ll mm nn",
	} {
		if got := guideTerms(input); got != want {
			t.Errorf("%q => %q; want %q", input, got, want)
		}
	}
}
