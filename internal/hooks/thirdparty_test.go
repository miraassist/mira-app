package hooks

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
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

// docs/spec/hooks.feature, step 6: a script called as a tool.

// scriptsFixture is a guard over a house with three scripts: a labelled one, renamed since; one
// without a label; and one Mira has no entity of ("script__weg").
func scriptsFixture(t *testing.T) (*tools.Guard, *memConfirmations) {
	t.Helper()
	snap := structure.Build(structure.Registry{
		Areas: []haws.Area{{AreaID: "flur", Name: "Flur"}},
		Entities: []haws.Entity{
			{EntityID: "lock.haustuer", AreaID: "flur", Name: "Haustür"},
			{EntityID: "light.flur", AreaID: "flur", Name: "Flurlicht"},
			{EntityID: "script.umbenannt", UniqueID: "alles_auf", Platform: "script", Name: "Alles aufschließen", Labels: []string{structure.LabelConfirm}},
			{EntityID: "script.schalte", UniqueID: "schalte", Platform: "script", Name: "Schalte"},
		},
		Exposed: map[string]bool{"lock.haustuer": true, "light.flur": true, "script.umbenannt": true, "script.schalte": true},
	})
	mem := &memConfirmations{}
	return tools.NewGuard(i18n.DE, config.Default().Security, mem, func() structure.Snapshot { return snap }, Load("", i18n.DE, nil)), mem
}

func haTool(name string) tools.Spec {
	return tools.Spec{ToolDef: prompt.ToolDef{Server: "ha", Name: name}}
}

func plain(text string) *tools.TurnState {
	return &tools.TurnState{SessionKey: "s", Channel: config.ChannelVoice, Person: "anna", UserText: text}
}

// HK-91 A script with the label asks when it is called as a tool
func TestHK91_AScriptWithTheLabelAsks(t *testing.T) {
	g, _ := scriptsFixture(t)
	ctx := context.Background()
	if v := g.Check(ctx, plain("x"), haTool("script__alles_auf"), args(`{}`)); v.Outcome != tools.NeedsConfirmation || v.Reason != "default/critical.star" {
		t.Errorf("labelled: %+v", v)
	}
	if v := g.Check(ctx, plain("x"), haTool("script__schalte"), args(`{}`)); v.Outcome != tools.Allow {
		t.Errorf("without a label: %+v", v)
	}
	// Another server's tool of that name is no script of Home Assistant.
	other := tools.Spec{ToolDef: prompt.ToolDef{Server: "x", Name: "script__alles_auf"}}
	if v := g.Check(ctx, plain("x"), other, args(`{}`)); v.Outcome != tools.Allow {
		t.Errorf("another server: %+v", v)
	}
}

// HK-92 A lock in a script's fields asks
func TestHK92_ALockInAScriptsFieldsAsks(t *testing.T) {
	g, _ := scriptsFixture(t)
	for raw, want := range map[string]tools.Outcome{
		`{"ziel":"lock.haustuer"}`:                 tools.NeedsConfirmation,
		`{"ziel":"light.flur, LOCK.haustuer"}`:     tools.NeedsConfirmation,
		`{"ziel":["light.flur","lock.haustuer"]}`:  tools.NeedsConfirmation,
		`{"ziel":{"entity_id":["lock.haustuer"]}}`: tools.NeedsConfirmation,
		`{"ziel":"lock.neu"}`:                      tools.NeedsConfirmation, // not known, but a lock
		`{"ziel":"Haustür"}`:                       tools.NeedsConfirmation,
		`{"ziel":"light.flur"}`:                    tools.Allow,
		`{"ziel":"Flurlicht"}`:                     tools.Allow,
		`{"grad":21.5,"text":"21.5","an":true}`:    tools.Allow,
		`{"text":"Die Haustür klemmt"}`:            tools.Allow,
	} {
		if v := g.Check(context.Background(), plain("x"), haTool("script__schalte"), args(raw)); v.Outcome != want {
			t.Errorf("%s: %+v, want %v", raw, v, want)
		}
	}
}

// HK-93 A script Mira cannot find asks
func TestHK93_AScriptMiraCannotFindAsks(t *testing.T) {
	g, _ := scriptsFixture(t)
	var logs bytes.Buffer
	was := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(was)
	if v := g.Check(context.Background(), plain("x"), haTool("script__weg"), args(`{}`)); v.Outcome != tools.NeedsConfirmation {
		t.Errorf("%+v", v)
	}
	if !strings.Contains(logs.String(), "tool=ha__script__weg") {
		t.Errorf("log: %s", logs.String())
	}
}

// HK-94 The yes to a script counts for the same arguments only
func TestHK94_TheYesToAScriptCountsForTheSameArgumentsOnly(t *testing.T) {
	g, mem := scriptsFixture(t)
	ctx := context.Background()
	script := haTool("script__alles_auf")
	g.Check(ctx, plain("x"), script, args(`{"dauer":5}`))
	pending := mem.pending()
	ts := plain("Ja")
	ts.Pending = pending
	if v := g.Check(ctx, ts, script, args(`{"dauer":500}`)); v.Outcome != tools.NeedsConfirmation {
		t.Errorf("another argument: %+v", v)
	}
	ts = plain("Ja")
	ts.Pending = pending
	if v := g.Check(ctx, ts, script, args(`{"dauer":5}`)); v.Outcome != tools.Allow {
		t.Errorf("the same: %+v", v)
	}
}

// HK-95 The fixed question names the script and the real tool names
func TestHK95_TheFixedQuestionNamesTheScriptAndTheRealToolNames(t *testing.T) {
	g, _ := scriptsFixture(t)
	for _, c := range []struct {
		lang             i18n.Lang
		tool, args, want string
	}{
		{i18n.DE, "script__alles_auf", `{}`, "Soll ich das Skript „Alles aufschließen“ ausführen?"},
		{i18n.DE, "script__alles_auf", `{"dauer":5}`, "Soll ich das Skript „Alles aufschließen“ ausführen (dauer: 5)?"},
		{i18n.EN, "script__alles_auf", `{}`, "Shall I run the script “Alles aufschließen”?"},
		{i18n.IT, "script__alles_auf", `{}`, "Devo eseguire lo script «Alles aufschließen»?"},
		{i18n.DE, "script__weg", `{}`, "Soll ich das ausführen: ha__script__weg?"},
		{i18n.DE, "intent__HassTurnOff", `{"name":"Haustür"}`, "Soll ich Haustür aufschließen?"},
		{i18n.DE, "intent__HassTurnOn", `{"name":"Haustür"}`, "Soll ich Haustür abschließen?"},
	} {
		ts := later("x")
		if g.Check(i18n.WithLang(context.Background(), c.lang), ts, haTool(c.tool), args(c.args)); ts.FixedQuestion() != c.want {
			t.Errorf("%s %s: %q, want %q", c.lang, c.tool, ts.FixedQuestion(), c.want)
		}
	}
}
