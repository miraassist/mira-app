package config

import (
	"strings"
	"testing"
)

// The scenarios of docs/spec/decision-models.feature that the config
// decides (DM-01 to DM-05) and the fallback rule of The kind in mira.yaml.

const dmMain = "  main: { endpoint: http://x/v1, model: y, privacy: local, max_tokens: 1024, timeout: 45s }\n"

// DM-01 A model without a kind is a generation model
func TestDM01_AModelWithoutAKindIsAGenerationModel(t *testing.T) {
	// Given mira.yaml has a model without kind
	// When Mira loads it
	cfg, err := parseModels(t, "models:\n"+dmMain+"  smart: { endpoint: http://s/v1, model: z, privacy: cloud }\n")
	// Then the model is a generation model, as every model so far
	if err != nil {
		t.Fatal(err)
	}
	if m := cfg.Models["smart"]; m.IsDecision() || m.MaxTokens != 1024 {
		t.Errorf("smart %+v", m)
	}
}

// DM-02 A decision model loads with its fields
func TestDM02_ADecisionModelLoadsWithItsFields(t *testing.T) {
	// Given a model with kind decision, endpoint, model, token, privacy, parallel and fallback
	// When Mira loads it
	cfg, err := parseModels(t, "models:\n"+dmMain+
		"  jev: { kind: decision, endpoint: https://openrouter.ai/api/v1/, model: typesafe/jev-1.14, token: t, privacy: cloud, parallel: 2, fallback: main }\n")
	// Then the model is a decision model under its name
	if err != nil {
		t.Fatal(err)
	}
	m := cfg.Models["jev"]
	if !m.IsDecision() || m.BaseURL != "https://openrouter.ai/api/v1" || m.Parallel != 2 || m.Fallback != "main" {
		t.Errorf("jev %+v", m)
	}
	// And it takes none of main's generation settings, only its timeout
	if m.MaxTokens != 0 || m.MaxToolRounds != 0 || m.Timeout != cfg.Models["main"].Timeout {
		t.Errorf("jev took main's settings: %+v", m)
	}
	if got := cfg.DecisionModels(); len(got) != 1 || got[0] != "jev" {
		t.Errorf("decision models %v", got)
	}
}

// DM-03 A field a decision model does not take fails loading
func TestDM03_AFieldADecisionModelDoesNotTakeFailsLoading(t *testing.T) {
	// Given a decision model with temperature
	// When Mira loads it
	_, err := parseModels(t, "models:\n"+dmMain+"  jev: { kind: decision, endpoint: http://j/v1, model: m, privacy: cloud, temperature: 0.2 }\n")
	// Then loading fails, and the error names the model and the field temperature
	if err == nil || !strings.Contains(err.Error(), "models.jev.temperature: a decision model has no temperature") {
		t.Errorf("err = %v", err)
	}
}

// DM-04 An unknown kind fails loading
func TestDM04_AnUnknownKindFailsLoading(t *testing.T) {
	// Given a model with kind judge
	// When Mira loads it
	_, err := parseModels(t, "models:\n"+dmMain+"  jev: { kind: judge, endpoint: http://j/v1, model: m, privacy: cloud }\n")
	// Then loading fails, and the error names the model and the kinds generation and decision
	if err == nil || !strings.Contains(err.Error(), `models.jev.kind "judge"`) ||
		!strings.Contains(err.Error(), "kind: generation") || !strings.Contains(err.Error(), "kind: decision") {
		t.Errorf("err = %v", err)
	}
}

// DM-05 main is never a decision model
func TestDM05_MainIsNeverADecisionModel(t *testing.T) {
	// Given main with kind decision
	// When Mira loads it
	_, err := parseModels(t, "models:\n  main: { kind: decision, endpoint: http://x/v1, model: y, privacy: local }\n")
	// Then loading fails, and the error says main must be a generation model
	if err == nil || !strings.Contains(err.Error(), "models.main must be a generation model") {
		t.Errorf("err = %v", err)
	}
}

// A generation model falls back only to a generation model
// (decision-models.md, The kind in mira.yaml, Fallback).
func TestGenerationModelFallsBackOnlyToAGenerationModel(t *testing.T) {
	_, err := parseModels(t, "models:\n"+dmMain+
		"  smart: { endpoint: http://s/v1, model: z, privacy: cloud, fallback: jev }\n"+
		"  jev: { kind: decision, endpoint: http://j/v1, model: m, privacy: cloud }\n")
	if err == nil || !strings.Contains(err.Error(), "models.smart.fallback: jev is a decision model") {
		t.Errorf("err = %v", err)
	}
}

// An agent that writes texts never gets a decision model; a decision use
// gets what its entry names (decision-models.md, decisions 6 and 7).
func TestModelForNeverNamesADecisionModel(t *testing.T) {
	cfg, err := parseModels(t, "models:\n"+dmMain+
		"  jev: { kind: decision, endpoint: http://j/v1, model: m, privacy: cloud }\n"+
		"agents:\n  conversation.voice: { model: jev }\n  test.decide: { model: jev }\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.ModelFor("conversation.voice"); got != MainModel {
		t.Errorf("ModelFor = %q, want main", got)
	}
	if got := cfg.DecisionModelFor("test.decide"); got != "jev" {
		t.Errorf("DecisionModelFor = %q, want jev", got)
	}
	if got := cfg.DecisionModelFor("tasks.assess"); got != MainModel {
		t.Errorf("DecisionModelFor without entry = %q, want main", got)
	}
}

// A character speaks with a model that writes texts (decision 3).
func TestACharacterRefusesADecisionModel(t *testing.T) {
	_, err := parseModels(t, "models:\n"+dmMain+
		"  jev: { kind: decision, endpoint: http://j/v1, model: m, privacy: cloud }\n"+
		"characters:\n  - { id: kater, name: Kater, model: jev }\n")
	if err == nil || !strings.Contains(err.Error(), `characters[kater].model: "jev" is a decision model`) {
		t.Errorf("err = %v", err)
	}
}
