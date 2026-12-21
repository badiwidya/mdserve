package main

import (
	"bytes"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func initMarkdownEngine() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM, extension.Footnote, extension.DefinitionList,
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(previewTransformer{}, 1000)),
		),
	)
}

type previewTransformer struct{}

func (previewTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	var blocked []*ast.AutoLink
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch n := node.(type) {
			case *ast.Blockquote:
				formatAlert(n, source)
			case *ast.Link:
				if !allowedURL(util.URLEscape(n.Destination, true)) {
					n.Destination = nil
				}
			case *ast.Image:
				if !allowedURL(util.URLEscape(n.Destination, true)) {
					n.Destination = nil
				}
			case *ast.AutoLink:
				if !allowedURL(n.URL(source)) {
					blocked = append(blocked, n)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	// Replacing nodes during the walk would skip their siblings.
	for _, link := range blocked {
		link.Parent().ReplaceChild(link.Parent(), link, ast.NewString(link.Label(source)))
	}
}

func allowedURL(dest []byte) bool {
	i := bytes.IndexAny(dest, ":/?#")
	if i < 0 || dest[i] != ':' {
		return true
	}
	switch strings.ToLower(string(dest[:i])) {
	case "http", "https", "mailto":
		return true
	}
	return false
}

func formatAlert(quote *ast.Blockquote, source []byte) {
	p, ok := quote.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return
	}
	line := p.Lines().At(0)
	marker := strings.TrimSpace(string(line.Value(source)))
	for _, name := range []string{"Note", "Tip", "Important", "Warning", "Caution"} {
		if !strings.EqualFold(marker, "[!"+name+"]") {
			continue
		}
		quote.SetAttributeString("class", []byte("markdown-alert markdown-alert-"+strings.ToLower(name)))
		title := ast.NewParagraph()
		title.SetAttributeString("class", []byte("markdown-alert-title"))
		title.AppendChild(title, ast.NewString([]byte(name)))
		quote.InsertBefore(quote, p, title)
		for child := p.FirstChild(); child != nil && child.Pos() < line.Stop; child = p.FirstChild() {
			p.RemoveChild(p, child)
		}
		if !p.HasChildren() {
			quote.RemoveChild(quote, p)
		}
		return
	}
}
