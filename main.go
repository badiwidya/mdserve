package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/fsnotify/fsnotify"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"go.abhg.dev/goldmark/mermaid"
)

func main() {
	prefTheme := flag.String("theme", "auto", "Set the Markdown preview theme")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: mdserve [-theme=auto|light|dark] <file.md>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}

	file := flag.Arg(0)
	if filepath.Ext(file) != ".md" {
		fmt.Fprintf(os.Stderr, "Error: '%s' is not a markdown file.\n", file)
		os.Exit(1)
	}

	if err := serve(file, *prefTheme); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(file, theme string) error {
	injectedCSS, themeSuffix, err := resolveTheme(theme)
	if err != nil {
		return err
	}
	app := &appState{
		themeSuffix: themeSuffix,
		injectedCSS: injectedCSS,
		mdEngine:    initMarkdownEngine(),
	}

	if err := app.reload(file); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:6942")
	if err != nil {
		return fmt.Errorf("failed to start preview server: %w", err)
	}

	watcher, err := watchFile(file, func() {
		if err := app.reload(file); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to watch file: %v\n", err)
	} else {
		defer watcher.Close()
	}

	dir := filepath.Dir(file)
	fileServer := http.FileServer(http.Dir(dir))

	http.HandleFunc("/ping", app.handlePing)
	http.HandleFunc("/", app.handleRoot(fileServer))

	url := "http://" + listener.Addr().String()

	fmt.Printf("Markdown served on %s\n", url)
	fmt.Println("CTRL + C to quit...")

	openBrowser(url)

	return http.Serve(listener, nil)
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

func watchFile(path string, onChange func()) (*fsnotify.Watcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	// Editors often replace the file on save, invalidating a watch on the file itself.
	path = filepath.Clean(path)
	if err := watcher.Add(filepath.Dir(path)); err != nil {
		watcher.Close()
		return nil, err
	}

	go func() {
		var reload <-chan time.Time
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if filepath.Clean(event.Name) == path && event.Has(fsnotify.Create|fsnotify.Write) {
					reload = time.After(200 * time.Millisecond)
				}
			case <-reload:
				onChange()
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Fprintf(os.Stderr, "watch error: %v\n", err)
			}
		}
	}()
	return watcher, nil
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
