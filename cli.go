package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("mdserve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	port := flags.Int("port", 6942, "listen on this loopback port (0 picks a free port)")
	noOpen := flags.Bool("no-open", false, "skip opening the browser")
	theme := flags.String("theme", "auto", "preview theme (auto, light, dark)")
	version := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stdout, "Usage: mdserve [options] [file.md | directory]")
			fmt.Fprintln(stdout, "Preview Markdown with live reload. A directory defaults to README.md.")
			fmt.Fprintln(stdout, "With no path, preview README.md in the current directory.")
			fmt.Fprintln(stdout, "\nOptions:")
			flags.SetOutput(stdout)
			flags.PrintDefaults()
			fmt.Fprintln(stdout, "\nExamples:\n  mdserve -theme=dark notes.md\n  mdserve -no-open -port=0 docs/")
			return 0
		}
		fmt.Fprintln(stderr, "Run mdserve -help for usage.")
		return 2
	}
	if *version {
		v := "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
		fmt.Fprintln(stdout, "mdserve", v)
		return 0
	}
	if flags.NArg() > 1 {
		fmt.Fprintln(stderr, "mdserve: expected at most one path. Place options before the path.")
		return 2
	}
	if *port < 0 || *port > 65535 {
		fmt.Fprintln(stderr, "mdserve: -port must be between 0 and 65535")
		return 2
	}
	css, suffix, err := resolveTheme(*theme)
	if err != nil {
		fmt.Fprintln(stderr, "mdserve:", err)
		return 2
	}
	path := "."
	if flags.NArg() == 1 {
		path = flags.Arg(0)
	}
	file, err := previewFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "mdserve:", err)
		return 1
	}
	app := &appState{themeSuffix: suffix, injectedCSS: css}
	if err := serve(file, app, *port, *noOpen, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "mdserve:", err)
		return 1
	}
	return 0
}

func previewFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		path = filepath.Join(path, "README.md")
		info, err = os.Stat(path)
		if err != nil {
			return "", fmt.Errorf("pass a Markdown file explicitly: %w", err)
		}
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q is not a regular file", path)
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".md" && ext != ".markdown" {
		return "", fmt.Errorf("expected a .md or .markdown file, got %q", path)
	}
	return path, nil
}
