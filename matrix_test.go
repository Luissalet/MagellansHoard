package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func offerRequest(c dossier) Request {
	return Request{ID: c.ID, Version: c.Version, Op: "matrix", Query: "Modelo A en enero de 2026", Indices: []int{1, 0}, Schema: []fieldSpec{{"Precio final en euros", "integer"}, {"Moneda", "text"}, {"Importe desglosado del envío en euros", "number"}}}
}
func TestMatrixResume(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 2 {
			http.Error(w, "busy", 503)
			return
		}
		v := "35"
		if n > 1 {
			v = "20"
		}
		json.NewEncoder(w).Encode(M{"ok": true, "model": "test", "json": M{"cells": []answer{{1, 1, v, v + " EUR"}}}})
	}))
	defer server.Close()
	e := newEngine(Config{Hub: server.URL})
	c := reviewFixture(t, e, nil)
	r := offerRequest(c)
	for _, ids := range [][]int{nil, {1}, {0, 0}, {1, 2}, {-1, 0}} {
		bad := r
		bad.Indices = ids
		if _, err := e.analyze(t.Context(), bad); err == nil {
			t.Fatal(ids)
		}
	}
	step := func() assessment {
		v, err := e.analyze(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return v.(assessment)
	}
	first := step()
	if first.Result.Pending != 1 || first.Result.Rows[0].Cells[0].Literal != "35" {
		t.Fatal(first)
	}
	if _, err := e.analyze(t.Context(), r); err == nil {
		t.Fatal("expected interruption")
	}
	var partial assessment
	if e.loadRecord("analyses", first.Key, &partial) != nil || partial.Result.Pending != 1 {
		t.Fatal("lost partial table")
	}
	second := step()
	if second.Key != first.Key || len(second.Result.Rows) != 2 || second.Result.Pending != 0 || second.Result.Missing != 4 {
		t.Fatal(second)
	}
	for i, row := range second.Result.Rows {
		cell := row.Cells[0]
		if row.Index != r.Indices[i] || cell.Citation.Source != row.Index || cell.Literal != []string{"35", "20"}[i] || row.Cells[2].Value != nil {
			t.Fatal(row)
		}
		if _, err := e.resolveEvidence(Request{Ref: cell.Ref}); err != nil {
			t.Fatal(err)
		}
	}
	if step().Key != first.Key || calls.Load() != 3 {
		t.Fatal("repeated completed work")
	}
}
func TestLiveMatrix(t *testing.T) {
	path := os.Getenv("MAGELLAN_LIVE_TOKEN_FILE")
	if path == "" {
		t.Skip("requires registered service")
	}
	token, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	e := newEngine(Config{Hub: "http://127.0.0.1:8810"})
	e.token = strings.TrimSpace(string(token))
	r := offerRequest(reviewFixture(t, e, nil))
	for i, price := range []string{"35", "20"} {
		v, err := e.analyze(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		a := v.(assessment)
		row := a.Result.Rows[i]
		t.Log(a.Model, row.Index, row.Cells[0].Literal, row.Cells[1].Literal, row.Cells[2].Status, a.Result.Pending)
		if row.Cells[0].Literal != price || row.Cells[1].Literal != "EUR" || row.Cells[2].Value != nil {
			t.Error("unexpected offer")
		}
		for _, cell := range row.Cells[:2] {
			if _, err := e.resolveEvidence(Request{Ref: cell.Ref}); err != nil {
				t.Error(err)
			}
		}
	}
}
