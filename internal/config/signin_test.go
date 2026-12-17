package config

import (
	"strings"
	"testing"
)

// SG-11: token subscription only with the codex endpoint, and that endpoint
// only with it.
func TestSG11_TokenSubscriptionOnlyWithTheCodexEndpoint(t *testing.T) {
	const mainModel = "  main: { endpoint: http://x/v1, model: y, privacy: local }\n"
	_, err := parseModels(t, "models:\n"+mainModel+"  abo: { endpoint: https://api.openai.com/v1, model: gpt, token: subscription, privacy: cloud }\n")
	if err == nil || !strings.Contains(err.Error(), "models.abo: token subscription needs the endpoint https://chatgpt.com/backend-api/codex") {
		t.Errorf("other endpoint: %v", err)
	}
	_, err = parseModels(t, "models:\n"+mainModel+"  abo: { endpoint: https://chatgpt.com/backend-api/codex, model: gpt, token: sk-1, privacy: cloud }\n")
	if err == nil || !strings.Contains(err.Error(), "models.abo: the endpoint https://chatgpt.com/backend-api/codex takes only") {
		t.Errorf("other token: %v", err)
	}
	cfg, err := parseModels(t, "models:\n"+mainModel+"  abo: { endpoint: https://chatgpt.com/backend-api/codex/, model: gpt, token: subscription, privacy: cloud }\n")
	if err != nil || cfg.Models["abo"].APIKey != TokenSubscription {
		t.Errorf("valid: %v", err)
	}
}
