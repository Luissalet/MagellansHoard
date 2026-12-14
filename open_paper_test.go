package main

import (
	"strings"
	"testing"
)

func TestPreferPapers(t *testing.T) {
	pdf := "https://papers.example/open.pdf?version=1"
	paper := paperHit("Open Research Papers", "10.1234/xyz", "", "", "openalex", "", nil)
	for _, loc := range []openLocation{{PDF: pdf}, {Open: true, PDF: "http://paper.example/x"}, {Open: true, PDF: pdf + "&signature=private"}, {Open: true, PDF: "https://bad@paper.example/a"}} {
		h := paper
		h.preferCopy(loc)
		if h.Copy != nil || h.URL != paper.URL {
			t.Fatal(h)
		}
	}
	available := paper
	available.preferCopy(openLocation{Open: true, PDF: pdf, Version: "publishedVersion", License: "cc-by"})
	items := []Hit{paper, available, paperHit("Attention Is All You Need", "10.48550/arXiv.1706.03762", "", "", "openalex", "", nil)}
	preferPapers(items)
	hits := rank(items, Request{}, nil).Hits
	if len(hits) != 2 || hits[0].URL != pdf || hits[0].Copy.License != "cc-by" || hits[1].URL != "https://arxiv.org/pdf/1706.03762" {
		t.Fatal(hits)
	}
	r := Request{ExcludeDomains: []string{"papers.example"}}
	if len(r.filterSources(Results{Hits: hits}).Hits) != 1 {
		t.Fatal("excluded publisher")
	}
}

func TestPaperOpening(t *testing.T) {
	const name = "Open Research Papers on Ecology"
	body := "Open research PAPERS\non ecology\n" + strings.Repeat("Long paper text with several lines. ", 20)
	for _, tc := range []struct {
		front, second string
		want          int
	}{
		{body, "", 1}, {"This is an archived copy of an accepted manuscript.", body, 2},
		{"Abstract\n" + body, "", 0}, {"Abstract: " + body, "", 0}, {"1. Introduction\n" + body, "", 0},
		{"A study on " + body, "", 0}, {"References\n" + body, "", 0}, {"", body, 0}, {"Something different entirely.", body, 0},
		{"Open Research Papers on Ecology\nTest linking.", "", 0},
		{strings.Repeat("source ", 180) + body, "", 0},
	} {
		text := tc.front + "\n\n" + tc.second
		p := Page{State: "readable", Reader: "kafka/doc_extract", URL: "https://example.org/doc", FileSHA: digest("doc"), Text: text, Units: []Unit{{1, 0, len(tc.front)}, {2, len(tc.front) + 2, len(text)}}}
		checkPaper(&p, name)
		if tc.want == 0 {
			if p.State == "readable" || p.Text != "" || p.FileSHA != "" || p.PaperTitle != "" {
				t.Fatal(p)
			}
		} else if p.PaperTitle != name || p.TitlePage != tc.want || p.State != "readable" {
			t.Fatal(p)
		}
	}
	e := newEngine(Config{})
	if _, err := e.research(t.Context(), Request{Query: "Ecology", PaperTitle: name}); err == nil {
		t.Fatal("title without a URL")
	}
	if _, err := e.research(t.Context(), Request{URLs: []string{"https://example.org"}, PreferPDF: true}); err == nil {
		t.Fatal("open discovery mixed with direct URLs")
	}
}

func TestAbstractIsNotATitle(t *testing.T) {
	opening := "Attention Is All You Need\nAuthors\nAbstract\nThe dominant sequence transduction models\ncontinue here."
	if !openingTitle(opening, titleKey("Attention Is All You Need")) || openingTitle(opening, titleKey("The dominant sequence transduction models")) || openingTitle(opening, titleKey("Attention Is All")) {
		t.Fatal(opening)
	}
}

func TestTitleStartingWithSectionWord(t *testing.T) {
	for _, name := range []string{"Introduction to\nQuantum Computing", "Abstract Interpretation of Loops"} {
		if !openingTitle(name+"\nAuthors\nAbstract", titleKey(name)) || openingTitle("Abstract\n"+name, titleKey(name)) || openingTitle("1 Introduction\n"+name, titleKey(name)) {
			t.Fatal(name)
		}
	}
}
