package hooks

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/hooks.feature, step 7: a tool's name.

func stranger() *tools.TurnState {
	return &tools.TurnState{SessionKey: "s", Channel: config.ChannelVoice, UserText: "x"}
}

// HK-96 The guide's example rule applies to Home Assistant's real tool names
func TestHK96_TheGuidesExampleRuleAppliesToTheRealToolNames(t *testing.T) {
	block := regexp.MustCompile("(?s)```python\n(DESCRIPTION = .*?)```")
	for _, file := range []string{"../../docs/guide/de.md", "../../docs/guide/en.md", "reference.md"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		rule := ""
		for _, m := range block.FindAllSubmatch(text, -1) {
			if strings.Contains(string(m[1]), "HassTurnOff") {
				rule = string(m[1])
			}
		}
		if rule == "" {
			t.Fatalf("%s has no example with HassTurnOff", file)
		}
		f := newFixture(t, map[string]string{"stimme.star": rule})
		ctx := context.Background()
		if v := f.g.Check(ctx, stranger(), haTool("intent__HassTurnOff"), args(`{"name":"Haustür"}`)); v.Outcome != tools.Deny ||
			v.Reason != "household/stimme.star" {
			t.Errorf("%s: unlocking: %+v", file, v)
		}
		if v := f.g.Check(ctx, stranger(), haTool("intent__HassTurnOn"), args(`{"name":"Haustür"}`)); v.Outcome == tools.Deny {
			t.Errorf("%s: locking: %+v", file, v)
		}
	}
}

// refuses says whether a household rule with this condition refuses a call of
// the tool.
func refuses(t *testing.T, condition string, spec tools.Spec) bool {
	t.Helper()
	f := newFixture(t, map[string]string{"regel.star": `DESCRIPTION = "x"

def pre_tool(call, verdict):
    # intent__ and intent__HassTurnOn in a comment change nothing
    if ` + condition + `:
        return deny("nein")
`})
	return f.g.Check(context.Background(), stranger(), spec, args(`{"name":"Küchenlicht"}`)).Reason == "household/regel.star"
}

// HK-97 A rule with the long name keeps working
func TestHK97_ARuleWithTheLongNameKeepsWorking(t *testing.T) {
	on, off, set := haTool("intent__HassTurnOn"), haTool("intent__HassTurnOff"), haTool("light__HassLightSet")
	for _, c := range []struct {
		condition string
		tool      tools.Spec
		want      bool
	}{
		{`call.tool.name == "HassTurnOff"`, off, true},
		{`call.tool.name == "HassTurnOff"`, on, false},
		{`call.tool.name == "intent__HassTurnOff"`, off, true},
		{`call.tool.name == "intent__HassTurnOff"`, on, false},
		{`call.tool.name in ["intent__HassTurnOff", "intent__HassTurnOn"]`, on, true},
		{`call.tool.name.startswith("intent__")`, off, true},
		{`call.tool.name.startswith("intent__")`, set, false},
		{`call.tool.name in ["intent__HassTurnOff", "HassLightSet"]`, off, true},
		{`call.tool.name in ["intent__HassTurnOff", "HassLightSet"]`, set, true},
		{`call.tool.name.split("__")[-1] == "HassTurnOff"`, off, true},
		{`call.tool.qualified == "ha__intent__HassTurnOff"`, off, true},
	} {
		if got := refuses(t, c.condition, c.tool); got != c.want {
			t.Errorf("%s for %s: %v", c.condition, c.tool.Name, got)
		}
	}
}

// HK-98 Scripts and other servers keep their names
func TestHK98_ScriptsAndOtherServersKeepTheirNames(t *testing.T) {
	other := tools.Spec{ToolDef: prompt.ToolDef{Server: "x", Name: "a__b"}}
	for condition, spec := range map[string]tools.Spec{
		`call.tool.name == "script__alles_auf"`:                                        haTool("script__alles_auf"),
		`call.tool.name.startswith("script__")`:                                        haTool("script__alles_auf"),
		`call.tool.name == "a__b"`:                                                     other,
		`call.tool.name == "HassTurnOn"`:                                               haTool("HassTurnOn"), // before 2026.10
		`call.tool.name == "homeassistant__weg" or call.tool.name == "GetLiveContext"`: haTool("homeassistant__GetLiveContext"),
	} {
		if !refuses(t, condition, spec) {
			t.Errorf("%s does not apply to %s", condition, spec.Name)
		}
	}
	if refuses(t, `call.tool.name == "alles_auf"`, haTool("script__alles_auf")) {
		t.Error("a script goes by its bare name")
	}
}
