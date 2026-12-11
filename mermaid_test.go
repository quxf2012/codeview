package main

import (
	"strings"
	"testing"
)

func TestMermaidBlock(t *testing.T) {
	src := "# t\n\n```mermaid\nflowchart LR\n  A --> B<x>\n```\n\n```go\nfunc f() {}\n```\n"
	html, _, err := renderMarkdown([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	want := `<div class="mermaid-block" data-sl="3" data-el="6"><pre class="mermaid-src"><code>flowchart LR
  A --&gt; B&lt;x&gt;
</code></pre></div>`
	if !strings.Contains(html, want) {
		t.Errorf("mermaid block not rendered as expected:\n%s", html)
	}
	if !strings.Contains(html, `class="md-code"`) {
		t.Errorf("other code blocks must still be highlighted:\n%s", html)
	}
}
