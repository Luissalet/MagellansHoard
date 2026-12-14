package main

import (
	"strings"
	"testing"
)

func TestSectionBoundaries(t *testing.T) {
	for _, test := range []struct{ source, want string }{
		{`<p>Previous<a name="x"></a> </p><h2>Section</h2><pre>if ready:
    go()</pre><h2>Next</h2>`, "Section\nif ready:\n    go()"},
		{`<section id="x"><h2>Title</h2><p>one <b>two</b></p><script>noise</script><div hidden>noise</div></section><h2>Other</h2>`, "Title\none two"},
		{`<dl><dt id="x">Path.walk</dt><dd>One</dd><dd>Two</dd><dt>Other</dt><dd>Three</dd></dl>`, "Path.walk\nOne\nTwo"},
		{`<a name="x"></a><h2>Title</h2><p>line</p><h3>Subheading</h3><h2>Neighbor</h2>`, "Title\nline\nSubheading"},
		{`<table><tr id="x"><td>pt</td><td>1/72</td></tr><tr><td>other</td></tr></table>`, "pt\n1/72"},
	} {
		got, err := htmlSection(test.source, "x")
		if err != nil || got != test.want {
			t.Fatal(got, err)
		}
	}
	for _, src := range []string{`<h2>X</h2>`, `<p id="x">A</p><a name="x"></a>`, `<section hidden><p id="x">A</p></section>`, `<a id="x"></a>unrelated<h2>wrong</h2>`, `<dt id="x">missing</dt>`, `<a name="x"></a><h2 hidden>title</h2><p>other</p>`, `<p><a name="x"></a>not empty</p><h2>other</h2>`} {
		if v, err := htmlSection(src, "x"); err == nil {
			t.Fatal(v)
		}
	}
}
func TestSectionAddress(t *testing.T) {
	for _, suffix := range []string{"", "#", "#a b", "#a:~:text=x", "#" + strings.Repeat("x", 513)} {
		if _, err := sectionID("https://example.org/" + suffix); err == nil {
			t.Fatal(suffix)
		}
	}
	if id, err := sectionID("https://example.org/#%E7%8C%AB"); id != "猫" || err != nil {
		t.Fatal(id, err)
	}
}

func TestSeparateTarget(t *testing.T) {
	if id, err := sectionTarget("https://example.org/", "data%20x"); err != nil || id != "data%20x" {
		t.Fatal(id, err)
	}
	if _, err := sectionTarget("https://example.org/#old", "new"); err == nil {
		t.Fatal("mixed targets")
	}
}

func TestJSONSnapshotPassages(t *testing.T) {
	e := newEngine(Config{})
	p := Page{URL: "https://example.org/a", Final: "https://example.org/a"}
	if err := parseJSONTable([]byte(`[{"name":"University"}]`), "", &p); err != nil {
		t.Fatal(err)
	}
	e.remember(&p)
	v, err := e.readWindow(t.Context(), Request{URL: p.URL, Revision: p.Snapshot, Query: "University"})
	if err != nil || v.Table == nil || v.Table.Rows != nil || len(v.Passages) == 0 {
		t.Fatal(err, v.Table)
	}
}
