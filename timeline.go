package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"time"
)

// Samples live only in a public voyage. A replay never sends input to the page
// or changes the live element references. Do not retain the command payload.
type sample struct {
	tree       string
	treeStart  int
	treeMore   bool
	Index      int    `json:"index"`
	Op         string `json:"op"`
	At         int64  `json:"at_ms"`
	Tab        string `json:"tab"`
	Frame      string `json:"frame"`
	Title      string `json:"title"`
	SHA        string `json:"image_sha256"`
	shot, text string
	items      []string
	filtered   bool
}
type timeline struct {
	on     bool
	serial int
	frames []sample
}

func (l *timeline) add(op string, r Request, m M) {
	shot, _ := m["image"].(string)
	if shot == "" {
		return
	}
	l.serial++
	s := sample{Index: l.serial, At: time.Now().UnixMilli(), Op: op, shot: shot, filtered: r.Query != "" || r.Offset != 0 || r.TextOffset != 0}
	if op == "accessibility" {
		s.tree, _ = m["accessibility"].(string)
		s.treeStart = max(0, r.TextOffset)
		s.treeMore = m["next_tree"] != nil
	}
	s.SHA, _ = m["image_sha256"].(string)
	s.Frame, _ = m["frame"].(string)
	s.Title, _ = m["title"].(string)
	s.Title = clip(s.Title, 130)
	s.text, _ = m["text"].(string)
	tabs, _ := m["tabs"].([]any)
	for _, tab := range tabs {
		v, _ := tab.(map[string]any)
		if v["active"] == true {
			s.Tab, _ = v["id"].(string)
		}
	}
	controls, _ := m["items"].([]any)
	for _, o := range controls {
		item, _ := o.(map[string]any)
		fields := M{}
		for _, k := range []string{"name", "role", "checked", "selected", "expanded", "visible", "editable"} {
			if val, ok := item[k]; ok {
				fields[k] = val
			}
		}
		b, _ := json.Marshal(fields)
		s.items = append(s.items, string(b))
	}
	if len(l.frames) >= 32 {
		l.frames[0] = sample{}
		l.frames = l.frames[1:]
	}
	l.frames = append(l.frames, s)
}
func (l *timeline) get(index int) (sample, error) {
	for _, s := range l.frames {
		if s.Index == index {
			return s, nil
		}
	}
	return sample{}, fmt.Errorf("sample expired or unknown, list timeline first")
}
func difference(a, b []string) []string {
	counts := map[string]int{}
	for _, v := range b {
		counts[v]++
	}
	out := []string{}
	for _, v := range a {
		if counts[v] > 0 {
			counts[v]--
			continue
		}
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
func (l *timeline) read(r Request) (M, error) {
	result := M{"session": r.Session, "recording": l.on}
	if r.Op == "timeline" {
		result["timeline"] = append([]sample{}, l.frames...)
		return result, nil
	}
	a, err := l.get(r.Index)
	if err != nil {
		return nil, err
	}
	result["sample"] = a
	if r.Op == "replay" {
		result["image"] = a.shot
		result["image_sha256"] = a.SHA
		result["text"] = a.text
		result["controls"] = a.items
		return result, nil
	}
	b, err := l.get(r.Offset)
	if err != nil {
		return nil, err
	}
	if a.Tab != b.Tab {
		return nil, fmt.Errorf("choose two observations from the same tab")
	}
	result["after"] = b
	if a.Frame == b.Frame && a.tree != "" && b.tree != "" && a.treeStart == b.treeStart {
		left, right := strings.Split(a.tree, "\n"), strings.Split(b.tree, "\n")
		result["tree_added"] = difference(right, left)
		result["tree_removed"] = difference(left, right)
		result["tree_changed"] = a.tree != b.tree
		result["tree_partial"] = a.treeMore || b.treeMore || a.treeStart > 0
	}
	if a.Frame == b.Frame && !a.filtered && !b.filtered {
		before, after := strings.Split(a.text, "\n"), strings.Split(b.text, "\n")
		result["text_added"] = difference(after, before)
		result["text_removed"] = difference(before, after)
		result["controls_added"] = difference(b.items, a.items)
		result["controls_removed"] = difference(a.items, b.items)
	}
	return highlightChange(result, a.shot, b.shot, r.Region)
}
func highlightChange(m M, first, second string, region []int) (M, error) {
	decode := func(data string) (image.Image, error) {
		return jpeg.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	}
	a, err := decode(first)
	if err != nil {
		return nil, err
	}
	b, err := decode(second)
	if err != nil {
		return nil, err
	}
	if a.Bounds() != b.Bounds() {
		if m["tree_changed"] != nil || m["text_added"] != nil {
			m["pixel_comparison"] = "different_dimensions"
			return m, nil
		}
		return nil, fmt.Errorf("incompatible screenshots")
	}
	box := a.Bounds()
	if len(region) > 0 {
		box, err = regionBox(region, box)
		if err != nil {
			return nil, err
		}
	}
	dst := image.NewRGBA(box)
	n := 0
	var bounds image.Rectangle
	dist := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			p := color.RGBAModel.Convert(a.At(x, y)).(color.RGBA)
			q := color.RGBAModel.Convert(b.At(x, y)).(color.RGBA)
			// Ignore small differences introduced by JPEG compression.
			if max(dist(p.R, q.R), dist(p.G, q.G), dist(p.B, q.B)) > 32 {
				n++
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
				dst.SetRGBA(x, y, color.RGBA{221, q.G / 4, 96, 255})
			} else {
				v := uint8(110 + (int(q.R)+int(q.G)+int(q.B))/6)
				dst.SetRGBA(x, y, color.RGBA{v, v, v, 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	m["image"] = base64.StdEncoding.EncodeToString(buf.Bytes())
	m["image_sha256"] = digest(buf.String())
	m["changed_pixels"] = n
	m["pixels"] = box.Dx() * box.Dy()
	if n > 0 {
		m["bounds"] = []int{bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Max.Y}
	}
	return m, nil
}
