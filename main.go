package main

import (
	"fmt"
	"io"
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
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func serve(file string, app *appState, port int, noOpen bool, stdout, stderr io.Writer) error {
	app.mdEngine = initMarkdownEngine()
	if err := app.reload(file); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		if port != 0 {
			return fmt.Errorf("start preview server: %w (try -port=0 for a free port)", err)
		}
		return fmt.Errorf("start preview server: %w", err)
	}

	app.allowedHost = listener.Addr().String()

	watcher, err := watchFile(file, func() {
		if err := app.reload(file); err != nil {
			fmt.Fprintln(stderr, "mdserve:", err)
		}
	})
	if err != nil {
		fmt.Fprintf(stderr, "mdserve: live reload unavailable: %v\n", err)
	} else {
		defer watcher.Close()
	}

	url := "http://" + app.allowedHost
	fmt.Fprintln(stdout, url)
	fmt.Fprintf(stderr, "Previewing %q. Press Ctrl+C to stop.\n", file)
	if !noOpen {
		go func() {
			if err := openBrowser(url); err != nil {
				fmt.Fprintf(stderr, "mdserve: could not open browser (%v). Visit %s\n", err, url)
			}
		}()
	}

	return http.Serve(listener, app.handler(filepath.Dir(file)))
}

func initMarkdownEngine() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			&mermaid.Extender{
				RenderMode: mermaid.RenderModeClient,
				MermaidURL: "/_mdserve/assets/mermaid.min.js",
			},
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

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Run()
}
