package decisionfake

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/jsonschema"
	"github.com/miraassist/mira-app/internal/llm"
)

// The fake answers Mira's own client as OpenRouter does (decision-models.md,
// The protocol), by its fixed rule.
func TestFakeAnswersByItsRule(t *testing.T) {
	f := New()
	srv := httptest.NewServer(f)
	defer srv.Close()
	ctx := context.Background()
	offers, err := llm.ListDecisionModels(ctx, nil, srv.URL+"/api/v1", "key")
	if err != nil || len(offers) != 1 || offers[0].ID != Model || offers[0].ContextTokens != 32768 {
		t.Fatalf("list %+v, %v", offers, err)
	}
	req := decide.Request{State: "Die Tür ist offen: ja", Questions: map[string]decide.Question{
		"open":  {Kind: decide.YesNo, Instructions: "Offen?"},
		"mood":  {Kind: decide.Choice, Instructions: "Stimmung?", Options: map[string]string{"b": "B", "a": "A"}},
		"level": {Kind: decide.Score, Instructions: "Wie sehr?", Levels: []string{"wenig", "mittel", "viel"}},
	}}
	body, _ := decide.SystemOneBody(Model, req)
	c := llm.New(llm.Options{BaseURL: srv.URL + "/api/v1", APIKey: "key", Model: Model})
	raw, err := c.SystemOne(ctx, body)
	if err != nil {
		t.Fatal(err)
	}
	res, err := decide.ReadSystemOne(raw, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Answers["open"].Yes != 0.9 || res.Answers["mood"].Choice != "a" || res.Answers["level"].Score != 2 || res.Answers["level"].Levels[2] != 1 {
		t.Fatalf("answers %+v", res.Answers)
	}
	if len(f.Received()) != 1 {
		t.Fatalf("received %d", len(f.Received()))
	}
	// A refused key is a 401, as OpenRouter's.
	_, err = llm.New(llm.Options{BaseURL: srv.URL + "/api/v1", APIKey: RefusedKey, Model: Model}).SystemOne(ctx, body)
	if llm.Cause(err) != llm.CauseKey {
		t.Fatalf("refused key: %v", err)
	}
}

// The generation model lists beside the decision model and answers a chat by
// its rule, with and without a structure (docs/spec/generation-tasks.md,
// step 3).
func TestFakeWritesByItsRule(t *testing.T) {
	f := New()
	srv := httptest.NewServer(f)
	defer srv.Close()
	ctx := context.Background()
	base := srv.URL + "/api/v1"
	all, err := llm.ListModels(ctx, nil, base, "key")
	if err != nil || len(all) != 2 || all[0] != Model || all[1] != Writer {
		t.Fatalf("list %v, %v", all, err)
	}
	if offers, _ := llm.ListDecisionModels(ctx, nil, base, "key"); len(offers) != 1 || offers[0].ID != Model {
		t.Fatalf("decisions %+v", offers)
	}
	if n, _ := llm.ContextSize(ctx, nil, base, "key", Writer); n != 32768 {
		t.Fatalf("context %d", n)
	}
	c := llm.New(llm.Options{BaseURL: base, APIKey: "key", Model: Writer})
	if err := c.Health(ctx); err != nil {
		t.Fatal(err)
	}
	msgs := []llm.Message{{Role: llm.RoleSystem, Content: "s"}, {Role: llm.RoleUser, Content: "Schreib etwas."}}
	resp, err := c.Chat(ctx, llm.ChatRequest{Model: Writer, Messages: msgs})
	if err != nil || len(resp.Choices) != 1 || resp.Choices[0].Message.Content != "Aufgabe: Schreib etwas." {
		t.Fatalf("text %+v, %v", resp, err)
	}
	schema := json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"},"n":{"type":"integer"},"ok":{"type":"boolean"},"tags":{"type":"array","items":{"type":"string"}}},"required":["title","n","ok","tags"]}`)
	resp, err = c.Chat(ctx, llm.ChatRequest{Model: Writer, Messages: msgs,
		ResponseFormat: map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "result", "schema": schema}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := jsonschema.Check(schema, json.RawMessage(resp.Choices[0].Message.Content), "answer"); err != nil {
		t.Fatalf("structured %q: %v", resp.Choices[0].Message.Content, err)
	}
}
