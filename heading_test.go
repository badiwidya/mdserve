package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeadingIDs(t *testing.T) {
	file := filepath.Join(t.TempDir(), "headings.md")
	content := "# Hello World\n# CAFÉ dan teh\n# 日本語\n# 日本語\n# !!!\n# ???\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	app := &appState{mdEngine: initMarkdownEngine()}
	for range 2 {
		if err := app.reload(file); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"hello-world", "café-dan-teh", "日本語", "日本語-1", "heading", "heading-1"} {
			if !strings.Contains(string(app.renderedHTML), `id="`+id+`"`) {
				t.Errorf("missing heading ID %q in %s", id, app.renderedHTML)
			}
		}
	}
}
