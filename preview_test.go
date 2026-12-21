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
	app := testApp(t, dir)
	handler := app.handler()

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

func TestRemoteImageHint(t *testing.T) {
	app := testApp(t, t.TempDir())
	for _, tc := range []struct {
		markdown string
		enabled  bool
		wantHint bool
	}{
		{"![Sky](https://example.org/sky.png)", false, true},
		{`<img src="//example.org/sky.png">`, false, true},
		{"![Sky](https://example.org/sky.png)", true, false},
		{`<img src="//example.org/sky.png">`, true, false},
		{"No images", false, false},
	} {
		app.remoteImages = tc.enabled
		page, err := app.renderPage([]byte(tc.markdown), "notes.md", "1")
		if err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{`<template id="remote-image">`, "<code>-r</code>", "<code>-remote-images</code>"} {
			if strings.Contains(string(page), marker) != tc.wantHint {
				t.Errorf("markdown %q, remote images %t: expected %q present = %t", tc.markdown, tc.enabled, marker, tc.wantHint)
			}
		}
	}
}

func TestMermaidImageBounds(t *testing.T) {
	// A narrow class diagram with width="100%" otherwise fills the article
	// and can become several screens tall.
	handler := testApp(t, t.TempDir()).handler()
	frame := getPreview(t, handler, "/_mdserve/diagram-frame.js")
	loader := getPreview(t, handler, "/_mdserve/diagrams.js")
	if !strings.Contains(frame, "viewBox.baseVal.width") || !strings.Contains(loader, "min(100%, ${width}px)") {
		t.Error("expected Mermaid images to fit both their SVG viewBox and the article")
	}
	if !strings.Contains(htmlTemplate, "img.diagram") || !strings.Contains(htmlTemplate, "max-height: 80vh") {
		t.Error("expected tall Mermaid images to fit the viewport")
	}
}

func TestEmbeddedAssets(t *testing.T) {
	const script = "/_mdserve/diagrams.js"
	const diagram = "```mermaid\ngraph TD\nA-->B\n```\n"
	dir := t.TempDir()
	file := filepath.Join(dir, "preview.md")
	app := testApp(t, dir)
	handler := app.handler()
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
		if !strings.Contains(page, `href="`+path+`"`) || strings.Contains(page, `src="http`) || strings.Contains(page, `href="http`) {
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

func testApp(t testing.TB, dir string) *appState {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return &appState{root: root, mdEngine: initMarkdownEngine()}
}
