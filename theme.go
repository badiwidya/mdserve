package main

import (
	_ "embed"
	"fmt"
	"html/template"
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
		return template.CSS(light + lightHighlight), "-light", nil
	case "dark":
		return template.CSS(dark + darkHighlight), "-dark", nil
	case "auto":
		lightCSS := light + lightHighlight
		darkCSS := dark + darkHighlight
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

//go:embed assets/highlight-github.min.css
var lightHighlight string

//go:embed assets/highlight-github-dark.min.css
var darkHighlight string
