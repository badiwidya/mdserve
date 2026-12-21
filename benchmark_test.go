package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkMarkdown(b *testing.B) {
	engine := initMarkdownEngine()
	for _, tc := range []struct{ name, markdown string }{
		{"Prose", strings.Repeat("## Details\n\nA **short** [link](guide.md) and a list.\n\n- [x] done\n\n", 100)},
		{"Go", "```go\n" + strings.Repeat("func add(a, b int) int { return a + b }\n", 200) + "```\n"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			data := []byte(tc.markdown)
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for b.Loop() {
				var out bytes.Buffer
				if err := engine.Convert(data, &out); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkPreview(b *testing.B) {
	dir := b.TempDir()
	file := filepath.Join(dir, "index.md")
	if err := os.WriteFile(file, []byte(strings.Repeat("# Title\n\nSome **text**.\n\n", 100)), 0600); err != nil {
		b.Fatal(err)
	}
	css, suffix, err := resolveTheme("auto")
	if err != nil {
		b.Fatal(err)
	}
	app := &appState{mdEngine: initMarkdownEngine(), injectedCSS: css, themeSuffix: suffix}
	if err := app.reload(file); err != nil {
		b.Fatal(err)
	}
	h := app.handler(dir)
	req := httptest.NewRequest("GET", "/", nil)
	b.ReportAllocs()
	for b.Loop() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 {
			b.Fatal(w.Code)
		}
	}
}

func BenchmarkRepeatedHeadings(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		ids := headingIDs{}
		for range 1000 {
			ids.Generate([]byte("Example"), 0)
		}
	}
}
