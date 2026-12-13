package main

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// Keep a media record together with the page that made the attribution.
// The page is the citation target. No image bytes enter the search cache.
type imageInfo struct {
	URL        string `json:"url"`
	Thumbnail  string `json:"thumbnail,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	Creator    string `json:"creator,omitempty"`
	License    string `json:"license,omitempty"`
	LicenseURL string `json:"license_url,omitempty"`
	Provider   string `json:"provider"`
	Uploaded   string `json:"uploaded,omitempty"`
}

const imageBatch = 20

func safeMediaURL(raw string, hosts ...string) string {
	u, ok := valid(raw)
	if !ok || u.Scheme != "https" || u.Port() != "" || strings.ContainsAny(raw, "\\\r\n\t") {
		return ""
	}
	if len(hosts) == 0 {
		return raw
	}
	for _, host := range hosts {
		if u.Host == host {
			return raw
		}
	}
	return ""
}

func metadataText(raw string) string {
	root, err := html.Parse(strings.NewReader(clip(raw, 10000)))
	if err != nil {
		return ""
	}
	return clip(guideText(root), 600)
}

func imageHit(r Request, title, page, summary, engine string, m imageInfo) (Hit, bool) {
	if safeMediaURL(page) == "" || safeMediaURL(m.URL) == "" || m.Width < r.MinWidth || m.Height < r.MinHeight {
		return Hit{}, false
	}
	m.License = clip(clean(m.License), 80)
	if r.ImageLicense != "" && !strings.EqualFold(m.License, r.ImageLicense) {
		return Hit{}, false
	}
	m.LicenseURL = safeMediaURL(m.LicenseURL)
	m.Creator = clip(clean(m.Creator), 300)
	h := Hit{URL: page, Title: title, Engine: engine, Snippet: summary, Media: &m}
	if m.Creator != "" {
		h.Authors = []string{m.Creator}
	}
	return h, true
}

func (e *Engine) commons(ctx context.Context, r Request) ([]Hit, error) {
	q := url.Values{"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "generator": {"search"}, "gsrsearch": {r.Query + " filetype:bitmap"}, "gsrnamespace": {"6"}, "gsrlimit": {strconv.Itoa(imageBatch)}, "gsroffset": {strconv.Itoa((max(1, r.Page) - 1) * imageBatch)}, "prop": {"imageinfo"}, "iiprop": {"url|size|mime|timestamp|extmetadata"}, "iiurlwidth": {"320"}, "iiextmetadatafilter": {"Artist|ImageDescription|LicenseShortName|LicenseUrl"}}
	var result struct {
		Error *struct{ Code string }
		Query struct {
			Pages []struct {
				Index     int
				Title     string
				ImageInfo []struct {
					URL, ThumbURL, DescriptionURL, Mime, Timestamp string
					Width, Height                                  int
					ExtMetadata                                    map[string]struct{ Value string }
				}
			}
		}
	}
	if err := e.json(ctx, "https://commons.wikimedia.org/w/api.php?"+q.Encode(), "", "", &result); err != nil {
		return nil, err
	}
	if result.Error != nil {
		return nil, fmt.Errorf("commons: %s", result.Error.Code)
	}
	pages := result.Query.Pages
	sort.SliceStable(pages, func(i, j int) bool { return pages[i].Index < pages[j].Index })
	var hits []Hit
	for _, p := range pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		info := p.ImageInfo[0]
		if !strings.HasPrefix(info.Mime, "image/") {
			continue
		}
		get := func(key string) string { return metadataText(info.ExtMetadata[key].Value) }
		m := imageInfo{URL: safeMediaURL(info.URL, "upload.wikimedia.org"), Thumbnail: safeMediaURL(info.ThumbURL, "upload.wikimedia.org", "thumb.wikimedia.org"), Width: info.Width, Height: info.Height, Creator: get("Artist"), License: get("LicenseShortName"), LicenseURL: info.ExtMetadata["LicenseUrl"].Value, Provider: "wikimedia", Uploaded: info.Timestamp}
		if h, ok := imageHit(r, strings.TrimPrefix(p.Title, "File:"), safeMediaURL(info.DescriptionURL, "commons.wikimedia.org"), get("ImageDescription"), "commons", m); ok {
			hits = append(hits, h)
		}
	}
	return hits, nil
}

func (e *Engine) openverse(ctx context.Context, r Request) ([]Hit, error) {
	q := url.Values{"q": {r.Query}, "page": {strconv.Itoa(max(1, r.Page))}, "page_size": {strconv.Itoa(imageBatch)}, "mature": {"false"}}
	var result struct {
		Results []struct {
			Title, URL, Creator, License, Provider, Thumbnail, Attribution string
			Page                                                           string `json:"foreign_landing_url"`
			LicenseURL                                                     string `json:"license_url"`
			Version                                                        string `json:"license_version"`
			Width, Height                                                  int
			Mature                                                         bool
		}
	}
	if err := e.json(ctx, "https://api.openverse.org/v1/images/?"+q.Encode(), "", "", &result); err != nil {
		return nil, err
	}
	var hits []Hit
	for _, p := range result.Results {
		if p.Mature {
			continue
		}
		label := strings.ToUpper(p.License)
		switch label {
		case "PDM":
			label = "Public domain"
		case "CC0":
		case "BY", "BY-SA", "BY-ND", "BY-NC", "BY-NC-ND", "BY-NC-SA":
			label = clean("CC " + label + " " + p.Version)
		}
		m := imageInfo{URL: p.URL, Thumbnail: safeMediaURL(p.Thumbnail, "api.openverse.org"), Width: p.Width, Height: p.Height, Creator: p.Creator, License: label, LicenseURL: p.LicenseURL, Provider: clip(p.Provider, 80)}
		if h, ok := imageHit(r, p.Title, p.Page, p.Attribution, "openverse", m); ok {
			hits = append(hits, h)
		}
	}
	return hits, nil
}
