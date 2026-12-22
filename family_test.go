package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheLookAndTheWayToTheHub(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("the Hub is asked with the app's token")
		}
		send(w, 200, M{"path": r.URL.RequestURI()})
	}))
	defer hub.Close()
	e := newEngine(Config{Hub: hub.URL, Port: 5297})
	e.token = "secret"
	get := func(method, path, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:5297"+path, strings.NewReader("{}"))
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		e.handler().ServeHTTP(w, r)
		return w
	}
	for path, kind := range map[string]string{"/api/family/gestures.js": "javascript", "/api/family/motion.js": "javascript", "/api/family/compare-view.js": "javascript", "/api/family/voice.js": "javascript", "/api/family/voice-mic.js": "javascript", "/api/family/place.js": "javascript", "/api/family/modelq.js": "javascript", "/api/family/offline.js": "javascript", "/api/family/theme.css": "css", "/api/family/fonts/literata.woff2": "woff2", "/api/family/gestures/info": "json"} {
		if w := get("GET", path, ""); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), kind) || w.Body.Len() < 100 {
			t.Error(path, w.Code)
		}
	}
	if w := get("GET", "/api/family/hub/api/things?uri=hoard%3A%2F%2Fa%2Fb%2Fc", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "/api/things?uri=hoard%3A%2F%2Fa%2Fb%2Fc") {
		t.Error(w.Code, w.Body.String())
	}
	for _, path := range []string{"/api/family/hub/api/arrival?app=magellan&page=%2F", "/api/family/hub/api/find?q=x", "/api/family/hub/api/shortcuts"} {
		if w := get("GET", path, ""); w.Code != 200 {
			t.Error(path, w.Code)
		}
	}
	for _, path := range []string{"/api/family/hub/api/link/chat", "/api/family/hub/api/apps/x/call"} {
		if w := get("POST", path, ""); w.Code != 404 {
			t.Error(path, w.Code)
		}
	}
	if w := get("POST", "/api/family/hub/api/tray/add", "https://evil.example"); w.Code != 403 {
		t.Error(w.Code)
	}
}
