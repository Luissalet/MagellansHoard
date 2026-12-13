package main

import (
	"strings"
	"testing"
	"time"
)

const guidePage = `<link rel="canonical" href="https://slabr.fr/en/pokemon/items/blue-cloud-elite-trainer-box-123">
<h1>Blue Cloud Elite Trainer Box</h1>
<time datetime="2026-02-11">Price as of 11 February 2026</time>
<table><caption>Blue Cloud Elite Trainer Box prices by language, in euros</caption>
<tr data-lang="EN"><td><span data-price-cell="EN"><span data-eur="99.95">€99.95</span></span></td>
<td><a href="https://www.cardmarket.com/en/Pokemon/Products?idProduct=456&amp;language=1&amp;minCondition=2">Cardmarket</a></td></tr></table>
<span data-eur="3">€3</span>`
const guideLink = "https://slabr.fr/en/pokemon/items/blue-cloud-elite-trainer-box-123"

func TestPriceGuide(t *testing.T) {
	day, _ := time.Parse(time.DateOnly, "2026-02-13")
	read := func(s string) (M, error) { return readGuide([]byte(s), guideLink, "blue cloud elite trainer box", day) }
	v, err := read(guidePage)
	if err != nil || v["stale"] != false || v["product_id"] != "456" || v["references"].([]M)[0]["price"] != 99.95 {
		t.Fatal(v, err)
	}
	for _, change := range [][2]string{{"language=1", "language=4"}, {"€99.95", "€17.00"}, {"cardmarket.com", "cardmarket.com.test"}, {"Blue Cloud", "Wrong Item"}, {"2026-02-11", "2026-02-15"}, {"data-price-cell=\"EN\"", "data-price-cell=\"DE\""}, {"in euros", "in USD"}} {
		if _, err := read(strings.ReplaceAll(guidePage, change[0], change[1])); err == nil {
			t.Fatal(change)
		}
	}
	day = day.Add(24 * time.Hour)
	v, err = read(guidePage)
	if err != nil || v["stale"] != true {
		t.Fatal("old data")
	}
}
func TestPriceSelection(t *testing.T) {
	for _, q := range []string{"¿Dónde puedo encontrar la ETB de Blue Cloud en español o en inglés con envío?", "ETB de Blue Cloud", "Blue Cloud Elite Trainer Box", "Pokémon Caja de Entrenador Élite Blue Cloud"} {
		name, kind := sealedName(q)
		if name != "blue cloud" || kind != "elite trainer box" {
			t.Fatal(name, kind)
		}
	}
	for _, suffix := range []string{"en inglés Pokémon Center", "en español o Otra Expansión", "in English case of 10", "en español con envío a Valencia edición especial"} {
		if n, _ := sealedName("ETB Blue Cloud " + suffix); n == "blue cloud" {
			t.Fatal(suffix)
		}
	}
	node := func(url string) string { return "<url><loc>" + url + "</loc></url>" }
	pick := func(s string) string {
		return sealedLink([]byte("<urlset>"+s+"</urlset>"), "blue cloud elite trainer box")
	}
	invalid := node(strings.Replace(guideLink, "blue", "pokemon-center-blue", 1)) + node(strings.Replace(guideLink, "slabr.fr", "wrong.example", 1))
	if pick(invalid) != "" || pick(invalid+node(guideLink)) != guideLink || pick(node(guideLink)+node(guideLink+"5")) != "" {
		t.Fatal("edition mismatch")
	}
}
