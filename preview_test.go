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

func TestPreviewReload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "preview.md")
	app := &appState{mdEngine: initMarkdownEngine()}
	root := app.handleRoot(http.FileServer(http.Dir(dir)))
	get := func(handler http.HandlerFunc, path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", path, w.Code)
		}
		return w.Body.String()
	}

	var version string
	for _, text := range []string{"first", "updated"} {
		if err := os.WriteFile(file, []byte("**"+text+"**"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := app.reload(file); err != nil {
			t.Fatal(err)
		}
		page := get(root, "/")
		if !strings.Contains(page, "<strong>"+text+"</strong>") {
			t.Errorf("preview missing rendered text %q", text)
		}
		next := get(app.handlePing, "/ping")
		if next == "" || next == version {
			t.Errorf("expected a new version after reload, got %q", next)
		}
		if !strings.Contains(page, `"`+next+`"`) {
			t.Errorf("preview missing version string %q from /ping", next)
		}
		version = next
	}

	page := get(root, "/")
	if err := app.reload(filepath.Join(dir, "missing.md")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
	if get(app.handlePing, "/ping") != version || get(root, "/") != page {
		t.Error("failed reload changed the last successful preview or version")
	}
}

func TestPreviewServesStaticFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "asset.txt"), []byte("**raw**"), 0o600); err != nil {
		t.Fatal(err)
	}
	var app appState
	root := app.handleRoot(http.FileServer(http.Dir(dir)))
	w := httptest.NewRecorder()
	root(w, httptest.NewRequest(http.MethodGet, "/asset.txt", nil))
	if w.Code != http.StatusOK || w.Body.String() != "**raw**" {
		t.Errorf("GET /asset.txt returned %d with body %q", w.Code, w.Body.String())
	}
}
