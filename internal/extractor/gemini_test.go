package extractor_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/jihuayu/chatgpt-share-page/internal/conversation"
	"github.com/jihuayu/chatgpt-share-page/internal/extractor"
)

func TestGeminiBatchNormalizesPublicTextTurns(t *testing.T) {
	payload := `[[null,[
		[["conv","turn-1"],null,[["Question"]],[[["reply-1",["**Answer**"]]]]],
		[["conv","turn-2"],null,[["Follow-up"]],null]
	],[null,"Shared Gemini"]]]`
	frame, err := json.Marshal([][]any{{"wrb.fr", "ujx1Bf", payload}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := extractor.ExtractGeminiConversation(")]}'\n\n42\n" + string(frame))
	if err != nil {
		t.Fatal(err)
	}
	got, err := conversation.Normalize(raw, "https://gemini.google.com/share/sample", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Shared Gemini" || len(got.Messages) != 3 {
		t.Fatalf("title = %q, messages = %d", got.Title, len(got.Messages))
	}
	for i, text := range []string{"Question", "**Answer**", "Follow-up"} {
		if msg := got.Messages[i]; len(msg.Blocks) != 1 || msg.Blocks[0].Content != text {
			t.Errorf("turn %d lost its Markdown text", i)
		}
	}
}
