package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const checkedText = "# El faro\n\nLa torre mide 55 metros y se encendió en 1853. Me gusta mucho su luz por la noche.\n\nLa escalera tiene 300 peldaños de granito gallego."

// A Hub that finds one page, answers as a model and owns the text as another app does.
func checkHub(t *testing.T, model bool, calls *[]M) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Tool      string
			Arguments M
			Messages  []struct{ Content string }
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch r.URL.Path {
		case "/api/web/search":
			send(w, 200, M{"ok": true, "hits": []M{{"title": "Faro", "url": "https://example.org/faro", "engine": "test", "snippet": "faro"}}})
		case "/api/web/fetch":
			send(w, 200, M{"ok": true, "status": 200, "final_url": "https://example.org/faro", "text": "<title>Faro</title>", "extract": M{"title": "Faro", "text": "La torre del faro mide 55 metros y se encendió en 1853.\n\n" + strings.Repeat("El edificio se levanta sobre una roca batida por el mar. ", 20) + "\n\nLa escalera interior tiene 272 peldaños de granito gallego."}})
		case "/api/link/chat":
			if !model {
				send(w, 503, M{"ok": false, "error": "no_model"})
				return
			}
			if strings.Contains(req.Messages[0].Content, "List the statements") {
				send(w, 200, M{"ok": true, "model": "test", "json": M{"claims": []M{{"text": "La torre mide 55 metros y se encendió en 1853.", "query": "faro torre altura"}, {"text": "La escalera tiene 300 peldaños de granito gallego.", "query": "faro escalera peldaños"}, {"text": "El farero vive allí desde siempre.", "query": "inventada"}}}})
				return
			}
			if strings.Contains(req.Messages[1].Content, "300") {
				send(w, 200, M{"ok": true, "model": "test", "json": M{"verdict": "differs", "id": passageWith(req.Messages[1].Content, "272"), "quote": "tiene 272 peldaños", "fix": "La escalera tiene 272 peldaños de granito gallego.", "note": "Son 272"}})
				return
			}
			send(w, 200, M{"ok": true, "model": "test", "json": M{"verdict": "supported", "id": 0, "quote": "mide noventa metros"}})
		case "/api/things/material":
			send(w, 200, M{"ok": true, "type": "text/plain", "title": "Cuento", "text": checkedText})
		case "/api/apps/writer/call":
			*calls = append(*calls, M{"tool": req.Tool, "args": req.Arguments})
			changes, _ := req.Arguments["changes"].([]any)
			switch {
			case req.Tool == "proposal_open":
				send(w, 200, M{"ok": true, "result": M{"id": "p1"}})
			case req.Tool == "proposal_add" && changes[0].(map[string]any)["path"] == "":
				send(w, 200, M{"ok": false, "error": "Change 1 (?): Say the place with path. Places: title, body"})
			case req.Tool == "proposal_add" && changes[0].(map[string]any)["path"] != "body":
				send(w, 200, M{"ok": false, "error": "That passage is not there."})
			default:
				send(w, 200, M{"ok": true, "result": M{"ok": true}})
			}
		default:
			send(w, 404, M{"ok": false})
		}
	}))
}

func passageWith(content, word string) int {
	var data struct {
		Passages []struct {
			ID   int
			Text string
		}
	}
	_ = json.Unmarshal([]byte(content), &data)
	for _, p := range data.Passages {
		if strings.Contains(p.Text, word) {
			return p.ID
		}
	}
	return -1
}

func finished(t *testing.T, e *Engine, id string) textCheck {
	for range 200 {
		if c, err := e.readCheck(id, ""); err == nil && c.Status == "done" {
			return c
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the check did not finish")
	return textCheck{}
}

func TestCheckTextAgainstSourcesAndProposeTheCorrection(t *testing.T) {
	calls := []M{}
	srv := checkHub(t, true, &calls)
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	e.dir = t.TempDir()
	started, err := e.checkText(t.Context(), Request{Op: "start", Ref: "hoard://writer/chapter/9"})
	if err != nil {
		t.Fatal(err)
	}
	c := finished(t, e, started.(M)["id"].(string))
	if len(c.Claims) != 2 || c.Title != "Cuento" {
		t.Fatalf("only literal claims count: %+v", c)
	}
	runes := []rune(c.Text)
	for _, x := range c.Claims {
		if string(runes[x.Start:x.End]) != x.Text {
			t.Fatal("the claim is not where it says", x)
		}
	}
	if c.Claims[0].Status != "unclear" {
		t.Fatal("a quote that is not in the page decides nothing", c.Claims[0])
	}
	if x := c.Claims[1]; x.Status != "differs" || x.Quote != "tiene 272 peldaños" || !strings.Contains(x.Fix, "272") {
		t.Fatal(x)
	}
	sent, err := e.checkText(t.Context(), Request{Op: "propose", ID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got := sent.(M)["sent"].([]int); len(got) != 1 || got[0] != 2 {
		t.Fatal(sent)
	}
	last := calls[len(calls)-2]["args"].(M)["changes"].([]any)[0].(map[string]any)
	if last["path"] != "body" || last["quote"] != c.Claims[1].Text || !strings.Contains(last["reason"].(string), "https://example.org/faro") {
		t.Fatal(last)
	}
	if _, err = e.checkText(t.Context(), Request{Op: "propose", ID: c.ID}); err == nil {
		t.Fatal("a correction is proposed once")
	}
}

func TestCheckWithoutAModelLeavesTheDecisionToThePerson(t *testing.T) {
	srv := checkHub(t, false, &[]M{})
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	e.dir = t.TempDir()
	started, err := e.checkText(t.Context(), Request{Op: "start", Value: checkedText})
	if err != nil {
		t.Fatal(err)
	}
	c := finished(t, e, started.(M)["id"].(string))
	if len(c.Claims) != 2 || c.Claims[0].Status != "review" || c.Claims[0].Note != "Sus cifras están en example.org" || c.Claims[1].Note != "Ninguna página trae sus cifras" {
		t.Fatalf("%+v", c.Claims)
	}
	set, err := e.checkText(t.Context(), Request{Op: "set", ID: c.ID, Indices: []int{2}, Role: "differs", Value: "La escalera tiene 272 peldaños."})
	if err != nil || set.(M)["counts"].(M)["differs"] != 1 {
		t.Fatal(set, err)
	}
	status, listed := e.things(map[string][]string{"kind": {"check"}})
	if rows := listed.(M)["things"].([]M); status != 200 || len(rows) != 1 || rows[0]["summary"] != "2 afirmaciones, 1 no coinciden" {
		t.Fatal(listed)
	}
}

func TestSentencesKeepTheirPlace(t *testing.T) {
	text := "# Título\n\nUno mide 3,5 m. ¿Dos? Tres…\n- Cuatro"
	runes := []rune(text)
	got := []string{}
	for _, s := range sentences(text) {
		if string(runes[s.start:s.end]) != s.text {
			t.Fatal(s)
		}
		got = append(got, s.text)
	}
	if strings.Join(got, "|") != "Título|Uno mide 3,5 m.|¿Dos?|Tres…|Cuatro" {
		t.Fatal(got)
	}
}
