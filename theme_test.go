package main

import (
	"slices"
	"strings"
	"testing"
)

func themeCSS(t *testing.T, theme string) string {
	t.Helper()
	css, _, err := resolveTheme(theme)
	if err != nil {
		t.Fatal(err)
	}
	return string(css)
}

func TestThemeFallbackColors(t *testing.T) {
	for _, tc := range []struct {
		theme string
		body  string
	}{
		{"light", "body { color: #1f2328; background-color: #ffffff; }"},
		{"dark", "body { color: #f0f6fc; background-color: #0d1117; }"},
	} {
		got := strings.Join(strings.Fields(themeCSS(t, tc.theme)), " ")
		if !strings.Contains(got, tc.body) {
			t.Errorf("%s theme missing fallback colors: want %s", tc.theme, tc.body)
		}
	}
}

func TestAutomaticThemeScopesBothPalettes(t *testing.T) {
	want := "@media (prefers-color-scheme: light) { " + themeCSS(t, "light") + " } " +
		"@media (prefers-color-scheme: dark) { " + themeCSS(t, "dark") + " }"
	if !slices.Equal(strings.Fields(themeCSS(t, "auto")), strings.Fields(want)) {
		t.Error("auto theme must scope each palette to its own color scheme")
	}
}

func TestRejectInvalidThemes(t *testing.T) {
	for _, theme := range []string{"system", "unknown", ""} {
		if _, _, err := resolveTheme(theme); err == nil {
			t.Errorf("expected an error for theme %q", theme)
		}
	}
}
