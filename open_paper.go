package main

import (
	"fmt"
	"regexp"
	"strings"
)

type openLocation struct {
	Open    bool   `json:"is_oa"`
	PDF     string `json:"pdf_url"`
	Version string `json:"version"`
	License string `json:"license"`
}
type paperCopy struct {
	Index   string `json:"index"`
	Version string `json:"version,omitempty"`
	License string `json:"license,omitempty"`
}

var archiveID = regexp.MustCompile("^[0-9]{4}[.][0-9]{4,5}$")

func (h *Hit) preferCopy(loc openLocation) {
	if !loc.Open {
		return
	}
	u, ok := valid(loc.PDF)
	if !ok || u.Scheme != "https" || u.Fragment != "" || u.Hostname() == "doi.org" {
		return
	}
	for name := range u.Query() {
		switch strings.ToLower(name) {
		case "version", "download", "filename", "id", "article", "format":
		default:
			return
		}
	}
	h.URL = loc.PDF
	h.Copy = &paperCopy{Index: h.Engine, Version: clip(clean(loc.Version), 60), License: clip(clean(loc.License), 80)}
}

func preferPapers(items []Hit) {
	// Other indexes may list the same DOI. Use one document URL before
	// deduplication so an abstract and its copy do not consume two slots.
	copies := map[string]Hit{}
	for i, h := range items {
		if strings.HasPrefix(h.DOI, "10.48550/arxiv.") {
			id := strings.TrimPrefix(h.DOI, "10.48550/arxiv.")
			if archiveID.MatchString(id) {
				h.preferCopy(openLocation{Open: true, PDF: "https://arxiv.org/pdf/" + id})
				items[i] = h
			}
		}
		if h.Copy != nil && doiName.MatchString(h.DOI) {
			copies[h.DOI] = h
		}
	}
	for i, h := range items {
		if copy, ok := copies[h.DOI]; ok {
			items[i].URL = copy.URL
			items[i].Copy = copy.Copy
			items[i].Title = copy.Title
		}
	}
}

func titleKey(s string) string {
	var keys []string
	for _, w := range tokenize([]rune(s)) {
		keys = append(keys, w.key)
	}
	return strings.Join(keys, " ")
}

func checkPaper(p *Page, title string) {
	if title == "" || p.State != "readable" {
		return
	}
	// A repository may prepend a short manuscript cover before page one.
	if p.Reader == "kafka/doc_extract" && len(p.Units) > 0 && p.Units[0].Number == 1 && p.FileSHA != "" {
		text := []rune(p.Text)
		start, end := p.Units[0].Start, min(p.Units[0].End, 2400, len(text))
		page := 1
		if start == 0 && end > 0 && end <= 600 && len(p.Units) > 1 && p.Units[1].Number == 2 && strings.Contains(titleKey(string(text[:end])), "archived copy") {
			start = p.Units[1].Start
			end = min(p.Units[1].End, start+2400, len(text))
			page = 2
		}
		key := titleKey(title)
		if start >= 0 && end > start && len(text)-start >= 300 && len(key) >= 14 && len(strings.Fields(key)) >= 3 {
			opening := titleKey(string(text[start:end]))
			opening, _, _ = strings.Cut(" "+opening+" ", " references ")
			if pos := strings.Index(opening, " "+key+" "); pos >= 0 && pos <= 1000 {
				p.TitlePage = page
				p.PaperTitle = title
				p.Title = title
				return
			}
		}
	}
	*p = Page{URL: p.URL, Final: p.Final, At: p.At, State: "paper_unconfirmed", Tier: p.Tier, Status: p.Status, Warning: "Insufficient document text or no opening title match"}
}

func (r Request) paperOptions() error {
	if r.PaperTitle != "" && (len(r.PaperTitle) > 1500 || clean(r.PaperTitle) == "") {
		return fmt.Errorf("invalid paper_title")
	}
	return nil
}
