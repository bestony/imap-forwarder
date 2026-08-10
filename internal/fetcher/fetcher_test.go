package fetcher

import (
	"strings"
	"testing"
)

func TestHTMLToMarkdownBasic(t *testing.T) {
	html := `
		<h2>Order Confirmation</h2>
		<p>Thank you for your purchase! Your order <strong>#12345</strong> has shipped.</p>
		<p>Track your package <a href="https://example.com">here</a>.</p>
	`
	md, err := htmlToMarkdown(html)
	if err != nil {
		t.Fatalf("htmlToMarkdown: %v", err)
	}
	if !strings.Contains(md, "Order Confirmation") {
		t.Errorf("missing heading text:\n%s", md)
	}
	if !strings.Contains(md, "#12345") {
		t.Errorf("missing order id:\n%s", md)
	}
	if !strings.Contains(md, "https://example.com") {
		t.Errorf("missing link url:\n%s", md)
	}
	// Should not retain raw HTML tags for common elements.
	for _, tag := range []string{"<h2>", "<p>", "<strong>", "<a "} {
		if strings.Contains(md, tag) {
			t.Errorf("markdown still contains HTML tag %q:\n%s", tag, md)
		}
	}
	t.Logf("markdown output:\n%s", md)
}

func TestHTMLToMarkdownStripsStyleCSS(t *testing.T) {
	input := `
		<html><head>
		<style type="text/css">
		#outlook a { padding:0; }
		body { margin:0;padding:0; }
		</style>
		<link rel="stylesheet" href="https://example.com/a.css"/>
		</head><body>
		<p style="color:red;font-size:14px">Hello from the real message body.</p>
		</body></html>
	`
	md, err := htmlToMarkdown(input)
	if err != nil {
		t.Fatalf("htmlToMarkdown: %v", err)
	}
	if !strings.Contains(md, "Hello from the real message body") {
		t.Errorf("missing body text:\n%s", md)
	}
	for _, leak := range []string{"#outlook", "padding:0", "color:red", "font-size", "stylesheet", "example.com/a.css"} {
		if strings.Contains(md, leak) {
			t.Errorf("CSS/style leaked %q into markdown:\n%s", leak, md)
		}
	}
}

func TestHTMLToMarkdownUnwrapsUnknownTags(t *testing.T) {
	input := `
		<mj-section>
			<custom-widget data-id="1">Hello <em>world</em></custom-widget>
			<x-unknown> and friends</x-unknown>
		</mj-section>
	`
	md, err := htmlToMarkdown(input)
	if err != nil {
		t.Fatalf("htmlToMarkdown: %v", err)
	}
	if !strings.Contains(md, "Hello") || !strings.Contains(md, "world") || !strings.Contains(md, "friends") {
		t.Errorf("missing unwrapped text:\n%s", md)
	}
	// Unknown tags themselves must not remain; known markdown tags (em→italic) may remain as markdown.
	for _, tag := range []string{"<mj-section", "<custom-widget", "<x-unknown", "</mj-section", "</custom-widget", "</x-unknown"} {
		if strings.Contains(md, tag) {
			t.Errorf("unknown tag leaked %q:\n%s", tag, md)
		}
	}
	// em should become markdown emphasis, not raw HTML.
	if strings.Contains(md, "<em>") {
		t.Errorf("raw <em> should not remain:\n%s", md)
	}
}

func TestStripHTMLDropsStyleContent(t *testing.T) {
	got := stripHTML(`
		<style>#outlook a { padding:0; }</style>
		<script>alert(1)</script>
		<p>visible <b>text</b></p>
	`)
	if !strings.Contains(got, "visible") || !strings.Contains(got, "text") {
		t.Errorf("missing visible text: %q", got)
	}
	for _, leak := range []string{"#outlook", "padding:0", "alert", "<", ">"} {
		if strings.Contains(got, leak) {
			t.Errorf("unexpected %q in stripHTML output: %q", leak, got)
		}
	}
}

func TestChooseBodyPrefersHTMLMarkdown(t *testing.T) {
	plain := "plain only view"
	html := `<h1>Title</h1><p>HTML version with <a href="https://ex.com">link</a>.</p>`
	got := chooseBody(plain, html, 42, "test")
	if !strings.Contains(got, "Title") {
		t.Errorf("expected markdown from HTML, got:\n%s", got)
	}
	if got == plain {
		t.Error("should prefer HTML→Markdown over plain when HTML is present")
	}
	if strings.Contains(got, "<h1>") {
		t.Errorf("raw HTML should not remain:\n%s", got)
	}
}

func TestChooseBodyPlainOnly(t *testing.T) {
	got := chooseBody("just plain text", "", 1, "test")
	if got != "just plain text" {
		t.Errorf("got %q", got)
	}
}

func TestChooseBodyNeither(t *testing.T) {
	got := chooseBody("  ", "\n", 1, "test")
	if got != "(no text body)" {
		t.Errorf("got %q", got)
	}
}

func TestChooseBodyHTMLFallbackStrip(t *testing.T) {
	// Valid HTML that converts successfully is preferred; this checks strip path
	// is still reachable when conversion yields empty-looking results is hard
	// without mocking. At least ensure stripHTML helper still works for junk tags.
	got := stripHTML(`<p>fallback <b>text</b></p>`)
	if !strings.Contains(got, "fallback") || !strings.Contains(got, "text") {
		t.Errorf("stripHTML unexpected: %q", got)
	}
	if strings.Contains(got, "<") {
		t.Errorf("stripHTML left tags: %q", got)
	}
}
