package fetcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/jihuayu/chatgpt-share-page/internal/security"
)

// FetchStructuredShare uses fixed provider endpoints and refuses redirects.
func (c *Client) FetchStructuredShare(ctx context.Context, rawURL string) (string, error) {
	if err := security.ValidateShareURL(rawURL); err != nil {
		return "", err
	}
	provider := security.ShareProvider(rawURL)
	id := security.ExtractShareID(rawURL)
	var method, endpoint string
	var body io.Reader
	switch provider {
	case "deepseek":
		method = http.MethodGet
		endpoint = "https://chat.deepseek.com/api/v0/share/content?" + url.Values{"share_id": {id}}.Encode()
	case "doubao":
		method = http.MethodPost
		endpoint = "https://www.doubao.com/im/message/share/get?aid=497858&device_platform=web&samantha_web=1"
		payload, err := json.Marshal(map[string]any{"share_id": id, "need_bot_info": true})
		if err != nil {
			return "", err
		}
		body = bytes.NewReader(payload)
	case "claude":
		method = http.MethodGet
		endpoint = "https://claude.ai/api/chat_snapshots/" + id
	default:
		return "", &security.InvalidURLError{URL: rawURL, Reason: "unsupported structured share provider"}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", shareDocumentUserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", rawURL)
	if provider == "deepseek" {
		req.Header.Set("X-Client-Platform", "web")
		req.Header.Set("X-Client-Version", "1.0.0-always")
		req.Header.Set("X-Client-Locale", "zh-CN")
	} else if provider == "doubao" {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://www.doubao.com")
	}
	client := *c.httpClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return "", &FetchError{URL: rawURL, Provider: provider, Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", &FetchError{URL: rawURL, Provider: provider, StatusCode: response.StatusCode}
	}
	limit := c.MaxHTMLSize
	if limit <= 0 {
		limit = defaultMaxHTML
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return "", &FetchError{URL: rawURL, Provider: provider, Err: err}
	}
	if int64(len(data)) > limit {
		return "", &FetchError{URL: rawURL, Provider: provider, Err: errors.New("response body exceeds size limit")}
	}
	return string(data), nil
}
