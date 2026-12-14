package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPagePDFFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sample.pdf")
	body := "%PDF-1.6\nexample"
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if !pdfHeader(file) || !verifiedPDF(dir, file, digest(body)) || verifiedPDF(dir, file, digest("another")) || verifiedPDF(t.TempDir(), file, digest(body)) {
		t.Fatal("file identity or path check")
	}
	if _, err := previewFile(dir, file, 3); err == nil {
		t.Fatal("oversized preview")
	}
	if err := os.WriteFile(file, []byte("html"), 0600); err != nil {
		t.Fatal(err)
	}
	if pdfHeader(file) || verifiedPDF(dir, file, digest("html")) {
		t.Fatal("accepted non-PDF")
	}
}
func TestPagePDFSource(t *testing.T) {
	e := newEngine(Config{})
	p := Page{State: "readable", URL: "https://example.org/a", Final: "https://cdn.example.net/b", DocumentFormat: "pdf",
		FileSHA: digest("doc"), Text: "abc", Units: []Unit{{2, 0, 3}}}
	e.remember(&p)
	for _, r := range []Request{
		{URL: p.URL, Page: 2},
		{URL: p.URL, Revision: "expired", Page: 2},
		{URL: p.URL, Revision: p.Snapshot, Page: 1},
		{URL: p.URL, Revision: p.Snapshot, Page: 2, ExcludeDomains: []string{"example.org"}},
		{URL: p.URL, Revision: p.Snapshot, Page: 2, IncludeDomains: []string{"example.org"}},
	} {
		if _, err := e.documentPage(context.Background(), r); err == nil || err.Error() == "document unavailable or changed. Read the source again" {
			t.Fatal(r, err)
		}
	}
}
