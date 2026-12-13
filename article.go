package main

import (
	"golang.org/x/net/html"
	"strings"
)

// Rescue short extractions only from one article. Ignore surrounding chrome,
// dialogs and controls. This does not fetch another copy of the page.
func articleParagraphs(src string) string {
	if !strings.Contains(src, "<p") {
		return ""
	}
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return ""
	}
	var bodies, articles []*html.Node
	skip := func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return false
		}
		switch n.Data {
		case "template", "head", "nav", "footer", "aside", "script", "style", "noscript", "form", "input", "textarea", "select", "button", "svg", "iframe", "dialog", "canvas", "object":
			return true
		}
		for _, a := range n.Attr {
			if a.Key == "hidden" || a.Key == "inert" || a.Key == "aria-hidden" && strings.EqualFold(a.Val, "true") || a.Key == "role" && (a.Val == "dialog" || a.Val == "navigation") {
				return true
			}
			if a.Key == "style" {
				v := strings.Join(strings.Fields(strings.ToLower(a.Val)), "")
				if strings.Contains(v, "display:none") || strings.Contains(v, "visibility:hidden") {
					return true
				}
			}
		}
		return false
	}
	var find func(*html.Node, int)
	find = func(n *html.Node, depth int) {
		if depth > 100 || skip(n) {
			return
		}
		if n.Type == html.ElementNode {
			if n.Data == "article" {
				articles = append(articles, n)
			}
			class := " " + strings.Join(strings.Fields(guideAttr(n, "class")), " ") + " "
			if guideAttr(n, "itemprop") == "articleBody" || strings.Contains(class, " entry-content ") || strings.Contains(class, " wp-block-post-content ") {
				bodies = append(bodies, n)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			find(c, depth+1)
		}
	}
	find(root, 0)
	if len(articles) > 1 {
		return ""
	}
	if len(bodies) == 0 {
		bodies = articles
	}
	if len(bodies) != 1 {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node, int, bool)
	walk = func(n *html.Node, depth int, paragraph bool) {
		if depth > 100 || skip(n) {
			return
		}
		if n.Type == html.TextNode && paragraph {
			b.WriteString(n.Data)
			return
		}
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "p" || n.Data == "h2" || n.Data == "h3" {
			paragraph = true
			b.WriteString("\n\n")
		}
		if n.Data == "br" {
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, depth+1, paragraph)
		}
	}
	walk(bodies[0], 0, false)
	return strings.TrimSpace(b.String())
}
