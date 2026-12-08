package extractor

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func ExtractDeepSeekConversation(payload string) (map[string]any, error) {
	var data struct {
		Data struct {
			Biz struct {
				Title    string `json:"title"`
				Messages []struct {
					Role       string  `json:"role"`
					Content    string  `json:"content"`
					InsertedAt float64 `json:"inserted_at"`
					Fragments  []struct {
						Type    string `json:"type"`
						Content string `json:"content"`
					} `json:"fragments"`
					Files []struct {
						Name string `json:"file_name"`
						Size any    `json:"file_size"`
					} `json:"files"`
				} `json:"messages"`
			} `json:"biz_data"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(payload), &data) != nil {
		return nil, &ParseError{Message: "DeepSeek returned invalid share data"}
	}
	var nodes []any
	for i, entry := range data.Data.Biz.Messages {
		role := strings.ToLower(entry.Role)
		if role != "user" && role != "assistant" {
			continue
		}
		content := entry.Content
		if content == "" {
			var parts []string
			for _, fragment := range entry.Fragments {
				if (role == "user" && fragment.Type == "REQUEST") || (role == "assistant" && fragment.Type == "RESPONSE") {
					parts = append(parts, fragment.Content)
				}
			}
			content = strings.Join(parts, "\n\n")
		}
		if strings.TrimSpace(content) == "" && len(entry.Files) == 0 {
			continue
		}
		node := textNode(fmt.Sprintf("deepseek-%d", i), role, content)
		msg := node["message"].(map[string]any)
		if entry.InsertedAt > 0 {
			msg["create_time"] = entry.InsertedAt
		}
		var attachments []any
		for _, file := range entry.Files {
			if file.Name != "" {
				attachments = append(attachments, map[string]any{"name": file.Name, "size": file.Size})
			}
		}
		msg["metadata"] = map[string]any{"attachments": attachments}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		return nil, &ParseError{Message: "DeepSeek did not return readable messages"}
	}
	return map[string]any{"title": data.Data.Biz.Title, "linear_conversation": nodes}, nil
}

type doubaoMessage struct {
	Index        json.Number   `json:"index_in_conv"`
	UserType     int           `json:"user_type"`
	Content      string        `json:"content"`
	ContentBlock []doubaoBlock `json:"content_block"`
}
type doubaoBlock struct {
	Content map[string]json.RawMessage `json:"content"`
}

func ExtractDoubaoConversation(payload string) (map[string]any, error) {
	var data struct {
		Data struct {
			ShareInfo struct {
				Name string `json:"share_name"`
			} `json:"share_info"`
			Snapshot struct {
				Messages []doubaoMessage `json:"message_list"`
			} `json:"message_snapshot"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(payload), &data) != nil {
		return nil, &ParseError{Message: "Doubao returned invalid share data"}
	}
	messages := data.Data.Snapshot.Messages
	sort.SliceStable(messages, func(i, j int) bool {
		left, _ := messages[i].Index.Int64()
		right, _ := messages[j].Index.Int64()
		return left < right
	})
	var nodes []any
	for i, entry := range messages {
		role := ""
		switch entry.UserType {
		case 1:
			role = "user"
		case 2:
			role = "assistant"
		default:
			continue
		}
		blocks := entry.ContentBlock
		if len(blocks) == 0 {
			_ = json.Unmarshal([]byte(entry.Content), &blocks)
		}
		var text []string
		var attachments []any
		if len(blocks) == 0 {
			var legacy struct {
				Text string `json:"text"`
			}
			if json.Unmarshal([]byte(entry.Content), &legacy) == nil && strings.TrimSpace(legacy.Text) != "" {
				text = append(text, legacy.Text)
			}
		}
		for _, block := range blocks {
			var tb struct {
				Text string `json:"text"`
			}
			if json.Unmarshal(block.Content["text_block"], &tb) == nil && strings.TrimSpace(tb.Text) != "" {
				text = append(text, tb.Text)
			}
			for _, key := range []string{"image_block", "gen_image_block", "file_block", "attachment_block", "local_file_block", "rich_media_block", "dora_image_block", "artifact_code_file_block", "image_analysis_block"} {
				var file struct {
					Name        string `json:"file_name"`
					Filename    string `json:"filename"`
					Title       string `json:"name"`
					MIME        string `json:"mime_type"`
					Size        any    `json:"file_size"`
					URL         string `json:"url"`
					OriginURL   string `json:"origin_url"`
					ImageURL    string `json:"image_url"`
					DownloadURL string `json:"download_url"`
				}
				if json.Unmarshal(block.Content[key], &file) == nil {
					name := file.Name
					if name == "" {
						name = file.Filename
					}
					if name == "" {
						name = file.Title
					}
					if name == "" {
						name = key
					}
					link := file.OriginURL
					if link == "" {
						link = file.URL
					}
					if link == "" {
						link = file.ImageURL
					}
					if link == "" {
						link = file.DownloadURL
					}
					if file.MIME == "" && strings.Contains(key, "image") {
						file.MIME = "image/unknown"
					}
					attachments = append(attachments, map[string]any{"name": name, "mime_type": file.MIME, "size": file.Size, "url": link})
				}
			}
		}
		if len(text) == 0 && len(attachments) == 0 {
			continue
		}
		node := textNode(fmt.Sprintf("doubao-%d", i), role, strings.Join(text, "\n\n"))
		node["message"].(map[string]any)["metadata"] = map[string]any{"attachments": attachments}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		return nil, &ParseError{Message: "Doubao did not return readable messages"}
	}
	return map[string]any{"title": data.Data.ShareInfo.Name, "linear_conversation": nodes}, nil
}
