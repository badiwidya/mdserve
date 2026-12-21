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

type serverOptions struct {
	port         int
	open         bool
	remoteImages bool
}

func (opts *serverOptions) registerFlags(flags *flag.FlagSet) {
	flags.IntVar(&opts.port, "port", 6419, "listen on this loopback port (0 picks a free port)")
	flags.BoolVar(&opts.remoteImages, "remote-images", false, "allow the browser to load remote HTTP and HTTPS images")
	flags.BoolVar(&opts.remoteImages, "r", false, "short for -remote-images")
	flags.BoolVar(&opts.open, "open", false, "open the preview in your default browser")
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("mdserve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var opts serverOptions
	opts.registerFlags(flags)
	theme := flags.String("theme", "auto", "preview theme (auto, light, dark)")
	licenses := flags.Bool("licenses", false, "show bundled asset licenses and notices")
	version := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(stdout, "Usage: mdserve [options] [file.md | directory]")
			_, _ = fmt.Fprintln(stdout, "Preview Markdown with live reload. A directory defaults to README.md.")
			_, _ = fmt.Fprintln(stdout, "With no path, preview README.md in the current directory.")
			_, _ = fmt.Fprintln(stdout, "\nOptions:")
			flags.SetOutput(stdout)
			flags.PrintDefaults()
			_, _ = fmt.Fprintln(stdout, "\nExamples:\n  mdserve -open -theme=dark notes.md\n  mdserve -port=0 docs/")
			return 0
		}
		_, _ = fmt.Fprintln(stderr, "Run mdserve -help for usage.")
		return 2
	}
	if *licenses {
		for _, file := range []string{"github-markdown-css.LICENSE", "highlight.LICENSE", "mermaid.LICENSE", "mermaid.NOTICES"} {
			notice, err := notices.ReadFile("assets/" + file)
			if err != nil {
				_, _ = fmt.Fprintln(stderr, "mdserve:", err)
				return 1
			}
			_, _ = fmt.Fprintf(stdout, "%s\n\n%s\n", file, notice)
		}
		return 0
	}
	if *version {
		v := "dev"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			v = info.Main.Version
		}
		_, _ = fmt.Fprintln(stdout, "mdserve", v)
		return 0
	}
	if flags.NArg() > 1 {
		_, _ = fmt.Fprintln(stderr, "mdserve: expected at most one path. Place options before the path.")
		return 2
	}
	if opts.port < 0 || opts.port > 65535 {
		_, _ = fmt.Fprintln(stderr, "mdserve: -port must be between 0 and 65535")
		return 2
	}
	css, suffix, err := resolveTheme(*theme)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdserve:", err)
		return 2
	}
	path := "."
	if flags.NArg() == 1 {
		path = flags.Arg(0)
	}
	file, err := previewFile(path)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "mdserve:", err)
		return 1
	}
	app := &appState{themeSuffix: suffix, injectedCSS: css, remoteImages: opts.remoteImages}
	if err := serve(file, app, opts, stdout, stderr); err != nil {
		_, _ = fmt.Fprintln(stderr, "mdserve:", err)
		return 1
	}
	return 0
}

func previewFile(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		path = filepath.Join(path, "README.md")
		info, err = os.Lstat(path)
		if err != nil {
			return "", fmt.Errorf("pass a Markdown file explicitly: %w", err)
		}
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("cannot preview symlink %q", path)
	}
	if strings.HasPrefix(filepath.Base(path), ".") {
		return "", fmt.Errorf("cannot preview hidden file %q", path)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q is not a regular file", path)
	}
	if !isMarkdown(filepath.Base(path)) {
		return "", fmt.Errorf("expected a .md or .markdown file, got %q", path)
	}
	return path, nil
}
