package fetcher

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestResolveGeminiShareURLChecksRedirectWithoutFollowingIt(t *testing.T) {
	tests := []struct {
		name, destination, want string
	}{
		{"canonical", "https://gemini.google.com/share/abc123?skid=tracking", "https://gemini.google.com/share/abc123"},
		{"other host", "https://example.org/share/abc123", ""},
		{"private chat path", "https://gemini.google.com/app/abc123", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := NewClient()
			client.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				if calls != 1 {
					t.Fatal("short-link resolver followed the redirect")
				}
				return &http.Response{
					StatusCode: http.StatusMovedPermanently,
					Header:     http.Header{"Location": {tt.destination}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    req,
				}, nil
			})}
			got, err := client.ResolveGeminiShareURL(context.Background(), "https://share.gemini.google/short")
			if got != tt.want || (err != nil) != (tt.want == "") {
				t.Fatalf("canonical URL = %q, err = %v; want %q", got, err, tt.want)
			}
		})
	}
}
