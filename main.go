package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/fsnotify/fsnotify"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"go.abhg.dev/goldmark/mermaid"
)

func main() {
	prefTheme := flag.String("theme", "system", "Set markdown preview theme (light|dark|system)")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Println("USAGE: mdserve [-theme=light|dark] [markdown file]")
		os.Exit(1)
	}

	file := flag.Arg(0)
	if _, err := os.Stat(file); os.IsNotExist(err) {
		fmt.Printf("Error: file '%s' not found.\n", file)
		os.Exit(1)
	}
	if filepath.Ext(file) != ".md" {
		fmt.Printf("Error: '%s' is not a markdown file.\n", file)
		os.Exit(1)
	}

	injectedCSS, themeSuffix := resolveTheme(*prefTheme)
	app := &appState{
		themeSuffix: themeSuffix,
		injectedCSS: injectedCSS,
		mdEngine:    initMarkdownEngine(),
	}

	app.reload(file)

	watchFile(file, func() { app.reload(file) })

	dir := filepath.Dir(file)
	fileServer := http.FileServer(http.Dir(dir))

	http.HandleFunc("/ping", app.handlePing)
	http.HandleFunc("/", app.handleRoot(fileServer))

	port := "6942"
	url := fmt.Sprintf("http://localhost:%s", port)

	fmt.Printf("Markdown served on %s\n", url)
	fmt.Println("CTRL + C to quit...")

	openBrowser(url)

	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}

func resolveTheme(prefTheme string) (template.CSS, string) {
	const light = `:root { color-scheme: light; }
body { color: #1f2328; background-color: #ffffff; }
`
	const dark = `:root { color-scheme: dark; }
body { color: #f0f6fc; background-color: #0d1117; }
`

	switch prefTheme {
	case "light":
		return template.CSS(light + getChromaCSS("github")), "-light"
	case "dark":
		return template.CSS(dark + getChromaCSS("github-dark")), "-dark"
	default:
		// Chroma omits inherited colors, so neither palette can be global.
		lightCSS := light + getChromaCSS("github")
		darkCSS := dark + getChromaCSS("github-dark")
		css := fmt.Sprintf(`@media (prefers-color-scheme: light) {
%s
}
@media (prefers-color-scheme: dark) {
%s
}`, lightCSS, darkCSS)
		return template.CSS(css), ""
	}
}

func getChromaCSS(themeName string) string {
	style := styles.Get(themeName)
	if style == nil {
		style = styles.Fallback
	}

	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	formatter.WriteCSS(&buf, style)
	return buf.String()
}

func initMarkdownEngine() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			&mermaid.Extender{},
			highlighting.NewHighlighting(
				highlighting.WithStyle("github"),
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
}

func watchFile(path string, onChange func()) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Printf("Error: failed to create watcher.\n%v\n", err)
		return
	}

	if err := watcher.Add(path); err != nil {
		fmt.Printf("Error: failed to watch file.\n%v\n", err)
		return
	}

	go func() {
		defer watcher.Close()
		var lastEvent time.Time
		for {
			select {
			case event := <-watcher.Events:
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Rename) {
					if time.Since(lastEvent) < 200*time.Millisecond {
						continue
					}
					lastEvent = time.Now()
					time.Sleep(50 * time.Millisecond)
					onChange()
					if err := watcher.Add(path); err != nil {
						fmt.Printf("Error: failed to watch file.\n%v\n", err)
					}
				}
			case err := <-watcher.Errors:
				fmt.Printf("Watch error: %v\n", err)
			}
		}
	}()
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}
