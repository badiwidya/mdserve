package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewRequestPolicy(t *testing.T) {
	app := testApp(t, t.TempDir())
	const host = "127.0.0.1:6419"
	app.allowedHost = host
	handler := app.handler()
	for _, tc := range []struct {
		method, path, host, origin, site string
		status                           int
	}{
		{"GET", "/", host, "", "none", 200},
		{"GET", "/ping", host, "http://" + host, "same-origin", 200},
		{"GET", "/", "example.com", "", "", 403},
		{"GET", "/ping", host, "https://example.com", "", 403},
		{"GET", "/", host, "null", "", 403},
		{"GET", "/notes.md", host, "", "cross-site", 403},
		{"GET", "/_mdserve/events", host, "", "same-site", 403},
		{"GET", "/_mdserve/diagram-frame.js", host, "", "cross-site", 200},
		{"POST", "/", host, "", "", 405},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Sec-Fetch-Site", tc.site)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%+v returned %d", tc, w.Code)
		}
		if tc.path == "/" {
			h := w.Header()
			if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "no-referrer" ||
				h.Get("Cross-Origin-Resource-Policy") != "same-origin" || h.Get("Cache-Control") != "no-store" {
				t.Errorf("missing privacy headers: %v", h)
			}
			for _, directive := range []string{"default-src 'none'", "script-src 'self';", "frame-ancestors 'none'", "base-uri 'none'"} {
				if !strings.Contains(h.Get("Content-Security-Policy"), directive) {
					t.Errorf("missing %s", directive)
				}
			}
		}
	}
}

func TestReloadRejectsFileReplacement(t *testing.T) {
	dir := t.TempDir()
	app := testApp(t, dir)
	file := filepath.Join(dir, "index.md")
	if err := os.WriteFile(file, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := app.reload(file); err != nil {
		t.Fatal(err)
	}
	first := app.version
	if err := os.Truncate(file, maxMarkdownSize+1); err != nil {
		t.Fatal(err)
	}
	if err := app.reload(file); err == nil || app.version != first {
		t.Fatal("oversized file replaced the preview")
	}
	outside := filepath.Join(t.TempDir(), "private.md")
	if err := os.WriteFile(outside, []byte("private"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, file); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := app.reload(file); err == nil || app.version != first {
		t.Fatal("symlink replaced the preview")
	}
	if _, err := previewFile(file); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("expected CLI symlink diagnostic, got %v", err)
	}
}

func TestRemoteImagePolicy(t *testing.T) {
	app := testApp(t, t.TempDir())
	policy := func() string {
		w := httptest.NewRecorder()
		app.handler().ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		return w.Header().Get("Content-Security-Policy")
	}
	local := policy()
	if !strings.Contains(local, "img-src 'self' data:;") {
		t.Fatalf("unexpected default policy %q", local)
	}
	app.remoteImages = true
	if got, want := policy(), strings.Replace(local, "img-src 'self' data:;", "img-src 'self' data: http: https:;", 1); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
