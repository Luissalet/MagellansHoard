package main

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var localePattern = regexp.MustCompile("^(all|[a-z]{2}(-[A-Z]{2})?)$")
var sitePattern = regexp.MustCompile("^[a-z0-9][a-z0-9.-]*[.][a-z0-9-]+$")

type pathRank struct {
	Route string `json:"route"`
	Rank  int    `json:"rank"`
}
type route struct{ source, language, domain string }

func routes(r Request) ([]route, error) {
	if err := r.domainRules(); err != nil {
		return nil, err
	}
	if r.Page < 0 || r.Page > 10 || len(r.Languages) > 3 || len(r.Prefer) > 8 || len(r.Channels) > 6 {
		return nil, fmt.Errorf("up to 3 languages, 6 channels, 8 preferred domains and page 1–10")
	}
	for _, d := range r.Prefer {
		if len(d) > 200 || !sitePattern.MatchString(normalizedDomain(d)) {
			return nil, fmt.Errorf("use a preferred domain without paths")
		}
	}
	if r.MinWidth < 0 || r.MinHeight < 0 || r.MinWidth > 100000 || r.MinHeight > 100000 || len(r.ImageLicense) > 80 {
		return nil, fmt.Errorf("invalid image dimensions or license filter")
	}
	languages := r.Languages
	if len(languages) == 0 {
		languages = []string{"es-ES"}
	}
	for _, v := range languages {
		if !localePattern.MatchString(v) {
			return nil, fmt.Errorf("use a language such as es-ES, en or all")
		}
	}
	channels := r.Channels
	if len(channels) == 0 {
		channels = []string{r.Source}
		if r.Source == "" {
			channels[0] = "web"
		}
	}
	var out []route
	seen := map[route]bool{}
	for _, c := range channels {
		switch c {
		case "web", "code", "news", "papers", "images", "videos":
		default:
			return nil, fmt.Errorf("unknown search channel")
		}
		values := languages
		if c == "videos" {
			values = languages[:1]
		} else if c != "web" {
			values = []string{""}
		}
		domains := []string{""}
		if c == "web" && len(r.IncludeDomains) > 0 {
			domains = r.IncludeDomains
		}
		for _, l := range values {
			for _, d := range domains {
				k := route{c, l, sourceDomain(d)}
				if !seen[k] {
					out = append(out, k)
					seen[k] = true
				}
			}
		}
	}
	n := 0
	for _, k := range out {
		if k.source == "web" {
			n++
		}
	}
	if n > 6 {
		return nil, fmt.Errorf("at most six web domain and language combinations")
	}
	return out, nil
}
func preferred(host string, domains []string) bool {
	for _, d := range domains {
		d = normalizedDomain(d)
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}
func (e *Engine) search(ctx context.Context, r Request) (Results, error) {
	list, err := routes(r)
	if err != nil {
		return Results{}, err
	}
	if r.Limit < 1 {
		r.Limit = 10
	}
	rows := make([]Results, len(list))
	failures := make([]error, len(list))
	var wg sync.WaitGroup
	for i, k := range list {
		wg.Go(func() {
			sub := r
			sub.Source = k.source
			if k.domain != "" && domainMatches(k.domain, r.ExcludeDomains) {
				rows[i] = Results{Hits: []Hit{}, Engines: []string{}, Errors: map[string]string{}, At: time.Now().Unix()}
				return
			}
			if k.domain != "" {
				sub.Domain = k.domain
			}
			sub.language = k.language
			sub.Limit = 50
			v, err := e.singleSearch(ctx, sub)
			rows[i], failures[i] = r.filterSources(v), err
		})
	}
	wg.Wait()
	for _, err := range failures {
		if err != nil {
			return Results{}, err
		}
	}
	// A preference can recover an absent publisher. Never widen a domain
	// restriction or turn a suggested domain into a direct fetch.
	focused := map[int]string{}
	if r.Domain == "" && r.IncludeDomains == nil && len(r.Prefer) > 0 {
		var language string
		for _, k := range list {
			if k.source == "web" {
				language = k.language
				break
			}
		}
		if language != "" {
			checked := map[string]bool{}
			for _, domain := range r.Prefer {
				d := normalizedDomain(domain)
				if checked[d] || domainMatches(d, r.ExcludeDomains) {
					continue
				}
				checked[d] = true
				found := map[string]bool{}
				for _, v := range rows {
					for _, h := range v.Hits {
						if preferred(h.Host, []string{d}) {
							found[identity(h.URL)] = true
						}
					}
				}
				if len(found) >= max(1, r.PreferredReads) {
					continue
				}
				sub := r
				sub.Domain = d
				sub.Source = "web"
				sub.language = language
				sub.Limit = 8
				v, err := e.singleSearch(ctx, sub)
				if err != nil {
					if ctx.Err() != nil {
						return Results{}, ctx.Err()
					}
					v.Errors = map[string]string{"search": err.Error()}
				}
				focused[len(list)] = d
				list = append(list, route{"web", language, ""})
				rows = append(rows, r.filterSources(v))
				if len(focused) == 2 {
					break
				}
			}
		}
	}
	// Preserve the provider order on a single route. Cache unweighted route
	// results so preferences can change without altering a shared entry.
	if len(list) == 1 && len(r.Prefer) == 0 && list[0].domain == "" {
		v := rows[0]
		v.Hits = v.Hits[:min(len(v.Hits), min(50, r.Limit))]
		return v, nil
	}
	out := Results{Hits: []Hit{}, Engines: []string{}, Errors: map[string]string{}, Cached: true, At: time.Now().Unix()}
	engines := map[string]bool{}
	ids := map[string]int{}
	weights := map[string]float64{}
	canonical := videoAliases(rows)
	out.excluded = combinedExclusions(rows)
	for i, k := range list {
		v := rows[i]
		routeName := k.source
		if k.language != "" {
			routeName += "/" + k.language
		}
		if k.domain != "" {
			routeName += "/" + k.domain
		}
		if d := focused[i]; d != "" {
			routeName += "/" + d
		}
		out.Cached = out.Cached && v.Cached
		out.At = min(out.At, v.At)
		for key, val := range v.Errors {
			out.Errors[routeName+"/"+key] = val
		}
		for _, s := range v.Engines {
			engines[s] = true
		}
		credited := map[string]bool{}
		for _, h := range v.Hits {
			if out.excluded.rejects(h) {
				continue
			}
			h = canonical(h)
			id := identity(h.URL)
			pos, ok := ids[id]
			if !ok {
				pos = len(out.Hits)
				ids[id] = pos
				h.Preferred = preferred(h.Host, r.Prefer)
				out.Hits = append(out.Hits, h)
			}
			hit := &out.Hits[pos]
			mergeHit(hit, h)
			if credited[id] {
				continue
			}
			credited[id] = true
			hit.Routes = append(hit.Routes, pathRank{routeName, h.Rank})
			weights[id] += 1 / (12 + float64(h.Rank))
		}
	}
	for k := range engines {
		out.Engines = append(out.Engines, k)
	}
	sort.Strings(out.Engines)
	// Promote one strong match per preferred publisher. Keep space for
	// independent publishers, even when a site-specific route filled a page.
	best := map[string]string{}
	for _, h := range out.Hits {
		if h.Preferred {
			id := identity(h.URL)
			group := publisher(h.URL)
			if weights[id] > weights[best[group]] {
				best[group] = id
			}
		}
	}
	for _, id := range best {
		weights[id] += float64(len(list)) / 12
	}
	score := func(h Hit) float64 { return weights[identity(h.URL)] }
	sort.SliceStable(out.Hits, func(i, j int) bool { return score(out.Hits[i]) > score(out.Hits[j]) })
	out.Hits = out.Hits[:min(len(out.Hits), min(50, r.Limit))]
	for i := range out.Hits {
		out.Hits[i].Rank = i + 1
	}
	return out, nil
}

func mergeHit(old *Hit, h Hit) {
	if old.Copy == nil && h.Copy != nil {
		old.Copy = h.Copy
		old.Title = h.Title
		old.DOI = h.DOI
	}
	if h.Video != nil && (old.Video == nil || old.Video.Status == "indexed" && h.Video.Status != "indexed") {
		old.Video = h.Video
		old.Published = h.Published
		old.Title = h.Title
	}
	if old.News == nil && h.News != nil {
		old.News = h.News
	}
	if old.Media == nil && h.Media != nil {
		old.Media = h.Media
	}
	if len(h.Snippet) > len(old.Snippet) {
		old.Snippet = h.Snippet
	}
	if len(h.Authors) > len(old.Authors) {
		old.Authors = h.Authors
	}
	if old.DOI == "" {
		old.DOI = h.DOI
	}
	if old.Published == "" && old.Video == nil {
		old.Published = h.Published
	}
	if old.Language == "" {
		old.Language = h.Language
	}
	old.Stars = max(old.Stars, h.Stars)
	old.Archived = old.Archived || h.Archived
	old.Engine = mergeEngines(old.Engine + "+" + h.Engine)
}

// A provider can expose an author or snippet that another route lacks.
// Keep exclusions across aliases without exposing rejected URLs on the wire.
func exclusionKey(raw string) string {
	for _, provider := range []string{"YouTube", "Vimeo"} {
		if canonical, _ := indexedVideo(raw, provider); canonical != "" {
			return canonical
		}
	}
	return identity(raw)
}

type exclusions map[string]bool

func (x exclusions) rejects(h Hit) bool {
	return len(x) > 0 && x[exclusionKey(h.URL)]
}

func combinedExclusions(rows []Results) exclusions {
	all := exclusions{}
	for _, v := range rows {
		for key := range v.excluded {
			all[key] = true
		}
	}
	return all
}
