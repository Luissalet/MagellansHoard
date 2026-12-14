package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
)

type CellSpan struct {
	Row    int `json:"row"`
	Column int `json:"column"`
	Across int `json:"across"`
	Down   int `json:"down"`
}
type TableData struct {
	JSONPointer     string     `json:"json_pointer,omitempty"`
	Windows         int        `json:"windows,omitempty"`
	Role            string     `json:"role,omitempty"`
	DeclaredColumns int        `json:"declared_columns,omitempty"`
	RowIndices      []int      `json:"row_indices,omitempty"`
	ColumnIndices   [][]int    `json:"column_indices,omitempty"`
	Partial         bool       `json:"partial,omitempty"`
	Index           int        `json:"index"`
	Caption         string     `json:"caption"`
	Revision        string     `json:"revision"`
	Count           int        `json:"count"`
	Columns         int        `json:"columns"`
	HeaderRows      int        `json:"header_rows"`
	FootRows        int        `json:"foot_rows"`
	Declared        int        `json:"declared"`
	Spans           []CellSpan `json:"spans,omitempty"`
	Rows            [][]string `json:"rows,omitempty"`
}

func (p *Page) tableSummary() {
	if p.Table == nil {
		return
	}
	summary := *p.Table
	summary.Rows = nil
	summary.RowIndices = nil
	summary.ColumnIndices = nil
	summary.Spans = nil
	p.Table = &summary
}
func attachTable(p *Page, raw any) error {
	data, err := json.Marshal(raw)
	if err != nil || len(data) > 1024*1024 {
		return fmt.Errorf("table exceeds 1 MiB, use table windows")
	}
	var t TableData
	if json.Unmarshal(data, &t) != nil || t.Revision == "" || len(t.Rows) == 0 || t.Count != len(t.Rows) {
		return fmt.Errorf("invalid table")
	}
	if t.Columns < 1 || t.Columns > 100000/len(t.Rows) || t.HeaderRows < 0 || t.FootRows < 0 || t.HeaderRows+t.FootRows > t.Count {
		return fmt.Errorf("invalid table dimensions")
	}
	if len(t.RowIndices) > 0 && len(t.RowIndices) != t.Count || len(t.ColumnIndices) > 0 && len(t.ColumnIndices) != t.Count {
		return fmt.Errorf("invalid logical row count")
	}
	for i, row := range t.Rows {
		if len(t.ColumnIndices) > 0 && len(t.ColumnIndices[i]) != len(row) {
			return fmt.Errorf("invalid logical column count")
		}
		if len(row) > t.Columns {
			return fmt.Errorf("invalid row width")
		}
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = '\t'
	if err := w.WriteAll(t.Rows); err != nil {
		return err
	}
	if b.Len() > maxReader {
		return fmt.Errorf("use table windows for large tables")
	}
	p.Text = b.String()
	p.State = "readable"
	p.Tier = "table"
	p.Table = &t
	if t.Caption != "" {
		p.Title = t.Caption
	}
	if t.Partial || t.Declared > t.Count || t.Declared < 0 || t.DeclaredColumns > t.Columns || t.DeclaredColumns < 0 {
		p.Trimmed = true
		p.Warning = "La tabla puede tener filas o columnas ausentes en esta vista."
	}
	return nil
}

// Preserve exactly the DOM cell order. Each row has a stable locator, even
// when labels repeat, column names are blank, or a cell spans multiple rows.
func (e *Engine) tableTransfer(c *dossier, r Request) (transfer, error) {
	if r.Index < 0 || r.Index >= len(c.Sources) {
		return transfer{}, fmt.Errorf("unknown source")
	}
	s := c.Sources[r.Index]
	var p Page
	if s.Table == nil || e.loadRecord("evidence", s.Snapshot, &p) != nil || p.Table == nil || p.Snapshot != s.Snapshot || p.Table.Revision != s.Table.Revision || digest(p.Text) != s.TextSHA {
		return transfer{}, fmt.Errorf("archived table unavailable")
	}
	t := p.Table
	var check Page
	if len(s.Snapshot) < 16 || attachTable(&check, t) != nil || check.Text != p.Text || t.Index != s.Table.Index || t.Caption != s.Table.Caption || t.Columns != s.Table.Columns || t.HeaderRows != s.Table.HeaderRows || t.JSONPointer != s.Table.JSONPointer || t.FootRows != s.Table.FootRows {
		return transfer{}, fmt.Errorf("invalid archived table")
	}
	rows := make([]M, len(t.Rows))
	for i, line := range t.Rows {
		role := "body"
		if i < t.HeaderRows {
			role = "header"
		} else if i >= t.Count-t.FootRows {
			role = "footer"
		}
		row := M{"source_url": s.Final, "table_index": t.Index, "table_sha256": t.Revision, "row_index": i, "row_role": role, "caption": t.Caption}
		if t.JSONPointer != "" {
			row["json_pointer"] = t.JSONPointer
		}
		if t.Windows > 0 {
			row["table_windows"] = t.Windows
		}
		if t.Role != "" {
			row["table_role"] = t.Role
		}
		if len(t.RowIndices) > i && t.RowIndices[i] > 0 {
			row["aria_rowindex"] = t.RowIndices[i]
		}
		if check.Trimmed {
			row["partial_table"] = true
		}
		for j := 0; j < t.Columns; j++ {
			if len(t.ColumnIndices) > i && len(t.ColumnIndices[i]) > j && t.ColumnIndices[i][j] > 0 {
				row[fmt.Sprintf("aria_colindex_%d", j+1)] = t.ColumnIndices[i][j]
			}
			key := fmt.Sprintf("column_%d", j+1)
			row[key] = nil
			if j < len(line) {
				row[key] = line[j]
			}
		}
		rows[i] = row
	}
	body, err := json.Marshal(rows)
	if err != nil || len(body) > 2<<20 {
		return transfer{}, fmt.Errorf("export table as JSON for large datasets")
	}
	return transfer{Target: "nightingale", Tool: "data_ingest", Args: M{"name": "magellan_" + s.Snapshot[:16], "kind": "paste", "fmt": "json", "text": string(body)}}, nil
}
