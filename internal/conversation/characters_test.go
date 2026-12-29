package conversation_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// docs/spec/characters.md, step 2: a turn of a character.

// withCharacters is twoModels whose running configuration has Billy (on
// smart) and Robo (no model), the house's persona, and voiceModel as the
// model of Mira's voice agent; logs gets the engine's log.
func withCharacters(t *testing.T, voiceModel string, logs *bytes.Buffer) (*conversation.Engine, *fakellm.Server, *fakellm.Server) {
	t.Helper()
	chars := []config.Character{
		{ID: "billy", Name: "Billy", Persona: "Du bist Billy, ein singender Fisch.", Model: "smart"},
		{ID: "robo", Name: "Robo", Persona: "Du bist Robo, ein Roboter."},
	}
	twoModelsOptions = func(o *conversation.Options) {
		o.Persona = func() string { return "HAUS-PERSONA: freundlich und knapp." }
		o.Character = func(id string) (config.Character, bool) {
			for _, c := range chars {
				if c.ID == id {
					return c, true
				}
			}
			return config.Character{}, false
		}
		o.CharacterAt = func(device string) string {
			if device == "sat-wohnzimmer" {
				return "billy"
			}
			return ""
		}
		o.ModelFor = func(agent string) string {
			if agent == config.VoiceAgent && voiceModel != "" {
				return voiceModel
			}
			return config.MainModel
		}
		if logs != nil {
			o.Logger = slog.New(slog.NewTextHandler(logs, nil))
		}
	}
	t.Cleanup(func() { twoModelsOptions = nil })
	return twoModels(t)
}

func turnAs(t *testing.T, e *conversation.Engine, character, conv string) conversation.Response {
	t.Helper()
	resp, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, ConversationID: conv,
		DeviceID: "sat-wohnzimmer", Text: "Wer bist du?", Character: character})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func systemText(r fakellm.Recorded) string {
	if len(r.Request.Messages) == 0 {
		return ""
	}
	return r.Request.Messages[0].Content
}

// CR-04 A turn of a character speaks with its persona instead of the house's
func TestCR04_ATurnOfACharacterSpeaksWithItsPersona(t *testing.T) {
	e, main, _ := withCharacters(t, "", nil)
	main.Push(fakellm.Step{Content: "Ich bin Robo."})
	turnAs(t, e, "robo", "c1")
	sys := systemText(main.Last())
	if !strings.Contains(sys, "Du bist Robo, ein Roboter.") || strings.Contains(sys, "HAUS-PERSONA") {
		t.Errorf("layer 1:\n%s", sys)
	}
	// Mira's own instructions stay; they name no one (decision 13).
	if strings.Contains(sys, "Du bist Mira") || !strings.Contains(sys, "Arbeitsweise:") {
		t.Errorf("layer 1:\n%.400s", sys)
	}
}

// CR-05 A turn without a character is Mira
func TestCR05_ATurnWithoutACharacterIsMira(t *testing.T) {
	e, main, _ := withCharacters(t, "", nil)
	main.Push(fakellm.Step{Content: "Ich bin Mira."})
	turnAs(t, e, "", "c1")
	if sys := systemText(main.Last()); !strings.Contains(sys, "HAUS-PERSONA") || strings.Contains(sys, "Robo") {
		t.Errorf("layer 1:\n%s", sys)
	}
	main.Push(fakellm.Step{Content: "Hallo."})
	if _, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelTelegram, ConversationID: "t",
		Text: "Hallo"}); err != nil {
		t.Fatal(err)
	}
}

// CR-06 A character the config does not have is answered as Mira, with a trace
func TestCR06_AnUnknownCharacterIsAnsweredAsMiraWithATrace(t *testing.T) {
	var logs bytes.Buffer
	e, main, _ := withCharacters(t, "", &logs)
	main.Push(fakellm.Step{Content: "Ich bin Mira."})
	turnAs(t, e, "gone", "c1")
	if sys := systemText(main.Last()); !strings.Contains(sys, "HAUS-PERSONA") {
		t.Errorf("layer 1:\n%s", sys)
	}
	if l := logs.String(); !strings.Contains(l, "character the configuration does not have") || !strings.Contains(l, "character=gone") ||
		!strings.Contains(l, "device=sat-wohnzimmer") {
		t.Errorf("log:\n%s", l)
	}
}

// CR-18 A turn of a character runs with its model
func TestCR18_ATurnOfACharacterRunsWithItsModel(t *testing.T) {
	e, main, smart := withCharacters(t, "", nil)
	smart.Push(fakellm.Step{Content: "Blubb."})
	if r := turnAs(t, e, "billy", "c1"); r.Model != "smart" || r.Text != "Blubb." {
		t.Errorf("billy: %+v", r)
	}
	main.Push(fakellm.Step{Content: "Piep."})
	if r := turnAs(t, e, "robo", "c2"); r.Model != config.MainModel {
		t.Errorf("robo: %+v", r)
	}
	// Mira's model is her voice agent's, read from the running configuration.
	e, _, smart = withCharacters(t, "smart", nil)
	smart.Push(fakellm.Step{Content: "Hallo."})
	if r := turnAs(t, e, "", "c3"); r.Model != "smart" {
		t.Errorf("mira: %+v", r)
	}
}

// CR-14 Speculation takes the satellite's character and is dropped when the
// turn names another
func TestCR14_SpeculationTakesTheSatellitesCharacter(t *testing.T) {
	billy := config.Character{ID: "billy", Name: "Billy", Persona: "Du bist Billy, ein singender Fisch."}
	harnessOptions = func(o *conversation.Options) {
		o.Character = func(id string) (config.Character, bool) { return billy, id == "billy" }
		o.CharacterAt = func(device string) string {
			if device == sat {
				return "billy"
			}
			return ""
		}
	}
	t.Cleanup(func() { harnessOptions = nil })
	for _, c := range []struct {
		character string
		taken     bool
	}{{"billy", true}, {"", false}} {
		h := newHarness(t)
		warm(t, h)
		h.llm.Push(fakellm.Step{Content: "Blubb, es ist 7:12 Uhr."}, fakellm.Step{Content: "Es ist 7:12 Uhr."})
		ready := h.logs.Await("speculative run ready")
		h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
		<-ready
		if sys := systemText(h.llm.Requests()[0]); !strings.Contains(sys, "Du bist Billy, ein singender Fisch.") {
			t.Fatalf("the run's layer 1:\n%.300s", sys)
		}
		ended := h.logs.Await("speculation", "ended=taken")
		if !c.taken {
			ended = h.logs.Await("speculation request differed", "device="+sat)
		}
		resp, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
			ConversationID: "c1", DeviceID: sat, Text: "Wie spät ist es?", Language: "de", Character: c.character})
		if err != nil {
			t.Fatal(err)
		}
		<-ended
		if got := len(h.llm.Requests()); (got == 1) != c.taken {
			t.Errorf("character %q: %d model requests, answer %q", c.character, got, resp.Text)
		}
	}
}

// CR-19 Speculation runs with the model of the satellite's character
func TestCR19_SpeculationRunsWithTheModelOfTheSatellitesCharacter(t *testing.T) {
	e, main, smart := withCharacters(t, "", nil)
	// An earlier turn there: the satellite's language is known.
	smart.Push(fakellm.Step{Content: "Blubb."})
	turnAs(t, e, "billy", "c0")
	taken := make(chan struct{})
	smart.Push(fakellm.Step{Content: "Blubb, es ist 7:12 Uhr.", Taken: taken})
	e.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), "sat-wohnzimmer")
	<-taken
	if n := len(main.Requests()); n != 0 {
		t.Errorf("%d requests went to main", n)
	}
	if sys := systemText(smart.Last()); !strings.Contains(sys, "Du bist Billy, ein singender Fisch.") {
		t.Errorf("the run's layer 1:\n%.300s", sys)
	}
}

// CR-23 An empty persona is the starting text
func TestCR23_AnEmptyPersonaIsTheStartingText(t *testing.T) {
	for _, persona := range []string{"", "  "} {
		h := newHarness(t, fakellm.Step{Content: "Ich bin Mira."})
		_ = persona
		h.say(t, config.ChannelVoice, "c1", "Wer bist du?")
		if sys := systemText(h.llm.Last()); !strings.Contains(sys, "\n\nDu bist Mira, die Sprachassistentin dieses Haushalts.") {
			t.Errorf("layer 1 without a persona:\n%.300s", sys)
		}
	}
	// A persona of one's own replaces it entirely: no name then.
	harnessOptions = func(o *conversation.Options) { o.Persona = func() string { return "Du bist Alexa." } }
	t.Cleanup(func() { harnessOptions = nil })
	h := newHarness(t, fakellm.Step{Content: "Ich bin Alexa."})
	h.say(t, config.ChannelVoice, "c1", "Wer bist du?")
	if sys := systemText(h.llm.Last()); strings.Contains(sys, "Mira") || !strings.Contains(sys, "Du bist Alexa.") {
		t.Errorf("layer 1 with Alexa:\n%.300s", sys)
	}
}

// CR-27 A character without device control gets nothing of Home Assistant's house
func TestCR27_ACharacterWithoutDeviceControlGetsNothingOfTheHouse(t *testing.T) {
	off := false
	billy := config.Character{ID: "billy", Name: "Billy", Persona: "Du bist Billy.", DeviceControl: &off}
	harnessOptions = func(o *conversation.Options) {
		o.HAServer = "ha"
		o.Character = func(id string) (config.Character, bool) { return billy, id == "billy" }
	}
	t.Cleanup(func() { harnessOptions = nil })
	h := newHarness(t)
	ask := func(character string) fakellm.Recorded {
		t.Helper()
		h.llm.Push(fakellm.Step{Content: "Hallo."})
		if _, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
			ConversationID: "c-" + character, Text: "Hallo", Language: "de", Character: character}); err != nil {
			t.Fatal(err)
		}
		return h.llm.Last()
	}
	haTools := func(r fakellm.Recorded) (ha, own int) {
		for _, tl := range r.Request.Tools {
			if strings.HasPrefix(tl.Function.Name, "ha__") {
				ha++
			} else {
				own++
			}
		}
		return ha, own
	}
	mira := ask("")
	if ha, _ := haTools(mira); ha == 0 || !strings.Contains(systemText(mira), h.housePrompt) {
		t.Fatalf("Mira's turn lacks the house: %d tools of Home Assistant", ha)
	}
	r := ask("billy")
	if ha, own := haTools(r); ha != 0 || own == 0 {
		t.Errorf("billy's tools: %d of Home Assistant, %d of Mira", ha, own)
	}
	if strings.Contains(systemText(r), h.housePrompt) {
		t.Errorf("billy's layer 1 to 5 has the house:\n%.500s", systemText(r))
	}
	// He is told that he controls nothing; Mira is not.
	if !strings.Contains(systemText(r), "Geräte im Haus kannst du nicht schalten") || strings.Contains(systemText(mira), "Geräte im Haus kannst du nicht schalten") {
		t.Errorf("the model is not told:\n%.600s", systemText(r))
	}
	// Without Home Assistant's description of the house he still answers.
	h.housePrompt = ""
	r = ask("billy")
	if !strings.Contains(systemText(r), "Du bist Billy.") {
		t.Errorf("billy was not asked without the house")
	}
	// A call of one of Home Assistant's tools anyway is unknown to him.
	h.housePrompt = harnessHousePrompt
	h.llm.Push(fakellm.Step{ToolCalls: []llm.ToolCall{{ID: "1", Type: "function",
		Function: llm.FunctionCall{Name: "ha__homeassistant__GetLiveContext", Arguments: `{}`}}}}, fakellm.Step{Content: "Geht nicht."})
	if _, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
		ConversationID: "c-billy-2", Text: "Wie warm ist es?", Language: "de", Character: "billy"}); err != nil {
		t.Fatal(err)
	}
	if calls := h.haCalls("homeassistant__GetLiveContext"); len(calls) != 0 {
		t.Errorf("Home Assistant's tool ran for billy: %v", calls)
	}
	if res := lastToolMessage(h.llm.Last().Request); !strings.Contains(res, "ha__homeassistant__GetLiveContext") {
		t.Errorf("the tool's result: %q", res)
	}
}
