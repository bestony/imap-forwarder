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
	html := `
		<html><head>
		<style type="text/css">
		#outlook a { padding:0; }
		body { margin:0;padding:0; }
		</style>
		</head><body>
		<p>Hello from the real message body.</p>
		</body></html>
	`
	md, err := htmlToMarkdown(html)
	if err != nil {
		t.Fatalf("htmlToMarkdown: %v", err)
	}
	if !strings.Contains(md, "Hello from the real message body") {
		t.Errorf("missing body text:\n%s", md)
	}
	if strings.Contains(md, "#outlook") || strings.Contains(md, "padding:0") {
		t.Errorf("CSS leaked into markdown:\n%s", md)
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
