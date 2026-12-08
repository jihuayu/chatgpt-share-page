package extractor

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ExtractClaudeConversation(payload string) (map[string]any, error) {
	var data struct {
		Name     string `json:"snapshot_name"`
		Fallback string `json:"name"`
		Messages []struct {
			ID      string `json:"uuid"`
			Sender  string `json:"sender"`
			Text    string `json:"text"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Attachments []struct {
				Name string `json:"file_name"`
				MIME string `json:"mime_type"`
				URL  string `json:"url"`
			} `json:"attachments"`
		} `json:"chat_messages"`
	}
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		return nil, &ParseError{Message: "Claude returned invalid share data"}
	}
	var nodes []any
	for i, entry := range data.Messages {
		role := ""
		switch entry.Sender {
		case "human":
			role = "user"
		case "assistant":
			role = "assistant"
		default:
			continue
		}
		var parts []string
		for _, part := range entry.Content {
			if part.Type == "text" && strings.TrimSpace(part.Text) != "" {
				parts = append(parts, part.Text)
			}
		}
		if len(parts) == 0 && strings.TrimSpace(entry.Text) != "" {
			parts = append(parts, entry.Text)
		}
		var attachments []any
		for _, file := range entry.Attachments {
			if file.Name != "" {
				attachments = append(attachments, map[string]any{"name": file.Name, "mime_type": file.MIME, "url": file.URL})
			}
		}
		if len(parts) == 0 && len(attachments) == 0 {
			continue
		}
		id := entry.ID
		if id == "" {
			id = fmt.Sprintf("claude-%d", i)
		}
		node := textNode(id, role, strings.Join(parts, "\n\n"))
		node["message"].(map[string]any)["metadata"] = map[string]any{"attachments": attachments}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		return nil, &ParseError{Message: "Claude did not return readable messages"}
	}
	title := data.Name
	if title == "" {
		title = data.Fallback
	}
	if title == "" {
		title = "Claude Shared Chat"
	}
	return map[string]any{"title": title, "linear_conversation": nodes}, nil
}
