package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func serve(file string, app *appState, opts serverOptions, stdout, stderr io.Writer) error {
	root, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	app.root = root
	app.mdEngine = initMarkdownEngine()
	watcher, err := watchFile(file, func() {
		if err := app.reload(file); err != nil {
			_, _ = fmt.Fprintln(stderr, "mdserve:", err)
		}
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mdserve: live reload unavailable: %v\n", err)
	} else {
		defer func() { _ = watcher.Close() }()
	}

	if err := app.reload(file); err != nil {
		return err
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", opts.port))
	if err != nil {
		if opts.port != 0 {
			return fmt.Errorf("start preview server: %w (try -port=0 for a free port)", err)
		}
		return fmt.Errorf("start preview server: %w", err)
	}

	app.allowedHost = listener.Addr().String()

	url := "http://" + app.allowedHost
	_, _ = fmt.Fprintln(stdout, url)
	_, _ = fmt.Fprintf(stderr, "Previewing %q. Press Ctrl+C to stop.\n", file)
	if opts.open {
		go func() {
			if err := openBrowser(url); err != nil {
				_, _ = fmt.Fprintf(stderr, "mdserve: could not open browser (%v). Visit %s\n", err, url)
			}
		}()
	}

	server := &http.Server{
		Handler:           app.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	return server.Serve(listener)
}
