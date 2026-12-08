package renderer

import (
	"github.com/jihuayu/chatgpt-share-page/internal/conversation"
	"strings"
	"testing"
)

func TestStaticHTMLDoesNotRunEmbeddedContent(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	snap := &conversation.ConversationSnapshot{Title: "Example", Messages: []conversation.ConversationMsg{{Role: "assistant", Blocks: []conversation.ContentBlock{{Type: "html", Content: `<h2>Dashboard</h2><p>Value <strong>42</strong></p><script>malicious()</script><img src=x onerror=evil()><a href="javascript:evil()">Click</a>`}}}}}
	for _, render := range []func(*conversation.ConversationSnapshot) ([]byte, error){r.RenderPage, r.RenderEmbed} {
		output, err := render(snap)
		if err != nil {
			t.Fatal(err)
		}
		page := string(output)
		if !strings.Contains(page, "Dashboard") || !strings.Contains(page, "<strong>42</strong>") {
			t.Fatal("static content missing")
		}
		for _, bad := range []string{"malicious()", "onerror=evil()", "javascript:evil()"} {
			if strings.Contains(page, bad) {
				t.Fatalf("unsafe content %q", bad)
			}
		}
	}
}

func TestStaticHTMLShowsEmbeddedSrcdocWithoutScripts(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	fragment := conversation.ContentBlock{Type: "html", Content: `<div>Outer<iframe srcdoc="&lt;h2&gt;Embedded&lt;/h2&gt;&lt;p&gt;Hello&lt;/p&gt;&lt;script&gt;evil()&lt;/script&gt;"></iframe></div>`}
	result, err := r.blockHTML(fragment)
	if err != nil {
		t.Fatal(err)
	}
	rendered := string(result)
	if !strings.Contains(rendered, "Embedded") || !strings.Contains(rendered, "Hello") {
		t.Fatalf("embedded content missing: %s", rendered)
	}
	if strings.Contains(rendered, "evil()") || strings.Contains(rendered, "iframe") {
		t.Fatalf("unsafe embedded content: %s", rendered)
	}
}
