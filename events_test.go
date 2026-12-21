package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPreviewEvents(t *testing.T) {
	dir := t.TempDir()
	app := testApp(t, dir)
	for _, name := range []string{"index.md", "linked.markdown"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("before"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.reload("index.md"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.handler())
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second

	for _, path := range []string{"/", "/linked.markdown"} {
		t.Run(path, func(t *testing.T) {
			version := app.version
			if path != "/" {
				info, err := app.root.Stat("linked.markdown")
				if err != nil {
					t.Fatal(err)
				}
				version = fileVersion(info)
			}
			endpoint := server.URL + "/_mdserve/events?path=" + url.QueryEscape(path) + "&version=" + version
			for attempt := range 2 {
				resp, err := client.Get(endpoint)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = resp.Body.Close() }()
				if resp.Header.Get("Content-Type") != "text/event-stream" {
					t.Fatalf("unexpected stream response %s", resp.Status)
				}
				if attempt == 0 {
					if path == "/" {
						if err := app.reload("index.md"); err != nil {
							t.Fatal(err)
						}
					} else if err := os.WriteFile(filepath.Join(dir, "linked.markdown"), []byte("updated"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				data, err := io.ReadAll(resp.Body)
				if err != nil || string(data) != "data: reload\n\n" {
					t.Fatalf("reload event = %q, %v", data, err)
				}
			}
		})
	}
}

func TestEventStreamCancellation(t *testing.T) {
	app := testApp(t, t.TempDir())
	handler := app.handler()
	for range 40 {
		r := httptest.NewRequest("GET", "/_mdserve/events?path=/", nil)
		ctx, cancel := context.WithCancel(r.Context())
		cancel()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r.WithContext(ctx))
		if !w.Flushed || w.Code != http.StatusOK || w.Body.Len() != 0 {
			t.Fatal("canceled stream should release its slot without triggering reload")
		}
	}
}
