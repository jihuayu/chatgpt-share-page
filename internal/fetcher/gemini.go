package fetcher

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/jihuayu/chatgpt-share-page/internal/security"
)

const (
	geminiShareHost = "gemini.google.com"
	geminiShareRPC  = "ujx1Bf"
)

// ResolveGeminiShareURL converts a public short link to its canonical share
// URL. Accept only the expected official destination, without following it.
func (c *Client) ResolveGeminiShareURL(ctx context.Context, rawURL string) (string, error) {
	if err := security.ValidateShareURL(rawURL); err != nil {
		return "", err
	}
	if security.ShareProvider(rawURL) != "gemini" {
		return "", &security.InvalidURLError{URL: rawURL, Reason: "expected a Gemini public share"}
	}
	u, _ := url.Parse(rawURL)
	if strings.EqualFold(u.Hostname(), geminiShareHost) {
		return "https://" + geminiShareHost + "/share/" + security.ExtractShareID(rawURL), nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", geminiFetchError(rawURL, 0, err)
	}
	req.Header.Set("User-Agent", shareDocumentUserAgent)
	res, err := c.geminiClient().Do(req)
	if err != nil {
		return "", geminiFetchError(rawURL, 0, err)
	}
	defer res.Body.Close()
	if res.StatusCode < 300 || res.StatusCode >= 400 {
		return "", geminiFetchError(rawURL, res.StatusCode, nil)
	}
	location, err := res.Location()
	if err != nil {
		return "", geminiFetchError(rawURL, 0, err)
	}
	if !strings.EqualFold(location.Hostname(), geminiShareHost) || security.ValidateShareURL(location.String()) != nil {
		return "", geminiFetchError(rawURL, 0, errors.New("Gemini short link did not resolve to a public share"))
	}
	return "https://" + geminiShareHost + "/share/" + security.ExtractShareID(location.String()), nil
}

// FetchGemini reads the public transcript through the same read-only RPC the
// official share page uses. The request is anonymous and uses a fixed endpoint.
func (c *Client) FetchGemini(ctx context.Context, canonicalURL string) (string, error) {
	u, err := url.Parse(canonicalURL)
	if err != nil || !strings.EqualFold(u.Hostname(), geminiShareHost) || security.ValidateShareURL(canonicalURL) != nil {
		return "", &security.InvalidURLError{URL: canonicalURL, Reason: "expected a canonical Gemini public share"}
	}
	id := security.ExtractShareID(canonicalURL)
	inner, err := json.Marshal([]any{nil, id, []int{4}})
	if err != nil {
		return "", geminiFetchError(canonicalURL, 0, err)
	}
	frame, err := json.Marshal([][][]any{{{geminiShareRPC, string(inner), nil, "generic"}}})
	if err != nil {
		return "", geminiFetchError(canonicalURL, 0, err)
	}
	query := url.Values{"rpcids": {geminiShareRPC}, "source-path": {"/share/" + id}, "rt": {"c"}}
	form := url.Values{"f.req": {string(frame)}}
	endpoint := "https://" + geminiShareHost + "/_/BardChatUi/data/batchexecute?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", geminiFetchError(canonicalURL, 0, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("User-Agent", shareDocumentUserAgent)
	res, err := c.geminiClient().Do(req)
	if err != nil {
		return "", geminiFetchError(canonicalURL, 0, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", geminiFetchError(canonicalURL, res.StatusCode, nil)
	}
	limit := c.MaxHTMLSize
	if limit <= 0 {
		limit = defaultMaxHTML
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return "", geminiFetchError(canonicalURL, 0, err)
	}
	if int64(len(body)) > limit {
		return "", geminiFetchError(canonicalURL, 0, errors.New("response body exceeds size limit"))
	}
	return string(body), nil
}

func (c *Client) geminiClient() *http.Client {
	client := *c.httpClient()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

func geminiFetchError(rawURL string, status int, err error) error {
	return &FetchError{URL: rawURL, Provider: "Gemini", StatusCode: status, Err: err}
}
