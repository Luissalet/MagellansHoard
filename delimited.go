package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const tabularBytes = 1 << 20

var separators = map[string]rune{"csv": ',', "tsv": '\t', "semicolon": ';'}

// Parse the public file before any HTML extraction or whitespace cleanup.
// Retain code-like and numeric fields verbatim. Header interpretation is left to the reader.
func parseDelimited(raw []byte, kind string, p *Page) error {
	sep, ok := separators[kind]
	if !ok || len(raw) > tabularBytes || !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
		return fmt.Errorf("expected a UTF-8 delimited file up to 1 MiB")
	}
	body := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	if bytes.HasPrefix(bytes.TrimSpace(body), []byte("<")) {
		return fmt.Errorf("expected a table, received markup")
	}
	rd := csv.NewReader(bytes.NewReader(body))
	rd.Comma = sep
	rows := [][]string{}
	for {
		cells, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(cells) < 2 {
			return fmt.Errorf("check the delimiter and field count at record %d", len(rows)+1)
		}
		if len(cells) > 100000/(len(rows)+1) {
			return fmt.Errorf("table exceeds 100000 cells")
		}
		rows = append(rows, cells)
	}
	if len(rows) < 2 {
		return fmt.Errorf("expected at least two records")
	}
	p.FileSHA = digest(string(raw))
	p.DocumentFormat = kind
	p.Reader = "CSV/TSV"
	t := TableData{Count: len(rows), Columns: len(rows[0]), Rows: rows, Revision: digest(kind + "\x00" + p.FileSHA)}
	return attachTable(p, t)
}

func (e *Engine) fileTable(ctx context.Context, r Request) (Page, error) {
	var p Page
	select {
	case e.jobs <- struct{}{}:
		defer func() { <-e.jobs }()
	case <-ctx.Done():
		return p, ctx.Err()
	}
	dir, err := os.MkdirTemp("", "magellan-table-")
	if err != nil {
		return p, fmt.Errorf("temporary directory unavailable")
	}
	defer os.RemoveAll(dir)
	req, _ := json.Marshal(M{"url": r.URL, "profile": "public", "dest_dir": dir, "max_bytes": tabularBytes, "timeout": 22})
	var file struct {
		OK                     bool
		Path, SHA256, Filename string
		Final                  string `json:"final_url"`
		Status                 int
		MIME                   string `json:"content_type"`
	}
	if e.json(ctx, e.cfg.Hub+"/api/web/fetch_file", string(req), e.hubAuth(), &file) != nil || !file.OK || file.Status != 200 ||
		file.Final != r.URL || !r.allowsSource(file.Final) || strings.Contains(strings.ToLower(file.MIME), "html") {
		return p, fmt.Errorf("expected a direct public data file, check the final address and file size")
	}
	if u, ok := valid(file.Final); !ok || u.Scheme != "https" {
		return p, fmt.Errorf("use a direct public HTTPS address")
	}
	f, err := previewFile(dir, file.Path, tabularBytes)
	if err != nil {
		return p, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, tabularBytes+1))
	if err != nil || digest(string(raw)) != file.SHA256 {
		return p, fmt.Errorf("table file hash mismatch")
	}
	p = Page{URL: r.URL, Final: file.Final, Title: clip(file.Filename, 300), At: time.Now().Unix(), Status: file.Status}
	if r.Value == "json" {
		err = parseJSONTable(raw, r.Target, &p)
	} else {
		err = parseDelimited(raw, r.Value, &p)
	}
	if err != nil {
		return Page{}, err
	}
	e.remember(&p)
	return p, nil
}

func (e *Engine) tableWindow(ctx context.Context, r Request) (any, error) {
	if err := r.domainRules(); err != nil {
		return nil, err
	}
	if u, ok := valid(r.URL); !ok || u.Scheme != "https" || !r.allowsSource(r.URL) || r.Row < 0 || r.Column < 0 {
		return nil, fmt.Errorf("use an allowed HTTPS address and non-negative row and column")
	}
	var p Page
	var err error
	if r.Target != "" && (r.Value != "json" || r.Revision != "") {
		return nil, fmt.Errorf("target requires a new JSON table")
	}
	if r.Revision != "" {
		if r.Value != "" {
			return nil, fmt.Errorf("omit value for a saved table")
		}
		p, err = e.snapshot(r.Revision, r.URL)
	} else if _, ok := separators[r.Value]; ok || r.Value == "json" {
		p, err = e.fileTable(ctx, r)
	} else {
		return nil, fmt.Errorf("use value csv, tsv, json or semicolon, or revision for a captured table")
	}
	if err != nil {
		return nil, err
	}
	t := p.Table
	if p.State != "readable" || !r.allowsSource(p.Final) || p.Snapshot == "" || t == nil || len(t.Rows) != t.Count || p.TextSHA != digest(p.Text) {
		return nil, fmt.Errorf("table snapshot unavailable for this source")
	}
	if r.Row >= t.Count || r.Column >= t.Columns {
		return nil, fmt.Errorf("table position out of range")
	}
	end, right := min(r.Row+25, t.Count), min(r.Column+12, t.Columns)
	rows := []M{}
	// Quote ranges refer to the normalized TSV returned by read, excluding each record terminator.
	var buf strings.Builder
	writer := csv.NewWriter(&buf)
	writer.Comma = '\t'
	offset := 0
	for i, line := range t.Rows[:end] {
		buf.Reset()
		if err = writer.Write(line); err != nil {
			return nil, err
		}
		writer.Flush()
		if err = writer.Error(); err != nil {
			return nil, err
		}
		next := offset + utf8.RuneCountInString(buf.String())
		if i >= r.Row {
			cells := []string{}
			cut := []int{}
			for j := r.Column; j < min(right, len(line)); j++ {
				value := clip(line[j], 300)
				if len(value) < len(line[j]) {
					cut = append(cut, j)
				}
				cells = append(cells, value)
			}
			entry := M{"row": i, "start": offset, "end": next - 1, "cells": cells}
			if len(cut) > 0 {
				entry["truncated_columns"] = cut
			}
			if len(t.RowIndices) > i && t.RowIndices[i] > 0 {
				entry["aria_rowindex"] = t.RowIndices[i]
			}
			rows = append(rows, entry)
		}
		offset = next
	}
	p.Image = ""
	p.tableSummary()
	p.window(0, 2400)
	out := M{"capture": p, "row": r.Row, "column": r.Column, "rows": rows}
	if end < t.Count {
		out["next_row"] = end
	}
	if right < t.Columns {
		out["next_column"] = right
	}
	return out, nil
}
