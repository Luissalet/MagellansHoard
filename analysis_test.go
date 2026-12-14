package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func reviewFixture(t *testing.T, e *Engine, img []byte) dossier {
	t.Helper()
	e.dir = t.TempDir()
	c := dossier{ID: randomID(), Version: 1, Scope: "personal", Status: "complete", Plan: Request{Fields: []string{"Precio"}}}
	for i, text := range []string{"Precio final del modelo A en enero de 2026: 20 EUR con envío.", "Precio final del modelo A en enero de 2026: 35 EUR con envío."} {
		url := []string{"https://one.org", "https://two.org"}[i]
		p := Page{State: "readable", URL: url, Final: url, Text: text}
		if i == 0 && len(img) > 0 {
			p.Image = base64.StdEncoding.EncodeToString(img)
			p.ImageSHA = digest(string(img))
		}
		if err := e.addSource(&c, candidate{URL: url}, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.saveCase(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLiveAnalysis(t *testing.T) {
	file, chart := os.Getenv("MAGELLAN_LIVE_TOKEN_FILE"), os.Getenv("MAGELLAN_CHART_TEST")
	if file == "" || chart == "" {
		t.Skip("requires registered service and sample chart")
	}
	token, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	pic, err := os.ReadFile(chart)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(Config{Hub: "http://127.0.0.1:8810"})
	e.token = strings.TrimSpace(string(token))
	c := reviewFixture(t, e, pic)
	for _, r := range []Request{{Op: "contrast", ID: c.ID, Query: "¿Cuál fue el precio final del modelo A en enero de 2026?"}, {Op: "chart", ID: c.ID, Query: "Compara las ventas de los dos meses", Region: []int{1, 1, 99, 99}}} {
		v, err := e.analyze(t.Context(), r)
		if err != nil {
			t.Error(err)
			continue
		}
		a := v.(assessment)
		t.Log(a.Mode, a.Model, a.Result.Status, a.Result.Explanation, a.Result.Values, len(a.Result.Citations))
		if r.Op == "contrast" && a.Result.Status != "conflict" {
			t.Error("expected conflicting prices")
		}
		if r.Op == "chart" && (a.Result.Status != "chart" || len(a.Result.Values) != 2) {
			t.Error("expected two points")
		}
	}
}

func TestAnalysisChecksQuotes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Capability string
			Images     []string
			Messages   []struct{ Content string }
		}
		if r.URL.Path != "/api/link/chat" || json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("invalid model request")
			return
		}
		if req.Capability == "vision" {
			raw, _ := base64.StdEncoding.DecodeString(req.Images[0])
			config, err := jpeg.DecodeConfig(bytes.NewReader(raw))
			if err != nil || config.Width != 50 || config.Height != 60 {
				t.Error("bad crop")
			}
			send(w, 200, M{"ok": true, "json": M{"status": "chart", "explanation": "Ventas", "values": []M{{"label": "Enero", "value": "20", "basis": "unknown"}}}})
			return
		}
		citations := []M{{"id": 1, "quote": "20 EUR"}, {"id": 2, "quote": "35 EUR"}}
		if strings.Contains(req.Messages[1].Content, "invented") {
			citations[1]["quote"] = "50 EUR"
		}
		if strings.Contains(req.Messages[1].Content, "repeated") {
			citations[1] = citations[0]
		}
		send(w, 200, M{"ok": true, "json": M{"status": "conflict", "explanation": "Precios distintos", "citations": citations}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 100, 100)), nil)
	c := reviewFixture(t, e, b.Bytes())
	for _, q := range []string{"Precio", "invented", "repeated"} {
		v, err := e.analyze(t.Context(), Request{ID: c.ID, Op: "contrast", Query: q})
		if err != nil {
			t.Fatal(err)
		}
		a := v.(assessment)
		if (a.Result.Status == "conflict") != (q == "Precio") {
			t.Fatal(q, a)
		}
		for _, ref := range a.Result.Citations {
			s := c.Sources[ref.Source]
			if string([]rune(s.Text)[ref.Start:ref.End]) != ref.Text || s.Snapshot != ref.Snapshot {
				t.Fatal("unbound quote")
			}
		}
	}
	if _, err := e.analyze(t.Context(), Request{ID: c.ID, Scope: "other", Op: "list"}); err == nil {
		t.Fatal("scope")
	}
	if _, err := e.analyze(t.Context(), Request{ID: c.ID, Op: "chart", Query: "?", Region: []int{0, 2, 101, 90}}); err == nil {
		t.Fatal("crop")
	}
	v, err := e.analyze(t.Context(), Request{ID: c.ID, Op: "chart", Query: "?", Region: []int{20, 10, 70, 70}})
	if err != nil || v.(assessment).Result.Values[0].Basis != "estimated" {
		t.Fatal(err)
	}
	if len(e.analyses(c)["items"].([]assessment)) != 4 {
		t.Fatal("archive")
	}
}

func TestObservedNumber(t *testing.T) {
	var rows []observation
	err := json.Unmarshal([]byte(`[{"label":"A","value":-2.50,"basis":"estimated"},{"value":"<3"},{"value":null}]`), &rows)
	if err != nil || len(rows) != 3 || rows[0].Label != "A" || rows[0].Value != "-2.50" || rows[0].Basis != "estimated" || rows[1].Value != "<3" || rows[2].Value != "" {
		t.Fatal(rows, err)
	}
	if json.Unmarshal([]byte(`[{"value":false}]`), &rows) == nil {
		t.Fatal("boolean reading")
	}
}
