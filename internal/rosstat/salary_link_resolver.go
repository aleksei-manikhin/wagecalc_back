package rosstat

import (
	"bytes"
	"errors"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func findSalaryFileInPage(pageHTML []byte, pageURL string, wantedTitle string) (string, string, error) {
	root, err := html.Parse(bytes.NewReader(pageHTML))
	if err != nil {
		return "", "", err
	}
	wantedTitle = normalizeText(wantedTitle)
	var foundURL string
	var foundInfo string
	walkHTML(root, func(node *html.Node) bool {
		if !hasClass(node, "document-list__item") {
			return true
		}
		title := normalizeText(textByClass(node, "document-list__item-title"))
		if title == "" || !strings.Contains(title, wantedTitle) {
			return true
		}
		href := firstXLSXHref(node)
		if href == "" {
			return true
		}
		resolved, err := resolveURL(pageURL, href)
		if err != nil {
			return true
		}
		foundURL = resolved
		foundInfo = strings.TrimSpace(textByClass(node, "document-list__item-info"))
		return false
	})
	if foundURL == "" {
		return "", "", errors.New("rosstat salary xlsx link not found")
	}
	return foundURL, foundInfo, nil
}

func walkHTML(node *html.Node, visit func(*html.Node) bool) bool {
	if node == nil {
		return true
	}
	if !visit(node) {
		return false
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if !walkHTML(child, visit) {
			return false
		}
	}
	return true
}

func hasClass(node *html.Node, className string) bool {
	classes := attrValue(node, "class")
	for _, class := range strings.Fields(classes) {
		if class == className {
			return true
		}
	}
	return false
}

func textByClass(node *html.Node, className string) string {
	var result string
	walkHTML(node, func(current *html.Node) bool {
		if hasClass(current, className) {
			result = textContent(current)
			return false
		}
		return true
	})

	return result
}

func firstXLSXHref(node *html.Node) string {
	var result string

	walkHTML(node, func(current *html.Node) bool {
		if current.Type != html.ElementNode || current.Data != "a" {
			return true
		}

		href := attrValue(current, "href")
		if strings.HasSuffix(strings.ToLower(href), ".xlsx") {
			result = href
			return false
		}

		return true
	})

	return result
}

func textContent(node *html.Node) string {
	var builder strings.Builder
	walkHTML(node, func(current *html.Node) bool {
		if current.Type == html.TextNode {
			builder.WriteString(current.Data)
			builder.WriteByte(' ')
		}
		return true
	})

	return strings.Join(strings.Fields(builder.String()), " ")
}

func attrValue(node *html.Node, name string) string {
	for _, attr := range node.Attr {
		if attr.Key == name {
			return attr.Val
		}
	}
	return ""
}

func resolveURL(baseURL string, href string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	ref, err := url.Parse(href)
	if err != nil {
		return "", err
	}

	return base.ResolveReference(ref).String(), nil
}
