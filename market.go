package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"time"
)

// Only product pages on known sites. The browser never receives an arbitrary operation.
func marketTarget(r Request) (string, error) {
	if len(r.City) > 90 || len(r.Province) > 70 {
		return "", fmt.Errorf("invalid area")
	}
	if r.URL == "" {
		q := clean(r.Query)
		if q == "" || len(q) > 400 {
			return "", fmt.Errorf("provide a product URL or search terms")
		}
		return "https://www.google.es/search?udm=28&hl=es&gl=es&q=" + url.QueryEscape(q), nil
	}
	u, ok := valid(r.URL)
	if !ok || u.Scheme != "https" || u.Port() != "" || u.RawQuery != "" || u.RawPath != "" || u.Fragment != "" {
		return "", fmt.Errorf("expected a clean product URL")
	}
	patterns := map[string]string{
		"www.game.es":        "^/[a-zA-Z0-9-]+/[a-zA-Z0-9]{5,12}$",
		"www.tcggo.com":      "^/[a-z0-9-]+/[a-z0-9-]+/[a-z0-9-]+/?$",
		"www.cardmarket.com": "^/[a-z]{2}/[A-Za-z0-9-]+/Products/[A-Za-z0-9-]+/[A-Za-z0-9-]+/?$",
	}
	if pat, ok := patterns[u.Host]; ok && regexp.MustCompile(pat).MatchString(u.Path) {
		return u.String(), nil
	}
	return "", fmt.Errorf("unsupported product URL")
}

func (e *Engine) market(ctx context.Context, r Request) (any, error) {
	target, err := marketTarget(r)
	if err != nil {
		return nil, err
	}
	var guide chan M
	if _, kind := sealedName(r.Query); r.URL == "" && kind != "" {
		guide = make(chan M, 1)
		go func() { guide <- e.prices(ctx, r.Query) }()
	}
	res, err := e.browsers.run(ctx, Request{Op: "guest_market", guest: true, URL: target, City: r.City, Province: r.Province})
	if err != nil {
		if guide == nil {
			return nil, err
		}
		res = M{"provider": "google_shopping", "url": target, "state": "unknown", "currency": "EUR", "reason": "reader_unavailable"}
	}
	if guide != nil {
		res["guide"] = <-guide
	}
	res["checked_at"] = time.Now().UTC().Format(time.RFC3339)
	if r.URL == "" && res["state"] != "observed" {
		// Always identify general web results separately from Shopping.
		if fallback, err := e.multiSearch(ctx, Request{Queries: []string{r.Query + " comprar precio", r.Query + " gastos de envío"}, Limit: 10}); err == nil {
			res["fallback"] = fallback
		}
	}
	return res, nil
}
