package extractor_test

import (
	"github.com/jihuayu/chatgpt-share-page/internal/conversation"
	"github.com/jihuayu/chatgpt-share-page/internal/extractor"
	"strings"
	"testing"
	"time"
)

func TestOctaneRetainsSourcesAndFiles(t *testing.T) {
	page := `<script type="application/json" id="__WEB_MOBILE_DATA__">{"kind":"conversation","conversation":{"title":"Sources","userMessageCount":1,"messages":[{"id":"u","role":"user","content":"Question"},{"id":"a","role":"assistant","content":"Answer","source":{"references":[{"type":"grouped_webpages","data":{"items":[{"title":"Example source","url":"https://example.com/article"}]}},{"type":"file","name":"report.pdf"}]}}]}}</script>`
	raw, err := extractor.ExtractConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := conversation.Normalize(raw, "https://chatgpt.com/share/test", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Messages) != 2 {
		t.Fatalf("messages=%d", len(snapshot.Messages))
	}
	foundCitation, foundFile := false, false
	for _, b := range snapshot.Messages[1].Blocks {
		if b.Type == "citation" && b.URL == "https://example.com/article" && b.Title == "Example source" {
			foundCitation = true
		}
		if b.Type == "attachment" && b.Title == "report.pdf" {
			foundFile = true
		}
	}
	if !foundCitation || !foundFile {
		t.Fatalf("citation=%t attachment=%t blocks=%+v", foundCitation, foundFile, snapshot.Messages[1].Blocks)
	}
}

func TestOctaneRetainsFileOnlyMessage(t *testing.T) {
	page := `<script type="application/json" id="__WEB_MOBILE_DATA__">{"kind":"conversation","conversation":{"userMessageCount":1,"messages":[{"id":"u","role":"user","content":"","source":{"references":[{"type":"file","name":"notes.pdf"}]}},{"id":"a","role":"assistant","content":"Answer"}]}}</script>`
	raw, err := extractor.ExtractConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://chatgpt.com/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Messages) != 2 || snap.Messages[0].Blocks[0].Title != "notes.pdf" {
		t.Fatalf("missing file-only message: %+v", snap.Messages)
	}
}

func TestOctanePreservesRenderedStaticHTML(t *testing.T) {
	page := `<script type="application/json" id="__WEB_MOBILE_DATA__">{"kind":"conversation","conversation":{"userMessageCount":1,"messages":[{"id":"u","role":"user","content":"Question"},{"id":"a","role":"assistant","content":"","renderedHtml":"<h2>Dashboard</h2><p>42</p>"}]}}</script>`
	raw, err := extractor.ExtractConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://chatgpt.com/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Messages) != 2 || snap.Messages[1].Blocks[0].Type != "html" || snap.Messages[1].Blocks[0].Content != "<h2>Dashboard</h2><p>42</p>" {
		t.Fatalf("static HTML missing: %+v", snap.Messages)
	}
}

func TestOctaneAppBlockAppearsInOriginalPosition(t *testing.T) {
	page := `<script id="__WEB_MOBILE_DATA__" type="application/json">{"kind":"conversation","conversation":{"userMessageCount":1,"messages":[{"id":"u","role":"user","content":"Question"},{"id":"a","role":"assistant","content":"Before\n\nLog in to view this content.\n\nAfter","source":{"references":[{"type":"client_defined_widget","data":{"category":"app_block","data":{"language":"html","title":"Preview","content":"<article><p>Static preview</p>"}}}]}}]}}</script>`
	raw, err := extractor.ExtractConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://chatgpt.com/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	blocks := snap.Messages[1].Blocks
	if len(blocks) != 3 || blocks[0].Type != "markdown" || blocks[1].Type != "html" || blocks[2].Type != "markdown" || !strings.Contains(blocks[1].Content, "Static preview") || strings.Contains(blocks[0].Content, "Log in") {
		t.Fatalf("unexpected blocks: %+v", blocks)
	}
}
