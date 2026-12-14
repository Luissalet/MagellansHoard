package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Check every object before unmarshalling maps. A duplicate key, even outside
// the chosen records, makes the source ambiguous.
func checkJSONValue(d *json.Decoder, depth int) error {
	if depth > 64 {
		return fmt.Errorf("JSON nesting exceeds 64 levels")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	keys := map[string]bool{}
	for d.More() {
		if delim == '{' {
			raw, err := d.Token()
			key, ok := raw.(string)
			if err != nil || !ok || keys[key] || strings.ContainsRune(key, utf8.RuneError) {
				return fmt.Errorf("duplicate or invalid JSON key")
			}
			keys[key] = true
		}
		if err := checkJSONValue(d, depth+1); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func jsonRecords(body []byte, pointer string) ([]map[string]json.RawMessage, error) {
	invalid := fmt.Errorf("expected a JSON Pointer to a nonempty array of objects")
	if pointer != "" {
		if len(pointer) > 512 || pointer[0] != '/' || strings.Count(pointer, "/") > 20 {
			return nil, invalid
		}
		for _, key := range strings.Split(pointer[1:], "/") {
			raw := strings.TrimSpace(string(body))
			if len(raw) == 0 {
				return nil, invalid
			}
			if strings.Contains(strings.NewReplacer("~1", "", "~0", "").Replace(key), "~") {
				return nil, invalid
			}
			key = strings.NewReplacer("~1", "/", "~0", "~").Replace(key)
			switch raw[0] {
			case '{':
				var o map[string]json.RawMessage
				if json.Unmarshal(body, &o) != nil {
					return nil, invalid
				}
				body = o[key]
			case '[':
				var a []json.RawMessage
				i, err := strconv.Atoi(key)
				if err != nil || i < 0 || strconv.Itoa(i) != key || json.Unmarshal(body, &a) != nil || i >= len(a) {
					return nil, invalid
				}
				body = a[i]
			default:
				return nil, invalid
			}
		}
	}
	var rows []map[string]json.RawMessage
	if json.Unmarshal(body, &rows) != nil || len(rows) == 0 {
		return nil, invalid
	}
	for _, row := range rows {
		if len(row) == 0 {
			return nil, invalid
		}
	}
	return rows, nil
}

func parseJSONTable(raw []byte, pointer string, p *Page) error {
	if len(raw) > tabularBytes || !utf8.Valid(raw) {
		return fmt.Errorf("expected UTF-8 JSON up to 1 MiB")
	}
	body := bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	if !json.Valid(body) {
		return fmt.Errorf("invalid JSON file")
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	if err := checkJSONValue(d, 0); err != nil {
		return err
	}
	records, err := jsonRecords(body, pointer)
	if err != nil {
		return err
	}
	names := map[string]bool{}
	for _, record := range records {
		for k := range record {
			if strings.TrimSpace(k) == "" || strings.ContainsAny(k, "\x00\t\r\n") {
				return fmt.Errorf("expected plain nonempty field names")
			}
			names[k] = true
			if len(names) > 100000/(len(records)+1) {
				return fmt.Errorf("JSON table exceeds 100000 cells")
			}
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("no JSON fields found")
	}
	header := make([]string, 0, len(names))
	for k := range names {
		header = append(header, k)
	}
	sort.Strings(header)
	rows := [][]string{header}
	// Keep JSON literals (including quotes and exact numeric tokens). Only an
	// absent member yields a blank cell. Never parse numbers via float64.
	for _, record := range records {
		cells := make([]string, len(header))
		for j, k := range header {
			if v, ok := record[k]; ok {
				var buf bytes.Buffer
				if err := json.Compact(&buf, v); err != nil {
					return err
				}
				cells[j] = buf.String()
			}
		}
		rows = append(rows, cells)
	}
	p.FileSHA = digest(string(raw))
	p.DocumentFormat = "json"
	p.Reader = "JSON"
	return attachTable(p, TableData{HeaderRows: 1, JSONPointer: pointer, Count: len(rows), Columns: len(header), Rows: rows, Revision: digest("json\x00" + p.FileSHA + "\x00" + pointer)})
}
