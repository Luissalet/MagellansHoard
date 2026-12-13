package main

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

const sealedIndex = "https://slabr.fr/sitemaps/pokemon-items-en-20-plus-1.xml"
const setsBase = "https://api.tcgdex.net/v2/"

var sealedURL = regexp.MustCompile("^https://slabr[.]fr/en/pokemon/items/([a-z0-9-]+)-[0-9]+$")
var nonWord = regexp.MustCompile("[^a-z0-9]+")
var editionType = regexp.MustCompile("(^| )(etb|elite trainer box|caja (de )?entrenador (de )?elite|booster bundle|booster box)( |$)")
var latin = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "&", " and ", "’", "", "'", "")

func priceWords(s string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(latin.Replace(strings.ToLower(s)), " "))
}

var shoppingPrefix = regexp.MustCompile("^((donde|puedo|encontrar|comprar|la|el|una|un|busco|quiero|buscar|mejor|cheap|buy|the) )+")

// Consume only complete shopping clauses. An edition or bundle after a language
// must survive normalization so it cannot silently select the ordinary box.
var shoppingSuffix = regexp.MustCompile("( en (espanol|ingles|castellano)( o (en )?(espanol|ingles|castellano))?| in english)?( lo mas barata( posible)?| precio)?( con envio( a [a-z]+)?| shipping to [a-z]+)?$")

func sealedName(query string) (string, string) {
	q := shoppingPrefix.ReplaceAllString(priceWords(query), "")
	q = shoppingSuffix.ReplaceAllString(q, "")
	m := editionType.FindStringSubmatch(q)
	if m == nil {
		return "", ""
	}
	kind := "elite trainer box"
	if strings.HasPrefix(m[2], "booster ") {
		kind = m[2]
	}
	q = clean(strings.Replace(q, m[0], " ", 1))
	for _, prefix := range []string{"pokemon tcg ", "pokemon ", "de "} {
		q = strings.TrimPrefix(q, prefix)
	}
	return q, kind
}

// Cache only the public catalogues. Price evidence always comes from a new product read.
type catalogEntry struct {
	raw   []byte
	until time.Time
}
type sealedCache struct {
	mu      sync.Mutex
	entries map[string]catalogEntry
}

func (e *Engine) guideRead(ctx context.Context, address string) ([]byte, error) {
	// Only the three fixed indexes and canonical product paths can reach the client.
	cached := address == sealedIndex || address == setsBase+"es/sets" || address == setsBase+"en/sets"
	if !cached && !sealedURL.MatchString(address) {
		return nil, errors.New("invalid_source")
	}
	if cached {
		e.sealed.mu.Lock()
		entry := e.sealed.entries[address]
		e.sealed.mu.Unlock()
		if time.Now().Before(entry.until) {
			return entry.raw, nil
		}
	}
	v, err, _ := e.flight.Do("guide:"+address, func() (any, error) {
		req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "Magellan/1.19 (local product research)")
		resp, err := e.client.Do(req)
		if err != nil {
			return nil, errors.New("reader_unavailable")
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("http_%d", resp.StatusCode)
		}
		const limit = 5 << 20
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if err != nil || len(body) > limit {
			return nil, errors.New("incomplete_source")
		}
		if cached {
			if address == sealedIndex && !bytes.Contains(body, []byte("<urlset ")) || address != sealedIndex && !json.Valid(body) {
				return nil, errors.New("invalid_catalog")
			}
			e.sealed.mu.Lock()
			if e.sealed.entries == nil {
				e.sealed.entries = map[string]catalogEntry{}
			}
			e.sealed.entries[address] = catalogEntry{body, time.Now().Add(6 * time.Hour)}
			e.sealed.mu.Unlock()
		}
		return body, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]byte), nil
}

type setName struct {
	ID   string
	Name string
}

func (e *Engine) matchSet(ctx context.Context, name string) map[string]string {
	names := map[string]map[string]string{}
	ids := map[string]bool{}
	for _, lang := range []string{"en", "es"} {
		var sets []setName
		data, err := e.guideRead(ctx, setsBase+lang+"/sets")
		if err != nil || json.Unmarshal(data, &sets) != nil {
			continue
		}
		for _, s := range sets {
			if s.ID == "" || s.Name == "" {
				continue
			}
			if names[s.ID] == nil {
				names[s.ID] = map[string]string{"id": s.ID}
			}
			names[s.ID][lang] = s.Name
			if priceWords(s.Name) == name {
				ids[s.ID] = true
			}
		}
	}
	// A translated set name in parentheses must agree with the same set ID.
	for id, s := range names {
		en, es := priceWords(s["en"]), priceWords(s["es"])
		if en != "" && es != "" && (name == en+" "+es || name == es+" "+en) {
			ids[id] = true
		}
	}
	if len(ids) == 1 {
		for id := range ids {
			return names[id]
		}
	}
	return nil
}

func sealedLink(raw []byte, title string) string {
	var index struct {
		Links []string `xml:"url>loc"`
	}
	if xml.Unmarshal(raw, &index) != nil {
		return ""
	}
	address := ""
	for _, link := range index.Links {
		parts := sealedURL.FindStringSubmatch(link)
		if parts == nil || priceWords(parts[1]) != title {
			continue
		}
		if address != "" && address != link {
			return ""
		}
		address = link
	}
	return address
}

func guideAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func guideText(n *html.Node) string {
	var s strings.Builder
	for x := range n.Descendants() {
		if x.Type == html.TextNode {
			s.WriteString(x.Data)
		}
	}
	return clean(s.String())
}

var decimalPrice = regexp.MustCompile("^[0-9]{1,6}([.][0-9]{1,2})?$")
var cardProduct = regexp.MustCompile("^[0-9]{1,10}$")
var marketLanguages = map[string]string{"EN": "1", "FR": "2", "DE": "3", "ES": "4", "IT": "5"}

func languageRow(row *html.Node) (M, string) {
	lang := guideAttr(row, "data-lang")
	code := marketLanguages[lang]
	if code == "" {
		return nil, ""
	}
	var price, href string
	for x := range row.Descendants() {
		if x.Type != html.ElementNode {
			continue
		}
		if v := guideAttr(x, "data-eur"); v != "" {
			if price != "" || guideAttr(x.Parent, "data-price-cell") != lang || !decimalPrice.MatchString(v) {
				return nil, ""
			}
			shown := strings.TrimPrefix(guideText(x), "€")
			if !decimalPrice.MatchString(shown) {
				return nil, ""
			}
			a, _ := strconv.ParseFloat(shown, 64)
			b, _ := strconv.ParseFloat(v, 64)
			if a != b || b <= 0 {
				return nil, ""
			}
			price = v
		}
		if x.Data == "a" {
			if href != "" {
				return nil, ""
			}
			href = guideAttr(x, "href")
		}
	}
	u, err := url.Parse(href)
	if price == "" || err != nil || u.User != nil || u.Scheme != "https" || u.Host != "www.cardmarket.com" || u.Path != "/en/Pokemon/Products" {
		return nil, ""
	}
	q := u.Query()
	id := q.Get("idProduct")
	if !cardProduct.MatchString(id) || q.Get("language") != code || len(q["language"]) != 1 || len(q["idProduct"]) != 1 || q.Get("minCondition") != "2" {
		return nil, ""
	}
	amount, _ := strconv.ParseFloat(price, 64)
	link := "https://www.cardmarket.com/en/Pokemon/Products?idProduct=" + id + "&language=" + code + "&minCondition=2"
	return M{"language": strings.ToLower(lang), "price": amount, "market_url": link}, id
}

func readGuide(raw []byte, address, title string, now time.Time) (M, error) {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("invalid_page")
	}
	var name, canonical, day, product string
	var table *html.Node
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "h1":
			name = guideText(n)
		case "link":
			if guideAttr(n, "rel") == "canonical" {
				canonical = guideAttr(n, "href")
			}
		case "time":
			if strings.HasPrefix(guideText(n), "Price as of ") {
				day = guideAttr(n, "datetime")
			}
		case "caption":
			if priceWords(guideText(n)) == title+" prices by language in euros" {
				table = n.Parent
			}
		}
	}
	if canonical != address || priceWords(name) != title || table == nil || table.Data != "table" {
		return nil, errors.New("unconfirmed_product")
	}
	asOf, err := time.Parse(time.DateOnly, day)
	if err != nil || asOf.After(now.UTC()) {
		return nil, errors.New("invalid_price_date")
	}
	rows := []M{}
	seen := map[string]bool{}
	for n := range table.Descendants() {
		if n.Type != html.ElementNode || n.Data != "tr" {
			continue
		}
		r, id := languageRow(n)
		if r == nil {
			continue
		}
		lang := r["language"].(string)
		if (product != "" && id != product) || seen[lang] {
			return nil, errors.New("conflicting_rows")
		}
		product = id
		seen[lang] = true
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return nil, errors.New("no_language_prices")
	}
	return M{"provider": "slabr", "marketplace": "cardmarket", "product_id": product, "url": address, "title": name,
		"state": "reference", "currency": "EUR", "price_date": day, "checked_at": now.UTC().Format(time.RFC3339),
		"stale": now.UTC().Sub(asOf) >= 72*time.Hour, "references": rows}, nil
}

func (e *Engine) prices(ctx context.Context, query string) M {
	ctx, cancel := context.WithTimeout(ctx, 16*time.Second)
	defer cancel()
	name, kind := sealedName(query)
	out := M{"provider": "slabr", "state": "unknown", "reason": "specify_exact_product", "url": "https://slabr.fr/en/pokemon/items"}
	if name == "" || kind == "" || len(query) > 400 {
		return out
	}
	set := e.matchSet(ctx, name)
	if set["en"] != "" {
		name = priceWords(set["en"])
		out["set"] = set
	}
	title := name + " " + kind
	index, err := e.guideRead(ctx, sealedIndex)
	if err != nil {
		out["reason"] = err.Error()
		return out
	}
	address := sealedLink(index, title)
	if address == "" {
		out["reason"] = "no_exact_candidate"
		return out
	}
	out["url"] = address
	data, err := e.guideRead(ctx, address)
	if err != nil {
		out["reason"] = err.Error()
		return out
	}
	v, err := readGuide(data, address, title, time.Now())
	if err != nil {
		out["reason"] = err.Error()
		return out
	}
	if set["en"] != "" {
		v["set"] = set
	}
	return v
}
