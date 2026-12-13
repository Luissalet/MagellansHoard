package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	"net/url"
	"strings"
	"time"
)

// Keep the publisher's calendar day and raw signal. A local date is not a
// UTC timestamp, and an update or a feed timestamp is not a publication.
type dateSignal struct {
	Field  string `json:"field"`
	Source string `json:"source"`
	Value  string `json:"value"`
}
type publication struct {
	Published        string       `json:"published,omitempty"`
	Modified         string       `json:"modified,omitempty"`
	Conflict         bool         `json:"published_conflict,omitempty"`
	ModifiedConflict bool         `json:"modified_conflict,omitempty"`
	Partial          bool         `json:"partial,omitempty"`
	Signals          []dateSignal `json:"signals,omitempty"`
}

func publisherDay(s string) string {
	for _, layout := range []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04Z07:00", "2006-01-02T15:04:05-0700", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006/01/02"} {
		if t, err := time.Parse(layout, s); err == nil && t.Year() > 0 {
			return t.Format(time.DateOnly)
		}
	}
	return ""
}
func (p *publication) add(field, source, raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 60 {
		return
	}
	day := publisherDay(raw)
	if day == "" {
		return
	}
	signal := dateSignal{field, source, raw}
	for _, s := range p.Signals {
		if s == signal {
			return
		}
	}
	if len(p.Signals) >= 16 {
		p.Partial = true
		return
	}
	p.Signals = append(p.Signals, signal)
	value, conflict := &p.Published, &p.Conflict
	if field == "modified" {
		value, conflict = &p.Modified, &p.ModifiedConflict
	}
	if *value != "" && *value != day {
		*conflict = true
		*value = ""
	}
	if !*conflict {
		*value = day
	}
}

func ldString(v any) string { s, _ := v.(string); return s }
func ldArticle(v map[string]any) bool {
	types, ok := v["@type"].([]any)
	if !ok {
		types = []any{v["@type"]}
	}
	for _, item := range types {
		switch strings.TrimPrefix(strings.TrimPrefix(ldString(item), "https://schema.org/"), "http://schema.org/") {
		case "Article", "NewsArticle", "BlogPosting", "ReportageNewsArticle", "TechArticle", "ScholarlyArticle", "AnalysisNewsArticle", "OpinionNewsArticle", "WebPage":
			return true
		}
	}
	return false
}
func ldPage(v map[string]any, base *url.URL, title string) bool {
	matched := false
	for _, key := range []string{"url", "mainEntityOfPage", "@id"} {
		value, exists := v[key]
		if !exists {
			continue
		}
		if obj, ok := value.(map[string]any); ok {
			value = obj["@id"]
			if value == nil {
				value = obj["url"]
			}
		}
		raw := strings.TrimSpace(ldString(value))
		if raw == "" {
			return false
		}
		u, err := base.Parse(raw)
		// Some publishers still declare an HTTP identifier on HTTPS. Only
		// reconcile that scheme when the title also confirms the identity.
		if err == nil && u.Scheme == "http" && base.Scheme == "https" && len(words(title)) >= 4 && headline(title) == headline(ldString(v["headline"])) {
			u.Scheme = "https"
		}
		if err != nil || identity(u.String()) != identity(base.String()) {
			return false
		}
		matched = true
	}
	if matched {
		return true
	}
	name := headline(ldString(v["headline"]))
	if name == "" {
		name = headline(ldString(v["name"]))
	}
	return len(words(name)) >= 4 && headline(title) == name
}
func (p *publication) linked(data any, base *url.URL, title string, depth int) {
	if depth > 4 {
		p.Partial = true
		return
	}
	switch v := data.(type) {
	case []any:
		for i, obj := range v {
			if i >= 160 {
				p.Partial = true
				break
			}
			p.linked(obj, base, title, depth+1)
		}
	case map[string]any:
		if graph, ok := v["@graph"]; ok {
			p.linked(graph, base, title, depth+1)
		}
		if !ldArticle(v) || !ldPage(v, base, title) {
			return
		}
		p.add("published", "jsonld.datePublished", ldString(v["datePublished"]))
		p.add("modified", "jsonld.dateModified", ldString(v["dateModified"]))
	}
}
func publicationOf(src, final, title string) *publication {
	base, ok := valid(final)
	if !ok || !strings.Contains(src, "<") {
		return nil
	}
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return nil
	}
	p := &publication{}
	bytes := 0
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "meta":
			if n.Parent == nil || n.Parent.Data != "head" {
				continue
			}
			key := guideAttr(n, "property")
			if key == "" {
				key = guideAttr(n, "name")
			}
			if key == "" {
				key = guideAttr(n, "itemprop")
			}
			key = strings.ToLower(strings.TrimSpace(key))
			switch key {
			case "article:published_time", "datepublished", "citation_publication_date", "pubdate", "parsely-pub-date", "dcterms.issued":
				p.add("published", "meta."+key, guideAttr(n, "content"))
			case "article:modified_time", "datemodified", "dcterms.modified":
				p.add("modified", "meta."+key, guideAttr(n, "content"))
			}
		case "script":
			if !strings.EqualFold(strings.TrimSpace(strings.Split(guideAttr(n, "type"), ";")[0]), "application/ld+json") || n.FirstChild == nil {
				continue
			}
			raw := n.FirstChild.Data
			bytes += len(raw)
			if bytes > 512*1024 {
				p.Partial = true
				continue
			}
			var data any
			if json.Unmarshal([]byte(raw), &data) == nil {
				p.linked(data, base, title, 0)
			}
		}
	}
	if len(p.Signals) == 0 && !p.Partial {
		return nil
	}
	return p
}

func (r Request) dateLimits() error {
	for _, s := range []string{r.PublishedFrom, r.PublishedThrough} {
		if s != "" && publisherDay(s) != s {
			return fmt.Errorf("use YYYY-MM-DD for publication limits")
		}
	}
	if r.PublishedThrough != "" && r.PublishedFrom > r.PublishedThrough {
		return fmt.Errorf("publication interval is reversed")
	}
	return nil
}
func (r Request) boundedDates() bool { return r.PublishedFrom != "" || r.PublishedThrough != "" }
func (r Request) checkDate(p *Page) {
	if !r.boundedDates() {
		return
	}
	d := p.Publication
	switch {
	case p.State != "readable":
	case d == nil || d.Published == "" || d.Partial || d.Conflict:
		p.State = "date_unconfirmed"
	case d.Published < r.PublishedFrom || r.PublishedThrough != "" && d.Published > r.PublishedThrough:
		p.State = "outside_dates"
	default:
		return
	}
	// No passage, snapshot or attachment from excluded documents in the answer.
	*p = Page{URL: p.URL, Final: p.Final, State: p.State, Title: p.Title, At: p.At, Publication: d, Status: p.Status, Tier: p.Tier, Error: p.Error, Warning: p.Warning}
}
func (r Request) dateSummary(result M, pages []Page, hits []Hit) {
	if !r.boundedDates() {
		return
	}
	counts := map[string]int{}
	for i, p := range pages {
		counts[p.State]++
		if p.State != "readable" {
			hits[i].Snippet = ""
		}
	}
	result["publication_window"] = M{"from": r.PublishedFrom, "through": r.PublishedThrough, "states": counts, "basis": "Inclusive publication dates as declared on each page. Only readable pages matched. No inference from index or modification time."}
}
