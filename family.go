package main

import (
	"embed"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// The look and the gestures of the family, as the shared package serves them in a Python or a Node app: the files are
// copies of it (ui/family) and the Hub is asked with this app's own token, which never reaches the page.

//go:embed ui/family
var familyFiles embed.FS

var (
	hubGet  = regexp.MustCompile(`^/api/(apps|open|arrival|find|(can|compare|things|materials|embeds|tray|night|proposals|world|places|matters|capture|listen|shortcuts|talk|prose)(/.*)?)$`)
	hubPost = regexp.MustCompile(`^/api/(can|can/.*|search|find|find/(picked|which)|open|arrival/back|compare|apps/[^/]+/open|things/refresh|materials/(convert|convert/resume|redo)|shortcuts/(run|decide|write)|tray/.*|night/.*|proposals/.*|capture/.*|prose/.*|world/.*|listen(/.*)?|talk/.*|places(/open)?)$`)
)

func (e *Engine) gestureInfo() M {
	var declared struct {
		Name   string `json:"name"`
		Family struct {
			Open []struct{ URI, Path, Locator string } `json:"open"`
		} `json:"x-family"`
	}
	_ = json.Unmarshal(manifest, &declared)
	opens := []M{}
	for _, row := range declared.Family.Open {
		if row.Locator == "" {
			opens = append(opens, M{"uri": row.URI, "path": row.Path})
		}
	}
	return M{"ok": true, "app": "magellan", "name": declared.Name, "hub": "/api/family/hub", "things": true, "open": opens}
}

func (e *Engine) lookRoutes(mux *http.ServeMux) {
	file := func(name, kind, cache string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			body, err := familyFiles.ReadFile("ui/family/" + name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Cache-Control", cache)
			_, _ = w.Write(body)
		}
	}
	scripts, _ := familyFiles.ReadDir("ui/family") // the gestures, how things move and the comparison of two versions
	for _, script := range scripts {
		if name := script.Name(); strings.HasSuffix(name, ".js") {
			mux.HandleFunc("GET /api/family/"+name, file(name, "application/javascript; charset=utf-8", "no-cache"))
		}
	}
	mux.HandleFunc("GET /api/family/theme.css", file("hoard-theme.css", "text/css; charset=utf-8", "no-cache"))
	for _, name := range []string{"radio-canada.woff2", "literata.woff2", "literata-italic.woff2"} {
		mux.HandleFunc("GET /api/family/fonts/"+name, file(name, "font/woff2", "public, max-age=2592000"))
	}
	mux.HandleFunc("GET /api/family/gestures/info", func(w http.ResponseWriter, r *http.Request) { send(w, 200, e.gestureInfo()) })
	mux.HandleFunc("GET /api/family/hub/", e.hubRelay)
	mux.HandleFunc("POST /api/family/hub/", e.hubRelay)
}

func (e *Engine) hubRelay(w http.ResponseWriter, r *http.Request) {
	path, _ := strings.CutPrefix(r.URL.Path, "/api/family/hub")
	allowed := hubGet
	if r.Method == "POST" {
		allowed = hubPost
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			send(w, 403, M{"ok": false, "code": "origin"})
			return
		}
	}
	if r.Method != "GET" && r.Method != "POST" || !allowed.MatchString(path) || strings.Contains(path, "..") {
		send(w, 404, M{"ok": false, "error": "Not found.", "code": "not_found"})
		return
	}
	target, _ := strings.CutPrefix(r.URL.EscapedPath(), "/api/family/hub")
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	timeout := 30 * time.Second
	if strings.HasSuffix(path, "/open") || path == "/api/search" {
		timeout = 90 * time.Second
	}
	ask, err := http.NewRequestWithContext(r.Context(), r.Method, e.cfg.Hub+target, http.MaxBytesReader(w, r.Body, 90<<20))
	if err != nil {
		send(w, 400, M{"ok": false})
		return
	}
	ask.ContentLength = r.ContentLength
	for _, name := range []string{"Range", "If-None-Match", "Accept-Language", "Content-Type"} {
		if v := r.Header.Get(name); v != "" {
			ask.Header.Set(name, v)
		}
	}
	ask.Header.Set("Authorization", "Bearer "+e.hubAuth())
	answer, err := (&http.Client{Timeout: timeout}).Do(ask)
	if err != nil {
		send(w, 503, M{"ok": false, "reason": "hub_unavailable"})
		return
	}
	defer answer.Body.Close()
	for _, name := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Content-Disposition", "Cache-Control", "ETag", "Last-Modified"} {
		if v := answer.Header.Get(name); v != "" {
			w.Header().Set(name, v)
		}
	}
	w.WriteHeader(answer.StatusCode)
	_, _ = io.Copy(w, answer.Body)
}
