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
