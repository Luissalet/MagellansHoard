package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func familyGet(t *testing.T, server *httptest.Server, path string, q url.Values) (int, map[string]any) {
	t.Helper()
	r, err := http.Get(server.URL + path + "?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body := map[string]any{}
	_ = json.NewDecoder(r.Body).Decode(&body)
	return r.StatusCode, body
}

func TestMaterials(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	e.library.cards = map[string]Card{"abc": {ID: "abc", Scope: "taller", URL: "https://example.org/petg", Title: "Guía del PETG", Checked: 1766000000, Versions: []Revision{{At: 1766000000, State: "readable", Text: "Seca el PETG cuatro horas."}}}}
	text := "El PETG absorbe humedad. Conviene secarlo a 65 grados."
	page := Page{Snapshot: strings.Repeat("a", 48), Text: text, TextSHA: digest(text), URL: "https://example.org/petg", Title: "PETG en detalle", State: "readable", At: 1766000000,
		Passages: []Passage{{Query: 1, Kind: "exact", Start: 25, End: 54, Text: "Conviene secarlo a 65 grados."}}, Table: &TableData{Revision: "r", Count: 2, Columns: 2, Caption: "Temperaturas", Rows: [][]string{{"Material", "Grados"}, {"PETG", "65"}}}}
	if err := e.store("evidence", page.Snapshot, page); err != nil {
		t.Fatal(err)
	}
	c := dossier{ID: strings.Repeat("b", 48), Scope: "taller", Title: "Secado de filamento", Version: 1, Status: "complete", Plan: Request{Queries: []string{"a cuántos grados se seca"}}, Sources: []source{{Page: page}, {Page: Page{URL: "https://example.net/x", State: "blocked"}}}}
	if err := e.saveCase(&c); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	e.familyRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()

	_, all := familyGet(t, server, "/api/family/things", nil)
	kinds := map[string]string{}
	for _, row := range all["things"].([]any) {
		kinds[row.(map[string]any)["kind"].(string)] = row.(map[string]any)["uri"].(string)
	}
	if len(kinds) != 3 {
		t.Fatal(all)
	}
	for kind, uri := range kinds {
		status, one := familyGet(t, server, "/api/family/things", url.Values{"uri": {uri}})
		if status != 200 || len(one["things"].([]any)) != 1 {
			t.Fatal(kind, one)
		}
		status, view := familyGet(t, server, "/api/family/things/preview", url.Values{"uri": {uri}})
		if status != 200 || len(view["blocks"].([]any)) < 2 {
			t.Fatal(kind, view)
		}
	}
	_, found := familyGet(t, server, "/api/family/things", url.Values{"q": {"65 GRADOS"}, "type": {"quote"}})
	if len(found["things"].([]any)) != 1 {
		t.Fatal(found)
	}
	_, report := familyGet(t, server, "/api/family/material", url.Values{"uri": {kinds["case"]}, "type": {"document/docx,text/markdown"}})
	if want := "> Conviene secarlo a 65 grados.\n>\n> [PETG en detalle](https://example.org/petg)"; !strings.Contains(report["text"].(string), want) {
		t.Fatal(report["text"])
	}
	_, table := familyGet(t, server, "/api/family/material", url.Values{"uri": {kinds["case"]}, "type": {"table/csv"}})
	if table["text"] != "Material,Grados\nPETG,65\n" || table["title"] != "Temperaturas" {
		t.Fatal(table)
	}
	_, quote := familyGet(t, server, "/api/family/material", url.Values{"uri": {kinds["evidence"]}})
	if q := quote["json"].(map[string]any); q["text"] != "Conviene secarlo a 65 grados." || q["title"] != "PETG en detalle" || q["uri"] != kinds["evidence"] {
		t.Fatal(quote)
	}
	if status, body := familyGet(t, server, "/api/family/material", url.Values{"uri": {kinds["page"]}, "type": {"audio/wav"}}); status != 406 || body["reason"] != "no_format" {
		t.Fatal(status, body)
	}
	if status, _ := familyGet(t, server, "/api/family/things/preview", url.Values{"uri": {"hoard://magellan/case/" + strings.Repeat("c", 48)}}); status != 404 {
		t.Fatal(status)
	}
	raw, err := http.Get(server.URL + "/api/family/material?raw=1&type=link/url&uri=" + url.QueryEscape(kinds["page"]))
	if err != nil || raw.Header.Get("X-Material-Type") != "link/url" || !strings.Contains(raw.Header.Get("Content-Disposition"), ".url") {
		t.Fatal(raw, err)
	}
}
