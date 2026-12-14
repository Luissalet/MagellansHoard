package main

import "testing"

func TestReportPDFRequiresArchivedVersion(t *testing.T) {
	e := newEngine(Config{})
	e.dir = t.TempDir()
	for _, r := range []Request{{Op: "report", Value: "pdf"}, {Op: "report", Value: "pdf", Version: -1}, {Op: "report", Value: "pdf", Version: 1, Scope: "other"}} {
		if _, err := e.caseAction(t.Context(), r); err == nil {
			t.Fatal("expected unavailable", r.Version)
		}
	}
}
