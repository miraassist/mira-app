package hooks

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// labelHouse is a house whose labels a test can rename: the night light
// carries "Kinderzimmer" (id kinderzimmer) and Mira's "Mira: nachfragen".
type labelHouse struct {
	mu     sync.Mutex
	labels []haws.Label
}

func (h *labelHouse) snap() structure.Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	return structure.Build(structure.Registry{
		Areas: []haws.Area{{AreaID: "kinderzimmer", Name: "Kinderzimmer"}, {AreaID: "kueche", Name: "Küche"}},
		Entities: []haws.Entity{
			{EntityID: "light.nachtlicht", AreaID: "kinderzimmer", Name: "Nachtlicht", Labels: []string{"mira_confirm", "kinderzimmer"}},
			{EntityID: "light.kueche", AreaID: "kueche", Name: "Küchenlicht"},
		},
		Labels:  h.labels,
		Exposed: map[string]bool{"light.nachtlicht": true, "light.kueche": true},
	})
}

func (h *labelHouse) rename(id, name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i := range h.labels {
		if h.labels[i].LabelID == id {
			h.labels[i].Name = name
		}
	}
}

// labelGuard is a guard with the household's hook files over the label house.
func labelGuard(t *testing.T, files map[string]string) (*tools.Guard, *labelHouse, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	h := &labelHouse{labels: []haws.Label{
		{LabelID: "kinderzimmer", Name: "Kinderzimmer"},
		{LabelID: "mira_confirm", Name: "Mira: nachfragen"},
		{LabelID: "kinder", Name: "Spielzeug"},
		{LabelID: "spielzeug", Name: "Kinder"},
	}}
	logs := &bytes.Buffer{}
	e := Load(dir, i18n.DE, slog.New(slog.NewTextHandler(logs, nil)))
	if p := e.Problems(); len(p) > 0 {
		t.Fatalf("problems: %+v", p)
	}
	return tools.NewGuard(i18n.DE, config.Default().Security, &memConfirmations{}, h.snap, e), h, logs
}

// asks is a household hook that denies when has_label(e, label) holds for
// a target, naming the label.
func asks(label string) string {
	return `DESCRIPTION = "x"
def pre_tool(call, verdict):
    for e in call.targets:
        if has_label(e, "` + label + `"):
            return deny("` + label + `")
`
}

func switchOn(g *tools.Guard, entity string) tools.Verdict {
	return g.Check(context.Background(), voice(), turnOn, args(`{"entity_id":"`+entity+`"}`))
}

// HK-87 A hook sees every label of an entity by its id
func TestHK87_AHookSeesEveryLabelOfAnEntityByItsID(t *testing.T) {
	g, _, logs := labelGuard(t, map[string]string{"seen.star": `DESCRIPTION = "x"
def pre_tool(call, verdict):
    for e in call.targets:
        log("labels", labels = ",".join(e.labels))
`})
	switchOn(g, "light.nachtlicht")
	if !strings.Contains(logs.String(), "labels=kinderzimmer,mira_confirm") {
		t.Fatalf("what the hook saw: %s", logs)
	}
}

// HK-88 has_label takes a label's id or its name
func TestHK88_HasLabelTakesALabelsIDOrItsName(t *testing.T) {
	for _, label := range []string{"kinderzimmer", "Kinderzimmer", "kinder zimmer", "KINDERZIMMER"} {
		g, _, _ := labelGuard(t, map[string]string{"kinder.star": asks(label)})
		if v := switchOn(g, "light.nachtlicht"); v.Outcome != tools.Deny {
			t.Errorf("%q on the night light: %+v", label, v)
		}
		if v := switchOn(g, "light.kueche"); v.Outcome != tools.Allow {
			t.Errorf("%q on the kitchen light: %+v", label, v)
		}
	}
	// The id comes first: "kinder" is the id of "Spielzeug", not the
	// label named "Kinder"; the night light carries neither.
	h := `DESCRIPTION = "x"
def pre_tool(call, verdict):
    log("ids", kinder = has_label(call.targets[0], "kinder"))
`
	g, _, logs := labelGuard(t, map[string]string{"ids.star": h})
	switchOn(g, "light.nachtlicht")
	if !strings.Contains(logs.String(), "kinder=False") {
		t.Errorf("by id first: %s", logs)
	}
	// A label that is no string fails the hook, which counts as deny.
	g, _, _ = labelGuard(t, map[string]string{"bad.star": `DESCRIPTION = "x"
def pre_tool(call, verdict):
    return deny("x") if has_label(call.targets[0], 7) else None
`})
	if v := switchOn(g, "light.kueche"); v.Outcome != tools.Deny || v.Reason != "household/bad.star" {
		t.Errorf("a label that is no string: %+v", v)
	}
}

// HK-89 After a rename a hook by id keeps working and one by name follows the new name
func TestHK89_AfterARenameAHookByIDKeepsWorkingAndOneByNameFollowsTheNewName(t *testing.T) {
	byID, house, _ := labelGuard(t, map[string]string{"id.star": asks("kinderzimmer")})
	byOld, oldHouse, _ := labelGuard(t, map[string]string{"old.star": asks("Kinderzimmer")})
	byNew, newHouse, _ := labelGuard(t, map[string]string{"new.star": asks("Kinderspaß")})
	for _, h := range []*labelHouse{house, oldHouse, newHouse} {
		h.rename("kinderzimmer", "Kinderspaß")
	}
	if v := switchOn(byID, "light.nachtlicht"); v.Outcome != tools.Deny {
		t.Errorf("by id after the rename: %+v", v)
	}
	if v := switchOn(byNew, "light.nachtlicht"); v.Outcome != tools.Deny {
		t.Errorf("by the new name: %+v", v)
	}
	// The night light carries Mira's label too: it asks, it is not denied.
	if v := switchOn(byOld, "light.nachtlicht"); v.Outcome == tools.Deny {
		t.Errorf("by the old name: %+v", v)
	}
}

// HK-90 A label the house does not have is false with one log line
func TestHK90_ALabelTheHouseDoesNotHaveIsFalseWithOneLogLine(t *testing.T) {
	g, _, logs := labelGuard(t, map[string]string{"tippfehler.star": asks("Kinderzimer")})
	for range 2 {
		if v := switchOn(g, "light.nachtlicht"); v.Outcome == tools.Deny {
			t.Fatalf("an unknown label: %+v", v)
		}
	}
	var lines []string
	for _, l := range strings.Split(logs.String(), "\n") {
		if strings.Contains(l, "neither as id nor as name") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "household/tippfehler.star") || !strings.Contains(lines[0], "label=Kinderzimer") {
		t.Errorf("log lines: %v", lines)
	}
}
