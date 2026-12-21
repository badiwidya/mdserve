# mdserve

Preview Markdown locally in your browser with live reload.

![mdserve in dark mode showing how live reload works with a Mermaid diagram, a table and a tip](docs/preview.png)

## Installation

Requires Go 1.26 or later.

```sh
go install github.com/badiwidya/mdserve@latest
```

## Usage

```sh
mdserve
mdserve -open notes.md
mdserve docs/
```

With no path, mdserve previews `README.md` in the current directory.
Open the printed URL or use `-open` to launch your browser.

Run `mdserve -h` or `mdserve -help` for all options.

> [!NOTE]
> Local processes can read all Markdown files (up to 20 MiB each) and supported
> images in the document's directory and its subdirectories. Remote images are
> disabled by default.

## Features

- GitHub Flavored Markdown, alerts, footnotes and selected HTML tags
- Relative links between documents and local images
- Offline syntax highlighting and Mermaid diagrams
- Light and dark themes

## License

[MIT](LICENSE). See [third-party licenses and notices](assets/) for
github-markdown-css 5.8.1, Highlight.js 11.13.0 and Mermaid 13.0.0.
