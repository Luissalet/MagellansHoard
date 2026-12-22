package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

type M map[string]any
type Config struct {
	Port       int
	Hub        string
	Searx      string
	SSH        string
	RemotePort int
}
type Request struct {
	section          string
	SuggestParts     bool            `json:"suggest_parts,omitempty"`
	Pinned           []pinnedPassage `json:"pinned,omitempty"`
	SeedURLs         []string        `json:"seed_urls,omitempty"`
	PassageQueries   []string        `json:"passage_queries,omitempty"`
	ProductPaths     bool            `json:"product_paths,omitempty"`
	FollowLinks      int             `json:"follow_links,omitempty"`
	PreferredReads   int             `json:"preferred_reads,omitempty"`
	PreferPDF        bool            `json:"prefer_open_pdf,omitempty"`
	PaperTitle       string          `json:"paper_title,omitempty"`
	IncludeDomains   allowedDomains  `json:"include_domains,omitempty"`
	ExcludeDomains   []string        `json:"exclude_domains,omitempty"`
	PublishedFrom    string          `json:"published_from,omitempty"`
	CoverQueries     bool            `json:"cover_queries,omitempty"`
	ResolveDOI       bool            `json:"resolve_doi,omitempty"`
	ReadBudget       int             `json:"read_budget,omitempty"`
	PublishedThrough string          `json:"published_through,omitempty"`
	Country          string          `json:"country,omitempty"`
	PlaceLanguage    string          `json:"place_language,omitempty"`
	PlaceID          int             `json:"place_id,omitempty"`
	ForecastDays     int             `json:"forecast_days,omitempty"`
	Format           string          `json:"format,omitempty"`
	ImageLicense     string          `json:"image_license,omitempty"`
	MinWidth         int             `json:"min_width,omitempty"`
	MinHeight        int             `json:"min_height,omitempty"`
	guest            bool
	Postcode         string      `json:"postcode,omitempty"`
	Province         string      `json:"province,omitempty"`
	City             string      `json:"city,omitempty"`
	Variant          string      `json:"variant,omitempty"`
	Seconds          int         `json:"time_budget_s,omitempty"`
	Indices          []int       `json:"indices,omitempty"`
	ContextChars     int         `json:"context_chars,omitempty"`
	Saved            []savedTab  `json:"saved,omitempty"`
	Input            M           `json:"input,omitempty"`
	Schema           []fieldSpec `json:"schema,omitempty"`
	Languages        []string    `json:"languages,omitempty"`
	Prefer           []string    `json:"prefer,omitempty"`
	Channels         []string    `json:"channels,omitempty"`
	Page             int         `json:"page,omitempty"`
	language         string
	X                *int       `json:"x,omitempty"`
	Y                *int       `json:"y,omitempty"`
	Near             string     `json:"near,omitempty"`
	RankControls     bool       `json:"rank_controls,omitempty"`
	Annotate         bool       `json:"annotate,omitempty"`
	Version          int        `json:"version,omitempty"`
	Region           []int      `json:"region,omitempty"`
	Revisions        []string   `json:"revisions,omitempty"`
	UI               bool       `json:"ui,omitempty"`
	Revision         string     `json:"revision,omitempty"`
	URLs             sourceURLs `json:"urls,omitempty"`
	Fields           []string   `json:"fields,omitempty"`
	Target           string     `json:"target,omitempty"`
	Project          string     `json:"project,omitempty"`
	Exact            bool       `json:"exact,omitempty"`
	Delta            bool       `json:"delta,omitempty"`
	Table            int        `json:"table,omitempty"`
	Row              int        `json:"row,omitempty"`
	Column           int        `json:"column,omitempty"`
	Condition        string     `json:"condition,omitempty"`
	Role             string     `json:"role,omitempty"`
	TimeoutMS        *int       `json:"timeout_ms,omitempty"`
	Expect           string     `json:"expect,omitempty"`
	Steps            []Step     `json:"steps,omitempty"`
	OCR              bool       `json:"ocr,omitempty"`
	Budget           int        `json:"budget,omitempty"`
	Index            int        `json:"index,omitempty"`
	Depth            int        `json:"depth,omitempty"`

	mapping        bool
	exploring      bool
	collectAnchors bool
	Occurrence     *int     `json:"occurrence,omitempty"`
	TextOffset     int      `json:"text_offset"`
	Op             string   `json:"op"`
	Session        string   `json:"session"`
	Ref            string   `json:"ref"`
	Value          string   `json:"value"`
	Image          bool     `json:"image"`
	Offset         int      `json:"offset"`
	Query          string   `json:"query"`
	Queries        []string `json:"queries"`
	URL            string   `json:"url"`
	Scope          string   `json:"scope"`
	Source         string   `json:"source"`
	Limit          int      `json:"limit"`
	Days           int      `json:"freshness_days"`
	Fresh          bool     `json:"fresh"`
	Domain         string   `json:"domain"`
	Exclude        string   `json:"exclude"`
	Tier           string   `json:"tier"`
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Note           string   `json:"note"`
	Minutes        int      `json:"minutes"`
	Action         string   `json:"action"`
}
type Hit struct {
	SeedIndex     int         `json:"seed_index,omitempty"`
	Via           *linkOrigin `json:"via,omitempty"`
	Copy          *paperCopy  `json:"open_pdf,omitempty"`
	Video         *videoInfo  `json:"video,omitempty"`
	News          *newsOrigin `json:"news,omitempty"`
	Media         *imageInfo  `json:"media,omitempty"`
	Authors       []string    `json:"authors,omitempty"`
	DOI           string      `json:"doi,omitempty"`
	Archived      bool        `json:"archived,omitempty"`
	Stars         int         `json:"stars,omitempty"`
	Language      string      `json:"language,omitempty"`
	PreferredPick int         `json:"preferred_pick,omitempty"`
	Preferred     bool        `json:"preferred,omitempty"`
	Routes        []pathRank  `json:"routes,omitempty"`
	Title         string      `json:"title"`
	URL           string      `json:"url"`
	Snippet       string      `json:"snippet"`
	Engine        string      `json:"engine"`
	Rank          int         `json:"rank"`
	Published     string      `json:"published,omitempty"`
	Host          string      `json:"host"`
}
type Results struct {
	excluded exclusions
	Hits     []Hit             `json:"hits"`
	Errors   map[string]string `json:"errors"`
	Engines  []string          `json:"engines"`
	At       int64             `json:"at"`
	Cached   bool              `json:"cached"`
}
type Engine struct {
	placeCalls placeQuota
	sealed     sealedCache
	maps       mapHistory
	archive    archive
	desk       desk

	videoSlots           chan struct{}
	newsSlots            chan struct{}
	browsers             fleet
	cfg                  Config
	client               *http.Client
	token, dir, hubToken string
	mu                   sync.Mutex
	cache                map[string]Results
	flight               singleflight.Group
	slots                chan struct{}
	jobs                 chan struct{}
	calls, reuse         atomic.Int64
	library              Library
}

func newEngine(cfg Config) *Engine {
	return &Engine{cfg: cfg, videoSlots: make(chan struct{}, 6), newsSlots: make(chan struct{}, 5), client: &http.Client{Timeout: 32 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cache: map[string]Results{}, slots: make(chan struct{}, 6), jobs: make(chan struct{}, 4)}
}
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:min(n, len(r))])
}
func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func valid(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 4096 || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return nil, false
	}
	h := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if !strings.Contains(h, ".") || strings.ContainsAny(h, "\\%") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".localhost") {
		return nil, false
	}
	if a := net.ParseIP(h); a != nil && (!a.IsGlobalUnicast() || a.IsPrivate()) {
		return nil, false
	}
	return u, true
}

var advert = regexp.MustCompile("^(utm_.*|fbclid|gclid|msclkid|mc_cid|mc_eid)$")

func identity(raw string) string {
	u, ok := valid(raw)
	if !ok {
		return ""
	}
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		if advert.MatchString(strings.ToLower(k)) {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	if u.Path == "/" {
		u.Path = ""
	}
	return u.String()
}

// For an isolated installation, keep the local MCP credential independent
// from the registered credential used for requests to the local Hub.
func (e *Engine) hubAuth() string {
	if e.hubToken != "" {
		return e.hubToken
	}
	return e.token
}
func (e *Engine) json(ctx context.Context, endpoint string, body string, token string, out any) error {
	method := "GET"
	if body != "" {
		method = "POST"
	}
	r, err := http.NewRequestWithContext(ctx, method, endpoint, strings.NewReader(body))
	if err != nil {
		return err
	}
	r.Header.Set("Accept", "application/json")
	r.Header.Set("User-Agent", "MagellansHoard/"+version+" (https://github.com/Luissalet/MagellansHoard)")
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(r)
	if err != nil {
		return fmt.Errorf("network unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		if strings.HasPrefix(endpoint, fmt.Sprintf("http://127.0.0.1:%d/api/agent/call", e.cfg.Port)) {
			var msg struct{ Error string }
			if json.NewDecoder(io.LimitReader(resp.Body, 2048)).Decode(&msg) == nil && msg.Error != "" {
				return fmt.Errorf("%s", clip(msg.Error, 400))
			}
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

type metaResult struct {
	Results []struct {
		Title, URL, Content, Engine, PublishedDate string
		Engines                                    []string
	}
	Failed [][]any `json:"unresponsive_engines"`
}

var alias = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,80}$")

func (e *Engine) meta(ctx context.Context, r Request, q string) ([]Hit, map[string]string) {
	params := url.Values{"q": {q}, "format": {"json"}, "language": {r.language}}
	if r.Page > 1 {
		params.Set("pageno", fmt.Sprint(r.Page))
	}
	if d := r.Days; d > 0 {
		tr := "year"
		switch {
		case d <= 1:
			tr = "day"
		case d <= 7:
			tr = "week"
		case d <= 31:
			tr = "month"
		case d > 365:
			tr = ""
		}
		if tr != "" {
			params.Set("time_range", tr)
		}
	}
	var raw metaResult
	var err error
	if e.cfg.SSH != "" {
		// Only a configured host alias and a numeric loopback port enter the SSH command.
		// The URL-encoded query is sent on stdin, never through a command string.
		if !alias.MatchString(e.cfg.SSH) {
			return nil, map[string]string{"web": "invalid SSH alias"}
		}
		cmd := exec.CommandContext(ctx, "ssh", "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=4", e.cfg.SSH,
			fmt.Sprintf("curl -fsS --max-time 11 -d @- http://127.0.0.1:%d/search", e.cfg.RemotePort))
		hideWindow(cmd)
		cmd.Stdin = strings.NewReader(params.Encode())
		pipe, x := cmd.StdoutPipe()
		if x != nil {
			return nil, map[string]string{"web": "pipe unavailable"}
		}
		if err = cmd.Start(); err == nil {
			err = json.NewDecoder(io.LimitReader(pipe, 8<<20)).Decode(&raw)
			pipe.Close()
			if w := cmd.Wait(); err == nil {
				err = w
			}
		}
	} else {
		err = e.json(ctx, strings.TrimSuffix(e.cfg.Searx, "/")+"/search?"+params.Encode(), "", "", &raw)
	}
	errors := map[string]string{}
	if err != nil {
		return nil, map[string]string{"web": "provider unavailable"}
	}
	for _, f := range raw.Failed {
		if len(f) > 1 {
			errors[fmt.Sprint(f[0])] = clip(fmt.Sprint(f[1]), 100)
		}
	}
	var hits []Hit
	for _, x := range raw.Results {
		if x.Engine == "" {
			x.Engine = "web"
		}
		if len(x.Engines) > 1 {
			x.Engine = strings.Join(x.Engines, "+")
		}
		hits = append(hits, Hit{Title: x.Title, URL: x.URL, Snippet: x.Content, Engine: x.Engine, Published: x.PublishedDate})
	}
	return hits, errors
}
func (e *Engine) retrieve(ctx context.Context, r Request) Results {
	q := r.Query
	if r.Domain != "" {
		q += " site:" + r.Domain
	}
	var items []Hit
	errors := map[string]string{}
	var err error
	switch r.Source {
	case "news":
		// Discover via RSS and look up publisher headlines for opaque index links.
		var out struct {
			Hits   []Hit
			Errors map[string]string
		}
		params := M{"query": q, "limit": 32, "news": true}
		if r.Days > 0 {
			params["freshness_days"] = r.Days
		}
		body, _ := json.Marshal(params)
		err = e.json(ctx, e.cfg.Hub+"/api/web/search", string(body), e.hubAuth(), &out)
		items = out.Hits
		for k, v := range out.Errors {
			errors[k] = v
		}
		if err == nil {
			return e.newsResults(ctx, r, items, errors)
		}
	case "videos":
		return e.specialist(ctx, r, e.videoLookup("YouTube", "youtube.com"), e.videoLookup("Vimeo", "vimeo.com"), lookup{"sepia", e.peerVideos})
	case "images":
		if r.Days > 0 {
			return rank(nil, r, map[string]string{"images": "Publication dates are unavailable. Omit freshness_days for images."})
		}
		return e.specialist(ctx, r, lookup{"commons", e.commons}, lookup{"openverse", e.openverse})
	case "papers":
		return e.specialist(ctx, r, lookup{"arxiv", e.arxiv}, lookup{"crossref", e.crossref}, lookup{"openalex", e.openAlex})
	case "code":
		return e.repositories(ctx, r)
	default:
		items, errors = e.meta(ctx, r, q)
		if len(items) == 0 && errors["web"] != "" && e.cfg.Hub != "" {
			// The search engine is down: the Hub has its own way to the web.
			var out struct{ Hits []Hit }
			body, _ := json.Marshal(M{"query": q, "limit": 24})
			if e.json(ctx, e.cfg.Hub+"/api/web/search", string(body), e.hubAuth(), &out) == nil && len(out.Hits) > 0 {
				items, errors = out.Hits, map[string]string{}
			}
		}
	}
	if err != nil {
		errors[r.Source] = clip(err.Error(), 120)
	}
	return rank(items, r, errors)
}
func normalizedDomain(raw string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), "www.")
}

// Keep provider order, but credit a provider only once across query variants.
func mergeEngines(names string) string {
	seen := map[string]bool{}
	var unique []string
	for _, name := range strings.Split(names, "+") {
		name = strings.TrimSpace(name)
		if name != "" && !seen[name] {
			seen[name] = true
			unique = append(unique, name)
		}
	}
	return strings.Join(unique, "+")
}
func rank(items []Hit, r Request, errors map[string]string) Results {
	r.Domain = normalizedDomain(r.Domain)
	out := Results{Hits: []Hit{}, Errors: errors, Engines: []string{}, At: time.Now().Unix()}
	seen := map[string]int{}
	engines := map[string]bool{}
	for _, h := range items {
		key := identity(h.URL)
		if key == "" {
			continue
		}
		u, _ := url.Parse(h.URL)
		h.Host = strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
		if r.Domain != "" && h.Host != r.Domain && !strings.HasSuffix(h.Host, "."+r.Domain) {
			continue
		}
		h.Title = clip(clean(h.Title), 300)
		h.Snippet = clip(clean(h.Snippet), 1000)
		if h.Title == "" {
			continue
		}
		skip := false
		searchable := strings.ToLower(strings.Join([]string{h.Title, h.Snippet, h.Host, strings.Join(h.Authors, " "), h.DOI, h.Language}, " "))
		if h.News != nil {
			searchable += " " + strings.ToLower(h.News.FeedTitle+" "+h.News.PublisherHost)
		}
		if h.Video != nil {
			searchable += " " + strings.ToLower(h.Video.Author+" "+h.Video.Provider)
		}
		if h.Media != nil {
			searchable += " " + strings.ToLower(strings.Join([]string{h.Media.Creator, h.Media.License, h.Media.Provider}, " "))
		}
		for _, term := range strings.Split(r.Exclude, ",") {
			if term = strings.TrimSpace(term); term != "" && strings.Contains(searchable, strings.ToLower(term)) {
				skip = true
				break
			}
		}
		if skip {
			if out.excluded == nil {
				out.excluded = exclusions{}
			}
			out.excluded[exclusionKey(h.URL)] = true
			continue
		}
		h.Engine = mergeEngines(h.Engine)
		for _, s := range strings.Split(h.Engine, "+") {
			if s != "" {
				engines[s] = true
			}
		}
		if pos, ok := seen[key]; ok {
			old := &out.Hits[pos]
			mergeHit(old, h)
			continue
		}
		seen[key] = len(out.Hits)
		out.Hits = append(out.Hits, h)
	}
	if len(out.excluded) > 0 {
		kept := out.Hits[:0]
		for _, h := range out.Hits {
			if !out.excluded.rejects(h) {
				kept = append(kept, h)
			}
		}
		out.Hits = kept
	}
	// Keep the provider's rank within a domain, with a small bonus for corroboration.
	score := func(h Hit) int { return seen[identity(h.URL)] - min(2, strings.Count(h.Engine, "+")) }
	sort.SliceStable(out.Hits, func(i, j int) bool { return score(out.Hits[i]) < score(out.Hits[j]) })
	for i := range out.Hits {
		out.Hits[i].Rank = i + 1
	}
	for s := range engines {
		out.Engines = append(out.Engines, s)
	}
	sort.Strings(out.Engines)
	return out
}
func (e *Engine) singleSearch(ctx context.Context, r Request) (Results, error) {
	r.Query = clean(r.Query)
	r.Domain = normalizedDomain(r.Domain)
	if r.Query == "" || len(r.Query) > 3000 || r.Days < 0 || r.Days > 3650 || r.Domain != "" && !alias.MatchString(r.Domain) && !validDomain(r.Domain) {
		return Results{}, fmt.Errorf("invalid query, time range or domain")
	}
	if r.Source == "" {
		r.Source = "web"
	}
	if r.Source != "web" && r.Source != "papers" && r.Source != "code" && r.Source != "news" && r.Source != "images" && r.Source != "videos" {
		return Results{}, fmt.Errorf("invalid source")
	}
	if r.Limit < 1 {
		r.Limit = 10
	}
	b, _ := json.Marshal([]any{r.Query, r.Source, r.Domain, r.Exclude, r.Days, r.language, r.Page, r.MinWidth, r.MinHeight, r.ImageLicense, r.PreferPDF})
	key := string(b)
	e.calls.Add(1)
	e.mu.Lock()
	out, ok := e.cache[key]
	e.mu.Unlock()
	if ok && !r.Fresh && time.Since(time.Unix(out.At, 0)) < 10*time.Minute {
		out.Cached = true
		e.reuse.Add(1)
	} else {
		ch := e.flight.DoChan(key, func() (any, error) {
			c, cancel := context.WithTimeout(context.Background(), 16*time.Second)
			defer cancel()
			select {
			case e.slots <- struct{}{}:
				defer func() { <-e.slots }()
			case <-c.Done():
				return nil, c.Err()
			}
			result := e.retrieve(c, r)
			if len(result.Hits) > 0 {
				e.mu.Lock()
				if len(e.cache) >= 192 {
					for k := range e.cache {
						delete(e.cache, k)
						break
					}
				}
				e.cache[key] = result
				e.mu.Unlock()
			}
			return result, nil
		})
		select {
		case <-ctx.Done():
			return Results{}, ctx.Err()
		case x := <-ch:
			if x.Err != nil {
				return Results{}, x.Err
			}
			out = x.Val.(Results)
		}
	}
	out.Hits = out.Hits[:min(len(out.Hits), min(50, r.Limit))]
	return out, nil
}

func (e *Engine) crossref(ctx context.Context, r Request) ([]Hit, error) {
	var items []Hit
	var err error

	var out struct {
		Message struct {
			Items []struct {
				Title     []string
				URL, DOI  string
				Author    []struct{ Given, Family, Name string }
				Journal   []string `json:"container-title"`
				Published struct {
					Dates [][]int `json:"date-parts"`
				}
			}
		}
	}
	p := url.Values{"query.bibliographic": {r.Query}, "rows": {"20"}, "offset": {fmt.Sprint(max(0, r.Page-1) * 20)}}
	if r.Days > 0 {
		p.Set("filter", "from-pub-date:"+time.Now().UTC().AddDate(0, 0, -r.Days).Format("2006-01-02"))
	}
	err = e.json(ctx, "https://api.crossref.org/works?"+p.Encode(), "", "", &out)
	for _, x := range out.Message.Items {
		pub := ""
		if len(x.Published.Dates) > 0 {
			for i, d := range x.Published.Dates[0] {
				if i > 0 {
					pub += "-"
				}
				pub += fmt.Sprintf("%02d", d)
			}
		}
		authors := []string{}
		for _, a := range x.Author {
			if name := clean(a.Given + " " + a.Family + " " + a.Name); name != "" {
				authors = append(authors, name)
			}
		}
		items = append(items, paperHit(strings.Join(x.Title, " "), x.DOI, x.URL, pub, "crossref", strings.Join(x.Journal, ", "), authors))
	}
	return items, err
}

func (e *Engine) github(ctx context.Context, r Request) ([]Hit, error) {
	var items []Hit
	var err error

	var out struct {
		Items []struct {
			URL                   string `json:"html_url"`
			Name                  string `json:"full_name"`
			Archived              bool
			Stars                 int `json:"stargazers_count"`
			Description, Language string
			Pushed                string `json:"pushed_at"`
		}
	}
	query := r.Query
	if r.Days > 0 {
		query += " pushed:>=" + time.Now().UTC().AddDate(0, 0, -r.Days).Format("2006-01-02")
	}
	err = e.json(ctx, "https://api.github.com/search/repositories?q="+url.QueryEscape(query)+"&per_page=24&page="+fmt.Sprint(max(1, r.Page)), "", "", &out)
	for _, x := range out.Items {
		items = append(items, Hit{Title: x.Name, URL: x.URL, Snippet: x.Description, Engine: "github", Published: x.Pushed, Archived: x.Archived, Stars: x.Stars, Language: x.Language})
	}
	return items, err
}
