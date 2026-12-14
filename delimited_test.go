package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDelimitedData(t *testing.T) {
	raw := "\ufeffcity;code;note\r\n東京;002;\"A; B\r\n🌐\"\r\n\r\nLima;;=SUM(A1)\r\n"
	var p Page
	if err := parseDelimited([]byte(raw), "semicolon", &p); err != nil {
		t.Fatal(err)
	}
	if p.FileSHA != digest(raw) || p.Table.Count != 3 || p.Table.Columns != 3 || p.Table.Rows[1][1] != "002" ||
		p.Table.Rows[1][2] != "A; B\n🌐" || p.Table.Rows[2][1] != "" || p.Table.Rows[2][2] != "=SUM(A1)" || p.Table.HeaderRows != 0 {
		t.Fatal(p.Table)
	}
	if p.Text != "city\tcode\tnote\n東京\t002\t\"A; B\n🌐\"\nLima\t\t=SUM(A1)\n" {
		t.Fatal(p.Text)
	}
	for _, bad := range []string{"a,b\nx", "a,b\na,b,c", "a,b\n1,\"x", "a,b\n", "a,b\n1,\xff", "a,b\n1,\x00", "<html>,a\n1,2", "a;b\n1;2", strings.Repeat("a,b\n", 50001), strings.Repeat("a", tabularBytes+1)} {
		if parseDelimited([]byte(bad), "csv", &Page{}) == nil {
			t.Fatalf("accepted %q", clip(bad, 20))
		}
	}
}
func TestTableWindows(t *testing.T) {
	e := newEngine(Config{})
	p := Page{URL: "https://example.org/data", Final: "https://example.org/data", At: 123}
	raw := "head\tvalue\n🌐\t\"line\nbreak\"\n" + strings.Repeat("é", 320) + "\t=1+2\n" + strings.Repeat("a\tb\n", 23)
	if err := parseDelimited([]byte(raw), "tsv", &p); err != nil {
		t.Fatal(err)
	}
	e.remember(&p)
	r := Request{URL: p.URL, Revision: p.Snapshot}
	result, err := e.tableWindow(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	data := result.(M)
	rows := data["rows"].([]M)
	if len(rows) != 25 || data["next_row"] != 25 || data["capture"].(Page).Table.Rows != nil ||
		rows[2]["truncated_columns"].([]int)[0] != 0 || len([]rune(rows[2]["cells"].([]string)[0])) != 300 {
		t.Fatal("bad preview")
	}
	if got := string([]rune(p.Text)[rows[1]["start"].(int):rows[1]["end"].(int)]); got != "🌐\t\"line\nbreak\"" {
		t.Fatal(got)
	}
	r.Row = 25
	r.Column = 1
	result, err = e.tableWindow(t.Context(), r)
	if err != nil || result.(M)["rows"].([]M)[0]["cells"].([]string)[0] != "b" {
		t.Fatal(result, err)
	}
	for _, bad := range []Request{{Row: -1}, {Column: 2}, {Row: 26}, {Value: "csv"}, {ExcludeDomains: []string{"example.org"}}} {
		bad.URL, bad.Revision = p.URL, p.Snapshot
		if _, err = e.tableWindow(t.Context(), bad); err == nil {
			t.Fatal("unexpected preview")
		}
	}
}
func TestReadPublicTable(t *testing.T) {
	for _, change := range []string{"ok", "redirect", "html", "hash", "blocked"} {
		t.Run(change, func(t *testing.T) {
			raw := "a,b\n1,2"
			url := "https://example.org/list.csv"
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req M
				if json.NewDecoder(r.Body).Decode(&req) != nil || r.URL.Path != "/api/web/fetch_file" || req["profile"] != "public" || req["url"] != url {
					t.Error("wrong request")
					return
				}
				path := filepath.Join(req["dest_dir"].(string), "list.csv")
				if os.WriteFile(path, []byte(raw), 0600) != nil {
					t.Error("write")
					return
				}
				reply := M{"ok": true, "path": path, "filename": "list.csv", "sha256": digest(raw), "status": 200, "final_url": url}
				switch change {
				case "redirect":
					reply["final_url"] = url + "2"
				case "html":
					reply["content_type"] = "text/html"
				case "hash":
					reply["sha256"] = digest("different")
				case "blocked":
					reply["status"] = 403
				}
				json.NewEncoder(w).Encode(reply)
			}))
			defer srv.Close()
			e := newEngine(Config{Hub: srv.URL})
			result, err := e.tableWindow(t.Context(), Request{URL: url, Value: "csv"})
			if change != "ok" {
				if err == nil {
					t.Errorf("%v", result)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			c := result.(M)["capture"].(Page)
			p, err := e.readWindow(t.Context(), Request{URL: url, Revision: c.Snapshot, TextOffset: 4})
			if err != nil || p.Table.Rows != nil || p.Text != "1\t2\n" || p.FileSHA != digest(raw) {
				t.Fatal(fmt.Sprint(p), err)
			}
		})
	}
}
