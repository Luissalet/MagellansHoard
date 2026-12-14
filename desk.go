package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
)

type Step struct {
	Ref    string `json:"ref,omitempty"`
	Op     string `json:"op"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Value  string `json:"value"`
	Expect string `json:"expect"`
}
type desk struct {
	files sync.RWMutex
	sync.Mutex
	active map[string]context.CancelFunc
}
type candidate struct {
	URL    string `json:"url"`
	Engine string `json:"engine"`
	Depth  int    `json:"depth"`
}
type source struct {
	Related []overlap `json:"similar_to,omitempty"`
	Page
	Engine    string `json:"engine"`
	Publisher string `json:"publisher"`
	Duplicate string `json:"duplicate_of,omitempty"`
	Facts     []Fact `json:"facts,omitempty"`
}
type Fact struct {
	Field string `json:"field"`
	Quote string `json:"quote"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}
type dossier struct {
	Timing     caseClock     `json:"timing"`
	Findings   []Finding     `json:"findings,omitempty"`
	Deltas     []Delta       `json:"deltas,omitempty"`
	Deliveries []Destination `json:"deliveries,omitempty"`
	Stop       string        `json:"stop_reason,omitempty"`
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Scope      string        `json:"scope"`
	Status     string        `json:"status"`
	Updated    int64         `json:"updated"`
	Plan       Request       `json:"plan"`
	Queue      []candidate   `json:"queue,omitempty"`
	Sources    []source      `json:"sources"`
	Queries    []string      `json:"searches,omitempty"`
	Issues     []string      `json:"issues,omitempty"`
	Previous   []source      `json:"previous,omitempty"`
	Changes    []string      `json:"changes,omitempty"`
	Watch      int           `json:"minutes"`
	Version    int           `json:"version"`
}

var recordID = regexp.MustCompile("^[0-9a-f]{48}$")

func (e *Engine) store(kind, id string, value any) error {
	dir := filepath.Join(e.dir, kind)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(b)
	closed := temp.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	e.desk.files.Lock()
	defer e.desk.files.Unlock()
	return os.Rename(temp.Name(), filepath.Join(dir, id+".json"))
}
func (e *Engine) loadRecord(kind, id string, out any) error {
	if !recordID.MatchString(id) {
		return fmt.Errorf("invalid record")
	}
	e.desk.files.RLock()
	b, err := os.ReadFile(filepath.Join(e.dir, kind, id+".json"))
	e.desk.files.RUnlock()
	if err != nil {
		return fmt.Errorf("record unavailable")
	}
	return json.Unmarshal(b, out)
}
func (e *Engine) cases(scope string) []M {
	rows := []M{}
	entries, _ := os.ReadDir(filepath.Join(e.dir, "cases"))
	for _, file := range entries {
		id := strings.TrimSuffix(file.Name(), ".json")
		var c dossier
		if e.loadRecord("cases", id, &c) != nil || c.Scope != scope {
			continue
		}
		if c.Status == "running" && e.desk.active[id] == nil {
			c.interrupted()
		}
		rows = append(rows, M{"id": id, "title": c.Title, "status": c.Status, "updated": c.Updated, "minutes": c.Watch, "count": len(c.Sources), "changes": len(c.Changes)})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i]["updated"].(int64) > rows[j]["updated"].(int64) })
	return rows
}
func (e *Engine) saveCase(c *dossier) error {
	c.Findings = c.contrast()
	c.Updated = time.Now().Unix()
	return e.store("cases", c.ID, c)
}
func (e *Engine) caseAction(ctx context.Context, r Request) (any, error) {
	if r.Op == "recall" {
		return e.recallCase(ctx, r)
	}
	if r.Op == "report" && r.Value == "pdf" {
		return e.printReport(ctx, r)
	}
	d := &e.desk
	d.Lock()
	defer d.Unlock()
	if r.Scope == "" {
		r.Scope = "personal"
	}
	if !alias.MatchString(r.Scope) {
		return nil, fmt.Errorf("invalid collection")
	}
	if r.Op == "list" {
		return M{"items": e.cases(r.Scope)}, nil
	}
	var c dossier
	if r.Seconds < 0 || r.Seconds > defaultSeconds {
		return nil, fmt.Errorf("usa de 1 a 480 segundos")
	}
	if r.Op == "start" {
		if len(r.Schema) > 0 {
			if err := validateFields(r.Schema); err != nil {
				return nil, err
			}
		}
		if _, err := routes(r); err != nil {
			return nil, err
		}
		if r.Query != "" {
			r.Queries = append([]string{r.Query}, r.Queries...)
		}
		if len(r.Queries) > 5 || len(r.URLs) > 30 || len(r.Fields) > 12 || len(r.Queries)+len(r.URLs) == 0 {
			return nil, fmt.Errorf("provide 1–5 queries or 1–30 addresses and up to 12 fields")
		}
		for _, q := range append(append([]string{}, r.Queries...), r.Fields...) {
			if clean(q) == "" || len(q) > 1000 {
				return nil, fmt.Errorf("invalid field or query")
			}
		}
		for _, u := range r.URLs {
			if !r.allowsSource(u) {
				return nil, fmt.Errorf("address outside allowed domains")
			}
			if _, ok := valid(u); !ok {
				return nil, fmt.Errorf("public URLs only")
			}
		}
		if r.Budget < 1 {
			r.Budget = 8
		}
		r.Budget = min(30, r.Budget)
		r.Depth = max(0, min(3, r.Depth))
		title := clean(r.Title)
		if title == "" {
			title = clean(strings.Join(r.Queries, " "))
		}
		if title == "" {
			title = r.URLs[0]
		}
		plan := Request{IncludeDomains: r.IncludeDomains, ExcludeDomains: r.ExcludeDomains, Schema: r.Schema, Languages: r.Languages, Prefer: r.Prefer, Channels: r.Channels, Page: r.Page, Queries: r.Queries, URLs: r.URLs, Fields: r.Fields, Source: r.Source, Domain: r.Domain, Exclude: r.Exclude, Days: r.Days, Tier: r.Tier, OCR: r.OCR, Depth: r.Depth, Budget: r.Budget, Exact: r.Exact}
		c = dossier{ID: randomID(), Title: clip(title, 180), Scope: r.Scope, Plan: plan, Sources: []source{}, Version: 1}
		for _, u := range r.URLs {
			c.enqueue(candidate{u, "direct", 0})
		}
		if r.Revision != "" {
			r.Revisions = []string{r.Revision}
		}
		if len(r.Revisions) > 0 {
			if len(r.Revisions) != len(r.URLs) || len(c.Queue) != len(r.URLs) || len(r.URLs) > r.Budget {
				return nil, fmt.Errorf("each capture needs a distinct URL, matching revision and available page budget")
			}
			for i, revision := range r.Revisions {
				page, err := e.snapshot(revision, r.URLs[i])
				if err != nil {
					return nil, err
				}
				if err = e.addSource(&c, c.Queue[0], page); err != nil {
					return nil, err
				}
				c.Queue = c.Queue[1:]
			}
		}
	} else {
		if e.loadRecord("cases", r.ID, &c) != nil || c.Scope != r.Scope {
			return nil, fmt.Errorf("unknown investigation")
		}
		running := d.active[c.ID] != nil
		if !running && c.Status == "running" {
			c.interrupted()
		}
		switch r.Op {
		case "report":
			if r.Version != 0 && r.Version != c.Version {
				var prior dossier
				if r.Version < 1 || r.Version > c.Version || e.loadRecord("history", versionKey(c.ID, r.Version), &prior) != nil || prior.Scope != c.Scope || prior.ID != c.ID || prior.Version != r.Version {
					return nil, fmt.Errorf("edition unavailable")
				}
				c = prior
			}
			if c.Status == "running" {
				return nil, fmt.Errorf("wait for a checkpoint")
			}
			if err := validateContext(r.ContextChars); err != nil {
				return nil, err
			}
			report := c.report()
			if r.ContextChars > 0 {
				compactReport(report, r.ContextChars)
			}
			return report, nil
		case "brief":
			return M{"timing": c.clockAt(time.Now().UnixMilli()), "budget": c.Plan.Budget, "time_budget_s": c.Plan.Seconds, "id": c.ID, "version": c.Version, "status": c.Status, "stop_reason": c.Stop, "read": len(c.Sources), "pending": len(c.Queue), "findings": c.Findings, "changes": c.Changes, "issues": c.Issues}, nil
		case "get":
			c.Timing = c.clockAt(time.Now().UnixMilli())
			return c, nil
		case "pause":
			if running {
				d.active[c.ID]()
			}
			return M{"pausing": running}, nil
		case "source":
			var p Page
			if e.loadRecord("evidence", r.Revision, &p) != nil || p.Snapshot != r.Revision {
				return nil, fmt.Errorf("evidence unavailable")
			}
			var authorized bool
			for _, s := range c.Sources {
				if s.Snapshot == r.Revision {
					authorized = true
					break
				}
			}
			if !authorized {
				var historic dossier
				if r.Index <= 0 || r.Index >= c.Version || e.loadRecord("history", versionKey(c.ID, r.Index), &historic) != nil {
					return nil, fmt.Errorf("specify the archived version")
				}
				for _, s := range historic.Sources {
					if s.Snapshot == r.Revision {
						authorized = true
						break
					}
				}
			}
			if !authorized {
				return nil, fmt.Errorf("unknown edition")
			}
			p.window(r.TextOffset, 48000)
			return p, nil
		case "history":
			var old dossier
			if r.Index <= 0 || r.Index >= c.Version || e.loadRecord("history", versionKey(c.ID, r.Index), &old) != nil {
				return nil, fmt.Errorf("edition unavailable")
			}
			return old, nil
		}
		if running {
			return nil, fmt.Errorf("pause or finish this investigation first")
		}
		switch r.Op {
		case "preview", "send":
			return e.delivery(ctx, &c, r)
		case "watch":
			if r.Minutes != 0 && (r.Minutes < 15 || r.Minutes > 43200) {
				return nil, fmt.Errorf("interval between 15 and 43200 minutes or 0")
			}
			c.Watch = r.Minutes
			return c, e.saveCase(&c)
		case "refresh":
			prior := c
			prior.Previous = nil
			if err := e.store("history", versionKey(c.ID, c.Version), prior); err != nil {
				return nil, err
			}
			c.Previous = c.Sources
			c.Version++
			c.Timing = caseClock{}
			c.Sources = []source{}
			c.Queue = nil
			c.Issues = nil
			c.Changes = nil
			c.Deltas = nil
			c.Queries = nil
			for _, s := range c.Previous {
				c.enqueue(candidate{s.URL, s.Engine, 0})
			}
			for _, u := range c.Plan.URLs {
				c.enqueue(candidate{u, "direct", 0})
			}
		case "extend":
			if err := e.extend(&c, r); err != nil {
				return nil, err
			}
		case "resume":
			if r.Version != 0 && r.Version != c.Version {
				return nil, fmt.Errorf("edición cambiada")
			}
			if c.Status != "paused" {
				return nil, fmt.Errorf("only paused investigations resume")
			}
		default:
			return nil, fmt.Errorf("invalid investigation action")
		}
	}
	if len(d.active) >= 3 {
		return nil, fmt.Errorf("three investigations running")
	}
	if d.active == nil {
		d.active = map[string]context.CancelFunc{}
	}
	if r.Seconds > 0 {
		c.Plan.Seconds = r.Seconds
	}
	c.begin()
	c.Stop = ""
	c.Status = "running"
	if err := e.saveCase(&c); err != nil {
		return nil, err
	}
	work, cancel := context.WithDeadline(context.Background(), time.UnixMilli(c.Timing.Deadline))
	d.active[c.ID] = cancel
	result := M{"id": c.ID, "status": c.Status, "version": c.Version, "timing": c.Timing}
	go e.runCase(work, c)
	return result, nil
}
func versionKey(id string, n int) string { return digest(fmt.Sprintf("%s/%d", id, n))[:48] }
func (c *dossier) enqueue(h candidate) {
	key := identity(h.URL)
	if key == "" || len(c.Queue) >= 100 || !c.Plan.allowsSource(h.URL) {
		return
	}
	for _, p := range c.Sources {
		if identity(p.URL) == key {
			return
		}
	}
	for _, p := range c.Queue {
		if identity(p.URL) == key {
			return
		}
	}
	c.Queue = append(c.Queue, h)
}
func publisher(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if d, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return d
	}
	return host
}
func (e *Engine) addSource(c *dossier, h candidate, p Page) error {
	c.Plan.checkSource(&p)
	if p.State == "readable" && h.Depth < c.Plan.Depth {
		links := append([]Hit{}, p.Links...)
		terms := strings.Fields(searchText(strings.Join(c.Plan.Queries, " ")))
		sort.SliceStable(links, func(i, j int) bool { return scoreLink(links[i], terms) > scoreLink(links[j], terms) })
		for _, link := range links {
			if strings.EqualFold(hostname(p.Final), link.Host) && identity(p.URL) != identity(link.URL) {
				c.enqueue(candidate{link.URL, "link", h.Depth + 1})
			}
		}
	}
	p.Links = nil
	var facts []Fact
	if p.State == "readable" || p.State == "visual" {
		p.TextSHA = digest(p.Text)
		p.TextLength = len([]rune(p.Text))
		table := ""
		if p.Table != nil {
			table = p.Table.Revision
		}
		p.Snapshot = digest(table + c.ID + fmt.Sprint(c.Version) + p.URL + p.TextSHA + p.ImageSHA + p.FileSHA + p.CaptionSHA)[:48]
		if err := e.store("evidence", p.Snapshot, p); err != nil {
			return err
		}
		p.find(c.Plan.Queries, c.Plan.Exact)
		for _, field := range c.Plan.Fields {
			f, ok := extractFact(p.Text, field)
			if ok {
				facts = append(facts, f)
			}
		}
	}
	p.Image = ""
	p.tableSummary()
	p.window(0, 320)
	item := source{Page: p, Engine: h.Engine, Publisher: publisher(p.Final), Facts: facts}
	for _, s := range c.Sources {
		if p.TextSHA != "" && ((p.TextLength > 0 && p.TextSHA == s.TextSHA) || (p.ImageSHA != "" && p.ImageSHA == s.ImageSHA) || identity(p.Final) == identity(s.Final)) {
			item.Duplicate = s.URL
			break
		}
	}
	c.Sources = append(c.Sources, item)
	return nil
}
func extractFact(text, field string) (Fact, bool) {
	// Return only literal lines. Missing labels have no inferred value.
	at := 0
	for line := range strings.SplitSeq(text, "\n") {
		if strings.Contains(searchText(line), searchText(field)) {
			pos := strings.Index(searchText(line), searchText(field))
			lo := max(0, len([]rune(searchText(line)[:pos]))-80)
			lineRunes := []rune(line)
			if lo >= len(lineRunes) {
				break
			}
			quote := clip(string(lineRunes[lo:]), 400)
			return Fact{field, quote, at + lo, at + lo + len([]rune(quote))}, true
		}
		at += len([]rune(line)) + 1
	}
	return Fact{}, false
}
func (c *dossier) gaps() []string {
	var missing []string
	for i, q := range c.Plan.Queries {
		found := false
		for _, s := range c.Sources {
			for _, p := range s.Passages {
				if p.Query == i+1 && p.Kind != "partial" {
					found = true
				}
			}
		}
		if !found {
			missing = append(missing, q)
		}
	}
	return missing
}
func (e *Engine) discover(ctx context.Context, c *dossier, qs []string) {
	var wg sync.WaitGroup
	rows := make([]Results, len(qs))
	for i, q := range qs {
		wg.Go(func() {
			r := c.Plan
			r.Query = q
			r.Limit = 16
			r.Fresh = c.Version > 1
			row, err := e.search(ctx, r)
			if err != nil {
				row.Errors = map[string]string{"search": err.Error()}
			}
			rows[i] = row
		})
	}
	wg.Wait()
	if ctx.Err() != nil {
		return
	}
	c.Queries = append(c.Queries, qs...)
	excluded := combinedExclusions(rows)
	canonical := videoAliases(rows)
	seen := map[string]bool{}
	for _, p := range c.Sources {
		seen[p.Publisher] = true
	}
	var extra []candidate
	for rank := 0; rank < 16; rank++ {
		for i, row := range rows {
			if rank == 0 {
				for k, v := range row.Errors {
					c.Issues = append(c.Issues, clip(fmt.Sprintf("%s · %s · %s", qs[i], k, v), 250))
				}
			}
			if rank >= len(row.Hits) {
				continue
			}
			if excluded.rejects(row.Hits[rank]) {
				continue
			}
			h := canonical(row.Hits[rank])
			group := publisher(h.URL)
			pick := candidate{h.URL, h.Engine, 0}
			if seen[group] {
				extra = append(extra, pick)
			} else {
				seen[group] = true
				c.enqueue(pick)
			}
		}
	}
	for _, pick := range extra {
		c.enqueue(pick)
	}
}
func (e *Engine) runCase(ctx context.Context, c dossier) {
	d := &e.desk
	elapsed := c.Timing.Elapsed
	defer func() {
		c.Timing.Elapsed = elapsed + max(int64(0), time.Now().UnixMilli()-c.Timing.Started)
		d.Lock()
		defer d.Unlock()
		if c.Status == "running" {
			c.Stop = "checkpoint"
			if ctx.Err() == context.DeadlineExceeded {
				c.Stop = "time_budget"
			} else if ctx.Err() != nil {
				c.Stop = "paused"
			}
			c.Status = "paused"
		}
		if err := e.saveCase(&c); err != nil {
			fmt.Println("case checkpoint unavailable")
		}
		d.active[c.ID]()
		delete(d.active, c.ID)
	}()
	if len(c.Queries) == 0 && len(c.Plan.Queries) > 0 && len(c.Plan.URLs) == 0 {
		e.discover(ctx, &c, c.Plan.Queries)
	}
	for ctx.Err() == nil && len(c.Sources) < c.Plan.Budget {
		if len(c.Plan.URLs) == 0 && len(c.Queries) == len(c.Plan.Queries) && (len(c.Queue) == 0 || len(c.Sources) >= max(1, c.Plan.Budget/2)) {
			gaps := c.gaps()
			if len(gaps) > 0 {
				for i, q := range gaps {
					gaps[i] = q + " " + strings.Join(c.Plan.Fields, " ") + " primary source"
				}
				old := c.Queue
				c.Queue = nil
				e.discover(ctx, &c, gaps)
				for _, p := range old {
					c.enqueue(p)
				}
			}
		}
		n := min(3, len(c.Queue), c.Plan.Budget-len(c.Sources))
		if n == 0 {
			break
		}
		pages := make([]Page, n)
		finished := make([]bool, n)
		var wg sync.WaitGroup
		for i, h := range c.Queue[:n] {
			wg.Go(func() {
				page, err := e.read(ctx, Request{URL: h.URL, Tier: c.Plan.Tier, Fresh: c.Version > 1, OCR: c.Plan.OCR, exploring: h.Depth < c.Plan.Depth})
				if err != nil {
					page = Page{URL: h.URL, State: "unavailable", Error: err.Error()}
				}
				pages[i] = page
				finished[i] = ctx.Err() == nil
			})
		}
		wg.Wait()
		// Keep finished pages even if another read in the batch was cancelled.
		for i, removed := 0, 0; i < n; i++ {
			if !finished[i] {
				continue
			}
			pos := i - removed
			if err := e.addSource(&c, c.Queue[pos], pages[i]); err != nil {
				c.Issues = append(c.Issues, "snapshot write failed")
				return
			}
			c.Queue = append(c.Queue[:pos], c.Queue[pos+1:]...)
			removed++
		}
		if ctx.Err() != nil {
			return
		}
		if err := e.saveCase(&c); err != nil {
			return
		}
	}
	if ctx.Err() != nil {
		return
	}
	e.compareSources(&c)
	c.Status = "complete"
	c.Stop = "exhausted"
	if len(c.Queue) > 0 {
		c.Stop = "budget"
		c.Status = "partial"
	}
	for _, f := range c.contrast() {
		if f.Kind == "field" && (f.Status == "missing" || f.Status == "review") {
			c.Status = "partial"
		}
	}
	for _, q := range c.gaps() {
		c.Issues = append(c.Issues, "Sin coincidencia completa · "+q)
		c.Status = "partial"
	}
	var readable int
	for _, s := range c.Sources {
		if s.Trimmed {
			c.Status = "partial"
		}
		if s.State == "readable" {
			readable++
		}
		for _, old := range c.Previous {
			if old.URL != s.URL {
				continue
			}
			if old.State != s.State {
				c.changed(old, s, "estado", old.State, s.State)
				continue
			}
			if len(c.Plan.Fields) == 0 && len(c.Plan.Queries) == 0 {
				c.changed(old, s, "texto", old.TextSHA, s.TextSHA)
			}
			for _, f := range c.Plan.Fields {
				c.changed(old, s, f, value(old.Facts, f), value(s.Facts, f))
			}
			for i, q := range c.Plan.Queries {
				excerpt := func(x source) string {
					for _, p := range x.Passages {
						if p.Query == i+1 {
							return p.Text
						}
					}
					return ""
				}
				c.changed(old, s, q, excerpt(old), excerpt(s))
			}
		}
	}
	if readable == 0 || readable < len(c.Sources) {
		c.Status = "partial"
	}
	c.Previous = nil
}
func value(facts []Fact, field string) string {
	for _, v := range facts {
		if v.Field == field {
			return v.Quote
		}
	}
	return ""
}
func (e *Engine) monitor(ctx context.Context, now time.Time) {
	files, _ := os.ReadDir(filepath.Join(e.dir, "cases"))
	for _, file := range files {
		var c dossier
		if e.loadRecord("cases", strings.TrimSuffix(file.Name(), ".json"), &c) == nil && c.Watch > 0 && (c.Status == "complete" || c.Status == "partial") && now.Unix()-c.Updated >= int64(c.Watch*60) {
			e.caseAction(ctx, Request{Op: "refresh", Scope: c.Scope, ID: c.ID})
		}
	}
}

func hostname(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}
