package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Recipe struct {
	ID    string `json:"id"`
	Scope string `json:"scope"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Steps []Step `json:"steps"`
}

func (e *Engine) recipe(ctx context.Context, r Request) (any, error) {
	if r.Scope == "" {
		r.Scope = "personal"
	}
	if !alias.MatchString(r.Scope) {
		return nil, fmt.Errorf("unknown collection")
	}
	switch r.Op {
	case "save":
		u, ok := valid(r.URL)
		if !ok || u.Scheme != "https" || len(r.Steps) < 1 || len(r.Steps) > 12 || clean(r.Title) == "" {
			return nil, fmt.Errorf("name, public HTTPS address and 1–12 steps required")
		}
		for _, s := range r.Steps {
			switch s.Op {
			case "click", "enter", "select", "fill", "type", "key", "hover", "double", "reveal":
				if clean(s.Name) == "" {
					return nil, fmt.Errorf("use an exact control name")
				}
			case "checkpoint":
				if clean(s.Expect) == "" || clean(s.Value) == "" {
					return nil, fmt.Errorf("a manual step needs instructions and a visible result")
				}
			case "scroll", "wait":
			default:
				return nil, fmt.Errorf("unsupported step")
			}
		}
		rec := Recipe{randomID(), r.Scope, clip(clean(r.Title), 160), r.URL, r.Steps}
		return rec, e.store("recipes", rec.ID, rec)
	case "list":
		items := []Recipe{}
		files, _ := os.ReadDir(filepath.Join(e.dir, "recipes"))
		for _, file := range files {
			var rec Recipe
			if e.loadRecord("recipes", strings.TrimSuffix(file.Name(), ".json"), &rec) == nil && rec.Scope == r.Scope {
				items = append(items, rec)
			}
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Title < items[j].Title })
		return M{"items": items}, nil
	case "run", "delete", "inspect", "resume":
		var rec Recipe
		if e.loadRecord("recipes", r.ID, &rec) != nil || rec.Scope != r.Scope {
			return nil, fmt.Errorf("unknown recipe")
		}
		if r.Op == "delete" {
			return M{"id": r.ID}, os.Remove(filepath.Join(e.dir, "recipes", rec.ID+".json"))
		}
		if r.Op == "inspect" || r.Op == "resume" {
			if r.Session == "" || r.Op == "resume" && (r.Revision == "" || (r.Value != "replace" && r.Value != "verify")) {
				return nil, fmt.Errorf("inspect the paused run, then choose replace or verify with its revision")
			}
			out, err := e.browsers.run(ctx, Request{Op: "recipe_" + r.Op, Session: r.Session, ID: rec.ID, Steps: rec.Steps, Image: r.Image, Revision: r.Revision, Ref: r.Ref, Value: r.Value})
			if err == nil {
				out["start_url"] = rec.URL
			}
			return out, err
		}
		start, err := e.browsers.run(ctx, Request{Op: "open", URL: rec.URL})
		if err != nil {
			return nil, err
		}
		sid := start["session"].(string)
		result, err := e.browsers.run(ctx, Request{Op: "recipe_run", ID: rec.ID, Steps: rec.Steps, Session: sid, Image: r.Image})
		if err != nil {
			e.browsers.run(ctx, Request{Op: "close", Session: sid})
			return nil, err
		}
		return result, nil
	}
	return nil, fmt.Errorf("invalid recipe action")
}
