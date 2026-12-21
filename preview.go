package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
)

//go:embed preview.html
var htmlTemplate string

var pageTemplate = template.Must(template.New("index").Parse(htmlTemplate))

type appState struct {
	reloadMu     sync.Mutex
	root         *os.Root
	allowedHost  string
	remoteImages bool
	themeSuffix  string
	injectedCSS  template.CSS
	mdEngine     goldmark.Markdown

	mu      sync.RWMutex
	page    []byte
	version string
	changed chan struct{}
}

func (a *appState) reload(filePath string) error {
	a.reloadMu.Lock()
	defer a.reloadMu.Unlock()
	name := filepath.Base(filePath)
	file, info, err := openPreviewFile(a.root, "/"+name)
	if err != nil {
		return fmt.Errorf("cannot open %q: %w", name, err)
	}
	defer func() { _ = file.Close() }()
	content, err := readMarkdown(file, info)
	if err != nil {
		return fmt.Errorf("cannot read %q: %w", name, err)
	}

	version := strconv.FormatInt(time.Now().UnixNano(), 10)
	page, err := a.renderPage(content, name, version)
	if err != nil {
		return err
	}

	// Publish complete, immutable pages. Slow clients never hold the reload lock.
	a.mu.Lock()
	defer a.mu.Unlock()
	a.page = page
	a.version = version
	if a.changed != nil {
		close(a.changed)
	}
	a.changed = make(chan struct{})
	return nil
}

func (a *appState) renderPage(content []byte, name, version string) ([]byte, error) {
	var body, page bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(headingIDs{}))
	if err := a.mdEngine.Convert(content, &body, parser.WithContext(ctx)); err != nil {
		return nil, fmt.Errorf("parse Markdown: %w", err)
	}
	err := pageTemplate.Execute(&page, struct {
		Title       string
		Content     template.HTML
		Version     string
		InjectedCSS template.CSS
		ThemeSuffix string
		ImageHint   bool
	}{
		Title:       name,
		Content:     template.HTML(body.String()),
		Version:     version,
		InjectedCSS: a.injectedCSS,
		ThemeSuffix: a.themeSuffix,
		ImageHint:   !a.remoteImages && bytes.Contains(body.Bytes(), []byte("<img ")),
	})
	return page.Bytes(), err
}

func (a *appState) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.handleRoot)
	mux.HandleFunc("GET /ping", a.handlePing)
	mux.HandleFunc("GET /_mdserve/events", a.events())
	registerAssets(mux)
	mux.HandleFunc("GET /", a.localFiles())
	return a.protect(mux)
}

func (a *appState) handlePing(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	version := a.version
	a.mu.RUnlock()
	_, _ = w.Write([]byte(version))
}

func (a *appState) handleRoot(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	page := a.page
	a.mu.RUnlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}
