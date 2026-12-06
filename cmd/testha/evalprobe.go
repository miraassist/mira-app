package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/llm"
)

// The provider check (docs/spec/evals.md, Run, decided 2026-12-06): before
// a run, and again when the eval service could not answer a step, every
// model of the setup gets one small question through Mira's own model
// client (its retries for retryable errors included). A model that does not
// answer ends the run: what is left is not run, and the report says why.

// probeTimeout bounds one model's answer; real time: the provider's.
const probeTimeout = 60 * time.Second

// probeModels asks every model of the setup one small question; the first
// that does not answer is the error, with the provider's answer.
func probeModels(ctx context.Context, setup map[string]any, vars env) error {
	models, _ := setup["models"].(map[string]any)
	for _, name := range keys(models) {
		m, _ := models[name].(map[string]any)
		endpoint, _ := m["endpoint"].(string)
		model, _ := m["model"].(string)
		token := os.Expand(fmt.Sprint(m["token"]), func(k string) string { return vars[k] })
		if m["token"] == nil {
			token = ""
		}
		effort, _ := m["reasoning_effort"].(string)
		c := llm.New(llm.Options{BaseURL: endpoint, APIKey: token, Model: model, Timeout: probeTimeout, MaxRetries: 2})
		cctx, cancel := context.WithTimeout(ctx, 3*probeTimeout) // real time: the provider's, with its retries
		_, err := c.Chat(cctx, llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "Antworte nur mit OK."}},
			MaxTokens: 64, ReasoningEffort: effort})
		cancel()
		if err != nil {
			return fmt.Errorf("the model %s (%s at %s) does not answer: %w", name, model, endpoint, err)
		}
	}
	return nil
}

// httpError is an answer of a server with a status of 300 or more.
type httpError struct {
	Method, URL string
	Status      int
	Body        string
}

func (e *httpError) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d %s", e.Method, e.URL, e.Status, e.Body)
}

// serviceFailed says whether a step's error is the eval service's 5xx.
func serviceFailed(err error) bool {
	var he *httpError
	return errors.As(err, &he) && he.Status >= 500
}

// stopReason is why a run stopped early; "" while it goes on.
type stopReason struct{ reason string }

func (s *stopReason) set(reason string) {
	if s.reason == "" {
		s.reason = strings.TrimSpace(reason)
	}
}

func (s *stopReason) stopped() bool { return s.reason != "" }
