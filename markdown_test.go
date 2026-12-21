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
