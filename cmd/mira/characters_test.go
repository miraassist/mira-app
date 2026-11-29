package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
)

// docs/spec/characters.md, step 1: the page's tab "Characters" saves
// sections that go into mira.yaml and hold at once.

// CR-03 The page edits the characters in mira.yaml, and it holds at once
func TestCR03_ThePageEditsTheCharactersInMiraYamlAndItHoldsAtOnce(t *testing.T) {
	a, u, path := sectionsApp(t)
	ctx := context.Background()
	before := read(t, path)
	save := func(list string) {
		t.Helper()
		if err := u.SetSections(ctx, map[string]json.RawMessage{"characters": json.RawMessage(list)}); err != nil {
			t.Fatal(err)
		}
	}
	save(`[{"id":"billy","name":"Billy","persona":"Du bist ein Fisch."},{"id":"robo","name":"Robo"}]`)
	file := read(t, path)
	if !strings.Contains(file, "characters:\n    - id: billy\n      name: Billy\n      persona: Du bist ein Fisch.\n    - id: robo\n      name: Robo\n") &&
		!strings.Contains(file, "characters:\n  - id: billy\n    name: Billy\n    persona: Du bist ein Fisch.\n  - id: robo\n    name: Robo\n") {
		t.Errorf("file:\n%s", file)
	}
	if !strings.HasPrefix(file, strings.TrimSuffix(before, "\n")) {
		t.Errorf("the rest of the file changed:\n%s", file)
	}
	if live := a.liveConfig().Characters; len(live) != 2 || live[0].Persona != "Du bist ein Fisch." {
		t.Errorf("live %+v", live)
	}
	// Renamed and one removed
	save(`[{"id":"billy","name":"Billy Bass","persona":"Du bist ein Fisch."}]`)
	if cfg, err := config.Load(path); err != nil || len(cfg.Characters) != 1 || cfg.Characters[0].Name != "Billy Bass" {
		t.Errorf("file reads %+v %v", cfg.Characters, err)
	}
	if live := a.liveConfig().Characters; len(live) != 1 || live[0].Name != "Billy Bass" {
		t.Errorf("live %+v", live)
	}
	// A wrong one is not written and the running one stays
	if err := u.SetSections(ctx, map[string]json.RawMessage{"characters": json.RawMessage(`[{"id":"mira","name":"X"}]`)}); err == nil ||
		!strings.Contains(err.Error(), "is Mira herself") {
		t.Errorf("refused: %v", err)
	}
	if live := a.liveConfig().Characters; len(live) != 1 || live[0].ID != "billy" {
		t.Errorf("live after a refusal %+v", live)
	}
	// All removed: no entry left
	save(`[]`)
	if file := read(t, path); strings.Contains(file, "characters") {
		t.Errorf("file still has characters:\n%s", file)
	}
}

// CR-20 Mira is a character of her own: her persona and her voice agent's model
func TestCR20_MirasPersonaAndModelGoIntoTheFileAndHoldAtOnce(t *testing.T) {
	a, u, path := sectionsApp(t)
	ctx := context.Background()
	if err := u.SetSections(ctx, map[string]json.RawMessage{
		"persona":     json.RawMessage(`"Du bist Mira."`),
		"voice_model": json.RawMessage(`"main"`)}); err != nil {
		t.Fatal(err)
	}
	file := read(t, path)
	if !strings.Contains(file, "conversation.voice:\n    model: main\n") || !strings.Contains(file, "persona: Du bist Mira.") ||
		!strings.Contains(file, "  helfer:\n") {
		t.Errorf("file:\n%s", file)
	}
	if live := a.liveConfig(); live.Prompt.Persona != "Du bist Mira." || live.Agents.Defined[config.VoiceAgent].Kind == 0 {
		t.Errorf("live %q %v", live.Prompt.Persona, live.Agents.Defined[config.VoiceAgent])
	}
	if err := u.SetSections(ctx, map[string]json.RawMessage{"voice_model": json.RawMessage(`"gone"`)}); err == nil ||
		!strings.Contains(err.Error(), `"gone" is not one of the models`) {
		t.Errorf("unknown model: %v", err)
	}
	// No model: the line goes, conversation.voice with it, the other agents stay
	if err := u.SetSections(ctx, map[string]json.RawMessage{"voice_model": json.RawMessage(`""`)}); err != nil {
		t.Fatal(err)
	}
	file = read(t, path)
	if strings.Contains(file, "conversation.voice") || !strings.Contains(file, "agents:\n") || !strings.Contains(file, "  helfer:\n") {
		t.Errorf("file:\n%s", file)
	}
	if _, ok := a.liveConfig().Agents.Defined[config.VoiceAgent]; ok {
		t.Error("the running config still has an entry for conversation.voice")
	}
}
