package skillha

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
)

// LG-45 A skill automation is made with its texts in Mira's language for
// Home Assistant: alias and the inputs that are text.
func TestLG45_ASkillAutomationIsMadeWithItsTextsInMirasLanguage(t *testing.T) {
	bp := blueprintV("1", inputsV1+"    message:\n      name: Message\n      default: \"quiet\"\n      selector: { text: {} }\n")
	root := skills.Root{Name: "mem", FS: fstest.MapFS{
		"zu-ruhig/SKILL.md": {Data: []byte("---\nname: zu-ruhig\ndescription: Ruhe.\nmetadata:\n  mira:\n    automations:\n" +
			"      - id: nachts\n        blueprint: zu_ruhig.yaml\n        alias: Zu ruhig in der Nacht\n        inputs:\n" +
			"          window_end: \"22:00\"\n          message: Es ist zu ruhig.\n---\nx\n")},
		"zu-ruhig/SKILL.en.md":              {Data: []byte("---\nautomations:\n  nachts:\n    alias: Too quiet at night\n    inputs:\n      message: It is too quiet.\n---\n")},
		"zu-ruhig/blueprints/zu_ruhig.yaml": {Data: []byte(bp)},
	}}
	list, problems := skills.LoadFrom([]skills.Root{root}, map[string]map[string]any{"zu-ruhig": nil})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	ha := newFakeHA()
	s := New(Options{HA: ha, Own: &fakeOwn{}, Lang: i18n.EN, Policy: noWait})
	s.Run(context.Background(), list)
	a := ha.automations[AutomationID("zu-ruhig", "nachts")]
	use, _ := a["use_blueprint"].(map[string]any)
	input, _ := use["input"].(map[string]any)
	if a["alias"] != "Too quiet at night" || input["message"] != "It is too quiet." || input["window_end"] != "22:00" {
		t.Errorf("made: %+v", a)
	}
}

// LG-35 A skill automation is made in the server language: its alias and
// description from the skill's translation.
func TestLG35_ASkillAutomationIsMadeInTheServerLanguage(t *testing.T) {
	root := skills.Root{Name: "mem", FS: fstest.MapFS{
		"zu-ruhig/SKILL.md": {Data: []byte("---\nname: zu-ruhig\ndescription: Ruhe.\nmetadata:\n  mira:\n    automations:\n" +
			"      - id: nachts\n        blueprint: zu_ruhig.yaml\n        alias: Zu ruhig\n        description: Meldet Ruhe.\n        inputs:\n" +
			"          window_end: \"22:00\"\n---\nx\n")},
		"zu-ruhig/SKILL.en.md":              {Data: []byte("---\nautomations:\n  nachts: { alias: Too quiet, description: Tells about quiet. }\n---\n")},
		"zu-ruhig/blueprints/zu_ruhig.yaml": {Data: []byte(blueprintV("1", inputsV1))},
	}}
	list, problems := skills.LoadFrom([]skills.Root{root}, map[string]map[string]any{"zu-ruhig": nil})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	for lang, want := range map[i18n.Lang][2]string{i18n.EN: {"Too quiet", "Tells about quiet."}, i18n.DE: {"Zu ruhig", "Meldet Ruhe."}} {
		ha := newFakeHA()
		New(Options{HA: ha, Own: &fakeOwn{}, Lang: lang, Policy: noWait}).Run(context.Background(), list)
		a := ha.automations[AutomationID("zu-ruhig", "nachts")]
		if a["alias"] != want[0] || a["description"] != want[1] {
			t.Errorf("%s: %v", lang, a)
		}
	}
}

// LG-36 What exists is not rewritten: an automation made in German keeps
// its alias when Mira's language for Home Assistant is English now.
func TestLG36_WhatExistsIsNotRewritten(t *testing.T) {
	ha := newFakeHA()
	ha.blueprints[bpPath] = blueprintV("1", inputsV1)
	id := AutomationID("zu-ruhig", "nachts")
	ha.automations[id] = map[string]any{"alias": "Zu ruhig in der Nacht", "use_blueprint": map[string]any{"path": bpPath, "input": map[string]any{"window_end": "07:00"}}}
	sk := skill(blueprintV("1", inputsV1), map[string]any{"window_end": "08:00"})
	New(Options{HA: ha, Own: &fakeOwn{}, Lang: i18n.EN, Policy: noWait}).Run(context.Background(), []skills.Skill{sk})
	if got := ha.automations[id]; got["alias"] != "Zu ruhig in der Nacht" {
		t.Errorf("alias rewritten: %v", got)
	}
}
