package skills_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
)

// Skills that may not be on together (docs/spec/mealie-cooking.md,
// decision 15).

func excludesDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"kochen": "---\nname: kochen\ndescription: Kochen.\n---\nKochen.\n",
		"kochen-mealie": "---\nname: kochen-mealie\ndescription: Kochen mit Mealie.\nmetadata:\n  mira:\n" +
			"    excludes: [kochen]\n---\nKochen mit Mealie.\n",
	} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "SKILL.md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// ML-01 Both skills on in mira.yaml
func TestML01_BothSkillsOnInMiraYAML(t *testing.T) {
	dir := excludesDir(t)
	// Given mira.yaml switches on kochen and kochen-mealie, and kochen-mealie names kochen under excludes
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"kochen": {}, "kochen-mealie": {}})
	// Then kochen is loaded and kochen-mealie is not
	if len(loaded) != 1 || loaded[0].Name != "kochen" {
		t.Fatalf("loaded %+v", loaded)
	}
	// And the skills page shows a problem naming both
	if len(problems) != 1 || problems[0].Skill != "kochen-mealie" || !strings.Contains(problems[0].Text(i18n.DE), "weil kochen an ist") {
		t.Fatalf("problems %+v", problems)
	}
	// Alone, kochen-mealie loads with its excludes.
	loaded, problems = skills.Load([]string{dir}, map[string]map[string]any{"kochen-mealie": {}})
	if len(problems) != 0 || len(loaded) != 1 || !slices.Equal(loaded[0].Excludes, []string{"kochen"}) {
		t.Fatalf("alone: %+v %+v", loaded, problems)
	}
	// excludes naming the skill itself, or no skill's name, does not load.
	bad := filepath.Join(dir, "kochen-mealie", "SKILL.md")
	if err := os.WriteFile(bad, []byte("---\nname: kochen-mealie\ndescription: K.\nmetadata:\n  mira:\n    excludes: [Kochen!]\n---\nK.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, problems := skills.Load([]string{dir}, map[string]map[string]any{"kochen-mealie": {}}); len(problems) != 1 ||
		!strings.Contains(problems[0].Text(i18n.DE), "Kochen!") {
		t.Errorf("bad name: %+v", problems)
	}
}

// ML-03 excludes holds both ways: each side names the other as its partner.
func TestML03_ExcludesHoldsBothWays(t *testing.T) {
	p := skills.Partners(skills.Roots([]string{excludesDir(t)}))
	if !slices.Equal(p["kochen"], []string{"kochen-mealie"}) || !slices.Equal(p["kochen-mealie"], []string{"kochen"}) {
		t.Errorf("partners %v", p)
	}
}
