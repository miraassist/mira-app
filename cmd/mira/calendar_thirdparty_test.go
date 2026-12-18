package main

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/mealplan"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// CA-21 A Starlark tool that reads a calendar makes its turn third-party
// (docs/spec/calendar.md, decision 7).
func TestCA21_AStarlarkToolThatReadsACalendarMakesItsTurnThirdParty(t *testing.T) {
	events := tools.InternalTool{Name: "calendar_events", ReadOnly: true, ThirdParty: true, Schema: `{"type":"object"}`,
		Run: func(context.Context, tools.Invocation) (string, error) { return "- [t1] 10:00 Arzt", nil }}
	var r starlarkReader
	r.reg.Store(tools.NewRegistry(nil, events))
	log, _ := logcap.Logger()
	f, err := startools.Load("briefing", []byte(`
def lesen():
    """Liest."""
    return mira.tool("calendar_events", {}).text
`), nil, log)
	if err != nil {
		t.Fatal(err)
	}
	env := startools.Env{Reader: &r, Reads: []string{"calendar_events"}}
	ts := &tools.TurnState{SessionKey: "s", Channel: config.ChannelVoice}
	res := f.Call(tools.WithTurn(context.Background(), ts), "lesen", []byte(`{}`), env)
	if res.Err != nil || res.Text == "" {
		t.Fatalf("the call: %q %v", res.Text, res.Err)
	}
	if !ts.Foreign() || ts.WebContentSeen() {
		t.Errorf("foreign %v, web read %v", ts.Foreign(), ts.WebContentSeen())
	}
	// Without a turn (a background job) there is nothing to mark.
	if res := f.Call(context.Background(), "lesen", []byte(`{}`), env); res.Err != nil {
		t.Errorf("without a turn: %v", res.Err)
	}
}

// CA-22 Every tool that returns a calendar's entries is third-party
func TestCA22_EveryToolThatReturnsACalendarsEntriesIsThirdParty(t *testing.T) {
	var marked []tools.InternalTool
	marked = append(marked, calendar.New(calendar.Options{Lang: i18n.DE}).Tool(i18n.DE))
	for _, tool := range mealplan.New(mealplan.Options{Lang: i18n.DE}).Tools() {
		if tool.Name == mealplan.ToolRead {
			marked = append(marked, tool)
		}
	}
	if len(marked) != 2 {
		t.Fatalf("tools: %d", len(marked))
	}
	reg := tools.NewRegistry(nil, marked...)
	for _, tool := range marked {
		spec, ok := reg.Lookup(tool.Name)
		if !ok || !spec.ThirdParty || spec.WebContent || !spec.ReadOnly {
			t.Errorf("%s: %+v", tool.Name, spec)
		}
		// A helper with only the right to read the house may still call it.
		if r := agent.RightFor(spec); r != agent.ReadHouse {
			t.Errorf("%s needs %v", tool.Name, r)
		}
	}
}
