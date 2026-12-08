package fetcher

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestStructuredFetchUsesFixedEndpointAndRejectsRedirects(t *testing.T) {
	tests := []struct{ source, method, host, path string }{
		{"https://chat.deepseek.com/share/example", "GET", "chat.deepseek.com", "/api/v0/share/content"},
		{"https://www.doubao.com/thread/example", "POST", "www.doubao.com", "/im/message/share/get"},
		{"https://claude.ai/share/9581bb8e-5cdf-40c8-b173-3d311fb6ee37", "GET", "claude.ai", "/api/chat_snapshots/9581bb8e-5cdf-40c8-b173-3d311fb6ee37"},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			calls := 0
			c := NewClient()
			c.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls != 1 {
					t.Fatal("unexpected redirect followed")
				}
				if req.Method != tt.method || req.URL.Hostname() != tt.host || req.URL.Path != tt.path {
					t.Fatalf("unexpected target %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"http://127.0.0.1/private"}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
			})}
			if _, err := c.FetchStructuredShare(context.Background(), tt.source); err == nil {
				t.Fatal("redirect was accepted")
			}
		})
	}
}
