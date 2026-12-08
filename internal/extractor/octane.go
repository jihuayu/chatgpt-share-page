package extractor

import (
	"encoding/json"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

type octanePage struct {
	Kind         string `json:"kind"`
	Conversation struct {
		Title            string `json:"title"`
		UserMessageCount *int   `json:"userMessageCount"`
		Messages         []struct {
			ID           string `json:"id"`
			Role         string `json:"role"`
			Content      string `json:"content"`
			RenderedHTML string `json:"renderedHtml"`
			Source       struct {
				References []map[string]any `json:"references"`
			} `json:"source"`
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
		if turn.Role != "user" && turn.Role != "assistant" {
			continue
		}
		node := textNode(turn.ID, turn.Role, turn.Content)
		message := node["message"].(map[string]any)
		var citations []any
		var attachments []any
		var appBlocks []string
		for _, reference := range turn.Source.References {
			if reference["isHidden"] == true || reference["type"] == "hidden" {
				continue
			}
			if reference["type"] == "file" {
				if name, ok := reference["name"].(string); ok && name != "" {
					attachments = append(attachments, map[string]any{"name": name})
				}
			}
			if reference["type"] == "client_defined_widget" {
				data, _ := reference["data"].(map[string]any)
				app, _ := data["data"].(map[string]any)
				if data["category"] == "app_block" && app["language"] == "html" {
					if content, ok := app["content"].(string); ok && strings.TrimSpace(content) != "" {
						appBlocks = append(appBlocks, content)
					}
				}
			}
			collectOctaneSources(reference["data"], &citations, 0)
		}
		if strings.TrimSpace(turn.Content) == "" && strings.TrimSpace(turn.RenderedHTML) == "" && len(attachments) == 0 && len(appBlocks) == 0 {
			continue
		}
		if len(appBlocks) > 0 {
			const placeholder = "Log in to view this content."
			var parts []any
			if strings.Count(turn.Content, placeholder) == len(appBlocks) {
				segments := strings.Split(turn.Content, placeholder)
				for i, block := range appBlocks {
					parts = append(parts, segments[i], map[string]any{"content_type": "static_html", "text": block})
				}
				parts = append(parts, segments[len(segments)-1])
			} else {
				parts = append(parts, turn.Content)
				for _, block := range appBlocks {
					parts = append(parts, map[string]any{"content_type": "static_html", "text": block})
				}
			}
			message["content"].(map[string]any)["parts"] = parts
		}
		renderedHTML := ""
		if strings.TrimSpace(turn.Content) == "" {
			renderedHTML = turn.RenderedHTML
		}
		message["metadata"] = map[string]any{"content_references": citations, "attachments": attachments, "rendered_html": renderedHTML}
		nodes = append(nodes, node)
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

// Public source metadata can be nested in groups or widget data.
func collectOctaneSources(value any, sources *[]any, depth int) {
	if depth > 12 {
		return
	}
	switch item := value.(type) {
	case map[string]any:
		if u, ok := item["url"].(string); ok && strings.HasPrefix(u, "https://") {
			sourcesTitle, _ := item["title"].(string)
			*sources = append(*sources, map[string]any{"url": u, "title": sourcesTitle})
		}
		keys := make([]string, 0, len(item))
		for key := range item {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			collectOctaneSources(item[key], sources, depth+1)
		}
	case []any:
		for _, nested := range item {
			collectOctaneSources(nested, sources, depth+1)
		}
	}
}
