package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
)

//go:embed preview.html
var htmlTemplate string

//go:embed assets diagrams.js diagram-frame.js
var previewAssets embed.FS

type appState struct {
	tmpl         *template.Template
	renderedHTML template.HTML
	version      string
	themeSuffix  string
	injectedCSS  template.CSS
	mdEngine     goldmark.Markdown
	mu           sync.RWMutex
}

func (a *appState) reload(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(headingIDs{}))
	if err := a.mdEngine.Convert(content, &buf, parser.WithContext(ctx)); err != nil {
		return fmt.Errorf("failed to parse markdown: %w", err)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.tmpl = tmpl
	a.renderedHTML = template.HTML(buf.String())
	a.version = strconv.FormatInt(time.Now().UnixNano(), 10)

	fmt.Println("File reloaded successfully!")
	return nil
}

func (a *appState) handler(dir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", a.handleRoot)
	mux.HandleFunc("/ping", a.handlePing)
	for _, path := range []string{"/_mdserve/diagrams.js", "/_mdserve/diagram-frame.js"} {
		mux.Handle(path, http.StripPrefix("/_mdserve", http.FileServerFS(previewAssets)))
	}
	mux.Handle("/_mdserve/assets/", http.StripPrefix("/_mdserve", http.FileServerFS(previewAssets)))
	mux.Handle("/", http.FileServer(http.Dir(dir)))
	return mux
}

func (a *appState) handlePing(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	fmt.Fprintf(w, "%s", a.version)
}

func (a *appState) handleRoot(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.tmpl != nil {
		a.tmpl.Execute(w, struct {
			Content     template.HTML
			Version     string
			InjectedCSS template.CSS
			ThemeSuffix string
		}{
			Content:     a.renderedHTML,
			Version:     a.version,
			InjectedCSS: a.injectedCSS,
			ThemeSuffix: a.themeSuffix,
		})
	}
}
