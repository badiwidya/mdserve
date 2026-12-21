package main

import (
	"bytes"
	"fmt"
	"html/template"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
)

func resolveTheme(prefTheme string) (template.CSS, string, error) {
	const light = `:root { color-scheme: light; }
body { color: #1f2328; background-color: #ffffff; }
`
	const dark = `:root { color-scheme: dark; }
body { color: #f0f6fc; background-color: #0d1117; }
`

	switch prefTheme {
	case "light":
		return template.CSS(light + getChromaCSS("github")), "-light", nil
	case "dark":
		return template.CSS(dark + getChromaCSS("github-dark")), "-dark", nil
	case "auto":
		// Chroma omits inherited colors, so neither palette can be global.
		lightCSS := light + getChromaCSS("github")
		darkCSS := dark + getChromaCSS("github-dark")
		css := fmt.Sprintf(`@media (prefers-color-scheme: light) {
%s
}
@media (prefers-color-scheme: dark) {
%s
}`, lightCSS, darkCSS)
		return template.CSS(css), "", nil
	default:
		return "", "", fmt.Errorf("invalid theme %q: expected auto, light, or dark", prefTheme)
	}
}

func getChromaCSS(themeName string) string {
	style := styles.Get(themeName)
	if style == nil {
		style = styles.Fallback
	}

	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	formatter.WriteCSS(&buf, style)
	return buf.String()
}
