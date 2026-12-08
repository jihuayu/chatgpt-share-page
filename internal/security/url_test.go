package security

import "testing"

func TestValidateShareURL(t *testing.T) {
	valid := []string{
		"https://share.gemini.google/l0Qbcd",
		"https://gemini.google.com/share/example123",
		"https://g.co/gemini/share/example123",
		"https://chat.deepseek.com/share/example-123",
		"https://www.doubao.com/thread/example_123",
		"https://claude.ai/share/9581bb8e-5cdf-40c8-b173-3d311fb6ee37",
		"https://chatgpt.com/share/abc-123",
		"https://chatgpt.com/s/t_example",
		"https://www.chatgpt.com/share/abc",
		"https://chat.openai.com/share/abc",
		"https://www.chat.openai.com/share/abc-123_extra",
		"https://chatgpt.com/share/abc?foo=bar",
	}
	for _, u := range valid {
		if err := ValidateShareURL(u); err != nil {
			t.Errorf("expected %q valid, got %v", u, err)
		}
	}

	invalid := []string{
		"",
		"chatgpt.com/share/abc",        // missing scheme
		"http://chatgpt.com/share/abc", // non-https
		"https://gemini.google.com/app/abc",
		"https://share.gemini.google/foo/bar",
		"https://g.co/evil/example123",
		"https://chat.deepseek.com/api/v0/share/content",
		"https://www.doubao.com/thread/abc/extra",
		"https://claude.ai/share/not-a-uuid",
		"https://evil.com/share/abc",            // wrong host
		"https://chatgpt.com.evil.com/share/x",  // suffix host
		"https://chatgpt.com/c/abc",             // wrong path
		"https://chatgpt.com/share/",            // empty id
		"https://chatgpt.com/share/abc/extra",   // trailing path
		"https://chatgpt.com:4443/share/abc",    // custom port
		"https://user:pass@chatgpt.com/share/x", // credentials
	}
	for _, u := range invalid {
		if err := ValidateShareURL(u); err == nil {
			t.Errorf("expected %q invalid", u)
		}
	}
}

func TestExtractShareID(t *testing.T) {
	const exampleShareID = "12345678-90ab-4cde-8f01-234567890abc"
	if got := ExtractShareID("https://chatgpt.com/share/" + exampleShareID); got != exampleShareID {
		t.Errorf("unexpected share id %q", got)
	}
	if got := ExtractShareID("https://evil.com/"); got != "" {
		t.Errorf("expected empty share id, got %q", got)
	}
}

func TestTokenRoundTrip(t *testing.T) {
	token, err := NewAdminToken()
	if err != nil {
		t.Fatal(err)
	}
	hash := HashToken(token)
	if !TokenMatches(token, hash) {
		t.Error("token should match its hash")
	}
	if TokenMatches("csp_wrong", hash) {
		t.Error("wrong token must not match")
	}
	if TokenMatches(token, "") {
		t.Error("empty hash must not match")
	}
	other, _ := NewAdminToken()
	if other == token {
		t.Error("tokens must be random")
	}
}
