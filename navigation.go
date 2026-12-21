package main

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

const maxMarkdownSize = 20 << 20

var errMarkdownTooLarge = errors.New("markdown file exceeds 20 MiB")

func readMarkdown(file *os.File, info os.FileInfo) ([]byte, error) {
	if info.Size() > maxMarkdownSize {
		return nil, errMarkdownTooLarge
	}
	// The file may grow between Stat and Read.
	content, err := io.ReadAll(io.LimitReader(file, maxMarkdownSize+1))
	if len(content) > maxMarkdownSize {
		return nil, errMarkdownTooLarge
	}
	return content, err
}

func imageType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	}
	return ""
}

func (a *appState) localFiles() http.HandlerFunc {
	slots := make(chan struct{}, 2)
	return func(w http.ResponseWriter, r *http.Request) {
		if isMarkdown(r.URL.Path) {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				http.Error(w, "Preview busy", http.StatusServiceUnavailable)
				return
			}
		}
		a.handleLocal(w, r)
	}
}

func (a *appState) handleLocal(w http.ResponseWriter, r *http.Request) {
	file, info, err := openPreviewFile(a.root, r.URL.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()

	if mime := imageType(r.URL.Path); mime != "" {
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, info.Name(), info.ModTime(), file)
		return
	}

	content, err := readMarkdown(file, info)
	if errors.Is(err, errMarkdownTooLarge) {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "Cannot read Markdown", http.StatusInternalServerError)
		return
	}
	page, err := a.renderPage(content, info.Name(), fileVersion(info))
	if err != nil {
		http.Error(w, "Cannot render Markdown", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(page)
}

func openPreviewFile(root *os.Root, urlPath string) (*os.File, os.FileInfo, error) {
	name, ok := strings.CutPrefix(urlPath, "/")
	if !ok || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") ||
		(!isMarkdown(name) && imageType(name) == "") {
		return nil, nil, fs.ErrNotExist
	}

	base := root
	defer func() {
		if root != base {
			_ = root.Close()
		}
	}()

	// Root confines lookups, but follows symlinks within the tree. Pin each
	// directory and check its identity so a link cannot expose hidden files.
	for {
		part, rest, more := strings.Cut(name, "/")
		if strings.HasPrefix(part, ".") {
			return nil, nil, fs.ErrNotExist
		}
		info, err := root.Lstat(part)
		if err != nil {
			return nil, nil, err
		}
		if more {
			if !info.IsDir() {
				return nil, nil, fs.ErrNotExist
			}
			child, err := root.OpenRoot(part)
			if err != nil {
				return nil, nil, err
			}
			if root != base {
				_ = root.Close()
			}
			root = child
			current, err := root.Stat(".")
			if err != nil || !os.SameFile(info, current) {
				return nil, nil, fs.ErrNotExist
			}
			name = rest
			continue
		}
		if !info.Mode().IsRegular() {
			return nil, nil, fs.ErrNotExist
		}
		file, err := root.Open(part)
		if err != nil {
			return nil, nil, err
		}
		current, err := file.Stat()
		if err != nil || !os.SameFile(info, current) {
			_ = file.Close()
			return nil, nil, fs.ErrNotExist
		}
		return file, current, nil
	}
}

func isMarkdown(name string) bool {
	ext := path.Ext(name)
	return strings.EqualFold(ext, ".md") || strings.EqualFold(ext, ".markdown")
}
