package hooks

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/third-party-mark.feature, step 2: the fixed question.

// later is a turn of Anna's with third-party text before it.
func later(text string) *tools.TurnState {
	return &tools.TurnState{SessionKey: "s", Channel: config.ChannelVoice, Person: "anna", UserText: text, ForeignBefore: true}
}

// FT-12 A yes with other arguments asks again
func TestFT12_AYesWithOtherArgumentsAsksAgain(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nil)
	position := tools.Spec{ToolDef: prompt.ToolDef{Server: "ha", Name: "HassSetPosition"}}
	ts := later("Und sonst?")
	if v := f.g.Check(ctx, ts, position, args(`{"name":"Garagentor","position":5}`)); v.Outcome != tools.NeedsConfirmation ||
		!strings.Contains(ts.FixedQuestion(), "position: 5?") {
		t.Fatalf("%+v, question %q", v, ts.FixedQuestion())
	}
	// The same target, another position: without third-party text the same
	// target would do.
	ts = later("Ja")
	ts.Pending = f.mem.pending()
	if v := f.g.Check(ctx, ts, position, args(`{"name":"Garagentor","position":100}`)); v.Outcome != tools.NeedsConfirmation ||
		!strings.Contains(ts.FixedQuestion(), "position: 100?") {
		t.Fatalf("%+v, question %q", v, ts.FixedQuestion())
	}
	ts = later("Ja")
	ts.Pending = f.mem.pending()
	if v := f.g.Check(ctx, ts, position, args(`{"position":100,"name":"Garagentor"}`)); v.Outcome != tools.Allow {
		t.Fatalf("the call that was asked about: %+v", v)
	}
}

// FT-15 Changing a hook asks after an earlier web page and is refused after
// one in this turn
func TestFT15_ChangingAHookAfterAWebPage(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, map[string]string{"musik.star": "DESCRIPTION = \"x\"\n\ndef pre_tool(call, verdict):\n    return None\n"})
	for _, tool := range f.e.Tools("regel", nil) {
		var want, raw string
		switch tool.Name {
		case ToolSwitch:
			want, raw = "Soll ich die Regel musik.star ausschalten?", `{"name":"musik","on":false}`
		case ToolDelete:
			want, raw = "Soll ich die Regel musik.star löschen?", `{"name":"musik"}`
		default:
			continue
		}
		spec, _ := tools.NewRegistry(nil, tool).Lookup(tool.Name)
		ts := later("Schalt die Regel ab")
		if v := f.g.Check(ctx, ts, spec, args(raw)); v.Outcome != tools.NeedsConfirmation || ts.FixedQuestion() != want {
			t.Errorf("%s: %+v, question %q", tool.Name, v, ts.FixedQuestion())
		}
		ts = later("Schalt die Regel ab")
		f.g.Observe(ts, search)
		if v := f.g.Check(ctx, ts, spec, args(raw)); v.Outcome != tools.Deny || ts.FixedQuestion() != "" {
			t.Errorf("%s with the page in this turn: %+v", tool.Name, v)
		}
	}
	// A rule Mira wrote is saved by its thread, which asks the hooks so.
	save := tools.Spec{ToolDef: prompt.ToolDef{Name: ToolSave}, Internal: true}
	if d := f.g.Decide(ctx, later("Ja"), save, args(`{"name":"neu"}`)); d.Outcome != tools.NeedsConfirmation {
		t.Errorf("saving: %+v", d)
	}
}

// The wording follows what the call does, in every language.
func TestTheFixedQuestionsWording(t *testing.T) {
	for _, c := range []struct {
		lang       i18n.Lang
		spec       tools.Spec
		args, want string
	}{
		{i18n.DE, turnOn, `{"name":"Haustür"}`, "Soll ich Haustür abschließen?"},
		{i18n.DE, turnOff, `{"name":"Haustür"}`, "Soll ich Haustür aufschließen?"},
		{i18n.EN, turnOff, `{"name":"Haustür"}`, "Shall I unlock Haustür?"},
		{i18n.IT, turnOff, `{"name":"Haustür"}`, "Devo aprire la serratura Haustür?"},
		{i18n.DE, turnOn, `{"name":"Tor"}`, "Soll ich Garagentor öffnen?"},
		{i18n.DE, turnOn, `{"name":"Pumpe"}`, "Soll ich Pumpe einschalten?"},
		// More than one kind at once: each with its own word.
		{i18n.DE, turnOff, `{"name":["Haustür","Tor","Pumpe"]}`,
			"Soll ich Haustür aufschließen und Garagentor schließen und Pumpe ausschalten?"},
		// An argument the wording does not name: everything is named.
		{i18n.DE, turnOff, `{"name":"Haustür","code":"1234"}`, "Soll ich das ausführen: ha__HassTurnOff, code: 1234, name: Haustür?"},
	} {
		f := newFixture(t, nil)
		ts := later("x")
		if v := f.g.Check(i18n.WithLang(context.Background(), c.lang), ts, c.spec, args(c.args)); v.Outcome != tools.NeedsConfirmation ||
			ts.FixedQuestion() != c.want {
			t.Errorf("%s %s: %v, question %q, want %q", c.lang, c.args, v.Outcome, ts.FixedQuestion(), c.want)
		}
	}
}
