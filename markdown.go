package main

import (
	"fmt"
	"golang.org/x/net/html"
	"strings"
)

// A text export, never render this markup as trusted HTML. Do not autoload
// images or copy form values. Retain the document's own link destinations.
func markdownPage(src, base string) (string, bool) {
	if !strings.Contains(src, "<") {
		return "", false
	}
	root, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return "", false
	}
	origin, ok := valid(base)
	if !ok {
		return "", false
	}
	var main, body, article, landmark *html.Node
	articles := 0
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if landmark == nil && guideAttr(n, "role") == "main" {
			landmark = n
		}
		switch n.Data {
		case "main":
			if main == nil {
				main = n
			}
		case "article":
			articles++
			article = n
		case "body":
			body = n
		}
	}
	if main == nil {
		main = landmark
	}
	if main == nil && articles == 1 {
		main = article
	}
	if main == nil {
		main = body
	}
	if main == nil {
		return "", false
	}
	var b strings.Builder
	gap := 0
	space := false
	truncated := false
	flush := func() {
		if b.Len() > 0 {
			if gap > 0 {
				b.WriteString(strings.Repeat("\n", gap))
			} else if space {
				b.WriteByte(' ')
			}
		}
		gap = 0
		space = false
	}
	escape := strings.NewReplacer("!", "\\!", "\\", "\\\\", "[", "\\[", "]", "\\]", "*", "\\*", "_", "\\_", "<", "&lt;", ">", "&gt;", "`", "\\`", "#", "\\#", "|", "\\|")
	var walk func(*html.Node, int)
	walk = func(n *html.Node, depth int) {
		if b.Len() > maxReader*4 || depth > 100 {
			truncated = true
			return
		}
		if n.Type == html.TextNode {
			v := strings.TrimSpace(n.Data)
			if v == "" {
				space = space || n.Data != ""
				return
			}
			if !strings.HasPrefix(n.Data, v) {
				space = true
			}
			flush()
			b.WriteString(escape.Replace(clean(v)))
			space = !strings.HasSuffix(n.Data, v)
			return
		}
		if n.Type != html.ElementNode {
			return
		}
		for _, a := range n.Attr {
			if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" {
				return
			}
		}
		tag := n.Data
		block := 0
		prefix, suffix := "", ""
		switch tag {
		case "template", "head", "nav", "footer", "aside", "script", "style", "noscript", "form", "input", "textarea", "select", "button", "svg", "iframe", "dialog", "canvas", "object":
			return
		case "h1", "h2", "h3", "h4", "h5", "h6":
			block = 2
			prefix = strings.Repeat("#", int(tag[1]-'0')) + " "
		case "div", "section", "p", "article", "ul", "ol", "table", "dl", "figure", "figcaption":
			block = 2
		case "dt", "dd", "br":
			block = 1
		case "tr":
			var cells []*html.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
					cells = append(cells, c)
				}
			}
			if len(cells) == 0 {
				return
			}
			gap = max(gap, 1)
			flush()
			b.WriteString("|")
			for _, c := range cells {
				b.WriteString(" ")
				walk(c, depth+1)
				gap = 0
				space = false
				b.WriteString(" |")
			}
			first := true
			for prev := n.PrevSibling; prev != nil; prev = prev.PrevSibling {
				if prev.Data == "tr" {
					first = false
					break
				}
			}
			if first && cells[0].Data == "th" {
				b.WriteString("\n|" + strings.Repeat(" --- |", len(cells)))
			}
			gap = 1
			return
		case "li":
			block = 1
			prefix = "- "
		case "blockquote":
			block = 2
			prefix = "> "
		case "pre", "code":
			var s strings.Builder
			var content func(*html.Node)
			content = func(c *html.Node) {
				if c.Type == html.ElementNode {
					switch c.Data {
					case "script", "style", "textarea", "form", "select", "input", "button", "template", "noscript":
						return
					}
					for _, a := range c.Attr {
						if a.Key == "hidden" || a.Key == "aria-hidden" && a.Val == "true" {
							return
						}
					}
				}
				if c.Type == html.TextNode {
					s.WriteString(c.Data)
				}
				for child := c.FirstChild; child != nil; child = child.NextSibling {
					content(child)
				}
			}
			content(n)
			text := s.String()
			fence := "`"
			if tag == "pre" {
				gap = 2
				fence = "```"
			}
			longest, run := 0, 0
			for _, ch := range text {
				if ch == '`' {
					run++
					longest = max(longest, run)
				} else {
					run = 0
				}
			}
			if longest > 255 {
				truncated = true
				return
			}
			if longest >= len(fence) {
				fence = strings.Repeat("`", longest+1)
			}
			flush()
			if tag == "pre" {
				fmt.Fprintf(&b, "%s\n%s\n%s", fence, strings.TrimSuffix(text, "\n"), fence)
				gap = 2
			} else if clean(text) != "" {
				fmt.Fprintf(&b, "%s %s %s", fence, clean(text), fence)
			}
			return
		case "a":
			href := guideAttr(n, "href")
			if href != "" && !strings.HasPrefix(href, "#") {
				if dest, err := origin.Parse(href); err == nil {
					if _, ok := valid(dest.String()); ok {
						prefix = "["
						suffix = "](<" + strings.NewReplacer("<", "%3C", ">", "%3E", "\\", "%5C").Replace(dest.String()) + ">)"
					}
				}
			}
		case "img":
			if alt := clean(guideAttr(n, "alt")); alt != "" {
				flush()
				b.WriteString(escape.Replace(alt))
			}
			return
		case "strong", "b":
			prefix = "**"
			suffix = "**"
		case "em", "i":
			prefix = "*"
			suffix = "*"
		}
		gap = max(gap, block)
		if prefix != "" {
			flush()
			b.WriteString(prefix)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, depth+1)
		}
		if suffix != "" {
			b.WriteString(suffix)
		}
		gap = max(gap, block)
	}
	walk(main, 0)
	return strings.TrimSpace(b.String()), truncated
}
