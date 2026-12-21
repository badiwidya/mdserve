package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/yuin/goldmark"
)

//go:embed preview.html
var htmlTemplate string

type appState struct {
	tmpl         *template.Template
	renderedHTML template.HTML
	version      string
	themeSuffix  string
	injectedCSS  template.CSS
	mdEngine     goldmark.Markdown
	mu           sync.RWMutex
}

func (a *appState) reload(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error: failed to read file.\n%v\n", err)
		return
	}

	var buf bytes.Buffer
	if err := a.mdEngine.Convert(content, &buf); err != nil {
		fmt.Printf("Error: failed to parse markdown.\n%v\n", err)
		return
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		fmt.Printf("Error: failed to parse html template.\n%v\n", err)
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.tmpl = tmpl
	a.renderedHTML = template.HTML(buf.String())
	a.version = strconv.FormatInt(time.Now().UnixNano(), 10)

	fmt.Println("File reloaded successfully!")
}

func (a *appState) handlePing(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	fmt.Fprintf(w, "%s", a.version)
}

func (a *appState) handleRoot(fs http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			a.mu.RLock()
			defer a.mu.RUnlock()

			if a.tmpl != nil {
				a.tmpl.Execute(w, struct {
					Content     template.HTML
					InjectedCSS template.CSS
					ThemeSuffix string
				}{
					Content:     a.renderedHTML,
					InjectedCSS: a.injectedCSS,
					ThemeSuffix: a.themeSuffix,
				})
			}
			return
		}
		fs.ServeHTTP(w, r)
	}
}
