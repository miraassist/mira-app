package skills_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/tools"
)

// mira.keep_recipe (docs/spec/mealie-cooking.md, decision 12).

type keptRecipe struct{ session, skill, title, picture string }

// keeper is a reader that keeps what mira.keep_recipe hands it.
type keeper struct{ kept []keptRecipe }

func (k *keeper) ReadTool(context.Context, string, json.RawMessage, startools.Turn) (string, bool, error) {
	return "", true, errors.New("no tools")
}

func (k *keeper) KeepRecipe(_ context.Context, inv tools.Invocation, skill, title, picture string) {
	k.kept = append(k.kept, keptRecipe{inv.SessionKey, skill, title, picture})
}

const keepStar = `
def lesen(titel):
    """Liest ein Rezept.

    Args:
      titel (str): Der Titel.
    """
    mira.keep_recipe(titel, "http://mealie.lan/api/media/recipes/1/images/min-original.webp")
    return "gelesen"
`

func keepTool(t *testing.T, target string) (tools.InternalTool, *keeper) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "rezepte"), 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: rezepte\ndescription: Rezepte.\nmetadata:\n  mira:\n" + target + "---\nRezepte.\n"
	for name, text := range map[string]string{"SKILL.md": md, "tools.star": keepStar} {
		if err := os.WriteFile(filepath.Join(dir, "rezepte", name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"rezepte": {}})
	if len(problems) != 0 || len(loaded) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	k := &keeper{}
	for _, x := range skills.StarlarkTools(loaded, nil, k, nil) {
		if x.Name == "rezepte__lesen" {
			return x, k
		}
	}
	t.Fatal("no rezepte__lesen")
	return tools.InternalTool{}, nil
}

// ML-04 mira.keep_recipe keeps title and picture on the open thread of the tool's skill
func TestML04_KeepRecipeKeepsTitleAndPictureOnTheOpenThreadOfTheToolsSkill(t *testing.T) {
	// Given a skill with a target and a plan, and a turn in it
	tl, k := keepTool(t, "    target:\n      plan: true\n")
	// When the skill's Starlark tool calls mira.keep_recipe with a title and a picture
	out, err := tl.Run(context.Background(), tools.Invocation{SessionKey: "voice:a", Args: json.RawMessage(`{"titel":"Pfannkuchen"}`)})
	// Then the keeper gets them for the call and the tool's skill (threads.SetRecipe keeps them on the plan, TK-12)
	if err != nil || out != "gelesen" {
		t.Fatalf("run: %s %v", out, err)
	}
	want := keptRecipe{"voice:a", "rezepte", "Pfannkuchen", "http://mealie.lan/api/media/recipes/1/images/min-original.webp"}
	if len(k.kept) != 1 || k.kept[0] != want {
		t.Errorf("kept %+v", k.kept)
	}
}

// ML-05 mira.keep_recipe without an open thread: the keeper writes the line
// (TK-13); a skill whose target has no plan cannot keep a recipe at all.
func TestML05_KeepRecipeWithoutAnOpenThread(t *testing.T) {
	tl, k := keepTool(t, "")
	_, err := tl.Run(context.Background(), tools.Invocation{Args: json.RawMessage(`{"titel":"Pfannkuchen"}`)})
	if err == nil || !strings.Contains(err.Error(), "only a skill whose target has a plan") || len(k.kept) != 0 {
		t.Errorf("without a plan: %v %+v", err, k.kept)
	}
}
