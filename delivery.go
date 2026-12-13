package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

type transfer struct {
	Target string `json:"target"`
	Tool   string `json:"tool"`
	Args   M      `json:"arguments"`
}

func (c *dossier) proposal(r Request) (transfer, error) { return c.makeProposal(r, false) }
func (c *dossier) makeProposal(r Request, legacy bool) (transfer, error) {
	if r.Index < 0 || r.Index >= len(c.Sources) {
		return transfer{}, fmt.Errorf("unknown source")
	}
	s := c.Sources[r.Index]
	if s.State != "readable" || s.Snapshot == "" {
		return transfer{}, fmt.Errorf("choose a readable source")
	}
	if r.Offset < 0 || r.Offset >= len(s.Passages)+len(s.Facts) {
		return transfer{}, fmt.Errorf("select a passage or field")
	}
	var quote string
	var start, end, page int
	if r.Offset < len(s.Passages) {
		p := s.Passages[r.Offset]
		quote = p.Text
		start = p.Start
		end = p.End
		page = p.Page
	} else {
		f := s.Facts[r.Offset-len(s.Passages)]
		quote = f.Quote
		start = f.Start
		end = f.End
		for _, u := range s.Units {
			if u.Start <= start && u.End >= end {
				page = u.Number
			}
		}
	}
	claim := clean(r.Note)
	if claim == "" {
		claim = quote
	}
	locator := fmt.Sprintf("[%d,%d) · SHA-256 %s", start, end, s.TextSHA)
	if page > 0 {
		locator = fmt.Sprintf("p. %d · ", page) + locator
	}
	if s.FileSHA != "" {
		locator += " · file " + s.FileSHA
	}
	ref := c.reference(s.Snapshot, start, end)
	if legacy {
		ref = evidencePrefix + c.ID + "/" + s.Snapshot
	}
	key := digest(strings.Join([]string{ref, locator, r.Target, r.Project, claim}, "\x00"))[:40]
	title := s.Title
	if title == "" {
		title = c.Title
	}
	project := strings.TrimSpace(r.Project)
	origin := M{"uri": s.Final, "revision": s.TextSHA, "locator": locator}
	excerpt := M{"source": origin, "excerpt": quote}
	pack := M{"ref": ref, "title": c.Title, "sources": []M{{"id": s.Snapshot, "title": title, "url": s.Final, "publisher": s.Publisher}}, "claims": []M{{"text": claim, "source_id": s.Snapshot, "quote": quote, "locator": locator}}}
	out := transfer{Target: r.Target}
	envelope := M{"v": 1, "request_id": key, "flow_id": "magellan-" + c.ID, "origin": M{"uri": ref, "revision": s.TextSHA, "locator": locator}, "scope": M{"sphere": "personal"}}
	switch r.Target {
	case "writer":
		out.Tool = "wh_import_evidence"
		out.Args = M{"projectId": project, "pack": pack}
	case "coase":
		out.Tool = "coase_add_source"
		out.Args = M{"case_id": project, "title": title, "text": quote, "url": s.Final, "notes": []string{locator, ref}}
	case "hermes":
		out.Tool = "watcher_add"
		out.Args = M{"name": clip(c.Title, 200), "url": s.Final, "source_ref": ref, "notes": clip(quote+"\n"+locator, 2000)}
	case "mopple":
		out.Tool = "mopple_ingest"
		out.Args = M{"scope": M{"sphere": "personal", "project": project}, "uri": ref, "title": title, "chunks": []M{{"locator": s.Final + " · " + locator, "text": quote}}, "idempotency_key": key}
	case "darwin", "hypatia":
		if r.Value == "" || !strings.HasPrefix(project, "hoard://") {
			return out, fmt.Errorf("specify project URI and its revision in value")
		}
		envelope["project"] = M{"uri": project, "revision": r.Value}
		if r.Target == "darwin" {
			out.Tool = "discovery_from_evidence"
			envelope["payload"] = M{"claim": claim, "evidence": []M{excerpt}}
		} else {
			out.Tool = "study_import_passages"
			envelope["payload"] = M{"notebook": envelope["project"], "passages": []M{excerpt}}
		}
		out.Args = envelope
	case "jobhunter":
		out.Tool = "application_capture_offer"
		envelope["payload"] = M{"offer": M{"title": clip(title, 180), "url": s.Final, "description": quote, "source": "Magellan"}}
		out.Args = envelope
	case "nightingale":
		rows, _ := json.Marshal([]M{{"claim": claim, "quote": quote, "url": s.Final, "locator": locator, "revision": s.TextSHA}})
		out.Tool = "data_ingest"
		out.Args = M{"name": "magellan_" + key[:16], "kind": "paste", "fmt": "json", "text": string(rows)}
	case "atlas":
		body, _ := json.MarshalIndent(pack, "", "  ")
		out.Tool = "atlas_file_upload"
		out.Args = M{"project_id": project, "name": "magellan-" + key[:12] + ".json", "size": len(body), "data": base64.StdEncoding.EncodeToString(body), "upload_id": key[:32], "offset": 0}
	case "", "pack":
		out.Target = "pack"
		out.Tool = "export"
		out.Args = pack
	default:
		return out, fmt.Errorf("unsupported destination")
	}
	if project == "" && (r.Target == "writer" || r.Target == "coase" || r.Target == "atlas" || r.Target == "mopple") {
		return out, fmt.Errorf("specify destination project")
	}
	return out, nil
}

// Persist intent before an external write. A timeout is not permission to
// send the same side effect again. Keep the preview tied to the exact payload.
func (e *Engine) delivery(ctx context.Context, c *dossier, r Request) (any, error) {
	var t transfer
	var err error
	isTable := r.Target == "nightingale_table"
	if isTable {
		t, err = e.tableTransfer(c, r)
	} else {
		t, err = c.proposal(r)
	}
	if err != nil {
		return nil, err
	}
	data, _ := json.Marshal(t)
	key := digest(string(data))[:48]
	if r.Op == "preview" || t.Target == "pack" {
		return M{"preview": t, "revision": key}, nil
	}
	if key != r.Revision {
		return nil, fmt.Errorf("preview this exact delivery first")
	}
	var receipt M
	if e.loadRecord("receipts", key, &receipt) == nil {
		return receipt, nil
	}
	// Do not replay a successful or ambiguous delivery from the old URI format.
	if old, err := c.makeProposal(r, true); !isTable && err == nil {
		raw, _ := json.Marshal(old)
		if e.loadRecord("receipts", digest(string(raw))[:48], &receipt) == nil && receipt["status"] != "failed" {
			return receipt, nil
		}
	}
	receipt = M{"status": "unconfirmed", "target": t.Target, "tool": t.Tool, "revision": key}
	if err = e.store("receipts", key, receipt); err != nil {
		return nil, err
	}
	var result any
	e.desk.Unlock()
	err = e.family(ctx, t.Target, t.Tool, t.Args, &result)
	e.desk.Lock()
	if err != nil {
		receipt["error"] = err.Error()
	} else {
		receipt["status"] = "sent"
		if obj, ok := result.(map[string]any); ok && (obj["ok"] == false || obj["status"] == "failed" || obj["error"] != nil) {
			receipt["status"] = "failed"
		}
		receipt["result"] = result
	}
	if err := e.store("receipts", key, receipt); err != nil {
		return receipt, err
	}
	if receipt["status"] == "sent" {
		var current dossier
		if e.loadRecord("cases", c.ID, &current) == nil && current.Version == c.Version && e.desk.active[c.ID] == nil {
			s := c.Sources[r.Index]
			field := ""
			if isTable {
				field = "texto"
			} else if r.Offset < len(s.Passages) {
				field = c.Plan.Queries[s.Passages[r.Offset].Query-1]
			} else {
				field = s.Facts[r.Offset-len(s.Passages)].Field
			}
			current.Deliveries = append(current.Deliveries, Destination{c.Version, t.Target, r.Project, s.URL, field, key})
			return receipt, e.saveCase(&current)
		}
	}
	return receipt, nil
}
