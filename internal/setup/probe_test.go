package setup_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/setup"
)

// MO-79 The setup's probe of a model asks with the room a thinking model
// needs (docs/spec/models.md, decision 16).
func TestMO79_TheSetupsProbeAsksWith8192Tokens(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"index":0,"finish_reason":"tool_calls","message":{"role":"assistant","content":"",
"tool_calls":[{"id":"1","type":"function","function":{"name":"turn_on","arguments":"{\"name\":\"kitchen light\"}"}}]}}]}`))
	}))
	defer srv.Close()
	if err := setup.Probe(context.Background(), setup.LLM{Kind: setup.KindCustom, BaseURL: srv.URL, Model: "m"}); err != nil {
		t.Fatal(err)
	}
	if body["max_tokens"] != 8192.0 {
		t.Errorf("max_tokens %v", body["max_tokens"])
	}
}
