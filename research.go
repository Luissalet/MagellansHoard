package main

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/net/html"
	"sort"
	"strings"
	"sync"
	"time"
)

type Page struct {
	SectionID      string            `json:"section_id,omitempty"`
	DocumentFormat string            `json:"document_format,omitempty"`
	Occurrence     *occurrenceResult `json:"occurrence,omitempty"`
	TitlePage      int               `json:"title_page,omitempty"`
	PaperTitle     string            `json:"matched_paper_title,omitempty"`
	ResolvedDOI    string            `json:"resolved_doi,omitempty"`
	Tracks         []mediaTrack      `json:"tracks,omitempty"`
	Cues           []cue             `json:"cues,omitempty"`
	CaptionSHA     string            `json:"caption_sha256,omitempty"`
	Publication    *publication      `json:"publication,omitempty"`
	Format         string            `json:"format,omitempty"`
	Table          *TableData        `json:"table,omitempty"`
	Image          string            `json:"image,omitempty"`
	ImageSHA       string            `json:"image_sha256,omitempty"`
	Trimmed        bool              `json:"source_truncated,omitempty"`
	Offset         int               `json:"text_offset,omitempty"`
	Next           int               `json:"next_text,omitempty"`
	FileSHA        string            `json:"file_sha256,omitempty"`
	Reader         string            `json:"reader,omitempty"`
	Units          []Unit            `json:"units,omitempty"`
	Coverage       []Coverage        `json:"coverage,omitempty"`
	Snapshot       string            `json:"snapshot,omitempty"`
	Warning        string            `json:"warning,omitempty"`

	TextSHA    string    `json:"text_sha256,omitempty"`
	TextLength int       `json:"text_length,omitempty"`
	Passages   []Passage `json:"passages,omitempty"`
	URL        string    `json:"url"`
	Final      string    `json:"final_url"`
	Title      string    `json:"title"`
	Status     int       `json:"status"`
	State      string    `json:"state"`
	Tier       string    `json:"tier"`
	Text       string    `json:"text"`
	Error      string    `json:"error,omitempty"`
	At         int64     `json:"at"`
	Links      []Hit     `json:"links,omitempty"`
}

func links(src, base string) []Hit {
	return pageLinks(src, base, 60)
}

func pageLinks(src, base string, limit int) []Hit {
	return collectLinks(src, base, limit, false)
}

func collectLinks(src, base string, limit int, aliases bool) []Hit {
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return nil
	}
	u, ok := valid(base)
	if !ok {
		return nil
	}
	var result []Hit
	seen := map[string]bool{}
	for a := range root.Descendants() {
		if a.Type != html.ElementNode || a.Data != "a" {
			continue
		}
		var dest string
		for _, attr := range a.Attr {
			if attr.Key == "href" {
				dest = attr.Val
				break
			}
		}
		if dest == "" || strings.HasPrefix(dest, "#") {
			continue
		}
		v, err := u.Parse(dest)
		if err != nil {
			continue
		}
		key := identity(v.String())
		if key == "" || (!aliases && seen[key]) {
			continue
		}
		label := ""
		for x := range a.Descendants() {
			if x.Type == html.TextNode {
				label += x.Data + " "
			}
		}
		if label = clean(label); label == "" {
			continue
		}
		if aliases {
			// A table of contents can use several labels for the same destination.
			// Keep distinct labels until ranking and skip links with parameters.
			if v.RawQuery != "" || v.ForceQuery {
				continue
			}
			key += "\x00" + clip(label, 130)
			if seen[key] {
				continue
			}
		}
		seen[key] = true
		result = append(result, Hit{URL: v.String(), Title: clip(label, 130), Host: v.Hostname(), Rank: len(result) + 1})
		if len(result) == limit {
			break
		}
	}
	return result
}
func pageState(p Page, blocked, ok bool) string {
	if blocked || p.Status == 401 || p.Status == 403 || p.Status == 429 {
		return "blocked"
	}
	if p.Status == 404 || p.Status == 410 {
		return "missing"
	}
	if !ok || p.Status >= 400 || identity(p.Final) == "" {
		return "unavailable"
	}
	if identity(p.Final) != identity(p.URL) {
		return "redirect"
	}
	low := strings.ToLower(p.Title + " " + clip(p.Text, 280))
	for _, phrase := range []string{"han volado los anuncios", "anuncio ya no está disponible", "page not found", "página no encontrada", "anuncio ha sido eliminado", "anuncio ha caducado"} {
		if strings.Contains(low, phrase) {
			return "suspect"
		}
	}
	if strings.TrimSpace(p.Text) == "" {
		return "empty"
	}
	return "readable"
}
func (e *Engine) read(ctx context.Context, r Request) (Page, error) {
	if _, ok := valid(r.URL); !ok {
		return Page{}, fmt.Errorf("public HTTP(S) URL required")
	}
	if r.Tier == "" {
		r.Tier = "auto"
	}
	if r.Tier != "auto" && r.Tier != "http" && r.Tier != "browser" {
		return Page{}, fmt.Errorf("invalid tier")
	}
	select {
	case e.jobs <- struct{}{}:
		defer func() { <-e.jobs }()
	case <-ctx.Done():
		return Page{}, ctx.Err()
	}
	address := r.URL
	if r.section != "" {
		address, _, _ = strings.Cut(address, "#")
	}
	req := M{"url": address, "extract": "readable", "profile": "public", "tier": r.Tier, "timeout": 18, "max_bytes": 2000000, "respect_robots": true}
	if r.Fresh {
		req["cache_ttl_s"] = 0
	}
	body, _ := json.Marshal(req)
	var raw struct {
		Status             int
		ContentType        string `json:"content_type"`
		OK, Blocked, Stale bool
		Final              string `json:"final_url"`
		Error, Text, Tier  string
		Extract            struct {
			Title, Text string
			Cut         bool `json:"text_truncated"`
		}
		Truncated bool
		Cut       bool `json:"text_truncated"`
	}
	err := e.json(ctx, e.cfg.Hub+"/api/web/fetch", string(body), e.hubAuth(), &raw)
	p := Page{URL: r.URL, Final: raw.Final, Status: raw.Status, Error: clip(raw.Error, 200), At: time.Now().Unix(), Tier: raw.Tier}
	if err != nil {
		p.Error = "Hub: " + err.Error()
	}
	if p.Final == "" {
		p.Final = p.URL
	}
	if _, ok := valid(p.Final); !ok {
		p.Final = ""
		raw.OK = false
	}
	if r.section != "" {
		if !raw.OK || raw.Blocked || raw.Stale || raw.Status != 200 || identity(p.URL) != identity(p.Final) || raw.Cut || raw.Truncated || strings.TrimSpace(strings.ToLower(strings.Split(raw.ContentType, ";")[0])) != "text/html" {
			return Page{}, fmt.Errorf("a complete public HTML response from this address is required")
		}
		p.Title = clip(clean(raw.Extract.Title), 300)
		p.Text = raw.Extract.Text
		if state := pageState(p, false, true); state != "readable" && state != "empty" {
			return Page{}, fmt.Errorf("section source unavailable")
		}
		p.Text, err = htmlSection(raw.Text, r.section)
		if err != nil {
			return Page{}, err
		}
		p.SectionID = r.section
		p.Reader = "HTML section"
		p.State = pageState(p, false, true)
		p.Warning = "Solo el texto HTML del fragmento indicado. No incluye el resto del documento ni comprueba estilos CSS."
		p.Publication = publicationOf(raw.Text, p.Final, p.Title)
		return p, nil
	}
	if !raw.OK && !raw.Stale && !raw.Blocked && raw.Status == 200 && strings.Contains(raw.Error, "not a text document") {
		return e.document(ctx, r, p)
	}
	if raw.OK && !raw.Blocked && !raw.Stale && p.Status == 200 && identity(p.URL) == identity(p.Final) && webVTT(raw.Text, raw.Truncated || raw.Cut, &p) {
		p.State = pageState(p, false, true)
		return p, nil
	}
	if raw.OK {
		p.Title = clip(clean(raw.Extract.Title), 300)
		text := strings.TrimSpace(raw.Extract.Text)
		if r.Format != "markdown" && len(text) < 240 && !raw.Stale && !raw.Blocked && raw.Status == 200 && identity(p.URL) == identity(p.Final) {
			if body := articleParagraphs(raw.Text); len(body) > 320 {
				text = body
				p.Warning = "Short extract replaced with paragraphs from the public article markup"
			}
		}
		if r.Format == "markdown" {
			if md, cut := markdownPage(raw.Text, p.Final); md != "" {
				text = md
				p.Format = "markdown"
				raw.Cut = raw.Cut || cut
			} else {
				p.Warning = "Markdown unavailable, returned readable text"
			}
		}
		p.Text = clip(text, maxReader)
		p.Trimmed = raw.Truncated || raw.Cut || raw.Extract.Cut || len(p.Text) < len(text)
		if r.mapping {
			if links, ok, partial := xmlLinks(raw.Text); ok {
				p.Trimmed = p.Trimmed || partial
				p.Links = links
				p.Text = raw.Text
			} else {
				p.Links = pageLinks(raw.Text, p.Final, 5001)
			}
			if len(p.Links) > 5000 {
				p.Trimmed = true
			}
		} else if r.collectAnchors {
			p.Links = collectLinks(raw.Text, p.Final, 1000, true)
		} else if r.exploring {
			// Search the whole bounded HTML response before selecting the top results.
			p.Links = pageLinks(raw.Text, p.Final, 0)
		} else {
			p.Links = links(raw.Text, p.Final)
		}
	}
	p.State = pageState(p, raw.Blocked, raw.OK)
	if r.ResolveDOI && p.State == "redirect" && !raw.Stale {
		if doi := landingDOI(p, raw.Text); doi != "" {
			landing := p
			landing.URL = p.Final
			if pageState(landing, false, true) == "readable" {
				p.State = "readable"
				p.ResolvedDOI = doi
			}
		}
	}
	if r.mapping && p.State == "empty" && len(p.Links) > 0 {
		p.State = "readable"
	}
	if raw.Stale {
		p.State = "stale"
	} else if p.State == "readable" || p.State == "empty" {
		p.Tracks = tracksOf(raw.Text, p.Final)
	}
	if p.State == "readable" {
		p.Publication = publicationOf(raw.Text, p.Final, p.Title)
		if p.Publication != nil && raw.Truncated {
			p.Publication.Partial = true
		}
	}
	return p, nil
}

var fold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func searchText(s string) string { return fold.Replace(strings.ToLower(s)) }

func scoreLink(h Hit, words []string) int {
	title, address := searchText(h.Title), searchText(h.URL)
	score := 0
	for _, w := range words {
		switch {
		case title == w:
			score += 5
		case strings.Contains(title, w):
			score += 3
		case strings.Contains(address, w):
			score += 2
		case len(w) >= 5 && strings.HasSuffix(w, "s") && strings.Contains(title, strings.TrimSuffix(w, "s")):
			score++
		}
	}
	return score
}
func (e *Engine) explore(ctx context.Context, r Request) (any, error) {
	words := strings.Fields(searchText(r.Query))
	if len(words) > 50 || len(r.Query) > 3000 {
		return nil, fmt.Errorf("query too long")
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("query is required")
	}
	if err := r.domainRules(); err != nil {
		return nil, err
	}
	if !r.allowsSource(r.URL) {
		return nil, fmt.Errorf("address outside allowed domains")
	}
	r.exploring = true
	p, err := e.read(ctx, r)
	if err != nil {
		return nil, err
	}
	r.checkSource(&p)
	if p.State != "readable" {
		return nil, fmt.Errorf("cannot follow links: %s", p.State)
	}
	base, _ := valid(p.Final)
	picks := []Hit{}
	for _, h := range p.Links {
		if !strings.EqualFold(h.Host, base.Hostname()) || identity(h.URL) == identity(p.Final) {
			continue
		}
		score := scoreLink(h, words)
		if score > 0 {
			h.Rank = score
			h.Engine = "links"
			picks = append(picks, h)
		}
	}
	sort.SliceStable(picks, func(i, j int) bool { return picks[i].Rank > picks[j].Rank })
	if r.Limit < 1 {
		r.Limit = 3
	}
	picks = picks[:min(len(picks), min(6, r.Limit))]
	pages := []Page{}
	for i, h := range picks {
		if ctx.Err() != nil {
			break
		}
		picks[i].Rank = i + 1
		child, err := e.read(ctx, Request{URL: h.URL, Tier: r.Tier, Fresh: r.Fresh, OCR: r.OCR})
		if err != nil {
			return nil, err
		}
		r.checkSource(&child)
		child.Links = nil
		e.preview(&child, []string{r.Query}, r.Exact)
		pages = append(pages, child)
	}
	return M{"hits": picks[:len(pages)], "pages": pages, "parent": p.Final, "queries": []string{r.Query}}, nil
}

// Promote distinct indexed pages in rounds across the requested domains.
// Supplied links stay first. One other host gets the next turn if available.
func (r Request) readingOrder(hits []Hit) []Hit {
	if r.PreferredReads == 0 {
		return hits
	}
	out := make([]Hit, 0, len(hits))
	used := make([]bool, len(hits))
	for i, h := range hits {
		if h.SeedIndex > 0 {
			out = append(out, h)
			used[i] = true
		}
	}
	count := 0
	for count < r.PreferredReads {
		before := count
		for _, d := range r.Prefer {
			for i, h := range hits {
				if used[i] || !preferred(h.Host, []string{d}) || newsHit(r, h) && fromNewsIndex(h.URL) {
					continue
				}
				h.Preferred = true
				h.PreferredPick = count + 1
				out = append(out, h)
				used[i] = true
				count++
				break
			}
			if count == r.PreferredReads {
				break
			}
		}
		if count == before {
			break
		}
	}
	for i, h := range hits {
		if !used[i] && !preferred(h.Host, r.Prefer) && !(newsHit(r, h) && fromNewsIndex(h.URL)) {
			out = append(out, h)
			used[i] = true
			break
		}
	}
	for i, h := range hits {
		if !used[i] {
			out = append(out, h)
		}
	}
	return out
}

func (r Request) validateReadingOrder() error {
	if r.PreferredReads == 0 {
		return nil
	}
	if r.PreferredReads < 2 || r.PreferredReads > 3 || r.ReadBudget == 0 || r.URLs != nil ||
		len(r.Prefer) == 0 || len(r.Prefer) > 2 || len(r.SeedURLs)+r.PreferredReads >= r.Limit {
		return fmt.Errorf("preferred_reads requires discovery, read_budget, one or two preferred domains and room for 2 or 3 reads plus another result after seeds")
	}
	for i, d := range r.Prefer {
		if !validDomain(d) || domainMatches(sourceDomain(d), r.ExcludeDomains) ||
			i > 0 && (domainMatches(sourceDomain(d), r.Prefer[:i]) || domainMatches(sourceDomain(r.Prefer[0]), r.Prefer[i:])) {
			return fmt.Errorf("use distinct non-overlapping preferred hosts within scope")
		}
	}
	return nil
}

func (e *Engine) research(ctx context.Context, r Request) (any, error) {
	if _, err := routes(r); err != nil {
		return nil, err
	}
	if err := r.dateLimits(); err != nil {
		return nil, err
	}
	if err := validateContext(r.ContextChars); err != nil {
		return nil, err
	}
	queries := append([]string{}, r.Queries...)
	if r.Query != "" {
		queries = append([]string{r.Query}, queries...)
	}
	if r.PassageQueries != nil {
		if len(r.PassageQueries) < 1 || len(r.PassageQueries) > 5 || r.URLs != nil {
			return nil, fmt.Errorf("passage_queries requires discovery and one to five distinct phrases")
		}
		seen := map[string]bool{}
		for _, q := range r.PassageQueries {
			key := strings.ToLower(clean(q))
			if key == "" || len(q) > 3000 || seen[key] {
				return nil, fmt.Errorf("use distinct non-empty passage queries")
			}
			seen[key] = true
		}
	}
	if !validFormat(r.Format) {
		return nil, fmt.Errorf("use text or markdown")
	}
	if err := r.paperOptions(); err != nil {
		return nil, err
	}
	if r.PreferredReads != 0 {
		if r.Limit < 1 {
			r.Limit = 5
		}
		if err := r.validateReadingOrder(); err != nil {
			return nil, err
		}
	}
	if r.PaperTitle != "" && len(r.URLs) != 1 {
		return nil, fmt.Errorf("paper_title requires one direct URL")
	}
	if r.PreferPDF && r.URLs != nil {
		return nil, fmt.Errorf("prefer_open_pdf applies only to discovery")
	}
	if r.FollowLinks != 0 && (r.FollowLinks < 1 || r.FollowLinks > 6 || len(queries) == 0 || len(r.URLs) == 0 || len(r.URLs)+r.FollowLinks > 12 || r.PaperTitle != "") {
		return nil, fmt.Errorf("follow_links requires 1–6 additional reads, direct URLs, a passage query and at most twelve total URLs, without paper_title")
	}
	if r.CoverQueries && r.ReadBudget == 0 {
		return nil, fmt.Errorf("cover_queries requires read_budget for discovery")
	}
	if r.URLs != nil {
		if r.SeedURLs != nil {
			return nil, fmt.Errorf("seed_urls requires discovery")
		}
		if r.ReadBudget != 0 {
			return nil, fmt.Errorf("read_budget applies only to discovery")
		}
		return e.readSources(ctx, r, queries)
	}
	if len(queries) == 0 || len(queries) > 5 {
		return nil, fmt.Errorf("provide one to five queries")
	}
	if r.Limit < 1 {
		r.Limit = 5
	}
	r.Limit = min(12, r.Limit)
	if r.ReadBudget != 0 && (r.ReadBudget < r.Limit || r.ReadBudget > 12) {
		return nil, fmt.Errorf("read_budget must be between limit and 12")
	}
	seeds, err := r.seedSources()
	if err != nil {
		return nil, err
	}
	rows := make([]Results, len(queries))
	var wg sync.WaitGroup
	for i, q := range queries {
		wg.Go(func() {
			sub := r
			sub.Query = q
			sub.PassageQueries = nil
			sub.SeedURLs = nil
			sub.Limit = 24
			v, err := e.search(ctx, sub)
			if err != nil {
				v.Errors = map[string]string{"search": err.Error()}
			}
			rows[i] = v
		})
	}
	wg.Wait()
	var all []Hit
	excluded := combinedExclusions(rows)
	canonical := videoAliases(rows)
	issues := map[string]string{}
	for j := 0; j < 24; j++ {
		for i, row := range rows {
			if j == 0 {
				for k, v := range row.Errors {
					issues[fmt.Sprintf("%d/%s", i+1, k)] = v
				}
			}
			if j < len(row.Hits) && !excluded.rejects(row.Hits[j]) {
				all = append(all, canonical(row.Hits[j]))
			}
		}
	}
	merged := rank(all, r, issues)
	// Read distinct hosts first, then additional pages from the same host.
	picks, extra, indirect := []Hit{}, []Hit{}, []Hit{}
	hosts := map[string]bool{}
	for _, h := range merged.Hits {
		if newsHit(r, h) && fromNewsIndex(h.URL) {
			indirect = append(indirect, h)
			continue
		}
		if hosts[h.Host] {
			extra = append(extra, h)
		} else {
			picks = append(picks, h)
			hosts[h.Host] = true
		}
	}
	picks = append(picks, extra...)
	picks = append(picks, indirect...)
	searches := queries
	if r.PassageQueries != nil {
		queries = r.PassageQueries
	}
	if len(seeds) > 0 {
		ids := map[string]bool{}
		for _, h := range seeds {
			ids[identity(h.URL)] = true
		}
		for _, h := range picks {
			if !ids[identity(h.URL)] {
				seeds = append(seeds, h)
			}
		}
		picks = seeds
		if r.Domain != "" {
			r.IncludeDomains = []string{r.Domain}
			r.Domain = ""
		}
	}
	picks, pages, selection := e.selectSources(ctx, r, queries, r.readingOrder(picks))
	for i := range picks {
		picks[i].Rank = i + 1
		if picks[i].SeedIndex > 0 && pages[i].State == "readable" && pages[i].Title != "" {
			picks[i].Title = pages[i].Title
		}
	}
	merged.Hits = picks
	result := M{"hits": picks, "pages": pages, "errors": issues, "at": merged.At, "engines": merged.Engines, "queries": queries}
	if r.PassageQueries != nil {
		result["search_queries"] = searches
	}
	if r.ContextChars > 0 {
		result["context"] = compactResearch(pages, picks, len(queries), r.ContextChars)
	}
	if r.ReadBudget > 0 {
		result["selection"] = selection
	}
	r.dateSummary(result, pages, picks)
	return result, nil
}

func (r Request) seedSources() (hits []Hit, err error) {
	if r.SeedURLs == nil {
		return nil, nil
	}
	if r.URLs != nil || len(r.SeedURLs) == 0 || len(r.SeedURLs) > 5 || len(r.SeedURLs) > r.Limit || r.ReadBudget == 0 {
		return nil, fmt.Errorf("use seed_urls with discovery, read_budget and one to five addresses within limit")
	}
	if r.Domain != "" {
		r.IncludeDomains = []string{r.Domain}
		r.Domain = ""
	}
	if err = r.domainRules(); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for i, raw := range r.SeedURLs {
		raw = strings.TrimSpace(raw)
		u, ok := valid(raw)
		key := identity(raw)
		if !ok || u.Scheme != "https" || !r.allowsSource(raw) || seen[key] || key == "" {
			return nil, fmt.Errorf("expected a distinct public HTTPS source within scope at seed_urls position %d", i+1)
		}
		seen[key] = true
		hits = append(hits, Hit{URL: raw, Host: u.Hostname(), Engine: "direct", Title: u.Hostname(), SeedIndex: i + 1})
	}
	return hits, nil
}
