package main

import (
	"strings"
	"testing"
)

func TestRecordTable(t *testing.T) {
	raw := []byte(`{"a/b":[{"~x":[{"b":9007199254740993,"c":null,"a":""},{"a":"猫","b":1.00e+3,"d":[true, {"ok":false}]}]}]}`)
	var p Page
	if err := parseJSONTable(raw, "/a~1b/0/~0x", &p); err != nil {
		t.Fatal(err)
	}
	rows := p.Table.Rows
	if strings.Join(rows[0], "|") != "a|b|c|d" || strings.Join(rows[1], "|") != `""|9007199254740993|null|` || strings.Join(rows[2], "|") != `"猫"|1.00e+3||[true,{"ok":false}]` || p.Table.JSONPointer != "/a~1b/0/~0x" || p.FileSHA != digest(string(raw)) {
		t.Fatal(rows)
	}
	for _, key := range []string{"a", "/a~2b", "/a~1b/00/~0x", "/a~1b/-1", "/a~1b/0/other", "/a~1b/+0/~0x"} {
		if parseJSONTable(raw, key, &Page{}) == nil {
			t.Fatal(key)
		}
	}
}

func TestRejectAmbiguousJSON(t *testing.T) {
	for _, s := range []string{`[]`, `[null,{"field":1}]`, `[{}]`, `[{"a":1},{}]`, `[1,2]`, `[{"a":1,"\u0061":2}]`, `[{"x":1}]{}`, `[{"a":{"x":1,"x":2}}]`, `[{"\n":1}]`, strings.Repeat("[", 70) + strings.Repeat("]", 70)} {
		if parseJSONTable([]byte(s), "", &Page{}) == nil {
			t.Fatal(s)
		}
	}
}
