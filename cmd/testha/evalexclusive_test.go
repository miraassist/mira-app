package main

import (
	"reflect"
	"testing"
)

// ML-17 The eval runner switches kochen off for kochen-mealie
// (docs/spec/mealie-cooking.md, step 7).
func TestML17_TheEvalRunnerSwitchesKochenOffForKochenMealie(t *testing.T) {
	partners := map[string][]string{"kochen": {"kochen-mealie"}, "kochen-mealie": {"kochen"}}
	// Given a run with a scenario of kochen and one that names kochen-mealie
	scenarios := []Scenario{{Name: "mealie-start", Skills: []string{"kochen-mealie"}}, {Name: "kochen-start"},
		{Name: "hermes", Skills: []string{"hermes"}}}
	// When the runner starts the services
	groups := byExclusive(scenarios, partners)
	// Then the scenario of kochen-mealie runs in a service of its own, after the others
	if len(groups) != 2 || groups[0].on != nil || len(groups[0].scenarios) != 2 ||
		!reflect.DeepEqual(groups[1].on, []string{"kochen-mealie"}) || groups[1].scenarios[0].Name != "mealie-start" {
		t.Fatalf("groups %+v", groups)
	}
	// with kochen off and kochen-mealie on, their settings kept
	cfg := map[string]any{"skills": map[string]any{"kochen-mealie": map[string]any{"enabled": false, "url": "${MEALIE_URL}"}}}
	withSwitched(cfg, groups[1].on, partners)
	want := map[string]any{"kochen": map[string]any{"enabled": false}, "kochen-mealie": map[string]any{"url": "${MEALIE_URL}"}}
	if !reflect.DeepEqual(cfg["skills"], want) {
		t.Errorf("skills %v", cfg["skills"])
	}
	// And the scenario of kochen runs in one with kochen on: its config is left as it is.
	plain := map[string]any{"skills": map[string]any{"kochen-mealie": map[string]any{"enabled": false}}}
	withSwitched(plain, groups[0].on, partners)
	if !reflect.DeepEqual(plain["skills"], map[string]any{"kochen-mealie": map[string]any{"enabled": false}}) {
		t.Errorf("plain %v", plain["skills"])
	}
	// The results come back in the scenarios' order.
	got := inOrder([]ScenarioResult{{Name: "kochen-start"}, {Name: "hermes"}, {Name: "mealie-start"}}, scenarios)
	if got[0].Name != "mealie-start" || got[2].Name != "hermes" {
		t.Errorf("order %+v", got)
	}
}
