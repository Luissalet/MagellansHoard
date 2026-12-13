package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Keep partial results when one public index fails.
type lookup struct {
	name string
	read func(context.Context, Request) ([]Hit, error)
}

func (e *Engine) specialist(ctx context.Context, r Request, providers ...lookup) Results {
	batches := make([][]Hit, len(providers))
	failures := make([]error, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		wg.Go(func() {
			c, cancel := context.WithTimeout(ctx, 11*time.Second)
			defer cancel()
			batches[i], failures[i] = p.read(c, r)
		})
	}
	wg.Wait()
	errors := map[string]string{}
	items := []Hit{}
	for i, err := range failures {
		if err != nil {
			errors[providers[i].name] = clip(err.Error(), 120)
		}
	}
	for j := 0; ; j++ {
		found := false
		for _, b := range batches {
			if j >= len(b) {
				continue
			}
			found = true
			h := b[j]
			if (r.Source == "papers" || r.Source == "videos") && r.Days > 0 && !withinPeriod(h.Published, r.Days, time.Now()) {
				continue
			}
			items = append(items, h)
		}
		if !found {
			break
		}
	}
	if r.Source == "papers" && r.PreferPDF {
		preferPapers(items)
	}
	result := rank(items, r, errors)
	if r.Source == "papers" || r.Source == "videos" {
		query := words(r.Query)
		sort.SliceStable(result.Hits, func(i, j int) bool { return relevance(query, result.Hits[i]) > relevance(query, result.Hits[j]) })
		for i := range result.Hits {
			result.Hits[i].Rank = i + 1
		}
	}
	return result
}

func withinPeriod(day string, days int, now time.Time) bool {
	if len(day) < 10 {
		return false
	}
	d, err := time.Parse(time.DateOnly, day[:10])
	return err == nil && !d.After(now) && day[:10] >= now.UTC().AddDate(0, 0, -days).Format(time.DateOnly)
}

var tokenPattern = regexp.MustCompile("[\\p{L}\\p{N}]+")
var yearToken = regexp.MustCompile("^(19|20)[0-9]{2}$")

func words(q string) []string { return tokenPattern.FindAllString(strings.ToLower(q), -1) }
func relevance(terms []string, h Hit) int {
	title := " " + strings.Join(words(h.Title), " ") + " "
	authors := " " + strings.Join(words(strings.Join(h.Authors, " ")), " ") + " "
	score := 0
	for _, term := range terms {
		if yearToken.MatchString(term) && strings.HasPrefix(h.Published, term) {
			score += 12
		}
		if strings.Contains(title, " "+term+" ") {
			score += 4
		} else if strings.Contains(authors, " "+term+" ") {
			score += 6
		}
	}
	if strings.TrimSpace(title) != "" && strings.Contains(" "+strings.Join(terms, " ")+" ", title) {
		score += 8
	}
	return score
}

func paperHit(title, doi, landing, day, engine, journal string, authors []string) Hit {
	doi = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(doi, "https://doi.org/")))
	if doi != "" {
		landing = "https://doi.org/" + doi
	}
	if strings.HasPrefix(doi, "10.48550/arxiv.") {
		landing = "https://arxiv.org/abs/" + strings.TrimPrefix(doi, "10.48550/arxiv.")
	}
	if len(authors) > 12 {
		authors = authors[:12]
	}
	for i := range authors {
		authors[i] = clip(clean(authors[i]), 96)
	}
	pieces := []string{}
	if len(authors) > 0 {
		pieces = append(pieces, strings.Join(authors[:min(3, len(authors))], ", "))
	}
	if journal != "" {
		pieces = append(pieces, journal)
	}
	if doi != "" {
		pieces = append(pieces, "DOI "+doi)
	}
	return Hit{URL: landing, DOI: doi, Title: title, Published: day, Engine: engine, Authors: authors, Snippet: strings.Join(pieces, " · ")}
}

func (e *Engine) openAlex(ctx context.Context, r Request) ([]Hit, error) {
	var data struct {
		Results []struct {
			Title, DOI  string
			Best        openLocation `json:"best_oa_location"`
			Date        string       `json:"publication_date"`
			Authorships []struct {
				Author struct {
					Name string `json:"display_name"`
				}
			}
			Location struct {
				URL    string `json:"landing_page_url"`
				Source struct {
					Name string `json:"display_name"`
				}
			} `json:"primary_location"`
		}
	}
	params := url.Values{"search": {r.Query}, "select": {"title,doi,publication_date,primary_location,authorships,best_oa_location"}, "per_page": {"20"}, "page": {fmt.Sprint(max(1, r.Page))}}
	if r.Days > 0 {
		params.Set("filter", "from_publication_date:"+time.Now().UTC().AddDate(0, 0, -r.Days).Format(time.DateOnly))
	}
	if err := e.json(ctx, "https://api.openalex.org/works?"+params.Encode(), "", "", &data); err != nil {
		return nil, err
	}
	hits := []Hit{}
	for _, x := range data.Results {
		authors := []string{}
		for _, a := range x.Authorships {
			if a.Author.Name != "" {
				authors = append(authors, a.Author.Name)
			}
		}
		hit := paperHit(x.Title, x.DOI, x.Location.URL, x.Date, "openalex", x.Location.Source.Name, authors)
		if r.PreferPDF {
			hit.preferCopy(x.Best)
		}
		hits = append(hits, hit)
	}
	return hits, nil
}

// Serialize arXiv requests with at least three seconds between starts.
var arxivLane = make(chan struct{}, 1)
var nextArxiv time.Time
var versionSuffix = regexp.MustCompile("v[0-9]+$")

func arxivTerms(query string) string {
	args := []string{}
	for _, t := range words(query) {
		if len(t) < 3 || yearToken.MatchString(t) || strings.Contains(" the for with and from you are all por con para los las del una ", " "+t+" ") {
			continue
		}
		args = append(args, "all:"+t)
		if len(args) >= 8 {
			break
		}
	}
	return strings.Join(args, " AND ")
}
func (e *Engine) arxiv(ctx context.Context, r Request) ([]Hit, error) {
	terms := arxivTerms(r.Query)
	if terms == "" {
		return nil, nil
	}
	select {
	case arxivLane <- struct{}{}:
		defer func() { <-arxivLane }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if wait := time.Until(nextArxiv); wait > 0 {
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	nextArxiv = time.Now().Add(3 * time.Second)
	params := url.Values{"search_query": {terms}, "max_results": {"20"}, "start": {fmt.Sprint(max(0, r.Page-1) * 20)}, "sortBy": {"relevance"}}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://export.arxiv.org/api/query?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Magellan/1.20 (academic search)")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return readArxiv(io.LimitReader(resp.Body, 4<<20))
}

func readArxiv(in io.Reader) ([]Hit, error) {
	var feed struct {
		Entries []struct {
			ID        string   `xml:"id"`
			Title     string   `xml:"title"`
			Authors   []string `xml:"author>name"`
			Published string   `xml:"published"`
			Summary   string   `xml:"summary"`
		} `xml:"entry"`
	}
	if err := xml.NewDecoder(in).Decode(&feed); err != nil {
		return nil, err
	}
	out := []Hit{}
	for _, x := range feed.Entries {
		u, err := url.Parse(x.ID)
		if err != nil || u.Host != "arxiv.org" || !strings.HasPrefix(u.Path, "/abs/") {
			continue
		}
		id := versionSuffix.ReplaceAllString(strings.TrimPrefix(u.Path, "/abs/"), "")
		h := paperHit(x.Title, "10.48550/arxiv."+id, "", x.Published, "arxiv", "", x.Authors)
		h.Snippet += " · " + clip(clean(x.Summary), 480)
		out = append(out, h)
	}
	return out, nil
}
func (e *Engine) repositories(ctx context.Context, r Request) Results {
	providers := []lookup{}
	if fields := strings.Fields(r.Query); len(fields) > 1 && len(fields) <= 6 && !strings.ContainsAny(r.Query, ":\"/") {
		providers = append(providers, lookup{"github-name", func(c context.Context, q Request) ([]Hit, error) {
			q.Query += " in:name"
			return e.github(c, q)
		}})
	}
	return e.specialist(ctx, r, append(providers, lookup{"github", e.github})...)
}
