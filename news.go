package main

import (
	"context"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// A feed entry describes what the index saw. Matching the publisher and
// headline gives a reading candidate, not an independently confirmed date.
type newsOrigin struct {
	FeedURL       string `json:"feed_url"`
	FeedTitle     string `json:"feed_title"`
	FeedPublished string `json:"feed_published,omitempty"`
	PublisherHost string `json:"publisher_host"`
	Match         string `json:"match"`
}

var publisherSuffix = regexp.MustCompile(`\[(https?://[^\s\[\]]+)\]\s*$`)
var clipping = regexp.MustCompile(`(?:\.{3}|…)(?:\s*[-|].*)?$`)

func fromNewsIndex(raw string) bool {
	u, ok := valid(raw)
	return ok && u.Scheme == "https" && u.Host == "news.google.com"
}
func newsDetails(h Hit) (newsOrigin, string, bool) {
	if !fromNewsIndex(h.URL) {
		return newsOrigin{}, "", false
	}
	m := publisherSuffix.FindStringSubmatch(h.Snippet)
	if len(m) == 0 {
		return newsOrigin{}, "", false
	}
	u, ok := valid(m[1])
	if !ok || u.Port() != "" || fromNewsIndex(m[1]) {
		return newsOrigin{}, "", false
	}
	host := normalizedDomain(u.Hostname())
	if !sitePattern.MatchString(host) || len(host) > 200 {
		return newsOrigin{}, "", false
	}
	publisher := strings.TrimSpace(h.Snippet[:len(h.Snippet)-len(m[0])])
	title := h.Title
	if i := strings.LastIndex(title, " - "); i > 0 && headline(title[i+3:]) == headline(publisher) {
		title = title[:i]
	}
	title = clean(title)
	if len(words(title)) < 4 || len(title) < 22 {
		return newsOrigin{}, "", false
	}
	return newsOrigin{h.URL, clip(h.Title, 300), h.Published, host, "unresolved"}, title, true
}

func headline(s string) string { return strings.Join(words(searchText(s)), " ") }
func slugLine(s string) string {
	return strings.ReplaceAll(headline(s), "ñ", "n")
}

func onPublisher(raw, host string) bool {
	u, ok := valid(raw)
	return ok && u.Scheme == "https" && u.Port() == "" && normalizedDomain(u.Hostname()) == host && len(strings.Trim(u.Path, "/")) > 3
}
func storyMatch(title string, origin newsOrigin, h Hit) string {
	host := origin.PublisherHost
	if !onPublisher(h.URL, host) {
		return ""
	}
	want := headline(title)
	got := headline(h.Title)
	if want == got {
		return "headline"
	}
	for _, sep := range []string{" - ", " | ", " – ", " — "} {
		if i := strings.LastIndex(h.Title, sep); i > 0 && headline(h.Title[:i]) == want && headline(h.Title[i+len(sep):]) != "" && headline(origin.FeedTitle) == got {
			return "headline"
		}
	}
	// Search titles may be cut short. Only accept a prefix when the full
	// normalized headline is also present in the publisher's article path.
	if m := clipping.FindStringIndex(h.Title); m != nil {
		prefix := headline(h.Title[:m[0]])
		u, _ := url.Parse(h.URL)
		if len(words(prefix)) >= 6 && strings.HasPrefix(want, prefix+" ") &&
			strings.Contains(" "+slugLine(u.Path)+" ", " "+slugLine(want)+" ") {
			return "headline_path"
		}
	}
	return ""
}

func resolveStory(origin newsOrigin, title string, rows []Hit) (Hit, bool) {
	var match Hit
	for _, h := range rows {
		method := storyMatch(title, origin, h)
		if method == "" {
			continue
		}
		if match.URL != "" && identity(match.URL) != identity(h.URL) {
			return Hit{}, false
		}
		origin.Match = method
		h.News = &origin
		match = h
	}
	return match, match.URL != ""
}

// For an abbreviated headline a matching prefix alone is insufficient.
// Check a single unambiguous publisher candidate using the public reader.
func (e *Engine) readHeadline(ctx context.Context, origin newsOrigin, title string, rows []Hit) (Hit, bool) {
	var candidate Hit
	for _, h := range rows {
		if !onPublisher(h.URL, origin.PublisherHost) {
			continue
		}
		if storyMatch(title, origin, h) != "" {
			return Hit{}, false
		}
		cut := clipping.FindStringIndex(h.Title)
		if cut == nil {
			continue
		}
		prefix := headline(h.Title[:cut[0]])
		if len(words(prefix)) < 6 || !strings.HasPrefix(headline(title), prefix+" ") {
			continue
		}
		if candidate.URL != "" && identity(candidate.URL) != identity(h.URL) {
			return Hit{}, false
		}
		candidate = h
	}
	if candidate.URL == "" || ctx.Err() != nil {
		return Hit{}, false
	}
	c, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	p, err := e.read(c, Request{URL: candidate.URL, Tier: "http"})
	if err != nil || p.State != "readable" || !onPublisher(p.Final, origin.PublisherHost) {
		return Hit{}, false
	}
	candidate.Title = p.Title
	if storyMatch(title, origin, candidate) != "headline" {
		return Hit{}, false
	}
	origin.Match = "page_headline"
	candidate.News = &origin
	return candidate, true
}

func (e *Engine) newsResults(ctx context.Context, r Request, items []Hit, errors map[string]string) Results {
	// Keep lookups separate from public page reads. Never open intermediary
	// redirects or treat the publisher string as a URL to fetch.
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	direct := []Hit{}
	for _, h := range items {
		if !fromNewsIndex(h.URL) {
			direct = append(direct, h)
		}
	}
	var wg sync.WaitGroup
	count := 0
	for i, h := range items {
		info, title, ok := newsDetails(h)
		if !ok {
			continue
		}
		items[i].News = &info
		if r.Domain != "" && !preferred(info.PublisherHost, []string{r.Domain}) {
			continue
		}
		if hit, ok := resolveStory(info, title, direct); ok {
			items[i] = hit
			continue
		}
		if count >= 8 {
			continue
		}
		count++
		wg.Go(func() {
			select {
			case e.newsSlots <- struct{}{}:
				defer func() { <-e.newsSlots }()
			case <-ctx.Done():
				return
			}
			q := strings.Join(words(title), " ") + " site:" + info.PublisherHost
			lang := r.language
			if lang == "" {
				lang = "es-ES"
			}
			rows, issues := e.meta(ctx, Request{language: lang}, q)
			hit, found := resolveStory(info, title, rows)
			if !found && len(rows) > 0 {
				hit, found = e.readHeadline(ctx, info, title, rows)
			}
			if len(rows) == 0 && len(issues) > 0 {
				info.Match = "lookup_failed"
			}
			if found {
				hit.Published = ""
				hit.Title = title
				hit.Engine = h.Engine
				items[i] = hit
			}
		})
	}
	wg.Wait()
	result := rank(items, r, errors)
	sort.SliceStable(result.Hits, func(i, j int) bool {
		return !fromNewsIndex(result.Hits[i].URL) && fromNewsIndex(result.Hits[j].URL)
	})
	for i := range result.Hits {
		result.Hits[i].Rank = i + 1
	}
	return result
}

func newsHit(r Request, h Hit) bool {
	if len(r.Channels) == 0 {
		return r.Source == "news"
	}
	if len(r.Channels) == 1 {
		return r.Channels[0] == "news"
	}
	for _, path := range h.Routes {
		if path.Route == "news" {
			return true
		}
	}
	return h.News != nil
}
