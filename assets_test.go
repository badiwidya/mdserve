package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMermaidBundle(t *testing.T) {
	source, err := os.ReadFile("assets/mermaid.min.js")
	if err != nil {
		t.Fatal(err)
	}
	handler := testApp(t, t.TempDir()).handler()
	for _, accept := range []string{"gzip, deflate, br", "gzip;q=0", ""} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/_mdserve/assets/mermaid.min.js", nil)
		r.Header.Set("Accept-Encoding", accept)
		handler.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Vary") != "Accept-Encoding" {
			t.Fatalf("unexpected response %d %v", w.Code, w.Header())
		}
		if accept == "gzip, deflate, br" {
			if w.Header().Get("Content-Encoding") != "gzip" || w.Body.String() != mermaidJS {
				t.Error("expected precompressed Mermaid")
			}
		} else if !bytes.Equal(w.Body.Bytes(), source) {
			t.Error("embedded gzip differs from upstream Mermaid")
		}
	}
}

func TestMermaidRevalidation(t *testing.T) {
	r := httptest.NewRequest("GET", "/_mdserve/assets/mermaid.min.js", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	serveMermaid(w, r)
	r.Header.Set("If-None-Match", w.Header().Get("ETag"))
	w = httptest.NewRecorder()
	serveMermaid(w, r)
	if w.Code != 304 || w.Body.Len() != 0 {
		t.Fatal("unchanged Mermaid bundle should not be retransmitted")
	}
}
