package main

import (
	"context"
	"crypto/sha1"
	_ "embed"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The family contract for materials: what Magellan has (investigations, their quotes and the saved pages), a view of
// each one and each one exported. Types and formats are read from the manifest, which is the declaration the Hub reads.

//go:embed faustus-plugin.json
var manifest []byte

type thingKind struct {
	Kind    string   `json:"kind"`
	Type    string   `json:"type"`
	Formats []string `json:"formats"`
}

var thingKinds = sync.OnceValue(func() map[string]thingKind {
	var declared struct {
		Family struct {
			Materials struct {
				Things []thingKind `json:"things"`
			} `json:"materials"`
		} `json:"x-family"`
	}
	_ = json.Unmarshal(manifest, &declared)
	kinds := map[string]thingKind{}
	for _, kind := range declared.Family.Materials.Things {
		kinds[kind.Kind] = kind
	}
	return kinds
})

type material struct {
	Type, Title, Name, Text, URL, Path string
	JSON                               any
}

// caseShelf keeps what the lists need of every saved investigation, read again only when its file changes.
type caseShelf struct {
	sync.Mutex
	rows map[string]caseRow
}
type caseRow struct {
	modified time.Time
	size     int64
	thing    M
	quotes   []M
	scope    string
}

var shelves sync.Map // data folder -> *caseShelf

func thingURI(kind, id string) string { return "hoard://magellan/" + kind + "/" + id }
func isoTime(seconds int64) any {
	if seconds <= 0 {
		return nil
	}
	return time.Unix(seconds, 0).UTC().Format("2006-01-02T15:04:05Z")
}
func (e *Engine) thing(kind, id, title string, updated int64, revision, summary string, formats []string) M {
	return M{"uri": thingURI(kind, id), "kind": kind, "type": thingKinds()[kind].Type, "title": clip(clean(title), 300), "updated": isoTime(updated),
		"created": nil, "revision": revision, "summary": clip(clean(summary), 160), "project": nil, "formats": formats}
}

func (e *Engine) caseRows() []caseRow {
	kept, _ := shelves.LoadOrStore(e.dir, &caseShelf{rows: map[string]caseRow{}})
	shelf := kept.(*caseShelf)
	shelf.Lock()
	defer shelf.Unlock()
	entries, _ := os.ReadDir(filepath.Join(e.dir, "cases"))
	present := map[string]bool{}
	for _, file := range entries {
		id := strings.TrimSuffix(file.Name(), ".json")
		info, err := file.Info()
		if err != nil || !recordID.MatchString(id) {
			continue
		}
		present[id] = true
		if row, ok := shelf.rows[id]; ok && row.modified.Equal(info.ModTime()) && row.size == info.Size() {
			continue
		}
		var c dossier
		if e.loadRecord("cases", id, &c) != nil {
			delete(shelf.rows, id)
			continue
		}
		shelf.rows[id] = e.caseRow(&c, info)
	}
	for id := range shelf.rows {
		if !present[id] {
			delete(shelf.rows, id)
		}
	}
	rows := make([]caseRow, 0, len(shelf.rows))
	for _, row := range shelf.rows {
		rows = append(rows, row)
	}
	return rows
}

var caseStates = map[string]string{"running": "leyendo", "paused": "en pausa", "complete": "completa", "budget": "páginas agotadas", "time_budget": "tiempo agotado"}

func (e *Engine) caseRow(c *dossier, info os.FileInfo) caseRow {
	report := c.report()
	formats := []string{"text/markdown", "document/pdf", "table/csv", "data/json"}
	readable, tables := 0, false
	for _, s := range c.Sources {
		if s.State == "readable" {
			readable++
		}
		tables = tables || s.Table != nil
	}
	if !tables {
		formats = slices.DeleteFunc(formats, func(f string) bool { return f == "table/csv" })
	}
	state := caseStates[c.Status]
	if state == "" {
		state = c.Status
	}
	quotes := caseQuotes(c, report)
	parts := []string{fmt.Sprintf("%d páginas leídas", readable), fmt.Sprintf("%d citas", len(quotes)), state}
	row := e.thing("case", c.ID, c.Title, c.Updated, fmt.Sprintf("%d-%d", c.Version, c.Updated), strings.Join(parts, " · "), formats)
	row["scope"] = c.Scope
	return caseRow{modified: info.ModTime(), size: info.Size(), thing: row, scope: c.Scope, quotes: quotes}
}

// caseQuotes is one row per distinct quoted passage of the current edition.
func caseQuotes(c *dossier, report M) []M {
	quotes, seen := []M{}, map[string]bool{}
	for _, row := range report["rows"].([]M) {
		for _, q := range row["citations"].([]excerpt) {
			if seen[q.Ref] || clean(q.Quote) == "" {
				continue
			}
			seen[q.Ref] = true
			s := c.Sources[q.Source]
			quotes = append(quotes, M{"ref": q.Ref, "text": q.Quote, "question": row["question"], "title": s.Title, "url": s.URL, "at": s.At, "publisher": s.Publisher})
		}
	}
	return quotes
}

func (e *Engine) quoteThing(q M, updated int64) M {
	id := strings.TrimPrefix(q["ref"].(string), evidencePrefix)
	title, _ := q["title"].(string)
	if title == "" {
		title, _ = q["url"].(string)
	}
	sum := sha1.Sum([]byte(id))
	return e.thing("evidence", id, clip(clean(q["text"].(string)), 90), updated, "r-"+hex.EncodeToString(sum[:])[:16], title, []string{"quote/json", "text/plain", "link/url"})
}

func (e *Engine) pageThing(c Card) M {
	formats := []string{"link/url"}
	state := "sin leer"
	if n := len(c.Versions); n > 0 {
		state = "leída"
		if n > 1 {
			state = fmt.Sprintf("%d versiones", n)
		}
		if c.Versions[0].Text != "" {
			formats = []string{"page/markdown", "link/url", "text/plain"}
		}
	}
	parts := []string{hostname(c.URL), state}
	if c.Unread {
		parts = append(parts, "ha cambiado")
	}
	if c.Note != "" {
		parts = append(parts, clean(c.Note))
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%s|%d|%s", c.Title, c.Note, len(c.Versions), c.URL)))
	row := e.thing("page", c.ID, c.Title, c.Checked, "r-"+hex.EncodeToString(sum[:])[:16], strings.Join(parts, " · "), formats)
	row["scope"] = c.Scope
	return row
}

func splitThing(uri string) (kind, id string, ok bool) {
	rest, ok := strings.CutPrefix(uri, "hoard://magellan/")
	if !ok {
		return "", "", false
	}
	rest, _, _ = strings.Cut(rest, "#")
	kind, id, ok = strings.Cut(rest, "/")
	if decoded, err := url.PathUnescape(id); err == nil {
		id = decoded
	}
	return kind, id, ok && id != "" && thingKinds()[kind].Kind != ""
}

func (e *Engine) oneThing(kind, id string) M {
	switch kind {
	case "case":
		for _, row := range e.caseRows() {
			if row.thing["uri"] == thingURI("case", id) {
				return row.thing
			}
		}
	case "evidence":
		quote, err := e.resolveEvidence(Request{Ref: evidencePrefix + id})
		if err != nil {
			return nil
		}
		found := quote.(M)
		page := found["source"].(Page)
		return e.quoteThing(M{"ref": evidencePrefix + id, "text": found["quote"], "title": page.Title, "url": page.URL}, page.At)
	case "check":
		if c, err := e.readCheck(id, ""); err == nil {
			return e.checkThing(c)
		}
	case "page":
		e.library.Lock()
		card, ok := e.library.cards[id]
		e.library.Unlock()
		if ok {
			return e.pageThing(card)
		}
	}
	return nil
}

func (e *Engine) things(q url.Values) (int, any) {
	head := M{"ok": true, "v": 1, "app": "magellan", "more": false}
	if uri := q.Get("uri"); uri != "" {
		kind, id, ok := splitThing(uri)
		if !ok {
			return 400, M{"ok": false, "reason": "bad_uri"}
		}
		row := e.oneThing(kind, id)
		if row == nil {
			return 404, M{"ok": false, "reason": "not_found"}
		}
		head["things"] = []M{row}
		return 200, head
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 {
		limit = 100
	}
	limit = min(limit, 500)
	wants := func(kind string) bool {
		if raw := q.Get("kind"); raw != "" && !slices.Contains(strings.Split(raw, ","), kind) {
			return false
		}
		if raw := q.Get("type"); raw != "" {
			return slices.ContainsFunc(strings.Split(raw, ","), func(t string) bool { return strings.Split(t, "/")[0] == thingKinds()[kind].Type })
		}
		return true
	}
	words := strings.Fields(searchText(q.Get("q")))
	since := q.Get("since")
	if at, err := time.Parse(time.RFC3339, since); err == nil {
		since = at.UTC().Format("2006-01-02T15:04:05Z")
	}
	rows := []M{}
	add := func(row M, extra string) {
		if at, _ := row["updated"].(string); since != "" && at < since {
			return
		}
		body := searchText(fmt.Sprint(row["title"], " ", row["summary"], " ", extra))
		for _, word := range words {
			if !strings.Contains(body, word) {
				return
			}
		}
		rows = append(rows, row)
	}
	if wants("case") || wants("evidence") {
		for _, c := range e.caseRows() {
			if wants("case") {
				add(c.thing, c.scope)
			}
			if wants("evidence") {
				for _, quote := range c.quotes {
					at := int64(0)
					if when, err := time.Parse("2006-01-02T15:04:05Z", fmt.Sprint(c.thing["updated"])); err == nil {
						at = when.Unix()
					}
					add(e.quoteThing(quote, at), fmt.Sprint(quote["text"], " ", quote["question"]))
				}
			}
		}
	}
	if wants("check") {
		for _, c := range e.checkRows("") {
			add(e.checkThing(c), clip(c.Text, 20000))
		}
	}
	if wants("page") {
		e.library.Lock()
		for _, card := range e.library.cards {
			add(e.pageThing(card), card.Note+" "+card.URL)
		}
		e.library.Unlock()
	}
	sort.SliceStable(rows, func(i, j int) bool { return fmt.Sprint(rows[i]["updated"]) > fmt.Sprint(rows[j]["updated"]) })
	if len(rows) > limit {
		rows, head["more"] = rows[:limit], true
	}
	head["things"] = rows
	return 200, head
}

func label(es, en string) M { return M{"es": es, "en": en} }
func facts(rows ...any) M {
	items := []M{}
	for i := 0; i+2 < len(rows); i += 3 {
		if text := fmt.Sprint(rows[i+2]); text != "" && text != "0" {
			items = append(items, M{"label": label(rows[i].(string), rows[i+1].(string)), "value": clip(text, 300)})
		}
	}
	return M{"as": "facts", "items": items}
}
func textBlock(text, format string) M {
	short := clip(text, 6000)
	return M{"as": "text", "text": short, "format": format, "truncated": short != text}
}
func spanishDay(seconds int64) string {
	if seconds <= 0 {
		return ""
	}
	return time.Unix(seconds, 0).Format("02-01-2006 15:04")
}

func (e *Engine) thingPreview(uri string) (int, any) {
	kind, id, ok := splitThing(uri)
	if !ok {
		return 400, M{"ok": false, "reason": "bad_uri"}
	}
	row := e.oneThing(kind, id)
	if row == nil {
		return 404, M{"ok": false, "reason": "not_found"}
	}
	blocks := []M{}
	switch kind {
	case "case":
		var c dossier
		if e.loadRecord("cases", id, &c) != nil {
			return 404, M{"ok": false, "reason": "not_found"}
		}
		blocks = append(blocks, textBlock(caseMarkdown(&c), "markdown"))
		sources := [][]string{}
		for _, s := range c.Sources {
			sources = append(sources, []string{first(s.Title, s.URL), s.Publisher, map[bool]string{true: "leída", false: s.State}[s.State == "readable"]})
		}
		if len(sources) > 0 {
			blocks = append(blocks, M{"as": "table", "columns": []string{"Página", "Publica", "Lectura"}, "rows": sources[:min(50, len(sources))], "total": len(sources)})
		}
		blocks = append(blocks, facts("Edición", "Edition", c.Version, "Actualizada", "Updated", spanishDay(c.Updated), "Se vigila cada", "Watched every", minutesText(c.Watch), "Colección", "Collection", c.Scope))
	case "check":
		c, err := e.readCheck(id, "")
		if err != nil {
			return 404, M{"ok": false, "reason": "not_found"}
		}
		n := c.counts()
		blocks = append(blocks, facts("No coinciden", "Differ", n["differs"], "Coinciden", "Agree", n["supported"], "Sin decidir", "Undecided", n["unclear"], "Sin fuente", "No source", n["missing"], "Actualizado", "Updated", spanishDay(c.Updated)), textBlock(c.markdown(), "markdown"))
	case "evidence":
		quote, _ := e.resolveEvidence(Request{Ref: evidencePrefix + id})
		found := quote.(M)
		page := found["source"].(Page)
		blocks = append(blocks, textBlock(found["quote"].(string), "plain"), M{"as": "link", "url": page.URL, "title": first(page.Title, page.URL), "site": hostname(page.URL)},
			facts("Leída", "Read", spanishDay(page.At), "Página", "Page", found["page"], "Edición", "Edition", found["version"]))
	case "page":
		e.library.Lock()
		card := e.library.cards[id]
		e.library.Unlock()
		if len(card.Versions) > 0 && card.Versions[0].Text != "" {
			blocks = append(blocks, textBlock(card.Versions[0].Text, "markdown"))
		}
		blocks = append(blocks, M{"as": "link", "url": card.URL, "title": first(card.Title, card.URL), "site": hostname(card.URL)},
			facts("Leída", "Read", spanishDay(card.Checked), "Se vigila cada", "Watched every", minutesText(card.Minutes), "Nota", "Note", card.Note, "Colección", "Collection", card.Scope))
	}
	return 200, M{"ok": true, "v": 1, "uri": row["uri"], "title": row["title"], "type": row["type"], "revision": row["revision"], "summary": row["summary"], "updated": row["updated"], "blocks": blocks}
}

func minutesText(minutes int) string {
	switch {
	case minutes <= 0:
		return ""
	case minutes%1440 == 0:
		return fmt.Sprintf("%d días", minutes/1440)
	case minutes%60 == 0:
		return fmt.Sprintf("%d h", minutes/60)
	}
	return fmt.Sprintf("%d min", minutes)
}
func first(values ...string) string {
	for _, value := range values {
		if clean(value) != "" {
			return value
		}
	}
	return ""
}

// caseMarkdown is the report as a text that keeps the address of every quote.
func caseMarkdown(c *dossier) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", clean(c.Title))
	states := map[string]string{"matched": "Con citas", "partial": "Solo indicios", "missing": "Sin respuesta", "review": "Las fuentes difieren"}
	used := map[int]bool{}
	for _, row := range c.report()["rows"].([]M) {
		question := clean(fmt.Sprint(row["question"]))
		if row["kind"] == "page" {
			index := slices.IndexFunc(c.Sources, func(s source) bool { return s.URL == question })
			if index >= 0 {
				question = first(c.Sources[index].Title, question)
			}
		}
		fmt.Fprintf(&b, "\n## %s\n\n", question)
		quotes := row["citations"].([]excerpt)
		if state := states[fmt.Sprint(row["status"])]; state != "" && state != "Con citas" || len(quotes) == 0 {
			fmt.Fprintf(&b, "%s.\n\n", first(state, "Sin citas"))
		}
		for _, q := range quotes {
			s := c.Sources[q.Source]
			used[q.Source] = true
			fmt.Fprintf(&b, "> %s\n>\n> [%s](%s)\n\n", strings.ReplaceAll(strings.TrimSpace(q.Quote), "\n", "\n> "), first(clean(s.Title), hostname(s.URL)), s.URL)
		}
	}
	rest := []string{}
	for i, s := range c.Sources {
		if !used[i] && s.State == "readable" {
			rest = append(rest, fmt.Sprintf("- [%s](%s)", first(clean(s.Title), hostname(s.URL)), s.URL))
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(&b, "\n## También leído\n\n%s\n", strings.Join(rest, "\n"))
	}
	return strings.TrimSpace(b.String()) + "\n"
}

func (e *Engine) exportThing(ctx context.Context, kind, id, format string) (*material, error) {
	switch kind {
	case "case":
		var c dossier
		if e.loadRecord("cases", id, &c) != nil {
			return nil, nil
		}
		switch format {
		case "text/markdown":
			return &material{Text: caseMarkdown(&c)}, nil
		case "data/json":
			return &material{JSON: c.report()}, nil
		case "table/csv":
			for _, s := range c.Sources {
				var page Page
				if s.Table == nil || e.loadRecord("evidence", s.Snapshot, &page) != nil || page.Table == nil || len(page.Table.Rows) == 0 {
					continue
				}
				var b strings.Builder
				w := csv.NewWriter(&b)
				_ = w.WriteAll(page.Table.Rows)
				return &material{Text: b.String(), Title: first(page.Table.Caption, c.Title)}, nil
			}
			return nil, nil
		case "document/pdf":
			target := filepath.Join(e.dir, "exports", fmt.Sprintf("%s-%d-%d.pdf", c.ID, c.Version, c.Updated))
			if _, err := os.Stat(target); err != nil {
				printed, err := e.printReport(ctx, Request{Op: "report", ID: c.ID, Scope: c.Scope, Version: c.Version})
				if err != nil {
					return nil, err
				}
				data, err := base64.StdEncoding.DecodeString(printed.(M)["pdf"].(string))
				if err != nil {
					return nil, err
				}
				if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
					return nil, err
				}
				if err = os.WriteFile(target, data, 0600); err != nil {
					return nil, err
				}
			}
			return &material{Path: target}, nil
		}
	case "check":
		c, err := e.readCheck(id, "")
		if err != nil {
			return nil, nil
		}
		if format == "table/csv" {
			return &material{Text: c.csv()}, nil
		}
		return &material{Text: c.markdown()}, nil
	case "evidence":
		quote, err := e.resolveEvidence(Request{Ref: evidencePrefix + id})
		if err != nil {
			return nil, nil
		}
		found := quote.(M)
		page := found["source"].(Page)
		switch format {
		case "quote/json":
			return &material{JSON: M{"uri": evidencePrefix + id, "title": first(clean(page.Title), hostname(page.URL)), "text": found["quote"], "url": page.URL,
				"locator": M{"start": found["start"], "end": found["end"], "page": found["page"]}, "read_at": isoTime(page.At)}}, nil
		case "text/plain":
			return &material{Text: found["quote"].(string)}, nil
		case "link/url":
			return &material{URL: page.URL}, nil
		}
	case "page":
		e.library.Lock()
		card, ok := e.library.cards[id]
		e.library.Unlock()
		if !ok {
			return nil, nil
		}
		if format == "link/url" {
			return &material{URL: card.URL}, nil
		}
		if len(card.Versions) == 0 || card.Versions[0].Text == "" {
			return nil, nil
		}
		if format == "page/markdown" {
			return &material{Text: fmt.Sprintf("# %s\n\n%s\n\n[%s](%s)\n", first(clean(card.Title), hostname(card.URL)), strings.TrimSpace(card.Versions[0].Text), hostname(card.URL), card.URL)}, nil
		}
		return &material{Text: card.Versions[0].Text}, nil
	}
	return nil, nil
}

var mimes = map[string]string{"text/markdown": "text/markdown; charset=utf-8", "page/markdown": "text/markdown; charset=utf-8", "text/plain": "text/plain; charset=utf-8",
	"document/pdf": "application/pdf", "table/csv": "text/csv; charset=utf-8", "link/url": "text/uri-list; charset=utf-8"}
var endings = map[string]string{"text/markdown": "md", "page/markdown": "md", "text/plain": "txt", "document/pdf": "pdf", "table/csv": "csv", "link/url": "url"}

func chooseFormat(kind, wanted string) (string, bool) {
	formats := thingKinds()[kind].Formats
	if wanted == "" {
		return formats[0], true
	}
	for _, want := range strings.Split(wanted, ",") {
		for _, have := range formats {
			if have == want || !strings.Contains(want, "/") && strings.HasPrefix(have, want+"/") || want == "text/plain" && have == "text/markdown" && !slices.Contains(formats, "text/plain") {
				return have, true
			}
		}
	}
	return "", false
}

func (e *Engine) materialRoute(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind, id, ok := splitThing(q.Get("uri"))
	if !ok {
		send(w, 400, M{"ok": false, "reason": "bad_uri"})
		return
	}
	format, ok := chooseFormat(kind, q.Get("type"))
	if !ok {
		send(w, 406, M{"ok": false, "reason": "no_format", "formats": thingKinds()[kind].Formats})
		return
	}
	row := e.oneThing(kind, id)
	made, err := (*material)(nil), error(nil)
	if row != nil {
		made, err = e.exportThing(r.Context(), kind, id, format)
	}
	if err != nil {
		send(w, 500, M{"ok": false, "reason": "error", "error": err.Error()})
		return
	}
	if made == nil {
		send(w, 404, M{"ok": false, "reason": "not_found"})
		return
	}
	title := first(made.Title, row["title"].(string))
	ending := endings[format]
	if ending == "" {
		ending = "json"
	}
	name := strings.TrimSpace(clip(strings.Map(func(c rune) rune {
		if c < 32 || strings.ContainsRune(`<>:|?*/\"`, c) {
			return ' '
		}
		return c
	}, title), 120)) + "." + ending
	out := M{"ok": true, "v": 1, "uri": row["uri"], "revision": row["revision"], "type": format, "title": title, "name": name,
		"src": "/api/family/material?uri=" + url.QueryEscape(q.Get("uri")) + "&type=" + url.QueryEscape(format) + "&raw=1"}
	var body []byte
	switch {
	case made.Path != "":
		if body, err = os.ReadFile(made.Path); err != nil {
			send(w, 404, M{"ok": false, "reason": "not_found"})
			return
		}
		out["path"] = made.Path
	case made.URL != "":
		out["url"], body = made.URL, []byte(made.URL)
	case made.JSON != nil:
		out["json"] = made.JSON
		body, _ = json.Marshal(made.JSON)
	default:
		out["text"], body = made.Text, []byte(made.Text)
	}
	out["bytes"] = len(body)
	if raw := q.Get("raw"); raw != "1" && raw != "true" {
		send(w, 200, out)
		return
	}
	kindOf := mimes[format]
	if kindOf == "" {
		kindOf = "application/json"
	}
	w.Header().Set("Content-Type", kindOf)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("X-Material-Type", format)
	_, _ = w.Write(body)
}

func (e *Engine) familyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/family/things", func(w http.ResponseWriter, r *http.Request) {
		status, body := e.things(r.URL.Query())
		send(w, status, body)
	})
	mux.HandleFunc("GET /api/family/things/preview", func(w http.ResponseWriter, r *http.Request) {
		status, body := e.thingPreview(r.URL.Query().Get("uri"))
		send(w, status, body)
	})
	mux.HandleFunc("GET /api/family/material", e.materialRoute)
}
