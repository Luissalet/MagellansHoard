package main

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var doiName = regexp.MustCompile("^10[.][0-9]{4,9}/[^[:space:]?#]+$")

// Only trust a DOI resolver redirect when the landing document identifies
// itself. A reference, a body link or a search snippet is not such a claim.
func landingDOI(p Page, markup string) string {
	u, ok := valid(p.URL)
	if !ok || u.Scheme != "https" || !strings.EqualFold(u.Host, "doi.org") || u.RawQuery != "" || u.ForceQuery || p.Status != 200 {
		return ""
	}
	doi := strings.ToLower(strings.TrimPrefix(u.Path, "/"))
	dest, ok := valid(p.Final)
	if !ok || dest.Scheme != "https" || strings.EqualFold(dest.Hostname(), "doi.org") || !doiName.MatchString(doi) {
		return ""
	}
	root, err := html.Parse(strings.NewReader(markup))
	if err != nil {
		return ""
	}
	found := false
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "meta" || n.Parent == nil || n.Parent.Data != "head" {
			continue
		}
		for _, attr := range []string{"name", "property"} {
			key := strings.ToLower(strings.TrimSpace(guideAttr(n, attr)))
			value := strings.ToLower(strings.TrimSpace(guideAttr(n, "content")))
			switch key {
			case "doi", "citation_doi", "prism.doi", "bepress_citation_doi":
			case "dc.identifier", "dcterms.identifier":
				if !strings.HasPrefix(value, "doi:") && !strings.HasPrefix(value, "https://doi.org/") && !doiName.MatchString(value) {
					continue
				}
			default:
				continue
			}
			value = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(value, "https://doi.org/"), "doi:"))
			if value != doi {
				return ""
			}
			found = true
		}
	}
	if found {
		return doi
	}
	return ""
}
