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
	allowedHost  string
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

	rendered, err := a.renderMarkdown(content)
	if err != nil {
		return err
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template: %w", err)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.tmpl = tmpl
	a.renderedHTML = rendered
	a.version = strconv.FormatInt(time.Now().UnixNano(), 10)

	fmt.Println("File reloaded successfully!")
	return nil
}

func (a *appState) handler(dir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.handleRoot)
	mux.HandleFunc("GET /ping", a.handlePing)
	assets := http.StripPrefix("/_mdserve", http.FileServerFS(previewAssets))
	for _, file := range []string{"diagrams.js", "diagram-frame.js"} {
		mux.Handle("GET /_mdserve/"+file, assets)
	}
	for _, file := range []string{"github-markdown.css", "github-markdown-dark.css", "github-markdown-light.css", "mermaid.min.js"} {
		mux.Handle("GET /_mdserve/assets/"+file, assets)
	}
	mux.HandleFunc("GET /", a.handleLocal(dir))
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
		a.executePreview(w, a.renderedHTML)
	}
}

func (a *appState) executePreview(w http.ResponseWriter, content template.HTML) {
	_ = a.tmpl.Execute(w, struct {
		Content     template.HTML
		Version     string
		InjectedCSS template.CSS
		ThemeSuffix string
	}{
		Content:     content,
		Version:     a.version,
		InjectedCSS: a.injectedCSS,
		ThemeSuffix: a.themeSuffix,
	})
}

func (a *appState) serveMarkdown(w http.ResponseWriter, r *http.Request, content []byte, info os.FileInfo) {
	rendered, err := a.renderMarkdown(content)
	if err != nil {
		http.Error(w, "Cannot render Markdown", http.StatusInternalServerError)
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	a.executePreview(w, rendered)
}

func (a *appState) renderMarkdown(content []byte) (template.HTML, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(headingIDs{}))
	if err := a.mdEngine.Convert(content, &buf, parser.WithContext(ctx)); err != nil {
		return "", fmt.Errorf("failed to parse markdown: %w", err)
	}

	return template.HTML(buf.String()), nil
}
