package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortExtractRecovery(t *testing.T) {
	body := strings.Repeat("Public article paragraph. ", 20)
	article := "<div class='entry-content wp-block-post-content'><p>" + body + "<form>drop</form><span hidden>drop</span><script>drop</script></p></div>"
	for _, src := range []string{"<dialog>" + article + "</dialog>", article + article, "<div style='display: none'>" + article + "</div>", "<nav>" + article + "</nav>"} {
		if articleParagraphs(src) != "" {
			t.Fatal("unrelated or ambiguous content")
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send(w, 200, M{"ok": true, "status": 200, "text": article, "extract": M{"text": "subscribe"}})
	}))
	defer srv.Close()
	e := newEngine(Config{Hub: srv.URL})
	p, err := e.read(context.Background(), Request{URL: "https://paper.example/reports/1"})
	if err != nil || p.State != "readable" || p.Warning == "" || p.Text != strings.TrimSpace(body) {
		t.Fatal(p, err)
	}
}
