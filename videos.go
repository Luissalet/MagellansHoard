package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// These are catalogue records. Neither a search result nor an oEmbed response
// describes what was actually said at a particular point in a recording.
type videoInfo struct {
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Author   string `json:"author,omitempty"`
	Duration int    `json:"duration_seconds,omitempty"`
	Status   string `json:"metadata_status"`
}

var youtubeID = regexp.MustCompile("^[A-Za-z0-9_-]{11}$")
var vimeoID = regexp.MustCompile("^[1-9][0-9]{0,14}$")
var peerID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func indexedVideo(raw, provider string) (string, *videoInfo) {
	u, ok := valid(raw)
	if !ok || u.Scheme != "https" || u.Port() != "" || u.RawPath != "" {
		return "", nil
	}
	host := strings.ToLower(u.Host)
	path := strings.TrimPrefix(u.Path, "/")
	id := ""
	switch provider {
	case "YouTube":
		switch host {
		case "youtube.com", "www.youtube.com", "m.youtube.com":
			switch {
			case path == "watch":
				q, err := url.ParseQuery(u.RawQuery)
				if err != nil || len(q["v"]) != 1 {
					return "", nil
				}
				id = q.Get("v")
			case strings.HasPrefix(path, "shorts/"), strings.HasPrefix(path, "live/"):
				_, id, _ = strings.Cut(path, "/")
			}
		case "youtu.be":
			id = path
		}
		if youtubeID.MatchString(id) {
			return "https://www.youtube.com/watch?v=" + id, &videoInfo{Provider: provider, ID: id, Status: "indexed"}
		}
	case "Vimeo":
		switch host {
		case "vimeo.com", "www.vimeo.com":
			id = path
		case "player.vimeo.com":
			if strings.HasPrefix(path, "video/") {
				id = strings.TrimPrefix(path, "video/")
			}
		}
		if vimeoID.MatchString(id) {
			return "https://vimeo.com/" + id, &videoInfo{Provider: provider, ID: id, Status: "indexed"}
		}
	}
	return "", nil
}

// Send only the canonical public ID to the fixed provider. Never load the
// embed, thumbnail, author URL, or any HTML returned by a provider.
func (e *Engine) enrichVideo(ctx context.Context, h *Hit) bool {
	c, cancel := context.WithTimeout(ctx, 3500*time.Millisecond)
	defer cancel()
	select {
	case e.videoSlots <- struct{}{}:
		defer func() { <-e.videoSlots }()
	case <-c.Done():
		return false
	}
	info := h.Video
	endpoint := "https://www.youtube.com/oembed?"
	if info.Provider == "Vimeo" {
		endpoint = "https://vimeo.com/api/oembed.json?"
	}
	var d struct {
		Type, Title string
		Provider    string `json:"provider_name"`
		Author      string `json:"author_name"`
		ID          int64  `json:"video_id"`
		Upload      string `json:"upload_date"`
		Duration    int
	}
	if e.json(c, endpoint+url.Values{"url": {h.URL}, "format": {"json"}}.Encode(), "", "", &d) != nil || d.Type != "video" || !strings.EqualFold(d.Provider, info.Provider) || clean(d.Title) == "" {
		return false
	}
	if info.Provider == "Vimeo" {
		if strconv.FormatInt(d.ID, 10) != info.ID {
			return false
		}
		if t, err := time.Parse("2006-01-02 15:04:05", d.Upload); err == nil {
			h.Published = t.Format(time.DateOnly)
		}
	}
	info.Status = "oembed"
	info.Duration = max(0, d.Duration)
	info.Author = clip(clean(d.Author), 180)
	h.Title = clip(clean(d.Title), 300)
	return true
}

func videoMatches(query string, h Hit) bool {
	text := " " + strings.Join(words(searchText(h.Title+" "+h.Video.Author)), " ") + " "
	terms := map[string]bool{}
	for _, term := range words(searchText(query)) {
		if strings.Contains(" a an and the of for in to el la en de y del los las una con para por que como video videos youtube vimeo peertube ", " "+term+" ") {
			continue
		}
		terms[term] = strings.Contains(text, " "+term+" ")
	}
	count := 0
	for _, found := range terms {
		if found {
			count++
		}
	}
	if len(terms) == 0 {
		return strings.Contains(text, " "+searchText(clean(query))+" ")
	}
	return count >= len(terms)/2+1
}

func (e *Engine) videoLookup(provider, domain string) lookup {
	return lookup{domain, func(ctx context.Context, r Request) ([]Hit, error) {
		if r.Domain != "" && r.Domain != domain {
			return nil, nil
		}
		if r.Days > 0 && provider == "YouTube" {
			return nil, fmt.Errorf("publication dates unavailable for this provider")
		}
		if r.language == "" {
			r.language = "es-ES"
		}
		items, failures := e.meta(ctx, r, r.Query+" site:"+domain)
		var hits []Hit
		seen := map[string]bool{}
		for _, h := range items {
			h.URL, h.Video = indexedVideo(h.URL, provider)
			if h.Video == nil || seen[h.URL] {
				continue
			}
			h.Published = ""
			if !videoMatches(r.Query, h) {
				continue
			}
			seen[h.URL] = true
			hits = append(hits, h)
			if len(hits) >= 20 {
				break
			}
		}
		var wg sync.WaitGroup
		ok := make([]bool, min(len(hits), 6))
		for i := range ok {
			wg.Go(func() { ok[i] = e.enrichVideo(ctx, &hits[i]) })
		}
		wg.Wait()
		failed := 0
		for _, success := range ok {
			if !success {
				failed++
			}
		}
		out := []Hit{}
		for _, h := range hits {
			if videoMatches(r.Query, h) {
				out = append(out, h)
			}
		}
		if failed > 0 || len(failures) > 0 {
			return out, fmt.Errorf("%d index engine failures, %d metadata lookups failed", len(failures), failed)
		}
		return out, nil
	}}
}

func (e *Engine) peerVideos(ctx context.Context, r Request) ([]Hit, error) {
	if r.Domain == "vimeo.com" || r.Domain == "youtube.com" {
		return nil, nil
	}
	q := url.Values{"search": {r.Query}, "nsfw": {"false"}, "count": {"20"}, "start": {strconv.Itoa(max(r.Page-1, 0) * 20)}}
	if r.Days > 0 {
		q.Set("startDate", time.Now().UTC().AddDate(0, 0, -r.Days).Format(time.DateOnly)+"T00:00:00Z")
	}
	var listing struct {
		Data []struct {
			Name, URL, UUID, PublishedAt string
			Duration                     int
			NSFW                         *bool
			Privacy                      struct{ ID int }
			Channel                      struct{ DisplayName string }
		}
	}
	if err := e.json(ctx, "https://sepiasearch.org/api/v1/search/videos?"+q.Encode(), "", "", &listing); err != nil {
		return nil, err
	}
	var hits []Hit
	for _, d := range listing.Data {
		u, ok := valid(d.URL)
		if !ok || u.Scheme != "https" || u.Port() != "" || !peerID.MatchString(d.UUID) || u.Path != "/videos/watch/"+d.UUID || u.RawPath != "" || !sitePattern.MatchString(strings.ToLower(u.Host)) || d.Privacy.ID != 1 || d.NSFW == nil || *d.NSFW {
			continue
		}
		info := &videoInfo{Provider: "PeerTube", ID: d.UUID, Author: clip(clean(d.Channel.DisplayName), 180), Status: "sepia", Duration: max(0, d.Duration)}
		h := Hit{Title: clip(clean(d.Name), 300), URL: "https://" + strings.ToLower(u.Host) + u.Path, Video: info, Engine: "sepia"}
		if t, err := time.Parse(time.RFC3339, d.PublishedAt); err == nil {
			h.Published = t.UTC().Format(time.RFC3339)
		}
		if videoMatches(r.Query, h) {
			hits = append(hits, h)
		}
		if len(hits) >= 20 {
			break
		}
	}
	return hits, nil
}

// Canonicalise aliases only when the video channel actually found that
// recording. Ordinary web results retain their timestamps and playlist URLs.
func videoAliases(rows []Results) func(Hit) Hit {
	videos := map[string]Hit{}
	for _, v := range rows {
		for _, h := range v.Hits {
			if h.Video != nil && h.Video.Provider != "PeerTube" {
				videos[h.URL] = h
			}
		}
	}
	return func(h Hit) Hit {
		if len(videos) == 0 || h.Video != nil {
			return h
		}
		for _, provider := range []string{"YouTube", "Vimeo"} {
			if canonical, _ := indexedVideo(h.URL, provider); canonical != "" {
				if v, ok := videos[canonical]; ok {
					h.URL = v.URL
					h.Host = v.Host
				}
				break
			}
		}
		return h
	}
}
