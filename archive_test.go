package main

import (
	"context"
	"fmt"
	"testing"
)

func TestBoundedArchive(t *testing.T) {
	var a archive
	put := func(id string, n int) bool { return a.insert(id, archivedPage{make([]byte, n), false}, 12) }
	if !put("a", 8) || !put("a", 4) || !put("b", 8) || len(a.order) != 2 || a.bytes != 12 || put("huge", 13) {
		t.Fatal(a.order, a.bytes)
	}
	put("c", 5)
	if len(a.order) != 1 || a.order[0] != "c" || a.bytes != 5 {
		t.Fatal(a.order, a.bytes)
	}
	e := newEngine(Config{})
	add := func(i int, visual bool) string {
		p := Page{State: "readable", URL: "https://example.org/", Text: fmt.Sprint(i), Links: []Hit{{Title: "Text"}}}
		if visual {
			p.Image = "image"
		}
		e.remember(&p)
		p.Links[0].Title = "mutated"
		return p.Snapshot
	}
	first := add(0, false)
	picture := add(1, true)
	for i := 2; i < 34; i++ {
		add(i, false)
	}
	if _, err := e.snapshot(picture, "https://example.org/"); err == nil {
		t.Fatal("image retained")
	}
	for i := 34; i <= archiveLimit; i++ {
		add(i, false)
	}
	x, err := e.snapshot(first, "https://example.org/")
	if err != nil || x.Text != "0" || x.Links[0].Title != "Text" {
		t.Fatal(x, err)
	}
	if _, err = e.snapshot(first, "https://other.example/"); err == nil {
		t.Fatal("wrong URL")
	}
	add(archiveLimit+1, false)
	if _, err = e.snapshot(first, "https://example.org/"); err == nil {
		t.Fatal("stale")
	}
	if e.archive.stats()["count"] != archiveLimit {
		t.Fatal(e.archive.stats())
	}
}
func TestInvalidPassageQueries(t *testing.T) {
	e := newEngine(Config{})
	for _, r := range []Request{{Query: "a", PassageQueries: []string{}}, {Query: "a", PassageQueries: []string{"one", " One "}},
		{Query: "a", PassageQueries: []string{" "}}, {Query: "a", PassageQueries: []string{"1", "2", "3", "4", "5", "6"}},
		{URLs: []string{"https://example.org/"}, PassageQueries: []string{"test"}}} {
		if _, err := e.research(context.Background(), r); err == nil {
			t.Fatal(r)
		}
	}
}
