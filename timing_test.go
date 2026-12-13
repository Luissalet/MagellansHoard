package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestExpandStoppedEdition(t *testing.T) {
	var fast, slow atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("expected page")
			return
		}
		if strings.HasSuffix(req.URL, "slow") {
			if slow.Add(1) == 1 {
				select {
				case <-r.Context().Done():
					return
				case <-time.After(5 * time.Second):
					t.Error("did not cancel")
					return
				}
			}
		} else {
			fast.Add(1)
		}
		send(w, 200, M{"ok": true, "status": 200, "final_url": req.URL, "extract": M{"text": "Precio 20 EUR"}})
	}))
	defer server.Close()
	e := newEngine(Config{Hub: server.URL})
	e.dir = t.TempDir()
	invoke := func(r Request) any {
		t.Helper()
		v, err := e.caseAction(t.Context(), r)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, n := range []int{-1, 481} {
		if _, err := e.caseAction(t.Context(), Request{Op: "start", URLs: []string{"https://example.org"}, Seconds: n}); err == nil {
			t.Fatal(n)
		}
	}
	id := invoke(Request{Op: "start", URLs: []string{"https://example.org/slow", "https://example.org/fast", "https://example.org/end"}, Budget: 2, Seconds: 1}).(M)["id"].(string)
	wait := func() dossier {
		for range 500 {
			c := invoke(Request{Op: "get", ID: id}).(dossier)
			if c.Status != "running" {
				return c
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("job did not finish")
		return dossier{}
	}
	c := wait()
	if c.Stop != "time_budget" || c.Status != "paused" || c.Timing.Runs != 1 || c.Timing.Elapsed < 900 || len(c.Queue) != 2 || len(c.Sources) != 1 || !strings.HasSuffix(c.Sources[0].URL, "fast") {
		t.Fatal(c.Stop, c.Timing, c.Queue)
	}
	snap := c.Sources[0].Snapshot
	invoke(Request{Op: "resume", ID: id, Version: 1, Seconds: 15})
	c = wait()
	if c.Stop != "budget" || c.Status != "partial" || fast.Load() != 1 || slow.Load() != 2 || c.Timing.Runs != 2 || c.Timing.Elapsed < 900 {
		t.Fatal(c.Stop, c.Timing)
	}
	for _, bad := range []Request{{Op: "extend", ID: id, Budget: 3}, {Op: "extend", ID: id, Version: 2, Budget: 3}, {Op: "extend", ID: id, Version: 1, Budget: 2}, {Op: "extend", ID: id, Version: 1, Budget: 31}} {
		if _, err := e.caseAction(t.Context(), bad); err == nil {
			t.Fatal(bad)
		}
	}
	invoke(Request{Op: "extend", ID: id, Version: 1, Budget: 3})
	c = wait()
	if c.Version != 1 || len(c.Sources) != 3 || c.Sources[0].Snapshot != snap || fast.Load() != 2 || slow.Load() != 2 || c.Timing.Runs != 3 || c.Stop != "exhausted" {
		t.Fatal(c.Timing, c.Stop)
	}
	invoke(Request{Op: "refresh", ID: id})
	c = wait()
	if c.Version != 2 || c.Timing.Runs != 1 || c.Plan.Seconds != 15 {
		t.Fatal(c.Timing)
	}
	prior := invoke(Request{Op: "history", Index: 1, ID: id}).(dossier)
	if prior.Timing.Runs != 3 || prior.Sources[0].Snapshot != snap {
		t.Fatal("history changed")
	}
}
func TestInterruptedClock(t *testing.T) {
	c := dossier{Status: "running", Updated: 50, Timing: caseClock{Started: 40000, Elapsed: 5500, Runs: 2}}
	c.interrupted()
	if c.Status != "paused" || c.Stop != "interrupted" || c.clockAt(9999999).Elapsed != 15500 {
		t.Fatal(c.Timing)
	}
}
