package main

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// A product URL shape is a lead only. Provider operators are hints, so
// classify the returned URL independently and keep the original query.
func productQueries(qs []string, r Request) ([]string, error) {
	country := strings.ToLower(strings.TrimSpace(r.Country))
	if len(qs) != 1 || len(qs[0]) > 500 || country != "" && !isoLanguage.MatchString(country) ||
		r.Source != "" && r.Source != "web" || len(r.Channels) > 0 && !slices.Equal(r.Channels, []string{"web"}) {
		return nil, fmt.Errorf("product_paths requires one short web query and optional two-letter country suffix")
	}
	q := qs[0]
	variants := []string{q, q + " inurl:products", q + " inurl:producto"}
	if country != "" && len(r.IncludeDomains) == 0 && r.Domain == "" {
		return append(variants, q+" site:*."+country+"/products/", q+" site:*."+country+"/producto/"), nil
	}
	return append(variants, q+" inurl:product", q+" inurl:dp"), nil
}

var referencePath = regexp.MustCompile(`(?i)\b(?:manuals?(?:lib)?|manuales|user guide|support|soporte|downloads?|descargas|reviews?|instructions?|instrucciones|documentation|troubleshooting)\b`)

func productRank(hits []Hit, query string, limit int) ([]Hit, map[string]string) {
	type lead struct {
		hit        Hit
		path, host string
		score      int
		reference  bool
	}
	wanted := map[string]bool{}
	for _, w := range tokenize([]rune(query)) {
		if !filler(w.key) {
			wanted[w.key] = true
		}
	}
	all := []lead{}
	for _, h := range hits {
		u, err := url.Parse(h.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			continue
		}
		path := ""
		parts := strings.Split(strings.Trim(strings.ToLower(u.EscapedPath()), "/"), "/")
		for i, s := range parts {
			if i+1 < len(parts) && parts[i+1] != "" && slices.Contains([]string{"products", "producto", "product", "produit", "produkt", "produto", "dp"}, s) {
				path = "/" + s + "/"
				break
			}
		}
		known := map[string]bool{}
		for _, w := range tokenize([]rune(h.Title + " " + u.Path)) {
			if wanted[w.key] {
				known[w.key] = true
			}
		}
		reference := referencePath.MatchString(h.Title+" "+u.Hostname()+" "+u.Path) && !referencePath.MatchString(query)
		all = append(all, lead{h, path, normalizedDomain(u.Hostname()), len(known), reference})
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.reference != b.reference {
			return b.reference
		}
		if (a.score == 0) != (b.score == 0) {
			return a.score > 0
		}
		if (a.path == "") != (b.path == "") {
			return a.path != ""
		}
		if a.hit.Preferred != b.hit.Preferred {
			return a.hit.Preferred
		}
		return a.score > b.score
	})
	// Sample one relevant listing per host first. Preserve the
	// provider's relative order for equal candidates on the same host.
	result := []Hit{}
	paths := map[string]string{}
	seen := map[string]bool{}
	var deferred []lead
	add := func(v lead) {
		if len(result) >= limit {
			return
		}
		v.hit.Rank = len(result) + 1
		result = append(result, v.hit)
		if v.path != "" {
			paths[v.hit.URL] = v.path
		}
	}
	for _, v := range all {
		if v.reference || v.score == 0 || seen[v.host] {
			deferred = append(deferred, v)
			continue
		}
		seen[v.host] = true
		add(v)
	}
	for _, v := range deferred {
		add(v)
	}
	return result, paths
}
