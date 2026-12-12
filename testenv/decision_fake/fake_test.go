package decisionfake

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/decide"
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
