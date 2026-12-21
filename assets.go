package main

import (
	"compress/gzip"
	"embed"
	"io"
	"net/http"
	"strings"
)

//go:embed assets/github-markdown*.css assets/highlight.min.js diagrams.js diagram-frame.js preview.js
var previewAssets embed.FS

//go:embed assets/*.LICENSE assets/*.NOTICES
var notices embed.FS

//go:embed assets/mermaid.min.js.gz
var mermaidJS string

func registerAssets(mux *http.ServeMux) {
	assets := http.StripPrefix("/_mdserve", http.FileServerFS(previewAssets))
	for _, name := range []string{
		"preview.js", "diagrams.js", "diagram-frame.js", "assets/highlight.min.js",
		"assets/github-markdown.css", "assets/github-markdown-dark.css", "assets/github-markdown-light.css",
	} {
		mux.Handle("GET /_mdserve/"+name, assets)
	}
	mux.HandleFunc("GET /_mdserve/assets/mermaid.min.js", serveMermaid)
}

func serveMermaid(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Vary", "Accept-Encoding")
	const tag = `W/"mermaid-13.0.0"`
	w.Header().Set("ETag", tag)
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	for encoding := range strings.SplitSeq(r.Header.Get("Accept-Encoding"), ",") {
		if strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = io.WriteString(w, mermaidJS)
			return
		}
	}
	reader, err := gzip.NewReader(strings.NewReader(mermaidJS))
	if err != nil {
		http.Error(w, "Cannot open Mermaid bundle", http.StatusInternalServerError)
		return
	}
	defer func() { _ = reader.Close() }()
	_, _ = io.Copy(w, reader)
}
