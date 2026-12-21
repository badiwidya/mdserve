package main

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServerOptions(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want serverOptions
	}{
		{"defaults", nil, serverOptions{port: 6419}},
		{"remote images", []string{"-remote-images"}, serverOptions{port: 6419, remoteImages: true}},
		{"short remote images", []string{"-r"}, serverOptions{port: 6419, remoteImages: true}},
		{"disable remote images", []string{"-remote-images", "-r=false"}, serverOptions{port: 6419}},
		{"open browser", []string{"-open"}, serverOptions{port: 6419, open: true}},
		{"free port", []string{"-port=0"}, serverOptions{port: 0}},
		{"custom port", []string{"-port", "9000"}, serverOptions{port: 9000}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			flags := flag.NewFlagSet("mdserve", flag.ContinueOnError)
			var opts serverOptions
			opts.registerFlags(flags)
			if err := flags.Parse(tt.args); err != nil {
				t.Fatal(err)
			}
			if opts != tt.want {
				t.Errorf("got %+v, want %+v", opts, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"help", []string{"--help"}, 0, "-open"},
		{"licenses", []string{"-licenses"}, 0, "Third-party notices for mermaid"},
		{"version", []string{"-version"}, 0, "mdserve "},
		{"unknown flag", []string{"-oops"}, 2, "-oops"},
		{"negative port", []string{"-port=-1"}, 2, "65535"},
		{"large port", []string{"-port", "65536"}, 2, "65535"},
		{"invalid theme", []string{"-theme=blue"}, 2, "invalid theme"},
		{"extra path", []string{"a.md", "b.md"}, 2, "one path"},
		{"missing default", nil, 1, "README.md"},
		{"missing file", []string{"-open", "-port=0", "notes.md"}, 1, "notes.md"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			output, other := stdout.String(), stderr.String()
			if tt.code != 0 {
				output, other = other, output
			}
			if code != tt.code || !strings.Contains(output, tt.want) || other != "" {
				t.Fatalf("run returned %d, stdout %q, stderr %q; want %d with %q", code, stdout.String(), stderr.String(), tt.code, tt.want)
			}
		})
	}
}

func TestPreviewFile(t *testing.T) {
	dir := t.TempDir()
	readme := filepath.Join(dir, "README.md")
	notes := filepath.Join(dir, "notes.MARKDOWN")
	text := filepath.Join(dir, "notes.txt")
	for _, path := range []string{readme, notes, text} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := previewFile(dir); err != nil || got != readme {
		t.Fatalf("directory resolved to %q, %v; want %q", got, err, readme)
	}
	if got, err := previewFile(notes); err != nil || got != notes {
		t.Fatalf("file resolved to %q, %v; want %q", got, err, notes)
	}
	if _, err := previewFile(text); err == nil {
		t.Fatal("accepted a text file")
	}
}

func TestHiddenInput(t *testing.T) {
	name := filepath.Join(t.TempDir(), ".private.md")
	if err := os.WriteFile(name, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := previewFile(name); err == nil || !strings.Contains(err.Error(), "hidden") {
		t.Errorf("expected hidden file diagnostic, got %v", err)
	}
}
