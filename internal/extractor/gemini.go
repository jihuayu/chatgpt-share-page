package extractor

import (
	"encoding/json"
	"strings"
)

const geminiShareRPC = "ujx1Bf"

// ExtractGeminiConversation reads the text turns in the Gemini public-share
// RPC response. The line with the matching RPC result contains a second JSON
// document; framing lines and other RPC results carry no transcript.
func ExtractGeminiConversation(response string) (map[string]any, error) {
	for _, line := range strings.Split(response, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[[") {
			continue
		}
		var frame [][]json.RawMessage
		if json.Unmarshal([]byte(line), &frame) != nil {
			continue
		}
		for _, entry := range frame {
			if len(entry) < 3 || string(entry[0]) != `"wrb.fr"` || string(entry[1]) != `"`+geminiShareRPC+`"` {
				continue
			}
			var inner string
			var transcript []any
			if json.Unmarshal(entry[2], &inner) == nil && json.Unmarshal([]byte(inner), &transcript) == nil {
				return decodeGeminiTranscript(transcript)
			}
		}
	}
	return nil, &ParseError{Message: "Gemini did not return a shared conversation"}
}

func decodeGeminiTranscript(response []any) (map[string]any, error) {
	turns, _ := geminiField(response, 0, 1).([]any)
	title, _ := geminiField(response, 0, 2, 1).(string)
	if strings.TrimSpace(title) == "" {
		title = "Gemini Shared Chat"
	}
	nodes := make([]any, 0, len(turns)*2)
	for _, turn := range turns {
		id, _ := geminiField(turn, 0, 1).(string)
		user, _ := geminiField(turn, 2, 0, 0).(string)
		reply, _ := geminiField(turn, 3, 0, 0, 1, 0).(string)
		var userFiles, assistantFiles []any
		geminiAttachments(geminiField(turn, 2, 0, 4), &userFiles, 0)
		geminiAttachments(geminiField(turn, 3), &assistantFiles, 0)
		if strings.TrimSpace(user) != "" || len(userFiles) > 0 {
			node := textNode(id+"-user", "user", user)
			node["message"].(map[string]any)["metadata"] = map[string]any{"attachments": userFiles}
			nodes = append(nodes, node)
		}
		if strings.TrimSpace(reply) != "" || len(assistantFiles) > 0 {
			node := textNode(id+"-assistant", "assistant", reply)
			node["message"].(map[string]any)["metadata"] = map[string]any{"attachments": assistantFiles}
			nodes = append(nodes, node)
		}
	}
	if len(nodes) == 0 {
		return nil, &ParseError{Message: "Gemini did not include any shared conversation text"}
	}
	return map[string]any{"title": title, "linear_conversation": nodes}, nil
}

func geminiAttachments(value any, result *[]any, depth int) {
	if depth > 8 {
		return
	}
	values, ok := value.([]any)
	if !ok {
		return
	}
	if len(values) >= 12 {
		name, nameOK := values[2].(string)
		url, urlOK := values[3].(string)
		mime, mimeOK := values[11].(string)
		if urlOK && mimeOK && strings.HasPrefix(url, "https://") && strings.Contains(mime, "/") {
			if !nameOK {
				name = "attachment"
			}
			*result = append(*result, map[string]any{"name": name, "url": url, "mime_type": mime})
			return
		}
	}
	for _, child := range values {
		geminiAttachments(child, result, depth+1)
	}
}

// geminiField follows a tuple path, allowing missing fields in partial turns.
func geminiField(value any, indexes ...int) any {
	for _, index := range indexes {
		fields, ok := value.([]any)
		if !ok || index >= len(fields) {
			return nil
		}
		value = fields[index]
	}
	return value
}
