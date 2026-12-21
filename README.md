# mdserve

Preview Markdown in your browser from a single Go binary. The preview updates
when you save the document, including when an editor replaces the file.

## Usage

```text
mdserve [options] [file.md | directory]
```

```bash
mdserve
mdserve -open -theme=dark notes.md
mdserve -port=0 docs/
```

With no path, mdserve serves `README.md` in the current directory. Pass a
directory to serve its `README.md`, or a file ending in `.md` or `.markdown`.
Put options before the path.

| Option | Effect |
| --- | --- |
| `-theme=auto` | Follow your browser's color scheme. Use `light` or `dark` to override it. |
| `-port=6419` | Choose a loopback port. Use `0` to pick an available one. |
| `-open` | Open the preview in your default browser. |
| `-remote-images` | Allow the browser to load remote HTTP and HTTPS images. |
| `-licenses` | Print bundled asset licenses and notices. |
| `-version` | Print the build version and exit. |
| `-help` | Show usage and examples. |

The server prints its URL to stdout and diagnostics to stderr. The default URL
is [http://127.0.0.1:6419](http://127.0.0.1:6419). Use `-open` to launch your
browser automatically. Press Ctrl+C to stop the server.

## Preview features

- GitHub Flavored Markdown tables, task lists, strikethrough and autolinks.
- GitHub-style alerts (`[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`,
  `[!CAUTION]`), footnotes, definition lists and Unicode heading anchors.
- Relative links such as `[Setup](docs/setup.md#install)` open another preview.
  Nested pages resolve links and images from their own directory. The browser's
  Back button returns to the previous page.
- Syntax highlighting for named languages in the Highlight.js common bundle.
  Unknown languages and code blocks over 100,000 characters stay plain.
- Fenced `mermaid` blocks render as static images in the browser. Diagram
  links are inactive. Invalid diagrams keep their source visible.
- Embedded styles, highlighting and Mermaid work offline. Live reload uses
  server-sent events. Each open page watches its own Markdown file.

## Local access and limits

The server listens only on IPv4 loopback. It has no login. Other local
processes can read **any supported file** under the starting document's
directory while the server runs, even files without incoming links.
Choose a directory containing only material you want to preview.

Markdown files are limited to 20 MiB each. Local images may be PNG, JPEG,
GIF or WebP. Hidden path components, symlinks within the preview directory,
directory listings and other file types are blocked. Keep relative links
inside this directory. Start from a common parent if you need sibling folders.

The preview keeps selected HTML tags such as `<details>`, `<summary>`, `<kbd>`,
`<mark>`, `<sub>`, `<sup>`, `<br>`, `<a>` and `<img>`. Scripts, inline styles
and event handlers are blocked. Mermaid runs in a sandboxed frame and the
page displays the result as an image.

Remote images are blocked by default. With `-remote-images`, the browser
contacts image hosts directly for both Markdown and HTML images. Only use
this option with trusted documents. Ordinary web links work either way.

## Installation

### Install using `go install`:

```bash
go install github.com/badiwidya/mdserve@latest
```

Make sure your Go binary path (`$GOPATH/bin`) is included in your system's environment `$PATH`.

1. **Linux/macOs**

Add the following line to your shell config (`~/.zshrc`, `~/.bashrc`, or anything you use).

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

Then apply changes by restarting your terminal or running:

```bash
source ~/.zshrc

# or

source ~/.bashrc
```

2. **Windows**

- Open **Start Menu** and search for `env`, then select **Edit the system environment variables.**
- In the System Properties window, click **Environment Variables....**
- Under **System variables** (or User variables), find and select the variable named `Path`, then click **Edit**.
- Click **New**, then enter:

```
%USERPROFILE%\go\bin
```

- Click `OK` to save and apply changes.
- Restart your terminal (e.g., PowerShell, CMD, or Git Bash).

### Manual installation

1. Clone this repository:

```bash
git clone https://github.com/badiwidya/mdserve.git
cd mdserve
```

2. Build the project:

```bash
make build
```

This builds a compact `mdserve` binary (`mdserve.exe` on Windows) without
debug symbols or HTTP/2. The module requires Go 1.26 and recommends Go 1.27.5.
Use `go build .` for a normal development build. Run `make check` for
formatting, vet and race-enabled tests.

3. (Optional) Move the binary to your `$PATH`

On **Linux/macOS**:

```bash
mv mdserve ~/.local/bin
```

On **Windows**:

```cmd
move mdserve.exe %USERPROFILE%\bin
```

> NOTE: Make sure `%USERPROFILE%\bin` is added to your `PATH`.

## Dependencies and assets

[Goldmark](https://github.com/yuin/goldmark) renders Markdown,
[x/net/html](https://pkg.go.dev/golang.org/x/net/html) tokenizes raw HTML,
and [fsnotify](https://github.com/fsnotify/fsnotify) watches the filesystem.

The [assets](assets/) directory includes upstream files, licenses and notices.

- [github-markdown-css 5.8.1](https://www.npmjs.com/package/github-markdown-css/v/5.8.1)
  provides the three page stylesheets.
- [Highlight.js 11.13.0](https://www.npmjs.com/package/@highlightjs/cdn-assets/v/11.13.0)
  provides the common browser bundle and GitHub light and dark themes.
- [Mermaid 13.0.0](https://www.npmjs.com/package/mermaid/v/13.0.0) provides
  `dist/mermaid.min.js`. The binary embeds only its gzip copy. Regenerate it
  after changing the upstream file with
  `gzip -9nc assets/mermaid.min.js > assets/mermaid.min.js.gz`.

## License

See [LICENSE](LICENSE).
