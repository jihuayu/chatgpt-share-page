package extractor_test

import (
	"encoding/json"
	"github.com/jihuayu/chatgpt-share-page/internal/conversation"
	"github.com/jihuayu/chatgpt-share-page/internal/extractor"
	"testing"
	"time"
)

func TestStructuredShareProviders(t *testing.T) {
	tests := []struct {
		name, payload, title string
		extract              func(string) (map[string]any, error)
	}{
		{"deepseek", `{"data":{"biz_data":{"title":"Example","messages":[{"role":"USER","content":"Question","thinking_content":"hidden"},{"role":"ASSISTANT","content":"Answer","files":[{"file_name":"notes.pdf"}]}]}}}`, "Example", extractor.ExtractDeepSeekConversation},
		{"doubao", `{"data":{"share_info":{"share_name":"Example"},"message_snapshot":{"message_list":[{"index_in_conv":"2","user_type":2,"content_block":[{"content":{"text_block":{"text":"Answer"}}}]},{"index_in_conv":"1","user_type":1,"content_block":[{"content":{"text_block":{"text":"Question"}}}]}]}}}`, "Example", extractor.ExtractDoubaoConversation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.extract(tt.payload)
			if err != nil {
				t.Fatal(err)
			}
			snap, err := conversation.Normalize(raw, "https://example.com/share/id", conversation.Options{}, time.Time{})
			if err != nil {
				t.Fatal(err)
			}
			if snap.Title != tt.title || len(snap.Messages) != 2 || snap.Messages[0].Role != "user" || snap.Messages[1].Role != "assistant" {
				t.Fatalf("title=%s messages=%+v", snap.Title, snap.Messages)
			}
			for i, text := range []string{"Question", "Answer"} {
				found := false
				for _, block := range snap.Messages[i].Blocks {
					if block.Type == "markdown" && block.Content == text {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing message %d", i)
				}
			}
		})
	}
}

func TestClaudeSnapshotTextAndHiddenAttachment(t *testing.T) {
	page := `{"snapshot_name":"Example","chat_messages":[{"uuid":"u1","sender":"human","text":"Question","attachments":[{"file_name":"brief.pdf"}]},{"uuid":"a1","sender":"assistant","content":[{"type":"text","text":"Answer"},{"type":"thinking","text":"hidden"}]}]}`
	raw, err := extractor.ExtractClaudeConversation(page)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://claude.ai/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if snap.Title != "Example" || len(snap.Messages) != 2 {
		t.Fatalf("title=%q messages=%d", snap.Title, len(snap.Messages))
	}
	for _, b := range snap.Messages[1].Blocks {
		if b.Content == "hidden" {
			t.Fatal("exposed thinking")
		}
	}
}

func TestDeepSeekFragmentsExcludeReasoningAndTips(t *testing.T) {
	payload := `{"data":{"biz_data":{"title":"Example","messages":[{"role":"USER","fragments":[{"type":"REQUEST","content":"Question"}]},{"role":"ASSISTANT","fragments":[{"type":"THINK","content":"secret thought"},{"type":"RESPONSE","content":"Answer"},{"type":"TIP","content":"ignore tip"}]}]}}}`
	raw, err := extractor.ExtractDeepSeekConversation(payload)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://chat.deepseek.com/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Messages) != 2 || snap.Messages[0].Blocks[0].Content != "Question" || snap.Messages[1].Blocks[0].Content != "Answer" {
		t.Fatalf("incorrect messages %+v", snap.Messages)
	}
}

func TestGeminiPublicImageAttachment(t *testing.T) {
	image := []any{nil, nil, "chart.png", "https://example.com/chart.png", nil, nil, nil, nil, nil, nil, nil, "image/png"}
	turn := []any{[]any{"conversation", "turn"}, nil, []any{[]any{"Look", nil, nil, nil, []any{image}}}, []any{[]any{[]any{"reply", []any{"Done"}}}}}
	payload, err := json.Marshal([]any{[]any{nil, []any{turn}, []any{nil, "Example"}}})
	if err != nil {
		t.Fatal(err)
	}
	frame, err := json.Marshal([][]any{{"wrb.fr", "ujx1Bf", string(payload)}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := extractor.ExtractGeminiConversation(string(frame))
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://gemini.google.com/share/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, block := range snap.Messages[0].Blocks {
		if block.Type == "image" && block.URL == "https://example.com/chart.png" {
			found = true
		}
	}
	if !found {
		t.Fatalf("image missing: %+v", snap.Messages[0].Blocks)
	}
}

func TestDoubaoLegacyJSONContent(t *testing.T) {
	payload := `{"data":{"share_info":{"share_name":"Example"},"message_snapshot":{"message_list":[{"index_in_conv":"1","user_type":1,"content":"{\"text\":\"Question\"}"},{"index_in_conv":"2","user_type":2,"content":"{\"text\":\"Answer\"}"}]}}}`
	raw, err := extractor.ExtractDoubaoConversation(payload)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := conversation.Normalize(raw, "https://doubao.com/thread/id", conversation.Options{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Messages) != 2 || snap.Messages[1].Blocks[0].Content != "Answer" {
		t.Fatalf("incorrect: %+v", snap.Messages)
	}
}
