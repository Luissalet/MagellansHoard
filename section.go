package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

func sectionTarget(raw, target string) (string, error) {
	if target == "" {
		return sectionID(raw)
	}
	u, ok := valid(raw)
	if !ok || strings.Contains(raw, "#") || strings.HasPrefix(target, "#") {
		return "", fmt.Errorf("use either target or a URL fragment")
	}
	u.Fragment = target
	return sectionID(u.String())
}

func sectionID(raw string) (string, error) {
	u, ok := valid(raw)
	if !ok || u.Scheme != "https" || u.Fragment == "" || len(u.Fragment) > 512 || strings.Contains(u.Fragment, ":~:") || !utf8.ValidString(u.Fragment) || strings.IndexFunc(u.Fragment, func(c rune) bool { return unicode.IsControl(c) || unicode.IsSpace(c) }) >= 0 {
		return "", fmt.Errorf("use an HTTPS address with a single HTML section fragment")
	}
	return u.Fragment, nil
}

func skipSection(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "script", "style", "noscript", "template", "iframe", "input", "textarea", "select", "button", "form", "nav", "head", "object", "canvas":
		return true
	}
	for _, a := range n.Attr {
		if a.Key == "hidden" || a.Key == "aria-hidden" && strings.EqualFold(a.Val, "true") {
			return true
		}
	}
	return false
}

func headingRank(n *html.Node) int {
	if n != nil && n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' {
		return int(n.Data[1] - '0')
	}
	return 0
}

func nextSectionElement(n *html.Node) *html.Node {
	for n = n.NextSibling; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode {
			return n
		}
		if n.Type == html.TextNode && clean(n.Data) != "" {
			return nil
		}
	}
	return nil
}

// Export static text from a uniquely identified element. Heading ranges stay
// within the same parent and definition terms include associated descriptions.
func htmlSection(src, id string) (string, error) {
	missing := fmt.Errorf("expected a unique, readable HTML section")
	root, err := html.Parse(strings.NewReader(src))
	if err != nil || id == "" {
		return "", missing
	}
	var target *html.Node
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && (guideAttr(n, "id") == id || n.Data == "a" && guideAttr(n, "name") == id) {
			if target != nil {
				return "", missing
			}
			target = n
		}
	}
	if target == nil {
		return "", missing
	}
	for n := target; n != nil; n = n.Parent {
		if skipSection(n) {
			return "", missing
		}
	}
	if target.Data == "a" && clean(guideText(target)) == "" {
		if headingRank(target.Parent) > 0 {
			target = target.Parent
		} else {
			// Some generators put a legacy named anchor immediately before
			// the paragraph's closing tag and the heading just outside it.
			if target.Parent != nil && target.Parent.Data == "p" {
				last := true
				for n := target.NextSibling; n != nil; n = n.NextSibling {
					if n.Type == html.ElementNode || n.Type == html.TextNode && clean(n.Data) != "" {
						last = false
						break
					}
				}
				if last {
					target = target.Parent
				}
			}
			target = nextSectionElement(target)
			if headingRank(target) == 0 {
				return "", missing
			}
		}
	}
	if skipSection(target) {
		return "", missing
	}
	var b strings.Builder
	var emit func(*html.Node)
	emit = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			return
		}
		if n.Type != html.ElementNode || skipSection(n) {
			return
		}
		block := headingRank(n) > 0
		switch n.Data {
		case "article", "div", "section", "p", "pre", "ul", "ol", "li", "dd", "dt", "dl", "tr", "td", "th", "br", "blockquote", "hr", "aside", "figure", "figcaption":
			block = true
		}
		if block {
			b.WriteByte('\n')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			emit(c)
		}
		if block {
			b.WriteByte('\n')
		}
	}
	emit(target)
	if rank := headingRank(target); rank > 0 {
		for n := target.NextSibling; n != nil; n = n.NextSibling {
			if level := headingRank(n); level > 0 && level <= rank {
				break
			}
			emit(n)
		}
	} else if target.Data == "dt" {
		next := nextSectionElement(target)
		if next == nil || next.Data != "dd" {
			return "", missing
		}
		for n := next; n != nil && n.Data == "dd"; n = nextSectionElement(n) {
			emit(n)
		}
	}
	var lines []string
	for line := range strings.SplitSeq(b.String(), "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimRight(line, " \t\r"))
		}
	}
	text := strings.Join(lines, "\n")
	if text == "" || utf8.RuneCountInString(text) > maxReader {
		return "", missing
	}
	return text, nil
}
