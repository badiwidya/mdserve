package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func fileVersion(info os.FileInfo) string {
	return fmt.Sprintf("%d-%d", info.ModTime().UnixNano(), info.Size())
}

// A single notification invalidates the page. EventSource reconnects on transport errors.
func (a *appState) events() http.HandlerFunc {
	slots := make(chan struct{}, 32)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Too many preview streams", http.StatusServiceUnavailable)
			return
		}

		query := r.URL.Query()
		path := query.Get("path")
		a.mu.RLock()
		version, changed := a.version, a.changed
		a.mu.RUnlock()
		if path != "/" {
			if !isMarkdown(path) {
				http.NotFound(w, r)
				return
			}
			file, _, err := openPreviewFile(a.root, path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			_ = file.Close()
			changed = make(chan struct{}, 1)
			watcher, err := watchFile(filepath.Join(a.root.Name(), filepath.FromSlash(path)), func() {
				select {
				case changed <- struct{}{}:
				default:
				}
			})
			if err != nil {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			defer func() { _ = watcher.Close() }()
			// Check again after subscribing so a save during page load isn't lost.
			file, info, err := openPreviewFile(a.root, path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			_ = file.Close()
			version = fileVersion(info)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		rc := http.NewResponseController(w)
		if version == query.Get("version") {
			_ = rc.SetWriteDeadline(time.Time{})
			if err := rc.Flush(); err != nil {
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-changed:
			}
			_ = rc.SetWriteDeadline(time.Now().Add(5 * time.Second))
		}
		_, _ = w.Write([]byte("data: reload\n\n"))
	}
}
