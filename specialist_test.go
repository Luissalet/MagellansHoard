package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestScientificRankingAndProvenance(t *testing.T) {
	input := "<feed><entry><id>http://arxiv.org/abs/2108.01234v3</id><title>Language models</title><published>2021-08-03T00:00:00Z</published><author><name>Test Author</name></author></entry></feed>"
	rows, err := readArxiv(strings.NewReader(input))
	if err != nil || len(rows) != 1 || rows[0].URL != "https://arxiv.org/abs/2108.01234" || rows[0].Authors[0] != "Test Author" {
		t.Fatal(rows, err)
	}
	results := newEngine(Config{}).specialist(context.Background(), Request{Query: "Language models Author 2021", Source: "papers"},
		lookup{"other", func(context.Context, Request) ([]Hit, error) {
			return []Hit{
				paperHit("Language models", "10.123/example", "", "2022", "crossref", "", nil),
				paperHit("Language models", "https://doi.org/10.48550/arXiv.2108.01234", "", "2021-08-03", "openalex", "", nil)}, nil
		}},
		lookup{"arxiv", func(context.Context, Request) ([]Hit, error) { return rows, nil }},
		lookup{"down", func(context.Context, Request) ([]Hit, error) { return nil, errors.New("temporary") }})
	if len(results.Hits) != 2 || results.Hits[0].URL != rows[0].URL || results.Hits[0].Rank != 1 || results.Errors["down"] != "temporary" || !strings.Contains(results.Hits[0].Engine, "openalex") {
		t.Fatal(results)
	}
}
func TestSpecialistExclusions(t *testing.T) {
	h := paperHit("Climate", "10.123/ABC", "", "2025", "crossref", "", []string{"First", "Second", "Third", "Fourth"})
	for _, q := range []string{"Fourth", "10.123/abc", "PYTHON"} {
		h.Language = "Python"
		if v := rank([]Hit{h}, Request{Exclude: q}, nil); len(v.Hits) != 0 {
			t.Fatal(q)
		}
	}
}

func TestMergeStructuredMetadata(t *testing.T) {
	web := Hit{Title: "Web", Engine: "web", Snippet: "An independent summary"}
	mergeHit(&web, Hit{Engine: "arxiv", Authors: []string{"Example"}, DOI: "10.123/ABC", Published: "2025"})
	if web.DOI == "" || len(web.Authors) != 1 || web.Snippet == "" || web.Published != "2025" {
		t.Fatal(web)
	}
	repo := Hit{Engine: "web"}
	mergeHit(&repo, Hit{Engine: "github", Language: "Go", Stars: 99, Archived: true})
	if repo.Language != "Go" || repo.Stars != 99 || !repo.Archived {
		t.Fatal(repo)
	}
}

func TestPublicationDate(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	if !withinPeriod("2025-12-31", 1, now) {
		t.Fatal("boundary")
	}
	for _, day := range []string{"2025-12-30", "2026", "2026-01", "2026-01-02", "unknown"} {
		if withinPeriod(day, 1, now) {
			t.Fatal(day)
		}
	}
}

type repoTransport func(*http.Request) (*http.Response, error)

func (f repoTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestRepositoryQueries(t *testing.T) {
	engine := newEngine(Config{})
	engine.client.Transport = repoTransport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if q.Get("page") != "2" {
			t.Error("wrong page")
		}
		name := "owner/other"
		if strings.Contains(q.Get("q"), " in:name") {
			name = "author/lib"
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"items":[{"full_name":"` + name + `","html_url":"https://github.com/` + name + `","language":"Go","archived":true,"stargazers_count":23}]}`))}, nil
	})
	r := engine.repositories(context.Background(), Request{Source: "code", Query: "author lib", Page: 2})
	if len(r.Hits) != 2 || r.Hits[0].Title != "author/lib" || r.Hits[0].Stars != 23 || !r.Hits[0].Archived {
		t.Fatal(r)
	}
	r = engine.repositories(context.Background(), Request{Source: "code", Query: "lib language:Go", Page: 2})
	if len(r.Hits) != 1 || r.Hits[0].Title != "owner/other" {
		t.Fatal(r)
	}
}
