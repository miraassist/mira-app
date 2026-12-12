package conversation_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/tools"
)

// haAnswer is Home Assistant's answer to a successful intent tool, as its MCP
// server gives it (checked on the test HA, 2026-12-12).
const haAnswer = `{"speech": {}, "response_type": "action_done", "data": {"success": [{"name": "Küchenlicht", "type": "entity", "id": "light.kueche"}, {"name": "Radio", "type": "entity", "id": "media_player.kueche"}], "failed": []}}`

// RO-01 A switching by voice is noted as a voice action, with who asked;
// a media player is left out (decision 21), a failed call notes nothing.
func TestRO01_ASwitchingByVoiceIsNotedAsAVoiceAction(t *testing.T) {
	harnessOptions = func(o *conversation.Options) { o.HAServer = "ha" }
	t.Cleanup(func() { harnessOptions = nil })
	h := newHarness(t,
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__HassTurnOff", `{"name":"Küchenlicht"}`)}},
		fakellm.Step{Content: "Das Küchenlicht ist aus."},
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c2", "ha__HassTurnOn", `{"name":"Küchenlicht"}`)}},
		fakellm.Step{Content: "Das ging nicht."},
	)
	h.ha.AddTool("HassTurnOff", "Turns off a device.", `{"type":"object","properties":{"name":{"type":"string"}}}`, false,
		func(map[string]any) (string, bool) { return haAnswer, false })
	h.ha.AddTool("HassTurnOn", "Turns on a device.", `{"type":"object","properties":{"name":{"type":"string"}}}`, false,
		func(map[string]any) (string, bool) { return "No matching entities", true })
	h.identify = func(context.Context, conversation.Request) (string, string) { return "anna", "" }

	h.say(t, config.ChannelVoice, "v1", "Mach das Licht in der Küche aus")
	h.say(t, config.ChannelVoice, "v1", "Und wieder an")

	got, err := h.store.UserActions(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("user actions %+v", got)
	}
	a := got[0]
	if a.EntityID != "light.kueche" || a.Action != "off" || a.Person != "anna" || a.Channel != string(config.ChannelVoice) ||
		!a.At.Equal(h.clock.Now()) {
		t.Errorf("user action %+v", a)
	}
}

// RO-07 (the engine): a switching that repeats a routine gets the routine's
// line after Home Assistant's answer, for the model's next round; the hook
// hears the entity, the action and the turn's person.
func TestRO07_TheRoutinesLineFollowsTheSwitching(t *testing.T) {
	var heard []string
	harnessOptions = func(o *conversation.Options) {
		o.HAServer = "ha"
		o.RoutineHint = func(_ context.Context, ts *tools.TurnState, entity, action string, _ time.Time) string {
			heard = append(heard, ts.Person+" "+entity+" "+action)
			return "Routine aus der Nacht: ROUTINE-LINE"
		}
	}
	t.Cleanup(func() { harnessOptions = nil })
	h := newHarness(t,
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__HassTurnOff", `{"name":"Küchenlicht"}`)}},
		fakellm.Step{Content: "Erledigt."},
	)
	h.ha.AddTool("HassTurnOff", "Turns off a device.", `{"type":"object","properties":{"name":{"type":"string"}}}`, false,
		func(map[string]any) (string, bool) { return haAnswer, false })
	h.identify = func(context.Context, conversation.Request) (string, string) { return "anna", "" }

	h.say(t, config.ChannelVoice, "v1", "Mach das Licht in der Küche aus")

	if len(heard) != 1 || heard[0] != "anna light.kueche off" {
		t.Fatalf("heard %v", heard)
	}
	msgs := h.llm.Last().Request.Messages
	tool := msgs[len(msgs)-1]
	if tool.Role != "tool" || !strings.Contains(tool.Content, "ROUTINE-LINE") || !strings.Contains(tool.Content, "light.kueche") {
		t.Errorf("the tool's message: %+v", tool)
	}
}
