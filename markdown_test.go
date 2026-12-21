package main

import (
	"strings"
	"testing"
)

func renderMarkdown(t *testing.T, source string) string {
	t.Helper()
	var html strings.Builder
	if err := initMarkdownEngine().Convert([]byte(source), &html); err != nil {
		t.Fatal(err)
	}
	return html.String()
}

func TestMarkdownExtensions(t *testing.T) {
	html := renderMarkdown(t, `- [x] ~~done~~

| key | value |
| --- | --- |
| one | two |

Term
: Definition

Text[^1]

[^1]: Footnote
`)
	for _, want := range []string{"checkbox", "<del>done</del>", "<table>", "<dt>Term</dt>", "<dd>Definition</dd>", "footnote-ref", "Footnote"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q in %s", want, html)
		}
	}
}

func TestMarkdownAlerts(t *testing.T) {
	for _, name := range []string{"Note", "Tip", "Important", "Warning", "Caution"} {
		html := renderMarkdown(t, "> [!"+strings.ToUpper(name)+"]\n> **Careful**\n>\n> More.\n\n> [!OTHER]\n> OK")
		for _, want := range []string{"markdown-alert-" + strings.ToLower(name), `class="markdown-alert-title">` + name, "<strong>Careful</strong>", "More.", "<blockquote>", "[!OTHER]"} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q in %s", want, html)
			}
		}
	}
}

func TestMarkdownSafety(t *testing.T) {
	html := renderMarkdown(t, `<script>alert(1)</script>

Hello <img onerror="alert()">

[bad](java&#115;cript:alert) [file](file:///etc) ![img](data:image/svg+xml,bad)
<custom:bad> [ok](https://example.org) [relative](foo.md#bar) [mail](mailto:a@b.com)
`)
	for _, bad := range []string{"<script", "onerror", `href="javascript:`, `href="file:`, `src="data:`, `href="custom:`} {
		if strings.Contains(html, bad) {
			t.Errorf("found %q in %s", bad, html)
		}
	}
	for _, good := range []string{"https://example.org", "foo.md#bar", "mailto:a@b.com"} {
		if !strings.Contains(html, `href="`+good+`"`) {
			t.Errorf("missing %q in %s", good, html)
		}
	}
}

func TestMermaidSourceEscaped(t *testing.T) {
	html := renderMarkdown(t, "~~~mermaid\n</code></pre><script>alert(1)</script>&amp;\n~~~")
	if !strings.Contains(html, `<code class="language-mermaid">&lt;/code&gt;&lt;/pre&gt;&lt;script&gt;alert(1)&lt;/script&gt;&amp;amp;`) {
		t.Errorf("unexpected diagram HTML %s", html)
	}
}

func TestSelectiveHTML(t *testing.T) {
	body := renderMarkdown(t, `Press <kbd onclick="bad()">K</kbd><br>H<sub>2</sub>O

<details open style="display:none"><summary>More</summary>
<mark>A &amp; B</mark> <a href="docs/a.md" target="_blank">Next</a>
<img src="https://example.org/a.png" alt="a&quot;b" width="30" height="10px" srcset="bad">
</details>

<iframe src="bad"></iframe><svg onload="bad()"></svg>
<a href="java&#115;cript:bad">Bad</a><img src="data:text/html,bad">
`)
	for _, want := range []string{"<kbd>K</kbd><br>H<sub>2</sub>O", `<details open=""><summary>More</summary>`, `<mark>A &amp; B</mark> <a href="docs/a.md">Next</a>`, `<img src="https://example.org/a.png" alt="a&#34;b" width="30">`, "</details>"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q in %s", want, body)
		}
	}
	for _, bad := range []string{"<iframe", "<svg", "onload", "onclick", "style=", "srcset", "javascript:", "data:"} {
		if strings.Contains(body, bad) {
			t.Errorf("found %q in %s", bad, body)
		}
	}
}
