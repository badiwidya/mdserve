package main

import (
	"slices"
	"strings"
	"testing"
)

func TestThemeFallbackColors(t *testing.T) {
	for _, tc := range []struct {
		theme string
		body  string
	}{
		{"light", "body { color: #1f2328; background-color: #ffffff; }"},
		{"dark", "body { color: #f0f6fc; background-color: #0d1117; }"},
	} {
		css, _ := resolveTheme(tc.theme)
		got := strings.Join(strings.Fields(string(css)), " ")
		if !strings.Contains(got, tc.body) {
			t.Errorf("%s theme missing fallback colors: want %s", tc.theme, tc.body)
		}
	}
}

func TestAutomaticThemeScopesBothPalettes(t *testing.T) {
	light, _ := resolveTheme("light")
	dark, _ := resolveTheme("dark")
	want := "@media (prefers-color-scheme: light) { " + string(light) + " } " +
		"@media (prefers-color-scheme: dark) { " + string(dark) + " }"

	for _, theme := range []string{"system", "auto"} {
		css, _ := resolveTheme(theme)
		if !slices.Equal(strings.Fields(string(css)), strings.Fields(want)) {
			t.Errorf("%s theme must scope each palette to its own color scheme", theme)
		}
	}
}
