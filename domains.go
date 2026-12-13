package main

import (
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strings"
)

// An omitted allow-list leaves search unrestricted. A supplied empty or
// null value must not silently broaden a restricted discovery request.
type allowedDomains []string

func (a *allowedDomains) UnmarshalJSON(data []byte) error {
	var values []string
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	if len(values) == 0 {
		return fmt.Errorf("include_domains requires at least one host")
	}
	*a = values
	return nil
}

var labelPattern = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func sourceDomain(raw string) string {
	return normalizedDomain(strings.TrimSuffix(strings.TrimSpace(raw), "."))
}
func validDomain(raw string) bool {
	d := sourceDomain(raw)
	if len(raw) > 200 || !strings.Contains(d, ".") || net.ParseIP(d) != nil {
		return false
	}
	parts := strings.Split(d, ".")
	for _, s := range parts {
		if !labelPattern.MatchString(s) {
			return false
		}
	}
	return strings.ContainsAny(parts[len(parts)-1], "abcdefghijklmnopqrstuvwxyz")
}
func domainMatches(host string, list []string) bool {
	for _, d := range list {
		d = sourceDomain(d)
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func (r Request) domainRules() error {
	if len(r.IncludeDomains) > 6 || len(r.ExcludeDomains) > 32 {
		return fmt.Errorf("up to 6 included and 32 excluded domains")
	}
	if r.IncludeDomains != nil && (len(r.IncludeDomains) == 0 || r.Domain != "") {
		return fmt.Errorf("supply one or more include_domains instead of domain")
	}
	for _, list := range [][]string{r.IncludeDomains, r.ExcludeDomains} {
		for _, d := range list {
			if !validDomain(d) {
				return fmt.Errorf("expected ASCII host names such as example.org without URL paths or wildcards")
			}
		}
	}
	return nil
}

func (r Request) allowsSource(raw string) bool {
	if r.IncludeDomains == nil && len(r.ExcludeDomains) == 0 {
		return true
	}
	u, ok := valid(raw)
	if !ok || !validDomain(u.Hostname()) {
		return false
	}
	host := sourceDomain(u.Hostname())
	return (r.IncludeDomains == nil || domainMatches(host, r.IncludeDomains)) && !domainMatches(host, r.ExcludeDomains)
}

// Route results can be shared by other callers. Always allocate a new list
// before applying per-request restrictions and assigning fresh ranks.
func (r Request) filterSources(v Results) Results {
	if r.IncludeDomains == nil && len(r.ExcludeDomains) == 0 {
		return v
	}
	hits := []Hit{}
	for _, h := range v.Hits {
		if h.News != nil && domainMatches(sourceDomain(h.News.PublisherHost), r.ExcludeDomains) {
			continue
		}
		if r.allowsSource(h.URL) {
			h.Rank = len(hits) + 1
			hits = append(hits, h)
		}
	}
	v.Hits = hits
	return v
}

// This is an evidence filter, not a network policy. A Hub fetch can follow
// redirects. Never publish off-scope content as evidence for an allowed URL.
func (r Request) checkSource(p *Page) {
	if r.IncludeDomains == nil && len(r.ExcludeDomains) == 0 {
		return
	}
	links := []Hit{}
	for _, link := range p.Links {
		if r.allowsSource(link.URL) {
			links = append(links, link)
		}
	}
	tracks := []mediaTrack{}
	for _, tr := range p.Tracks {
		if r.allowsSource(tr.URL) {
			tracks = append(tracks, tr)
		}
	}
	p.Links = links
	p.Tracks = tracks
	if p.Final != "" && !r.allowsSource(p.Final) {
		*p = Page{URL: p.URL, At: p.At, State: "outside_domains", Tier: p.Tier, Status: p.Status}
	}
}
