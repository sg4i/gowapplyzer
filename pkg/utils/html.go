package utils

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

// HTMLInfo contains extracted information from HTML content.
type HTMLInfo struct {
	Title      string
	MetaTags   map[string]string
	ScriptSrcs []string
	LinkHrefs  []string
}

// ParseHTML extracts structured information from HTML content.
func ParseHTML(body []byte) *HTMLInfo {
	info := &HTMLInfo{
		MetaTags:   make(map[string]string),
		ScriptSrcs: make([]string, 0),
		LinkHrefs:  make([]string, 0),
	}

	tokenizer := html.NewTokenizer(bytes.NewReader(body))

	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			return info
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			switch token.Data {
			case "title":
				if tokenizer.Next() == html.TextToken {
					info.Title = strings.TrimSpace(tokenizer.Token().Data)
				}
			case "meta":
				name, content := getMetaNameContent(token)
				if name != "" {
					info.MetaTags[strings.ToLower(name)] = content
				}
			case "script":
				src := getAttr(token, "src")
				if src != "" {
					info.ScriptSrcs = append(info.ScriptSrcs, src)
				}
			case "link":
				href := getAttr(token, "href")
				if href != "" {
					info.LinkHrefs = append(info.LinkHrefs, href)
				}
			}
		}
	}
}

func getMetaNameContent(token html.Token) (name, content string) {
	for _, attr := range token.Attr {
		switch strings.ToLower(attr.Key) {
		case "name", "property", "http-equiv":
			name = attr.Val
		case "content":
			content = attr.Val
		}
	}
	return
}

func getAttr(token html.Token, key string) string {
	for _, attr := range token.Attr {
		if strings.ToLower(attr.Key) == key {
			return attr.Val
		}
	}
	return ""
}

// ExtractScriptSrcs extracts script src attributes from HTML.
func ExtractScriptSrcs(body []byte) []string {
	var srcs []string
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			return srcs
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			if token.Data == "script" {
				if src := getAttr(token, "src"); src != "" {
					srcs = append(srcs, src)
				}
			}
		}
	}
}

// ExtractMetaTags extracts meta tags from HTML.
func ExtractMetaTags(body []byte) map[string]string {
	result := make(map[string]string)
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			return result
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			if token.Data == "meta" {
				name, content := getMetaNameContent(token)
				if name != "" {
					result[strings.ToLower(name)] = content
				}
			}
		}
	}
}

// ExtractTitle extracts the page title from HTML.
func ExtractTitle(body []byte) string {
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			return ""
		case html.StartTagToken:
			token := tokenizer.Token()
			if token.Data == "title" {
				if tokenizer.Next() == html.TextToken {
					return strings.TrimSpace(tokenizer.Token().Data)
				}
			}
		}
	}
}
