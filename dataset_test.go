package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTableTransfer(t *testing.T) {
	e := newEngine(Config{})
	c := reviewFixture(t, e, nil)
	p := Page{URL: "https://example.org/", Final: "https://example.org/"}
	data := TableData{Caption: "Precios", Count: 3, Columns: 2, HeaderRows: 1, FootRows: 1, Revision: "r1", Declared: 4, Rows: [][]string{{"Producto", "Precio"}, {"A\tB", "35 €\nIVA incluido"}, {"Total"}}}
	if err := attachTable(&p, data); err != nil || !p.Trimmed {
		t.Fatal(err)
	}
	if err := e.addSource(&c, candidate{URL: p.URL}, p); err != nil {
		t.Fatal(err)
	}
	if c.Sources[2].Table.Rows != nil {
		t.Fatal("unexpected full table in case list")
	}
	pack, err := e.tableTransfer(&c, Request{Index: 2})
	if err != nil {
		t.Fatal(err)
	}
	var rows []M
	if json.Unmarshal([]byte(pack.Args["text"].(string)), &rows) != nil || len(rows) != 3 || rows[1]["column_2"] != data.Rows[1][1] || rows[2]["column_2"] != nil || rows[2]["row_role"] != "footer" {
		t.Fatal(rows)
	}
	snap := c.Sources[2].Snapshot
	if err := e.loadRecord("evidence", snap, &p); err != nil {
		t.Fatal(err)
	}
	p.Table.Rows[1][1] = "changed"
	if err := e.store("evidence", snap, p); err != nil {
		t.Fatal(err)
	}
	if _, err := e.tableTransfer(&c, Request{Index: 2}); err == nil {
		t.Fatal("changed rows accepted")
	}
}
func TestTimelineRetention(t *testing.T) {
	var l timeline
	for range 34 {
		l.add("fill", Request{Value: "private-value"}, M{"image": "data", "tabs": []any{map[string]any{"id": "one", "active": true}}})
	}
	if _, err := l.get(1); err == nil {
		t.Fatal("expired sample retained")
	}
	m, _ := l.read(Request{Op: "timeline"})
	l.add("click", Request{}, M{"image": "new"})
	b, _ := json.Marshal(m)
	if len(l.frames) != 32 || m["timeline"].([]sample)[0].Index != 3 || strings.Contains(string(b), "private-value") {
		t.Fatal("timeline integrity")
	}
	if _, err := l.read(Request{Op: "diff", Index: 12, Offset: 35}); err == nil {
		t.Fatal("mixed tabs")
	}
}

func TestVirtualGrid(t *testing.T) {
	var p Page
	d := TableData{Role: "grid", Revision: "v1", Count: 1, Columns: 1, Rows: [][]string{{"Paris"}}, RowIndices: []int{46}, ColumnIndices: [][]int{{4}}, Partial: true}
	if err := attachTable(&p, d); err != nil || !p.Trimmed || p.Table.RowIndices[0] != 46 || p.Warning == "" {
		t.Fatal(p, err)
	}
	d.ColumnIndices = [][]int{{2, 4}}
	if err := attachTable(&p, d); err == nil {
		t.Fatal("mismatched columns")
	}
}
