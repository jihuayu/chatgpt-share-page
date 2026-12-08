package security

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	sharePathRE       = regexp.MustCompile(`^/(?:share|s)/([A-Za-z0-9_-]+)/?$`)
	geminiPathRE      = regexp.MustCompile(`^/share/([A-Za-z0-9]+)/?$`)
	geminiShortPathRE = regexp.MustCompile(`^/([A-Za-z0-9]+)/?$`)
	deepseekPathRE    = regexp.MustCompile(`^/share/([A-Za-z0-9_-]+)/?$`)
	doubaoPathRE      = regexp.MustCompile(`^/thread/([A-Za-z0-9_-]+)/?$`)
	claudePathRE      = regexp.MustCompile(`(?i)^/share/([a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})/?$`)
	geminiGcoPathRE   = regexp.MustCompile(`^/gemini/share/([A-Za-z0-9]+)/?$`)
)

// InvalidURLError indicates that a URL is not a supported public share URL.
type InvalidURLError struct {
	URL    string
	Reason string
}

func (e *InvalidURLError) Error() string {
	if e.Reason == "" {
		return "invalid public share URL"
	}
	return "invalid public share URL: " + e.Reason
}

func providerAndPath(host string) (string, *regexp.Regexp) {
	switch strings.ToLower(host) {
	case "chatgpt.com", "www.chatgpt.com", "chat.openai.com", "www.chat.openai.com":
		return "chatgpt", sharePathRE
	case "gemini.google.com":
		return "gemini", geminiPathRE
	case "share.gemini.google":
		return "gemini", geminiShortPathRE
	case "g.co":
		return "gemini", geminiGcoPathRE
	case "chat.deepseek.com":
		return "deepseek", deepseekPathRE
	case "doubao.com", "www.doubao.com":
		return "doubao", doubaoPathRE
	case "claude.ai":
		return "claude", claudePathRE
	default:
		return "", nil
	}
}

// ValidateShareURL permits HTTPS public share paths on the supported hosts.
func ValidateShareURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Hostname() == "" {
		return &InvalidURLError{URL: rawURL, Reason: "use an absolute HTTPS share URL"}
	}
	if strings.ToLower(parsed.Scheme) != "https" {
		return &InvalidURLError{URL: rawURL, Reason: "only HTTPS share URLs are supported"}
	}
	if parsed.User != nil {
		return &InvalidURLError{URL: rawURL, Reason: "credentials in URL are not allowed"}
	}
	if parsed.Port() != "" {
		return &InvalidURLError{URL: rawURL, Reason: "custom ports are not allowed"}
	}
	_, path := providerAndPath(parsed.Hostname())
	if path == nil {
		return &InvalidURLError{URL: rawURL, Reason: "host must be a supported public sharing host"}
	}
	if !path.MatchString(parsed.Path) {
		return &InvalidURLError{URL: rawURL, Reason: "path must point to a public conversation share"}
	}
	return nil
}

// ShareProvider returns the provider for a validated share URL.
func ShareProvider(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	provider, _ := providerAndPath(parsed.Hostname())
	return provider
}

// ExtractShareID returns the share identifier from a supported URL.
func ExtractShareID(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	_, path := providerAndPath(parsed.Hostname())
	if path != nil {
		if match := path.FindStringSubmatch(parsed.Path); len(match) == 2 {
			return match[1]
		}
	}
	return ""
}
