package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const maxReader = 600000

type Unit struct {
	Number int `json:"number"`
	Start  int `json:"start"`
	End    int `json:"end"`
}
type Coverage struct {
	Index   int      `json:"query_index"`
	Match   string   `json:"match"`
	Missing []string `json:"missing_terms,omitempty"`
}

// Store immutable serialized readings, bounded by both count and payload
// size. A visual capture cannot survive more than 31 newer insertions.
const archiveLimit = 128
const archiveBytes = 96 << 20

type archivedPage struct {
	body   []byte
	visual bool
}
type archive struct {
	sync.Mutex
	items map[string]archivedPage
	order []string
	bytes int
}

func (a *archive) insert(id string, entry archivedPage, capacity int) bool {
	a.Lock()
	defer a.Unlock()
	if len(entry.body) > capacity {
		return false
	}
	if a.items == nil {
		a.items = make(map[string]archivedPage)
	}
	// Refreshing a key must not count its bytes twice.
	keep := a.order[:0]
	for _, key := range a.order {
		if key == id {
			a.bytes -= len(a.items[key].body)
			delete(a.items, key)
		} else {
			keep = append(keep, key)
		}
	}
	a.items[id] = entry
	a.bytes += len(entry.body)
	a.order = append(keep, id)
	keep = a.order[:0]
	for i, key := range a.order {
		v := a.items[key]
		if len(a.order)-i > 32 && v.visual {
			a.bytes -= len(v.body)
			delete(a.items, key)
		} else {
			keep = append(keep, key)
		}
	}
	a.order = keep
	for len(a.order) > archiveLimit || a.bytes > capacity {
		first := a.order[0]
		a.bytes -= len(a.items[first].body)
		delete(a.items, first)
		a.order = a.order[1:]
	}
	return true
}
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func (e *Engine) remember(p *Page) {
	if (p.State != "readable" || p.Text == "") && (p.State != "visual" || p.Image == "") {
		return
	}
	p.TextSHA = digest(p.Text)
	p.TextLength = utf8.RuneCountInString(p.Text)
	table := ""
	if p.Table != nil {
		table = p.Table.Revision
	}
	if p.SectionID != "" {
		table = "section:" + p.SectionID + "\x00"
	}
	p.Snapshot = digest(table + p.URL + "\x00" + p.Final + "\x00" + p.TextSHA + "\x00" + p.FileSHA + p.ImageSHA + p.CaptionSHA + p.Format + fmt.Sprint(p.At))
	body, err := json.Marshal(p)
	if err != nil || !e.archive.insert(p.Snapshot, archivedPage{body, p.Image != ""}, archiveBytes) {
		p.Snapshot = ""
		p.Warning = strings.TrimSpace(p.Warning + " No se pudo conservar esta captura.")
	}
}
func (e *Engine) snapshot(id, url string) (Page, error) {
	a := &e.archive
	a.Lock()
	v, ok := a.items[id]
	a.Unlock()
	var p Page
	if !ok || json.Unmarshal(v.body, &p) != nil || p.Snapshot != id || url != p.URL {
		return Page{}, fmt.Errorf("snapshot unavailable for this URL; read again without revision")
	}
	return p, nil
}
func (p *Page) locate(qs []string) { p.find(qs, false) }
func (p *Page) find(qs []string, exact bool) {
	p.Coverage = nil
	p.Passages = nil
	if p.State != "readable" || p.Text == "" {
		return
	}
	if p.TextSHA == "" {
		p.TextSHA = digest(p.Text)
		p.TextLength = utf8.RuneCountInString(p.Text)
	}
	if len(qs) == 0 {
		return
	}
	text := []rune(p.Text)
	if len(p.Units) > 0 {
		p.findInUnits(text, qs, exact)
		return
	}
	words := tokenize(text)
	lower := strings.ToLower(p.Text)
	for i, q := range qs {
		term := strings.ToLower(strings.TrimSpace(q))
		c := Coverage{Index: i + 1, Match: "none"}
		span, found := bestPassage(text, passageWords(words, q), q, i+1)
		if pos := strings.Index(lower, term); pos >= 0 && term != "" && utf8.RuneCountInString(term) <= 480 && (exact || len(tokenize([]rune(term))) > 1) {
			first := utf8.RuneCountInString(lower[:pos])
			last := first + utf8.RuneCountInString(term)
			// Case conversion preserves code point counts. Keep exact phrase offsets.
			start := max(0, first-(480-(last-first))/2)
			end := min(len(text), start+480)
			span = Passage{focusStart: first, focusEnd: last, Start: start, End: end, Text: string(text[start:end]), Query: i + 1, Matched: []string{strings.TrimSpace(q)}, Kind: "phrase"}
			found = true
		} else if exact {
			found = false
		}
		if found {
			p.timePassage(&span, text)
			if span.Kind == "" {
				if span.Time != nil {
					present := map[string]bool{}
					for _, w := range passageWords(tokenize([]rune(span.Text)), q) {
						present[w.key] = true
					}
					filtered := span.Matched[:0]
					for _, w := range span.Matched {
						if present[w] {
							filtered = append(filtered, w)
						}
					}
					span.Matched = filtered
				}
				known := map[string]bool{}
				for _, v := range span.Matched {
					known[v] = true
				}
				for _, w := range tokenize([]rune(q)) {
					if !known[w.key] && !filler(w.key) {
						c.Missing = append(c.Missing, w.key)
						known[w.key] = true
					}
				}
				span.Kind = "terms"
				if len(c.Missing) > 0 {
					span.Kind = "partial"
				}
			}
			c.Match = span.Kind
			p.Passages = append(p.Passages, span)
		}
		p.Coverage = append(p.Coverage, c)
	}
}

// Rank within each extracted unit so that a quote cannot borrow terms
// from an adjacent page. Restore offsets in the complete reader text.
func (p *Page) findInUnits(text []rune, qs []string, exact bool) {
	best := make([]Passage, len(qs))
	for i := range qs {
		p.Coverage = append(p.Coverage, Coverage{Index: i + 1, Match: "none"})
	}
	rank := map[string]int{"phrase": 3, "terms": 2, "partial": 1}
	for _, u := range p.Units {
		if u.Start < 0 || u.End > len(text) || u.End <= u.Start {
			continue
		}
		section := Page{State: "readable", Text: string(text[u.Start:u.End])}
		section.find(qs, exact)
		for _, span := range section.Passages {
			i := span.Query - 1
			old := best[i]
			if rank[span.Kind] < rank[old.Kind] || (span.Kind == old.Kind && len(span.Matched) <= len(old.Matched)) {
				continue
			}
			span.Start += u.Start
			span.End += u.Start
			span.Page = u.Number
			best[i] = span
			p.Coverage[i] = section.Coverage[i]
		}
	}
	for _, span := range best {
		if span.Query > 0 {
			p.Passages = append(p.Passages, span)
		}
	}
}

func (p *Page) window(start, size int) {
	t := []rune(p.Text)
	start = max(0, min(start, len(t)))
	end := min(len(t), start+size)
	p.Offset = start
	p.Next = 0
	if end < len(t) {
		p.Next = end
	}
	if len(p.Cues) > 0 {
		i := 0
		for i < len(p.Cues) && p.Cues[i].End <= start {
			i++
		}
		j := i
		for j < len(p.Cues) && p.Cues[j].Start < end {
			j++
		}
		p.Cues = p.Cues[i:j]
	}
	p.Text = string(t[start:end])
}
func (e *Engine) preview(p *Page, queries []string, exact bool) {
	e.remember(p)
	p.find(queries, exact)
	p.window(0, 2400)
}
func validFormat(s string) bool { return s == "" || s == "text" || s == "markdown" }
func (e *Engine) readWindow(ctx context.Context, r Request) (Page, error) {
	var p Page
	if err := r.paperOptions(); err != nil {
		return p, err
	}
	if err := r.domainRules(); err != nil {
		return p, err
	}
	if !r.allowsSource(r.URL) {
		return p, fmt.Errorf("address outside allowed domains")
	}
	var err error
	if r.Value == "section" {
		if r.Revision != "" || r.Format == "markdown" || r.PaperTitle != "" || r.ResolveDOI || r.OCR || r.Tier == "browser" {
			return p, fmt.Errorf("read a new HTML section in HTTP text mode, omit value on continuation")
		}
		id, ex := sectionTarget(r.URL, r.Target)
		if ex != nil {
			return p, ex
		}
		r.section = id
		r.Tier = "http"
	}
	if !validFormat(r.Format) {
		return p, fmt.Errorf("use text or markdown")
	}
	if len(r.Query) > 3000 || r.TextOffset < 0 {
		return p, fmt.Errorf("invalid query or offset")
	}
	if r.Occurrence != nil && (!r.Exact || *r.Occurrence < 1 || strings.TrimSpace(r.Query) == "" || utf8.RuneCountInString(strings.TrimSpace(r.Query)) > 480 || r.TextOffset != 0) {
		return p, fmt.Errorf("occurrence needs a positive index, exact=true, query of 1–480 characters and no text_offset")
	}
	if r.Revision != "" {
		p, err = e.snapshot(r.Revision, r.URL)
		if err == nil {
			checkPaper(&p, r.PaperTitle)
		}
		if err == nil && r.Format != "" && (r.Format == "markdown") != (p.Format == "markdown") {
			return Page{}, fmt.Errorf("format differs from snapshot")
		}
	} else {
		p, err = e.read(ctx, r)
		if err == nil {
			checkPaper(&p, r.PaperTitle)
			e.remember(&p)
		}
	}
	if err != nil {
		return Page{}, err
	}
	r.checkSource(&p)
	if strings.TrimSpace(r.Query) != "" {
		if r.Occurrence != nil {
			p.occurrence(r.Query, *r.Occurrence)
		} else {
			p.find([]string{r.Query}, r.Exact)
		}
		p.Text = ""
		p.Links = nil
		p.Cues = nil
	} else {
		size := 48000
		if len(p.Cues) > 500 {
			for i, c := range p.Cues {
				if c.End <= r.TextOffset {
					continue
				}
				if i+500 < len(p.Cues) {
					size = min(size, p.Cues[i+500].Start-r.TextOffset)
				}
				break
			}
		}
		p.window(r.TextOffset, size)
	}
	if !r.Image {
		p.Image = ""
	}
	if _, ok := separators[p.DocumentFormat]; ok || p.DocumentFormat == "json" {
		p.tableSummary()
	}
	return p, nil
}
func (e *Engine) family(ctx context.Context, app, tool string, args M, out any) error {
	body, _ := json.Marshal(M{"tool": tool, "arguments": args, "timeout_s": 28})
	var reply struct {
		OK     bool
		Result json.RawMessage
		Error  any
	}
	if err := e.json(ctx, e.cfg.Hub+"/api/apps/"+app+"/call", string(body), e.hubAuth(), &reply); err != nil {
		return err
	}
	if !reply.OK || len(reply.Result) == 0 {
		return fmt.Errorf("%s: %v", app, reply.Error)
	}
	return json.Unmarshal(reply.Result, out)
}

// Use only the Hub's public file transport and pass a file from our own
// temporary directory to the document reader. Never accept a path from a caller.
func (e *Engine) document(ctx context.Context, r Request, p Page) (Page, error) {
	fail := func(msg string) (Page, error) { p.Error = clip(msg, 300); p.State = "unavailable"; return p, nil }
	dir, err := os.MkdirTemp("", "magellan-doc-")
	if err != nil {
		return fail("temporary directory unavailable")
	}
	defer os.RemoveAll(dir)
	req, _ := json.Marshal(M{"url": r.URL, "profile": "public", "dest_dir": dir, "max_bytes": 25000000, "timeout": 22})
	var file struct {
		OK                            bool
		Path, SHA256, Error, Filename string
		Final                         string `json:"final_url"`
		MIME                          string `json:"content_type"`
		Status                        int
	}
	if err = e.json(ctx, e.cfg.Hub+"/api/web/fetch_file", string(req), e.hubAuth(), &file); err != nil {
		return fail("document download: " + err.Error())
	}
	if !file.OK {
		return fail(file.Error)
	}
	if !strings.EqualFold(filepath.Clean(filepath.Dir(file.Path)), filepath.Clean(dir)) {
		return fail("document path mismatch")
	}
	if _, ok := valid(file.Final); !ok {
		return fail("document destination unavailable")
	}
	p.Final = file.Final
	p.Status = file.Status
	redirected := identity(file.Final) != identity(r.URL)
	if redirected {
		// A download can redirect to a versioned CDN. Bind the citation to that
		// destination only after a direct fetch confirms the identical artifact.
		var final struct {
			OK     bool
			SHA256 string
			Final  string `json:"final_url"`
		}
		confirm, _ := json.Marshal(M{"url": file.Final, "profile": "public", "dest_dir": dir, "max_bytes": 25000000, "timeout": 22})
		if file.SHA256 == "" || e.json(ctx, e.cfg.Hub+"/api/web/fetch_file", string(confirm), e.hubAuth(), &final) != nil || !final.OK || final.SHA256 != file.SHA256 || identity(final.Final) != identity(file.Final) {
			p.State = "redirect"
			p.Error = "unconfirmed document destination"
			return p, nil
		}
		p.Warning = "Redirección a un documento verificado por SHA-256. Comprueba la edición."
	}
	mode := "off"
	if r.OCR {
		mode = "auto"
	}
	var doc struct {
		Status, Title string
		Error         any
		Needs         bool `json:"needs_ocr"`
		Total         int  `json:"pages_total"`
		Units         []struct {
			Number int
			Text   string
		}
	}
	err = e.family(ctx, "kafka", "doc_extract", M{"path": file.Path, "ocr": mode, "max_pages": 100, "wait_s": 22}, &doc)
	if err != nil {
		return fail("Kafka: " + err.Error())
	}
	if doc.Status != "done" || len(doc.Units) == 0 {
		return fail(fmt.Sprintf("Kafka %s: %v", doc.Status, doc.Error))
	}
	p.FileSHA = file.SHA256
	p.Reader = "kafka/doc_extract"
	if pdfHeader(file.Path) {
		p.DocumentFormat = "pdf"
	}
	p.Title = clip(doc.Title, 300)
	p.Tier = "document"
	if p.Title == "" {
		p.Title = clip(file.Filename, 300)
	}
	var b strings.Builder
	offset := 0
	for i, u := range doc.Units {
		if offset+2 >= maxReader {
			p.Trimmed = true
			break
		}
		if i > 0 {
			b.WriteString("\n\n")
			offset += 2
		}
		body := clip(u.Text, maxReader-offset)
		end := offset + utf8.RuneCountInString(body)
		n := u.Number
		if n <= 0 {
			n = i + 1
		}
		p.Units = append(p.Units, Unit{n, offset, end})
		b.WriteString(body)
		offset = end
		if len(body) < len(u.Text) {
			p.Trimmed = true
			break
		}
	}
	p.Trimmed = p.Trimmed || doc.Total > len(p.Units) || doc.Needs || len(p.Units) >= 100
	if doc.Needs {
		p.Warning = strings.TrimSpace(p.Warning + " Algunas páginas necesitan OCR.")
	}
	p.Text = b.String()
	p.Error = ""
	verified := p
	verified.URL = p.Final
	p.State = pageState(verified, false, true)
	return p, nil
}

func (a *archive) stats() M {
	a.Lock()
	defer a.Unlock()
	return M{"count": len(a.order), "max_count": archiveLimit, "payload_bytes": a.bytes, "max_payload_bytes": archiveBytes}
}
