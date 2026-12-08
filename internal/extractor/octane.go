package extractor

import (
	"encoding/json"
	"strings"

	"golang.org/x/net/html"
)

type octanePage struct {
	Kind         string `json:"kind"`
	Conversation struct {
		Title            string `json:"title"`
		UserMessageCount *int   `json:"userMessageCount"`
		Messages         []struct {
			ID      string `json:"id"`
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	} `json:"conversation"`
}

// extractOctane reads the public conversation from the embedded JSON. Keep the
// ordered turns as a linear conversation so the existing normalizer and
// renderer can handle them like the equivalent legacy payload.
func extractOctane(page string) (map[string]any, error) {
	tokens := html.NewTokenizer(strings.NewReader(page))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return nil, nil
		case html.StartTagToken:
			name, hasAttrs := tokens.TagName()
			if string(name) != "script" {
				continue
			}
			var id, mediaType string
			for hasAttrs {
				key, value, more := tokens.TagAttr()
				switch string(key) {
				case "id":
					id = string(value)
				case "type":
					mediaType = string(value)
				}
				hasAttrs = more
			}
			if id == "__WEB_MOBILE_DATA__" && strings.EqualFold(strings.TrimSpace(mediaType), "application/json") {
				if tokens.Next() != html.TextToken {
					return nil, &ParseError{Message: "ChatGPT returned an empty Octane payload"}
				}
				// A script is raw text. HTML-unescaping this JSON would alter
				// literal entities in messages, or turn them into invalid JSON.
				return decodeOctane(tokens.Text())
			}
		}
	}
}

func decodeOctane(raw []byte) (map[string]any, error) {
	var payload octanePage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, &ParseError{Message: "ChatGPT returned invalid Octane conversation JSON"}
	}
	if payload.Kind != "conversation" {
		return nil, nil
	}

	conversation := payload.Conversation
	nodes := make([]any, 0, len(conversation.Messages))
	userMessages := 0
	for _, turn := range conversation.Messages {
		if turn.Role == "user" {
			userMessages++
		}
		if (turn.Role != "user" && turn.Role != "assistant") || strings.TrimSpace(turn.Content) == "" {
			continue
		}
		nodes = append(nodes, textNode(turn.ID, turn.Role, turn.Content))
	}
	if conversation.UserMessageCount != nil && *conversation.UserMessageCount != userMessages {
		return nil, &ParseError{Message: "ChatGPT returned an incomplete shared conversation"}
	}
	if len(nodes) == 0 {
		return nil, &ParseError{Message: "ChatGPT did not include any Octane conversation text"}
	}
	return map[string]any{
		"title":               conversation.Title,
		"linear_conversation": nodes,
	}, nil
}
