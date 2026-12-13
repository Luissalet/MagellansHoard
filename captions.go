package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Discover only declared text tracks. Never fetch them as a side effect of
// reading the parent, or disclose an audio/video source or player parameters.
type mediaTrack struct {
	Media    int    `json:"media_index"`
	Kind     string `json:"kind"`
	Language string `json:"language,omitempty"`
	Label    string `json:"label,omitempty"`
	URL      string `json:"url"`
}
type interval struct {
	Start int64 `json:"start_ms"`
	End   int64 `json:"end_ms"`
}
type cue struct {
	Start int `json:"start"`
	End   int `json:"end"`
	interval
}

func tracksOf(body, base string) []mediaTrack {
	if !strings.Contains(strings.ToLower(body), "<track") {
		return nil
	}
	root, err := html.Parse(strings.NewReader(body))
	u, ok := valid(base)
	if err != nil || !ok {
		return nil
	}
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && n.Data == "base" && guideAttr(n, "href") != "" {
			rel, err := u.Parse(guideAttr(n, "href"))
			if err != nil {
				return nil
			}
			u = rel
			break
		}
	}
	var tracks []mediaTrack
	ix := 0
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "video" && n.Data != "audio" {
			continue
		}
		ix++
		for child := range n.ChildNodes() {
			if child.Type != html.ElementNode || child.Data != "track" {
				continue
			}
			kind := strings.ToLower(guideAttr(child, "kind"))
			if kind == "" {
				kind = "subtitles"
			}
			if kind != "subtitles" && kind != "captions" && kind != "chapters" && kind != "descriptions" {
				continue
			}
			ref := strings.TrimSpace(guideAttr(child, "src"))
			if ref == "" || strings.HasPrefix(ref, "#") {
				continue
			}
			link, err := u.Parse(ref)
			if err != nil || link.Scheme != "https" || link.RawQuery != "" || identity(link.String()) == "" {
				continue
			}
			link.Fragment = ""
			tracks = append(tracks, mediaTrack{ix, kind, clip(clean(guideAttr(child, "srclang")), 24), clip(clean(guideAttr(child, "label")), 100), link.String()})
			if len(tracks) >= 48 {
				return tracks
			}
		}
	}
	return tracks
}

var cueClock = regexp.MustCompile("^(?:([0-9]{2,8}):)?([0-5][0-9]):([0-5][0-9])[.]([0-9]{3})$")
var cueTags = regexp.MustCompile("<[^>]*>")
var cueBreak = regexp.MustCompile("\n[ \t]*\n(?:[ \t]*\n)*")

func cueMillis(s string) int64 {
	m := cueClock.FindStringSubmatch(s)
	if m == nil {
		return -1
	}
	num := func(i int) int64 { v, _ := strconv.ParseInt(m[i], 10, 64); return v }
	return ((num(1)*60+num(2))*60+num(3))*1000 + num(4)
}

func webVTT(raw string, partial bool, p *Page) bool {
	source := strings.TrimPrefix(raw, "\ufeff")
	if !strings.HasPrefix(source, "WEBVTT") {
		return false
	}
	source = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(source)
	header, _, _ := strings.Cut(source, "\n")
	if (header != "WEBVTT" && !strings.HasPrefix(header, "WEBVTT ") && !strings.HasPrefix(header, "WEBVTT\t")) || strings.Contains(header, "-->") {
		return false
	}
	blocks := cueBreak.Split(source, 12002)
	cut := partial || len(blocks) >= 12002
	var body strings.Builder
	pos, skipped := 0, 0
	for i, block := range blocks {
		if i == 0 || strings.TrimSpace(block) == "" || block == "NOTE" || strings.HasPrefix(block, "NOTE ") || strings.HasPrefix(block, "NOTE\n") || strings.HasPrefix(block, "NOTE\t") || strings.HasPrefix(block, "STYLE\n") || strings.HasPrefix(block, "REGION\n") {
			continue
		}
		if cut && i == len(blocks)-1 {
			break
		}
		timing, payload, _ := strings.Cut(block, "\n")
		if !strings.Contains(timing, "-->") {
			timing, payload, _ = strings.Cut(payload, "\n")
		}
		parts := strings.Fields(timing)
		if len(parts) < 3 || parts[1] != "-->" || strings.Contains(payload, "-->") {
			skipped++
			continue
		}
		from, to := cueMillis(parts[0]), cueMillis(parts[2])
		text := clean(html.UnescapeString(cueTags.ReplaceAllString(payload, "")))
		if from < 0 || to <= from || text == "" {
			skipped++
			continue
		}
		length := utf8.RuneCountInString(text)
		if pos+length+1 > maxReader || len(p.Cues) >= 6000 {
			cut = true
			break
		}
		if pos > 0 {
			body.WriteByte(' ')
			pos++
		}
		p.Cues = append(p.Cues, cue{pos, pos + length, interval{from, to}})
		body.WriteString(text)
		pos += length
	}
	p.Title = "WebVTT"
	p.Reader = "webvtt"
	p.CaptionSHA = digest(raw)
	p.Text = body.String()
	p.Trimmed = cut || skipped > 0
	if p.Trimmed {
		p.Warning = fmt.Sprintf("Partial WebVTT. Skipped %d malformed or empty cues.", skipped)
	}
	return true
}

// Shorten the excerpt to the matching cues. The time range covers these
// cues, including overlaps. It is not a word-level alignment.
func (p Page) timePassage(span *Passage, text []rune) {
	if len(p.Cues) == 0 {
		return
	}
	lo, hi := span.focusStart, span.focusEnd
	if hi <= lo {
		return
	}
	first, end := -1, 0
	var times interval
	for _, c := range p.Cues {
		if c.Start >= hi {
			break
		}
		if c.End <= lo {
			continue
		}
		if first < 0 {
			first = c.Start
			times = c.interval
		}
		times.Start = min(times.Start, c.interval.Start)
		times.End = max(times.End, c.interval.End)
		end = c.End
	}
	if first < 0 {
		return
	}
	span.Start = max(first, span.Start)
	span.End = min(end, span.End)
	span.Text = string(text[span.Start:span.End])
	span.Time = &times
}
