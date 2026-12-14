package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Each live page belongs to a private, expiring browser process. The proxy
// resolves once per connection and dials the checked address, including redirects.
func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() {
		return false
	}
	for _, prefix := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "64:ff9b::/96", "64:ff9b:1::/48"} {
		if netip.MustParsePrefix(prefix).Contains(ip) {
			return false
		}
	}
	return ip.Is4() || netip.MustParsePrefix("2000::/3").Contains(ip)
}
func tunnel(key string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != key {
			w.Header().Set("Proxy-Authenticate", "Basic realm=\"Magellan\"")
			w.WriteHeader(407)
			return
		}
		host, port, err := net.SplitHostPort(r.Host)
		if r.Method != "CONNECT" || err != nil || port != "443" || !strings.Contains(host, ".") {
			w.WriteHeader(403)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
		defer cancel()
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
		if err != nil || len(ips) == 0 {
			w.WriteHeader(502)
			return
		}
		for _, ip := range ips {
			if !publicIP(ip) {
				w.WriteHeader(403)
				return
			}
		}
		upstream, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(ips[0].String(), port))
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer upstream.Close()
		downstream, buf, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer downstream.Close()
		downstream.SetDeadline(time.Now().Add(2 * time.Minute))
		upstream.SetDeadline(time.Now().Add(2 * time.Minute))
		io.WriteString(downstream, "HTTP/1.1 200 Connection Established\r\n\r\n")
		go func() { io.Copy(upstream, buf); upstream.Close() }()
		io.Copy(downstream, upstream)
	}
}

type voyage struct {
	view      liveView
	viewStart int
	testing   bool
	log       timeline
	personal  bool
	grant     string // protected by fleet mutex
	manual    atomic.Bool
	lock      sync.Mutex
	in        io.WriteCloser
	out       *bufio.Scanner
	timer     *time.Timer
	cancel    context.CancelFunc
}
type fleet struct {
	sync.Mutex
	sessions map[string]*voyage
}

func (f *fleet) launch(personal bool) (string, *voyage, error) {
	f.Lock()
	defer f.Unlock()
	if len(f.sessions) >= 4 {
		return "", nil, fmt.Errorf("four active sessions, close a tab group first")
	}
	if f.sessions == nil {
		f.sessions = map[string]*voyage{}
	}
	exe, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	token := randomID()
	auth := http.Request{Header: make(http.Header)}
	auth.SetBasicAuth("magellan", token)
	proxy := http.Server{Handler: tunnel(auth.Header.Get("Authorization")), ReadHeaderTimeout: 8 * time.Second}
	go proxy.Serve(listener)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "node", "browser.cjs")
	cmd.Dir = filepath.Dir(exe)
	hideWindow(cmd)
	stdin, err := cmd.StdinPipe()
	stdout, err2 := cmd.StdoutPipe()
	if err != nil || err2 != nil || cmd.Start() != nil {
		cancel()
		proxy.Close()
		return "", nil, fmt.Errorf("browser unavailable, check Node and npm ci")
	}
	id := randomID()
	v := &voyage{personal: personal, in: stdin, out: bufio.NewScanner(stdout), cancel: cancel}
	v.out.Buffer(make([]byte, 8192), 10<<20)
	f.sessions[id] = v
	v.timer = time.AfterFunc(8*time.Minute, func() { f.close(id, v) })
	go func() { cmd.Wait(); proxy.Close(); f.close(id, v) }()
	json.NewEncoder(stdin).Encode(M{"proxy": "http://" + listener.Addr().String(), "key": token, "personal": personal})
	return id, v, nil
}
func (f *fleet) close(id string, v *voyage) {
	f.Lock()
	defer f.Unlock()
	if f.sessions[id] == v {
		delete(f.sessions, id)
		v.timer.Stop()
		v.in.Close()
		v.cancel()
	}
}
func (f *fleet) run(ctx context.Context, r Request) (M, error) {
	if r.Op == "guest_market" && !r.guest {
		return nil, fmt.Errorf("use magellan_market")
	}
	if r.Op == "guest_quote" && !r.guest {
		return nil, fmt.Errorf("use magellan_quote")
	}
	if r.Op == "live" {
		return f.live(r)
	}
	id := r.Session
	f.Lock()
	v := f.sessions[id]
	delegated := false
	if v == nil && id != "" {
		for key, session := range f.sessions {
			if session.personal && session.grant == id {
				v = session
				id = key
				delegated = true
				break
			}
		}
	}
	f.Unlock()
	if (r.Op == "personal" || r.Op == "share" || r.Op == "revoke" || r.Op == "check") && !r.UI {
		return nil, fmt.Errorf("open a personal window from the app")
	}
	if r.Op == "personal" || r.Op == "open" || r.Op == "tab" || r.Op == "navigate" {
		u, ok := valid(r.URL)
		if !ok || u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") {
			return nil, fmt.Errorf("interactive navigation requires a public HTTPS address")
		}
	}
	initial := r.guest || r.Op == "open" || r.Op == "personal" || r.Op == "resume_tabs"
	if initial {
		var err error
		id, v, err = f.launch(r.Op == "personal")
		delegated = false
		if err != nil {
			return nil, err
		}
	}
	if v == nil {
		return nil, fmt.Errorf("unknown or expired browser session")
	}
	if v.personal {
		if delegated {
			switch r.Op {
			case "observe", "extract", "scroll", "table", "handoff":
			default:
				return nil, fmt.Errorf("shared page supports reading only")
			}
		} else if !r.UI {
			return nil, fmt.Errorf("use the shared reading code")
		} else {
			switch r.Op {
			case "personal", "share", "revoke", "check", "close":
			default:
				return nil, fmt.Errorf("use the personal window")
			}
		}
	} else if r.Op == "share" || r.Op == "revoke" || r.Op == "check" {
		return nil, fmt.Errorf("not a personal window")
	}
	if r.Op == "close" {
		f.close(id, v)
		return M{"closed": true}, nil
	}
	if r.guest {
		defer f.close(id, v)
	}
	if !v.lock.TryLock() {
		return nil, fmt.Errorf("session busy")
	}
	defer v.lock.Unlock()
	if v.personal {
		f.Lock()
		ok := f.sessions[id] == v && (!delegated || v.grant == r.Session)
		if ok && (r.Op == "revoke" || r.Op == "handoff" || r.Op == "share") {
			v.grant = ""
		}
		f.Unlock()
		if !ok {
			return nil, fmt.Errorf("reading ended")
		}
	}
	v.timer.Reset(8 * time.Minute)
	op, wantImage := r.Op, r.Image
	if !v.personal {
		switch op {
		case "share_view", "unshare_view":
			return f.shareView(v, op)
		case "timeline", "replay", "diff":
			m, err := v.log.read(r)
			if err == nil && v.testing {
				m["testing"] = true
			}
			return m, err
		case "handoff", "release", "pause_recording", "erase":
			f.shareView(v, "unshare_view")
			v.viewStart = v.log.serial
			v.log.on = false
			if op == "erase" || op == "pause_recording" {
				if op == "erase" {
					v.log.frames = nil
				}
				r.Op = "timeline"
				m, err := v.log.read(r)
				if err == nil && v.testing {
					m["testing"] = true
				}
				return m, err
			}
		case "record":
			if v.manual.Load() {
				return nil, fmt.Errorf("recording unavailable during handoff")
			}
			r.Op = "observe"
		}
		if v.log.on || op == "record" {
			r.Image = true
		}
	}
	timeout, stop := context.WithTimeout(ctx, 42*time.Second)
	defer stop()
	interrupted := context.AfterFunc(timeout, func() { f.close(id, v) })
	defer interrupted()
	var result M
	if json.NewEncoder(v.in).Encode(r) != nil || !v.out.Scan() || json.Unmarshal(v.out.Bytes(), &result) != nil || result == nil {
		f.close(id, v)
		return nil, fmt.Errorf("browser worker stopped, check Node, Chrome and playwright-core")
	}
	if msg, ok := result["error"].(string); ok {
		if initial {
			f.close(id, v)
		}
		return nil, fmt.Errorf("%s", clip(msg, 380))
	}
	if m, ok := result["manual"].(bool); ok {
		v.manual.Store(m)
	}
	if !v.personal {
		if network, ok := result["network"].(map[string]any); ok && network["testing"] == true {
			v.testing = true
		}
		if v.testing {
			result["testing"] = true
		}
		if op == "record" {
			v.log.on = true
		}
		if v.log.on {
			v.log.add(op, r, result)
			f.updateView(v, result)
			if !wantImage {
				delete(result, "image")
				delete(result, "image_sha256")
			}
		}
		if v.log.on || len(v.log.frames) > 0 {
			result["recording"] = v.log.on
			result["timeline"] = append([]sample{}, v.log.frames...)
		}
	}
	if r.guest {
		return result, nil
	}
	result["session"] = id
	if v.personal {
		f.Lock()
		if delegated {
			result["session"] = r.Session
		} else {
			if r.Op == "share" {
				v.grant = randomID()
			}
			if result["sharing"] == false {
				v.grant = ""
			}
			if v.grant != "" {
				result["code"] = v.grant
			}
		}
		f.Unlock()
	}
	return result, nil
}

func (e *Engine) browse(ctx context.Context, r Request) (any, error) {
	if r.RankControls && r.Op != "guide" && r.Op != "observe" {
		return nil, fmt.Errorf("rank_controls requires observe or guide")
	}
	if r.RankControls && (r.Offset < 0 || (r.Op == "observe" && (len(r.Query) > 300 || r.Value == "focus"))) {
		return nil, fmt.Errorf("provide up to 300 bytes of control terms without focus mode")
	}
	if r.Op == "guide_check" {
		return nil, fmt.Errorf("internal browser operation")
	}
	if r.Op == "guide" {
		if r.Annotate {
			r.Image = true
		}
		return e.guide(ctx, r)
	}
	if r.Op == "recipe_run" || r.Op == "recipe_inspect" || r.Op == "recipe_resume" {
		return nil, fmt.Errorf("use magellan_recipe")
	}
	if r.Op == "resume_tabs" || r.Op == "collect_tabs" {
		return nil, fmt.Errorf("use magellan_workspace")
	}
	if r.Op == "release" && !r.UI {
		return nil, fmt.Errorf("release from Magellan UI")
	}
	if r.Op == "close" && !r.UI {
		// The current interactive owner must return control before automation closes it.
		e.browsers.Lock()
		v := e.browsers.sessions[r.Session]
		e.browsers.Unlock()
		if v != nil && v.manual.Load() {
			return nil, fmt.Errorf("session under human control")
		}
	}
	if r.Op == "figure" {
		r.Image = true
		r.Annotate = false
	}
	if r.Annotate {
		r.Image = true
	}
	if r.Op == "find" {
		pattern, err := treePattern(r)
		if err != nil {
			return nil, err
		}
		if r.Offset < 0 || r.Offset > 0 && r.Revision == "" {
			return nil, fmt.Errorf("use tree_sha256 to continue")
		}
		result, err := e.browsers.run(ctx, r)
		if err != nil {
			return nil, err
		}
		tree, ok := result["search_tree"].(string)
		if !ok {
			return nil, fmt.Errorf("tree not available")
		}
		delete(result, "search_tree")
		result["found"] = searchTree(tree, pattern, r.Offset)
		if r.Annotate && result["image"] != nil {
			if err := annotate(result); err != nil {
				return nil, err
			}
		}
		return result, nil
	}
	result, err := e.browsers.run(ctx, r)
	if err != nil {
		return nil, err
	}
	if r.Op == "bundle" {
		rows, _ := result["captures"].([]any)
		pages := []Page{}
		for _, row := range rows {
			data, ok := row.(map[string]any)
			if !ok {
				continue
			}
			p := Page{State: "readable", Tier: "live", At: time.Now().Unix()}
			p.URL, _ = data["url"].(string)
			p.Final = p.URL
			p.Title, _ = data["title"].(string)
			p.Text, _ = data["text"].(string)
			p.Trimmed, _ = data["truncated"].(bool)
			if _, ok := valid(p.URL); !ok || strings.TrimSpace(p.Text) == "" {
				continue
			}
			e.remember(&p)
			p.window(0, 160)
			pages = append(pages, p)
		}
		result["captures"] = pages
	}
	if r.Op == "capture" || r.Op == "figure" || r.Op == "dataset" || r.Op == "table_collect" {
		data, ok := result["capture"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("capture unavailable")
		}
		page := Page{State: "readable", Tier: "live", At: time.Now().Unix()}
		page.URL, _ = data["url"].(string)
		page.Final = page.URL
		page.Title, _ = result["title"].(string)
		page.Text, _ = data["text"].(string)
		page.Trimmed, _ = data["truncated"].(bool)
		if strings.TrimSpace(page.Text) == "" {
			page.State = "empty"
		}
		page.Image, _ = result["image"].(string)
		page.ImageSHA, _ = result["image_sha256"].(string)
		if r.Op == "figure" {
			page.Tier = "figure"
			page.Reader = "figure"
		}
		if page.State == "empty" && page.Image != "" {
			page.State = "visual"
		}
		if r.Op == "dataset" || r.Op == "table_collect" {
			if err := attachTable(&page, data["table"]); err != nil {
				return nil, err
			}
		}
		e.remember(&page)
		page.tableSummary()
		page.Image = ""
		if r.Query != "" {
			page.find([]string{r.Query}, r.Exact)
		}
		page.window(0, 48000)
		result["capture"] = page
	}
	if r.Annotate && result["image"] != nil {
		if err := annotate(result); err != nil {
			return nil, err
		}
	}
	return result, nil
}
