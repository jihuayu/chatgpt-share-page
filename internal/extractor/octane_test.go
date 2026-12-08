package extractor_test

import (
	"testing"
	"time"

	"github.com/jihuayu/chatgpt-share-page/internal/conversation"
	"github.com/jihuayu/chatgpt-share-page/internal/extractor"
)

func TestOctaneNormalizesVisibleMessagesInOrder(t *testing.T) {
	page := `<script id=__WEB_MOBILE_DATA__ type="application/json">{
		"kind":"conversation",
		"conversation":{"title":"Octane example","userMessageCount":1,"messages":[
			{"id":"u1","role":"user","content":"Show &quot; unchanged"},
			{"id":"a1","role":"assistant","content":"**Answer**\nSecond line","renderedHtml":"<p>Ignore this HTML</p>"},
			{"id":"t1","role":"tool","content":"not a public turn"}
		]}
	}</script>`
	raw, err := extractor.ExtractConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	got, err := conversation.Normalize(raw, "https://chatgpt.com/share/test", conversation.Options{AllNodes: true, IncludeHidden: true}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Octane example" || len(got.Messages) != 2 {
		t.Fatalf("title = %q, messages = %d", got.Title, len(got.Messages))
	}
	want := []struct{ id, role, text string }{
		{"u1", "user", "Show &quot; unchanged"},
		{"a1", "assistant", "**Answer**\nSecond line"},
	}
	for i, turn := range got.Messages {
		expected := want[i]
		if turn.ID != expected.id || turn.Role != expected.role || len(turn.Blocks) != 1 || turn.Blocks[0].Content != expected.text {
			t.Errorf("turn %d = %+v, want %+v", i, turn, expected)
		}
	}
}

func TestOctaneRejectsTruncatedMessageList(t *testing.T) {
	page := `<script id="__WEB_MOBILE_DATA__" type="application/json">
		{"kind":"conversation","conversation":{"userMessageCount":2,"messages":[{"id":"u1","role":"user","content":"only one turn"}]}}
	</script>`
	_, err := extractor.ExtractConversation(page)
	if err == nil || err.Error() != "ChatGPT returned an incomplete shared conversation" {
		t.Fatalf("expected incomplete conversation error, got %v", err)
	}
}
