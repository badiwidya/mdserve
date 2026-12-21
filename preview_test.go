package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownUsesStandardsMode(t *testing.T) {
	// In quirks mode Chromium resets the table text color to black.
	page := strings.TrimSpace(htmlTemplate)
	if !strings.HasPrefix(strings.ToLower(page), "<!doctype html>") {
		t.Error("missing HTML doctype")
	}
}

func getPreview(t *testing.T, handler http.Handler, path string) string {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s returned %d", path, w.Code)
	}
	return w.Body.String()
}

func TestPreviewReload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "preview.md")
	app := &appState{mdEngine: initMarkdownEngine()}
	handler := app.handler(dir)

	var version string
	for _, text := range []string{"first", "updated"} {
		if err := os.WriteFile(file, []byte("**"+text+"**"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := app.reload(file); err != nil {
			t.Fatal(err)
		}
		page := getPreview(t, handler, "/")
		if !strings.Contains(page, "<strong>"+text+"</strong>") {
			t.Errorf("preview missing rendered text %q", text)
		}
		next := getPreview(t, handler, "/ping")
		if next == "" || next == version {
			t.Errorf("expected a new version after reload, got %q", next)
		}
		if !strings.Contains(page, `"`+next+`"`) {
			t.Errorf("preview missing version string %q from /ping", next)
		}
		version = next
	}

	page := getPreview(t, handler, "/")
	if err := app.reload(filepath.Join(dir, "missing.md")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
	if getPreview(t, handler, "/ping") != version || getPreview(t, handler, "/") != page {
		t.Error("failed reload changed the last successful preview or version")
	}
}

func TestPreviewServesStaticFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "asset.txt"), []byte("**raw**"), 0o600); err != nil {
		t.Fatal(err)
	}
	var app appState
	if got := getPreview(t, app.handler(dir), "/asset.txt"); got != "**raw**" {
		t.Errorf("GET /asset.txt returned %q", got)
	}
}

func TestEmbeddedAssets(t *testing.T) {
	const script = "/_mdserve/diagrams.js"
	const diagram = "```mermaid\ngraph TD\nA-->B\n```\n"
	dir := t.TempDir()
	file := filepath.Join(dir, "preview.md")
	app := &appState{mdEngine: initMarkdownEngine()}
	handler := app.handler(dir)
	for _, tc := range []struct {
		theme, stylesheet, markdown string
		blocks                      int
	}{
		{"auto", "github-markdown.css", "# Hello", 0},
		{"light", "github-markdown-light.css", diagram, 1},
		{"dark", "github-markdown-dark.css", diagram + diagram, 2},
	} {
		css, suffix, err := resolveTheme(tc.theme)
		if err != nil {
			t.Fatal(err)
		}
		app.injectedCSS, app.themeSuffix = css, suffix
		if err := os.WriteFile(file, []byte(tc.markdown), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := app.reload(file); err != nil {
			t.Fatal(err)
		}
		page := getPreview(t, handler, "/")
		path := "/_mdserve/assets/" + tc.stylesheet
		if !strings.Contains(page, `href="`+path+`"`) || strings.Contains(page, "://") {
			t.Errorf("expected only local assets with stylesheet %s", path)
		}
		if !strings.Contains(getPreview(t, handler, path), ".markdown-body") {
			t.Errorf("missing Markdown styles in %s", path)
		}
		if strings.Count(page, `src="`+script+`"`) != 1 {
			t.Error("expected exactly one diagram loader")
		}
		if got := strings.Count(page, `class="language-mermaid"`); got != tc.blocks {
			t.Errorf("got %d Mermaid blocks, want %d", got, tc.blocks)
		}
	}
	for _, path := range []string{script, "/_mdserve/diagram-frame.js", "/_mdserve/assets/mermaid.min.js"} {
		if getPreview(t, handler, path) == "" {
			t.Errorf("empty script %s", path)
		}
	}
}
