package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Revision struct {
	Trimmed bool     `json:"source_truncated,omitempty"`
	At      int64    `json:"at"`
	State   string   `json:"state"`
	Final   string   `json:"final_url"`
	Text    string   `json:"text"`
	Added   []string `json:"added,omitempty"`
	Removed []string `json:"removed,omitempty"`
}
type Card struct {
	ID       string     `json:"id"`
	Scope    string     `json:"scope"`
	URL      string     `json:"url"`
	Title    string     `json:"title"`
	Note     string     `json:"note"`
	Minutes  int        `json:"minutes"`
	Checked  int64      `json:"checked"`
	Unread   bool       `json:"unread"`
	Last     string     `json:"last_attempt"`
	Versions []Revision `json:"versions"`
}
type Library struct {
	sync.Mutex
	cards map[string]Card
	busy  map[string]bool
}

func randomID() string { var b [24]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (e *Engine) load() error {
	l := &e.library
	l.cards = map[string]Card{}
	l.busy = map[string]bool{}
	return filepath.WalkDir(filepath.Join(e.dir, "pages"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var c Card
		if err = json.Unmarshal(b, &c); err != nil {
			return err
		}
		if c.ID+".json" != d.Name() || !alias.MatchString(c.ID) {
			return fmt.Errorf("invalid record")
		}
		l.cards[c.ID] = c
		return nil
	})
}
func (e *Engine) write(c Card) error {
	file := filepath.Join(e.dir, "pages", c.ID+".json")
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err = os.WriteFile(file+".tmp", data, 0600); err != nil {
		return err
	}
	if err = os.Rename(file+".tmp", file); err != nil {
		return err
	}
	e.library.cards[c.ID] = c
	return nil
}
func diff(a, b string) []string {
	seen := map[string]bool{}
	for _, s := range strings.Split(a, "\n") {
		seen[clean(s)] = true
	}
	var d []string
	for _, s := range strings.Split(b, "\n") {
		s = clean(s)
		if s != "" && !seen[s] {
			d = append(d, clip(s, 450))
			seen[s] = true
		}
		if len(d) >= 15 {
			break
		}
	}
	return d
}
func observe(c Card, p Page) Card {
	c.Checked = p.At
	c.Last = p.State
	// An error, login challenge or empty shell is not evidence that a page disappeared.
	switch p.State {
	case "readable", "missing", "redirect", "suspect":
	default:
		return c
	}
	v := Revision{Trimmed: p.Trimmed, At: p.At, State: p.State, Final: p.Final, Text: p.Text}
	if len(c.Versions) > 0 {
		last := c.Versions[0]
		if last.State == v.State && last.Final == v.Final && last.Text == v.Text {
			return c
		}
		c.Unread = true
		v.Added = diff(last.Text, v.Text)
		v.Removed = diff(v.Text, last.Text)
	}
	if c.Title == "" || c.Title == c.URL {
		if p.Title != "" {
			c.Title = p.Title
		}
	}
	c.Versions = append([]Revision{v}, c.Versions[:min(7, len(c.Versions))]...)
	return c
}
func (e *Engine) shelf(ctx context.Context, r Request) (any, error) {
	l := &e.library
	l.Lock()
	defer l.Unlock()
	scope := clean(r.Scope)
	if scope == "" {
		scope = "personal"
	}
	if !alias.MatchString(scope) {
		return nil, fmt.Errorf("invalid collection")
	}
	c, ok := l.cards[r.ID]
	switch r.Action {
	case "", "list":
		rows := []Card{}
		for _, row := range l.cards {
			if row.Scope == scope {
				row.Versions = nil
				rows = append(rows, row)
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].Checked > rows[j].Checked })
		return M{"items": rows, "scope": scope}, nil
	case "save":
		key := identity(r.URL)
		if key == "" {
			return nil, fmt.Errorf("invalid link")
		}
		var capture Page
		if r.Revision != "" {
			p, err := e.snapshot(r.Revision, r.URL)
			if err != nil || p.State != "readable" {
				return nil, fmt.Errorf("readable snapshot required for this URL")
			}
			capture = p
		}
		ok = false
		for _, row := range l.cards {
			if row.Scope == scope && identity(row.URL) == key {
				c = row
				ok = true
				break
			}
		}
		if !ok {
			c = Card{ID: randomID(), Title: clip(clean(r.Title), 300), URL: r.URL, Scope: scope}
		}
		if c.Title == "" {
			c.Title = c.URL
		}
		if r.Note != "" {
			c.Note = clip(r.Note, 3000)
		}
		if !ok && r.Revision != "" {
			capture.Trimmed = capture.Trimmed || len([]rune(capture.Text)) > 48000
			capture.Text = clip(capture.Text, 48000)
			c = observe(c, capture)
			return c, e.write(c)
		}
		if err := e.write(c); err != nil {
			return nil, err
		}
		if ok {
			return c, nil
		}
		r.Action = "refresh"
	default:
		if !ok || c.Scope != scope {
			return nil, fmt.Errorf("unknown item")
		}
	}
	switch r.Action {
	case "get":
		return c, nil
	case "seen":
		c.Unread = false
	case "note":
		c.Note = clip(r.Note, 3000)
	case "watch":
		if r.Minutes != 0 && (r.Minutes < 15 || r.Minutes > 43200) {
			return nil, fmt.Errorf("interval between 15 and 43200 minutes or 0 to pause")
		}
		c.Minutes = r.Minutes
	case "refresh":
		if l.busy[c.ID] {
			return nil, fmt.Errorf("refresh in progress")
		}
		l.busy[c.ID] = true
		l.Unlock()
		p, err := e.read(ctx, Request{URL: c.URL, Fresh: true, Tier: r.Tier})
		l.Lock()
		delete(l.busy, c.ID)
		if err != nil {
			return nil, err
		}
		p.Trimmed = p.Trimmed || len([]rune(p.Text)) > 48000
		p.Text = clip(p.Text, 48000)
		c = observe(l.cards[c.ID], p)
	default:
		return nil, fmt.Errorf("unknown action")
	}
	return c, e.write(c)
}
func (e *Engine) scheduler(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			e.monitor(ctx, now)
			l := &e.library
			l.Lock()
			var due []Card
			for _, c := range l.cards {
				if c.Minutes > 0 && now.Unix()-c.Checked >= int64(c.Minutes*60) {
					due = append(due, c)
				}
			}
			l.Unlock()
			for _, c := range due {
				l.Lock()
				cur := l.cards[c.ID]
				l.Unlock()
				if cur.Minutes > 0 && cur.Checked == c.Checked {
					_, _ = e.shelf(ctx, Request{Action: "refresh", Scope: c.Scope, ID: c.ID})
				}
			}
		}
	}
}
