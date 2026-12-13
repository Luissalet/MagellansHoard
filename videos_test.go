package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestVideoLinks(t *testing.T) {
	for _, s := range []string{"https://youtu.be/abcd1234_-X?t=31", "https://www.youtube.com/watch?list=k&v=abcd1234_-X", "https://m.youtube.com/shorts/abcd1234_-X", "https://youtube.com/live/abcd1234_-X#now"} {
		if u, v := indexedVideo(s, "YouTube"); u != "https://www.youtube.com/watch?v=abcd1234_-X" || v == nil || v.Status != "indexed" {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"https://youtube.com/watch?v=abcd1234_-X&v=abcd1234_-Y", "https://youtu.be/short", "http://youtu.be/abcd1234_-X", "https://user@youtu.be/abcd1234_-X", "https://youtube.com/playlist?list=abcd1234_-X", "https://youtu.be.evil.org/abcd1234_-X", "https://youtube.com:8080/watch?v=abcd1234_-X", "https://vimeo.com/showcase/123", "https://vimeo.com/123/private"} {
		for _, p := range []string{"YouTube", "Vimeo"} {
			if _, v := indexedVideo(s, p); v != nil {
				t.Fatal(s)
			}
		}
	}
	if u, _ := indexedVideo("https://player.vimeo.com/video/123?autoplay=1", "Vimeo"); u != "https://vimeo.com/123" {
		t.Fatal(u)
	}
}

func TestVideoSearch(t *testing.T) {
	e := newEngine(Config{Searx: "https://search.example.org"})
	today := time.Now().UTC().Format(time.DateOnly)
	uuid := "aabbccdd-0156-4485-99cc-123456789abc"
	e.client.Transport = placeTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.URL.Scheme != "https" {
			t.Error("unexpected request")
		}
		var d any
		switch r.URL.Host + r.URL.Path {
		case "search.example.org/search":
			if q.Get("language") != "en" || q.Get("pageno") != "2" {
				t.Error(q)
			}
			d = M{"results": []M{
				{"title": "Curso Python", "url": "https://vimeo.com/123"},
				{"title": "Curso Python", "url": "https://youtu.be/abcd1234_-X?t=25", "publishedDate": today},
				{"title": "Curso Python", "url": "https://youtube.com/watch?v=abcd1234_-X"},
				{"title": "Monty Python", "url": "https://youtu.be/abcd1234_-Y"},
				{"title": "Curso Python 2", "url": "https://vimeo.com/456", "publishedDate": today},
				{"title": "Curso Python", "url": "https://video.example.org/item"},
			}}
		case "www.youtube.com/oembed":
			if q.Get("url") != "https://www.youtube.com/watch?v=abcd1234_-X" {
				t.Error(q)
			}
			d = M{"title": "Curso de Python", "type": "video", "provider_name": "YouTube", "author_name": "Docente", "html": "forbidden"}
		case "vimeo.com/api/oembed.json":
			d = M{"title": "Curso Python básico", "type": "video", "provider_name": "Vimeo", "author_name": "Lecturer", "video_id": 123, "upload_date": today + " 09:00:00", "duration": 62}
		case "sepiasearch.org/api/v1/search/videos":
			if q.Get("nsfw") != "false" || q.Get("start") != "20" || q.Get("search") != "curso python" {
				t.Error(q)
			}
			items := []M{}
			for i, host := range []string{"https://video.example.org", "https://127.0.0.1", "https://private.example.org", "https://nsfw.example.org", "https://other.example.org", "https://user@video.example.org"} {
				id := uuid
				if i == 4 {
					id = "bad"
				}
				items = append(items, M{"uuid": uuid, "url": host + "/videos/watch/" + id + "?other=ignored", "name": "Curso Python", "publishedAt": today + "T00:00:00Z", "privacy": M{"id": map[bool]int{true: 2, false: 1}[i == 2]}, "nsfw": i == 3, "channel": M{"displayName": "Academy"}, "duration": 21})
			}
			d = M{"data": items}
		default:
			t.Error(r.URL)
		}
		b, _ := json.Marshal(d)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})
	req := Request{Query: "curso python", Source: "videos", Languages: []string{"en"}, Page: 2}
	search := func(n int) Results {
		v, err := e.search(context.Background(), req)
		if err != nil || len(v.Hits) != n {
			t.Fatalf("%v %#v", err, v)
		}
		b, _ := json.Marshal(v.Hits)
		if strings.Contains(string(b), "forbidden") || strings.Contains(string(b), "ignored") {
			t.Fatal(string(b))
		}
		return v
	}
	v := search(4)
	if len(v.Errors) != 1 {
		t.Fatal(v.Errors)
	}
	for _, h := range v.Hits {
		if h.Video == nil {
			t.Fatal(h)
		}
		switch h.Video.ID {
		case "123":
			if h.Video.Duration != 62 || h.Published != today {
				t.Fatal(h)
			}
		case "456":
			if h.Video.Status != "indexed" || h.Published != "" || h.Video.Duration != 0 {
				t.Fatal(h)
			}
		case "abcd1234_-X":
			if h.Video.Author != "Docente" || h.Published != "" {
				t.Fatal(h)
			}
		case uuid:
			if h.Video.Author != "Academy" || h.Video.Status != "sepia" {
				t.Fatal(h)
			}
		default:
			t.Fatal(h)
		}
	}
	if !search(4).Cached {
		t.Fatal("cache")
	}
	req.Days = 1
	for _, h := range search(2).Hits {
		if !strings.HasPrefix(h.Published, today) {
			t.Fatal(h)
		}
	}
	req.Days = 0
	req.Exclude = "Docente, Academy"
	search(2)
	req.Domain = "vimeo.com"
	search(2)
	req.Domain = "youtube.com"
	search(0)
	req.Channels = []string{"web", "videos"}
	search(0)
	req.Exclude = ""
	for _, h := range search(1).Hits {
		if h.Video == nil || h.Video.Author != "Docente" || len(h.Routes) != 2 || h.URL != "https://www.youtube.com/watch?v=abcd1234_-X" {
			t.Fatal(h)
		}
	}
}

func TestVideoRoutes(t *testing.T) {
	list, err := routes(Request{Channels: []string{"web", "news", "images", "code", "papers", "videos"}, Languages: []string{"fr", "en", "all"}})
	if err != nil || len(list) != 8 || list[7].language != "fr" {
		t.Fatal(list, err)
	}
	h := Hit{Published: "1900-01-01"}
	mergeHit(&h, Hit{Video: &videoInfo{Status: "oembed"}, Title: "Video"})
	mergeHit(&h, Hit{Published: "1999-01-01"})
	if h.Video == nil || h.Published != "" {
		t.Fatal(h)
	}
}

func TestExcludedAcrossQueries(t *testing.T) {
	e := newEngine(Config{Searx: "https://search.example.org"})
	e.client.Transport = placeTransport(func(r *http.Request) (*http.Response, error) {
		title, link := "Python news", "https://youtu.be/abcd1234_-X?t=70"
		if r.URL.Query().Get("q") == "course" {
			title = "Python news by hidden author"
			link = "https://www.youtube.com/watch?v=abcd1234_-X"
		}
		b, _ := json.Marshal(M{"results": []M{{"title": title, "url": link}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(b)))}, nil
	})
	out, err := e.multiSearch(context.Background(), Request{Queries: []string{"news", "course"}, Exclude: "hidden author"})
	if err != nil || len(out.(M)["hits"].([]Hit)) != 0 {
		t.Fatal(out, err)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "abcd1234") {
		t.Fatal(string(raw))
	}
}
