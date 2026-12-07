package skills_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
)

// loadTaking loads a skill antwort that takes the kind reply, with the given
// inbox section and target fields.
func loadTaking(t *testing.T, inbox, fields string) ([]skills.Skill, []skills.Problem) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "antwort")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: antwort\ndescription: Antwortet\nmetadata:\n  mira:\n    takes: reply\n" + inbox +
		"    target:\n      fields:\n" + fields + "      finish:\n        tool: antwort__send\n---\nAntworten.\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	return skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"antwort": {}})
}

const takingFields = "        - {name: to, description: Empfänger}\n" +
	"        - {name: question, description: nie selbst setzen, optional: true, reading_required: true}\n" +
	"        - {name: body, description: Text}\n"

// The inbox section's fields are read with their own descriptions.
func TestTheReadingsFieldsAreLoaded(t *testing.T) {
	loaded, ps := loadTaking(t, "    inbox:\n      extract: Eine Mail, die fragt.\n      fields:\n"+
		"        to: der Absender der Mail\n        question: was die Mail fragt\n", takingFields)
	if len(ps) > 0 || len(loaded) != 1 {
		t.Fatalf("%v", ps)
	}
	f := loaded[0].Inbox.Fields
	if len(f) != 2 || f["question"] != "was die Mail fragt" || f["to"] != "der Absender der Mail" {
		t.Errorf("fields %v", f)
	}
}

// IN-69 A taking skill without the reading's fields does not start
func TestIN69_ATakingSkillWithoutTheReadingsFieldsDoesNotStart(t *testing.T) {
	for name, inbox := range map[string]string{
		"no inbox section": "",
		"no fields":        "    inbox:\n      extract: Eine Mail, die fragt.\n",
	} {
		loaded, ps := loadTaking(t, inbox, takingFields)
		if len(loaded) != 0 || len(ps) != 1 || !strings.Contains(ps[0].Text(i18n.EN), "inbox") {
			t.Errorf("%s: loaded %d, problems %v", name, len(loaded), ps)
		}
	}
}

// IN-70 A reading field the target does not have is a problem of the skill
func TestIN70_AReadingFieldTheTargetDoesNotHaveIsAProblemOfTheSkill(t *testing.T) {
	for name, c := range map[string]struct{ fields, want string }{
		"unknown field":         {"        to: Absender\n        question: Frage\n        subject: Betreff\n", "subject"},
		"required field absent": {"        to: Absender\n", "question"},
	} {
		loaded, ps := loadTaking(t, "    inbox:\n      extract: Eine Mail, die fragt.\n      fields:\n"+c.fields, takingFields)
		if len(loaded) != 0 || len(ps) != 1 || !strings.Contains(ps[0].Text(i18n.EN), c.want) {
			t.Errorf("%s: loaded %d, problems %v", name, len(loaded), ps)
		}
	}
}
