# mdserve - Serve Markdown

A simple markdown renderer written in Go.

## Features

- Live reloading [<sup>\[1\]</sup>](#credits)
- GitHub Flavored Markdown (GFM) support [<sup>\[2\]</sup>](#credits)
- GitHub-style light and dark themes [<sup>\[3\]</sup>](#credits)
- Syntax highlighting support [<sup>\[4\]</sup>](#credits)
- Mermaid diagrams in fenced `mermaid` code blocks [<sup>\[5\]</sup>](#credits)
- Offline previews from the first run
- Zero configuration

It renders your Markdown file to the browser, nothing more, nothing less.

## Usage

```text
mdserve [-theme=auto|light|dark] <file.md>
```

The default theme is `auto`, which follows your browser's color scheme.
Use `-theme=light` or `-theme=dark` to override it.

```bash
mdserve README.md
mdserve -theme=dark README.md
```

mdserve listens only on `127.0.0.1:6942` and opens the preview in your default browser.
If the browser doesn't open, visit [http://127.0.0.1:6942](http://127.0.0.1:6942).
Press `Ctrl+C` to stop the server.

The binary includes all three stylesheets and Mermaid. Your browser loads
Mermaid locally only when the document contains a Mermaid diagram. Remote
images and other external resources linked in the document still need a
network connection.

Only preview Markdown files you trust. mdserve renders raw HTML and serves files
from the Markdown file's directory, including hidden files. Symlinks can point
outside that directory.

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

# or etc.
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
go build .
```

This will generate a `mdserve` (or `mdserve.exe` on Windows) binary in the current directory.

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

## Credits

1. [fsnotify](https://github.com/fsnotify/fsnotify)
2. [goldmark](https://github.com/yuin/goldmark)
3. [github-markdown-css](https://github.com/sindresorhus/github-markdown-css)
4. [chroma](https://github.com/alecthomas/chroma)
5. [goldmark/mermaid](https://pkg.go.dev/go.abhg.dev/goldmark/mermaid)

The [assets](assets/) directory contains the stylesheets from
[github-markdown-css 5.8.1](https://www.npmjs.com/package/github-markdown-css/v/5.8.1)
and `dist/mermaid.min.js` from [Mermaid 13.0.0](https://www.npmjs.com/package/mermaid/v/13.0.0),
along with their licenses and third-party notices.

## License

See [LICENSE](LICENSE)
