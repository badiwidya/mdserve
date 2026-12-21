package main

import (
	"bytes"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"golang.org/x/net/html"
)

type htmlRenderer struct{}

func (htmlRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindRawHTML, renderHTML)
	reg.Register(ast.KindHTMLBlock, renderHTML)
}

func renderHTML(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	var raw []byte
	switch n := node.(type) {
	case *ast.RawHTML:
		raw = n.Segments.Value(source)
	case *ast.HTMLBlock:
		raw = n.Lines().Value(source)
		if n.HasClosure() {
			raw = append(raw, n.ClosureLine.Value(source)...)
		}
	}
	z := html.NewTokenizer(bytes.NewReader(raw))
	for z.Next() != html.ErrorToken {
		t := z.Token()
		switch t.Type {
		case html.TextToken:
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			switch t.Data {
			case "a", "b", "br", "code", "del", "details", "em", "hr", "i", "img", "ins", "kbd", "mark", "p", "pre", "s", "small", "strong", "sub", "summary", "sup", "u":
			default:
				continue
			}
			t.Attr = slices.DeleteFunc(t.Attr, func(a html.Attribute) bool { return !allowedAttribute(t.Data, a) })
		default:
			continue
		}
		if _, err := w.WriteString(t.String()); err != nil {
			return ast.WalkStop, err
		}
	}
	return ast.WalkContinue, nil
}

func allowedAttribute(tag string, a html.Attribute) bool {
	switch tag {
	case "details":
		return a.Key == "open"
	case "a":
		return a.Key == "title" || a.Key == "href" && allowedURL([]byte(a.Val))
	case "img":
		switch a.Key {
		case "src":
			return allowedURL([]byte(a.Val)) && !strings.HasPrefix(strings.ToLower(a.Val), "mailto:")
		case "alt", "title":
			return true
		case "width", "height":
			_, err := strconv.ParseUint(a.Val, 10, 16)
			return err == nil
		}
	}
	return false
}
