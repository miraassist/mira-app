package llm_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/llm"
)

// headerTap keeps the headers of every request and answers with a chat
// completion of one word.
type headerTap struct{ got []http.Header }

func (h *headerTap) RoundTrip(r *http.Request) (*http.Response, error) {
	h.got = append(h.got, r.Header.Clone())
	body := `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`
	if strings.HasSuffix(r.URL.Path, "/models") {
		body = `{"data":[{"id":"claude-sonnet-5-5"}]}`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// headersOf makes one chat call and one /models question with key and
// returns their headers.
func headersOf(t *testing.T, key string) (chat, models http.Header) {
	t.Helper()
	tap := &headerTap{}
	hc := &http.Client{Transport: tap}
	c := llm.New(llm.Options{BaseURL: "https://api.anthropic.com/v1", Model: "claude-sonnet-5-5", APIKey: key, HTTPClient: hc})
	if _, err := c.Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "Sag ok"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := llm.ListModels(context.Background(), hc, "https://api.anthropic.com/v1", key); err != nil {
		t.Fatal(err)
	}
	if len(tap.got) != 2 {
		t.Fatalf("requests: %d", len(tap.got))
	}
	return tap.got[0], tap.got[1]
}

// SG-01: a token of claude setup-token goes as Bearer with the beta header,
// never as x-api-key, to the chat and to /models.
func TestSG01_ASetupTokenGoesAsBearerWithTheBetaHeader(t *testing.T) {
	const key = "sk-ant-oat01-test"
	chat, models := headersOf(t, key)
	for name, h := range map[string]http.Header{"chat": chat, "models": models} {
		if h.Get("Authorization") != "Bearer "+key || h.Get("anthropic-beta") != "oauth-2025-04-20" || h.Get("x-api-key") != "" {
			t.Errorf("%s: %v", name, h)
		}
	}
}

// SG-02: an API key goes as before: Bearer to the chat, x-api-key besides to
// /models, no beta header.
func TestSG02_AnAPIKeyGoesToAnthropicAsBefore(t *testing.T) {
	const key = "sk-ant-api03-test"
	chat, models := headersOf(t, key)
	if chat.Get("Authorization") != "Bearer "+key || chat.Get("anthropic-beta") != "" || chat.Get("x-api-key") != "" {
		t.Errorf("chat: %v", chat)
	}
	if models.Get("x-api-key") != key || models.Get("anthropic-beta") != "" {
		t.Errorf("models: %v", models)
	}
}

// A setup token sent to another server gets no beta header.
func TestASetupTokenElsewhereGetsNoBetaHeader(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://openrouter.ai/api/v1/models", nil)
	llm.SetAuth(req, "sk-ant-oat01-test")
	if req.Header.Get("anthropic-beta") != "" {
		t.Errorf("%v", req.Header)
	}
}
