package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelativeNavigation(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"index.md":            "[Details](nested/Next%20page.MD#details)",
		"nested/Next page.MD": "# Details\n\n[Home](../index.md) ![Photo](photo.jpg)",
		"nested/photo.jpg":    "image bytes",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	app := testApp(t, dir)
	if err := app.reload(filepath.Join(dir, "index.md")); err != nil {
		t.Fatal(err)
	}
	handler := app.handler()
	root := getPreview(t, handler, "/")
	if !strings.Contains(root, `href="nested/Next%20page.MD#details"`) {
		t.Error("missing relative link with fragment")
	}
	page := getPreview(t, handler, "/nested/Next%20page.MD?x=1")
	for _, want := range []string{`id="details"`, `href="../index.md"`, `src="photo.jpg"`, "/_mdserve/assets/github-markdown.css"} {
		if !strings.Contains(page, want) {
			t.Errorf("linked preview missing %q", want)
		}
	}
	if getPreview(t, handler, "/") != root {
		t.Error("navigation changed the initial preview")
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nested/photo.jpg", nil))
	if w.Body.String() != "image bytes" || w.Header().Get("Content-Type") != "image/jpeg" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("unexpected image response %v %q", w.Header(), w.Body.String())
	}
}

func TestRestrictedPreviewFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{".secret", "directory.md"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{".hidden.md", ".secret/image.png", "asset.txt", "config.json", "unsafe.svg", "unsafe.html", "unsafe.js"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("private"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	app := testApp(t, dir)
	handler := app.handler()
	for _, url := range []string{
		"/.hidden.md", "/%2esecret/image.png", "/asset.txt", "/config.json",
		"/unsafe.svg", "/unsafe.html", "/unsafe.js", "/directory.md", "/directory.md/",
		"/directory.md/..%2f.hidden.md", "/%2e%2e/outside.md", "/_mdserve/assets/",
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("GET %s returned %d", url, w.Code)
		}
	}
}

func TestPreviewRejectsSymlinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".private.png"), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "public.png"), []byte("public"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"image.png": ".private.png", "sub": "."} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	for _, url := range []string{"/image.png", "/sub/public.png"} {
		if f, _, err := openPreviewFile(testApp(t, dir).root, url); err == nil {
			_ = f.Close()
			t.Errorf("opened symlink %s", url)
		}
	}
}

func TestMarkdownSizeLimit(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "large.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	const limit = 20 << 20
	if err := f.Truncate(limit); err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readMarkdown(f, info); err != nil {
		t.Fatalf("at 20 MiB: %v", err)
	}
	if err := f.Truncate(limit + 1); err != nil {
		t.Fatal(err)
	}
	app := testApp(t, dir)
	w := httptest.NewRecorder()
	app.handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/large.md", nil))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("unexpected status %d", w.Code)
	}
}
