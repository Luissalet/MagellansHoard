package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type savedTab struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Active bool   `json:"active"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Hash   string `json:"text_sha256"`
}
type workspace struct {
	ID       string     `json:"id"`
	Scope    string     `json:"scope"`
	Title    string     `json:"title"`
	At       int64      `json:"at"`
	Revision string     `json:"revision"`
	Tabs     []savedTab `json:"tabs"`
}

func (w workspace) fingerprint() (string, error) {
	if len(w.Tabs) < 1 || len(w.Tabs) > 6 {
		return "", fmt.Errorf("save between one and six tabs")
	}
	active := 0
	for _, t := range w.Tabs {
		u, ok := valid(t.URL)
		if !ok || u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") || t.Width < 320 || t.Width > 1920 || t.Height < 320 || t.Height > 1400 || len(t.Hash) != 64 {
			return "", fmt.Errorf("invalid public tab or dimensions")
		}
		if t.Active {
			active++
		}
	}
	if active != 1 {
		return "", fmt.Errorf("choose one active tab")
	}
	raw, _ := json.Marshal([]any{w.Scope, w.Title, w.Tabs})
	return digest(string(raw)), nil
}
func (e *Engine) workspace(ctx context.Context, r Request) (any, error) {
	if r.Scope == "" {
		r.Scope = "personal"
	}
	if !alias.MatchString(r.Scope) {
		return nil, fmt.Errorf("invalid collection")
	}
	switch r.Op {
	case "preview", "save":
		title := clip(clean(r.Title), 140)
		if title == "" {
			return nil, fmt.Errorf("choose a workspace title")
		}
		view, err := e.browsers.run(ctx, Request{Op: "collect_tabs", Session: r.Session, UI: r.UI})
		if err != nil {
			return nil, err
		}
		w := workspace{Title: title, Scope: r.Scope}
		data, err := json.Marshal(view["saved"])
		if err != nil || json.Unmarshal(data, &w.Tabs) != nil {
			return nil, fmt.Errorf("unavailable tabs")
		}
		w.Revision, err = w.fingerprint()
		if err != nil {
			return nil, err
		}
		if r.Op == "preview" {
			return w, nil
		}
		if r.Revision != w.Revision {
			return nil, fmt.Errorf("las pestañas han cambiado. Revisa las direcciones de nuevo")
		}
		w.ID = w.Revision[:48]
		w.At = time.Now().Unix()
		return w, e.store("workspaces", w.ID, w)
	case "list":
		rows := []workspace{}
		files, _ := os.ReadDir(filepath.Join(e.dir, "workspaces"))
		for _, file := range files {
			var w workspace
			if e.loadRecord("workspaces", strings.TrimSuffix(file.Name(), ".json"), &w) == nil && w.Scope == r.Scope {
				rows = append(rows, w)
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].At > rows[j].At })
		return M{"items": rows}, nil
	case "restore", "delete":
		var w workspace
		if e.loadRecord("workspaces", r.ID, &w) != nil || w.ID != r.ID || w.Scope != r.Scope {
			return nil, fmt.Errorf("unknown workspace")
		}
		if r.Op == "delete" {
			return M{"id": r.ID}, os.Remove(filepath.Join(e.dir, "workspaces", r.ID+".json"))
		}
		key, err := w.fingerprint()
		if err != nil || key != w.Revision || w.ID != key[:48] {
			return nil, fmt.Errorf("workspace changed")
		}
		return e.browsers.run(ctx, Request{Op: "resume_tabs", Saved: w.Tabs, Image: r.Image})
	}
	return nil, fmt.Errorf("use preview, save, list, restore or delete")
}
