package main

import (
	"fmt"
	"strconv"
	"strings"
)

const evidencePrefix = "hoard://magellan/evidence/"

func (c *dossier) reference(snapshot string, start, end int) string {
	return fmt.Sprintf("%s%s.%d.%s.%d.%d", evidencePrefix, c.ID, c.Version, snapshot, start, end)
}

// References resolve only against the exact saved revision. Legacy source
// links have no range, so they open the beginning of that archived page.
func (e *Engine) resolveEvidence(r Request) (any, error) {
	invalid := fmt.Errorf("cita o edición no disponible")
	if !strings.HasPrefix(r.Ref, evidencePrefix) {
		return nil, invalid
	}
	id := strings.TrimPrefix(r.Ref, evidencePrefix)
	parts := strings.Split(id, ".")
	legacy := false
	if len(parts) == 1 {
		parts = strings.Split(id, "/")
		if len(parts) != 2 {
			return nil, invalid
		}
		parts = []string{parts[0], "0", parts[1], "0", "0"}
		legacy = true
	}
	if len(parts) != 5 || !recordID.MatchString(parts[0]) || !recordID.MatchString(parts[2]) {
		return nil, invalid
	}
	version, ev := strconv.Atoi(parts[1])
	start, es := strconv.Atoi(parts[3])
	end, ee := strconv.Atoi(parts[4])
	var c dossier
	if ev != nil || es != nil || ee != nil || start < 0 || (!legacy && (version < 1 || end <= start || end-start > 480)) || e.loadRecord("cases", parts[0], &c) != nil || version > c.Version || r.Scope != "" && c.Scope != r.Scope {
		return nil, invalid
	}
	var s source
	for n := c.Version; n >= 1; n-- {
		if !legacy && n != version {
			continue
		}
		var candidate dossier
		if n == c.Version {
			candidate = c
		} else if e.loadRecord("history", versionKey(c.ID, n), &candidate) != nil {
			continue
		}
		for _, row := range candidate.Sources {
			if row.Snapshot == parts[2] {
				s = row
				version = n
				break
			}
		}
		if s.Snapshot != "" || !legacy {
			break
		}
	}
	var p Page
	if s.Snapshot == "" || e.loadRecord("evidence", s.Snapshot, &p) != nil || p.Snapshot != s.Snapshot || digest(p.Text) != s.TextSHA || r.Revision != "" && r.Revision != s.TextSHA {
		return nil, invalid
	}
	text := []rune(p.Text)
	if end > len(text) {
		return nil, invalid
	}
	if legacy {
		end = min(len(text), 480)
	}
	page := 0
	for _, u := range p.Units {
		if u.Start <= start && end <= u.End {
			page = u.Number
			break
		}
	}
	quote := string(text[start:end])
	p.Image = ""
	p.tableSummary()
	p.window(max(0, start-300), max(1200, end-start+600))
	return M{"id": c.ID, "scope": c.Scope, "version": version, "quote": quote, "start": start, "end": end, "page": page, "source": p, "ref": r.Ref}, nil
}
