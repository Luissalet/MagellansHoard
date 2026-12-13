package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestImageProviders(t *testing.T) {
	e := newEngine(Config{})
	e.client.Transport = repoTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		var s string
		if r.Header.Get("Authorization") != "" || !strings.Contains(r.UserAgent(), "MagellansHoard") {
			t.Error("wrong headers")
		}
		switch r.URL.Host {
		case "commons.wikimedia.org":
			if q.Get("gsroffset") != "20" || !strings.HasSuffix(q.Get("gsrsearch"), " filetype:bitmap") {
				t.Error(q)
			}
			s = `{"query":{"pages":[{"title":"File:Map.jpg","index":1,"imageinfo":[{"mime":"image/jpeg","descriptionurl":"https://commons.wikimedia.org/wiki/File:Map.jpg","url":"https://upload.wikimedia.org/test.jpg","thumburl":"https://thumb.wikimedia.org.evil.example/test.png","width":1200,"height":600,"extmetadata":{"Artist":{"value":"<a href='https://example.org'>A &amp; B</a>"},"LicenseShortName":{"value":"CC BY 4.0"},"LicenseUrl":{"value":"javascript:bad"}}}]}]}}`
		case "api.openverse.org":
			if q.Get("page") != "2" || q.Get("mature") != "false" {
				t.Error(q)
			}
			s = `{"results":[{"title":"Mature","url":"https://example.org/1.jpg","foreign_landing_url":"https://example.org/1","mature":true},{"title":"Print","url":"https://example.org/2.jpg","foreign_landing_url":"https://example.org/2","license":"by-sa","license_version":"3.0","provider":"museum","creator":"Museum","width":720,"height":600}]}`
		default:
			t.Error(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(s))}, nil
	})
	ctx := context.Background()
	r := Request{Source: "images", Query: "map", Page: 2}
	v, err := e.search(ctx, r)
	if err != nil || len(v.Hits) != 2 {
		t.Fatal(v, err)
	}
	a, b := v.Hits[0], v.Hits[1]
	if a.Media.Creator != "A & B" || a.Media.Thumbnail != "" || a.Media.LicenseURL != "" || b.Media.License != "CC BY-SA 3.0" {
		t.Fatal(a.Media, b.Media)
	}
	r.Exclude = "CC BY-SA, wikimedia"
	if v, err = e.search(ctx, r); err != nil || len(v.Hits) != 0 {
		t.Fatal(v, err)
	}
	r.Exclude = ""
	r.MinWidth = 900
	v, err = e.search(ctx, r)
	if err != nil || v.Cached || len(v.Hits) != 1 || v.Hits[0].Media.Width != 1200 {
		t.Fatal(v, err)
	}
	r.MinWidth = 0
	r.ImageLicense = "cc by-sa 3.0"
	r.Queries = []string{"chart"}
	d, err := e.multiSearch(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	x := d.(M)
	if h := x["hits"].([]Hit); len(h) != 1 || h[0].Media.Provider != "museum" || len(x["matched_queries"].(map[string][]int)[h[0].URL]) != 2 {
		t.Fatal(d)
	}
	r.MinHeight = 630
	if v, _ = e.search(ctx, r); len(v.Hits) != 0 {
		t.Fatal(v)
	}
	r.Days = 1
	if v, _ = e.search(ctx, r); len(v.Hits) != 0 || v.Errors["images"] == "" {
		t.Fatal(v)
	}
}

func TestImageLimits(t *testing.T) {
	for _, s := range []string{"data:image/abc", "http://images.example/file", "https://127.0.0.1/test", "https://x.example@bad.example/", "javascript:window.close()", "https://images.example:8000/file"} {
		if safeMediaURL(s) != "" {
			t.Error(s)
		}
	}
	for _, r := range []Request{{MinWidth: -1}, {MinHeight: 100001}, {ImageLicense: strings.Repeat("x", 81)}} {
		if _, err := routes(r); err == nil {
			t.Fatal(r)
		}
	}
	var h Hit
	mergeHit(&h, Hit{Media: &imageInfo{Creator: "Alice"}})
	mergeHit(&h, Hit{Media: &imageInfo{Creator: "Bob", License: "Other"}})
	if h.Media.Creator != "Alice" || h.Media.License != "" {
		t.Fatal(h.Media)
	}
}
