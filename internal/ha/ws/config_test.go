package ws

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// UN-02 at the client: a delete of an automation or a script Home Assistant
// does not have answers 400 "Resource not found" (its config view); it is
// ErrNoAutomation or ErrNoScript. Any other 400 stays a ConfigError.
func TestDeleteConfigNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method %s", r.Method)
		}
		w.WriteHeader(http.StatusBadRequest)
		switch r.URL.Path {
		case "/api/config/automation/config/gone", "/api/config/script/config/gone":
			_, _ = w.Write([]byte(`{"message":"Resource not found"}`))
		default:
			_, _ = w.Write([]byte(`{"message":"Message malformed"}`))
		}
	}))
	defer srv.Close()
	c, err := New(Options{URL: srv.URL, Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.DeleteAutomationConfig(ctx, "gone"); !errors.Is(err, ErrNoAutomation) {
		t.Errorf("automation gone: %v", err)
	}
	if err := c.DeleteScriptConfig(ctx, "gone"); !errors.Is(err, ErrNoScript) {
		t.Errorf("script gone: %v", err)
	}
	var refusal *ConfigError
	if err := c.DeleteAutomationConfig(ctx, "bad"); !errors.As(err, &refusal) || errors.Is(err, ErrNoAutomation) || refusal.Retryable() {
		t.Errorf("another 400: %v", err)
	}
}
