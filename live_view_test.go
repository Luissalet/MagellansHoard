package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReadOnlyView(t *testing.T) {
	v := &voyage{}
	f := &fleet{sessions: map[string]*voyage{"control-session": v}}
	if _, err := f.shareView(v, "share_view"); err == nil {
		t.Fatal("not recording")
	}
	v.log.on = true
	v.log.add("record", Request{}, M{"image": "first", "text": "hidden-body", "items": []any{M{"name": "hidden-control"}}})
	share, err := f.shareView(v, "share_view")
	if err != nil {
		t.Fatal(err)
	}
	code := share["code"].(string)
	if code == "" || code == "control-session" {
		t.Fatal("missing separate code")
	}
	v.lock.Lock()
	a, err := f.run(t.Context(), Request{Op: "live", Session: code})
	v.lock.Unlock()
	if err != nil || a["image"] != "first" {
		t.Fatal("blocked on owner", err)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "hidden-") || strings.Contains(string(b), "control-session") {
		t.Error("exposed owner data")
	}
	v.log.add("click", Request{}, M{"image": "next"})
	v.testing = true
	f.updateView(v, M{})
	next, err := f.live(Request{Session: code, Index: 1})
	if err != nil || next["image"] != "next" || next["testing"] != true {
		t.Fatal(next)
	}
	again, err := f.live(Request{Session: code, Index: 2})
	if err != nil || again["unchanged"] != true || again["image"] != nil {
		t.Fatal(again)
	}
	second, err := f.shareView(v, "share_view")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.live(Request{Session: code}); err == nil {
		t.Fatal("old code valid")
	}
	f.shareView(v, "unshare_view")
	if _, err = f.live(Request{Session: second["code"].(string)}); err == nil {
		t.Fatal("revocation failed")
	}
	v.personal = true
	if _, err = f.shareView(v, "share_view"); err == nil {
		t.Fatal("personal tab")
	}
	v.personal = false
	v.manual.Store(true)
	if _, err = f.shareView(v, "share_view"); err == nil {
		t.Fatal("manual session")
	}
	v.manual.Store(false)
	v.viewStart = v.log.serial
	if _, err = f.shareView(v, "share_view"); err == nil {
		t.Fatal("stale frame")
	}
}
