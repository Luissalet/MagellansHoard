package main

import (
	"sort"
	"strings"
)

// Ranks refer to hits in the returned batch, never to positions in the input.
type linkOrigin struct {
	Parent int    `json:"parent_rank"`
	Query  int    `json:"query_index"`
	Label  string `json:"anchor"`
}

type scoredLink struct {
	hit   Hit
	score int
}

func linkTerms(s string) map[string]bool {
	terms := map[string]bool{}
	for _, w := range tokenize([]rune(s)) {
		if !filler(w.key) {
			terms[w.key] = true
		}
	}
	return terms
}

// Only follow ordinary HTTPS paths on the very same origin. Link labels
// drive ranking, never passage evidence. Alternate between questions.
func (r Request) linkedSources(pages []Page, links [][]Hit, queries []string) []Hit {
	groups := make([][]scoredLink, len(queries))
	keys := make([]map[string]bool, len(queries))
	for i, q := range queries {
		keys[i] = linkTerms(q)
	}
	seen := map[string]bool{}
	for _, p := range pages {
		seen[identity(p.URL)] = true
		seen[identity(p.Final)] = true
	}
	for i, page := range pages {
		root, ok := valid(page.Final)
		if !ok || page.State != "readable" || root.Scheme != "https" {
			continue
		}
		for _, link := range links[i] {
			u, ok := valid(link.URL)
			if !ok || u.Scheme != "https" || !strings.EqualFold(root.Host, u.Host) || u.RawQuery != "" || u.ForceQuery || !r.allowsSource(link.URL) {
				continue
			}
			url := identity(link.URL)
			if url == "" || seen[url] {
				continue
			}
			label, path := linkTerms(link.Title), linkTerms(u.Path)
			for q, wanted := range keys {
				score := 0
				for term := range label {
					if wanted[term] {
						score += 3
					}
				}
				for term := range path {
					if wanted[term] {
						score++
					}
				}
				if score == 0 {
					continue
				}
				h := Hit{URL: url, Host: u.Hostname(), Engine: "linked", Title: link.Title, Via: &linkOrigin{Parent: i + 1, Query: q + 1, Label: link.Title}}
				groups[q] = append(groups[q], scoredLink{h, score})
			}
		}
	}
	for _, group := range groups {
		sort.SliceStable(group, func(i, j int) bool { return group[i].score > group[j].score })
	}
	var result []Hit
	for len(result) < r.FollowLinks {
		before := len(result)
		for i, group := range groups {
			for j, option := range group {
				groups[i] = group[j+1:]
				if seen[option.hit.URL] {
					continue
				}
				seen[option.hit.URL] = true
				option.hit.Rank = len(pages) + len(result) + 1
				result = append(result, option.hit)
				break
			}
			if len(result) == r.FollowLinks {
				break
			}
		}
		if before == len(result) {
			break
		}
	}
	return result
}
