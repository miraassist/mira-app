package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/testsupport/fakeha"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// docs/spec/characters.md, step 1: the page's tab "Characters" saves
// sections that go into mira.yaml and hold at once.

// CR-03 The page edits the characters in mira.yaml, and it holds at once
func TestCR03_ThePageEditsTheCharactersInMiraYamlAndItHoldsAtOnce(t *testing.T) {
	a, u, path := sectionsApp(t)
	ctx := context.Background()
	before := read(t, path)
	save := func(list string) {
		t.Helper()
		if err := u.SetSections(ctx, map[string]json.RawMessage{"characters": json.RawMessage(list)}); err != nil {
			t.Fatal(err)
		}
	}
	save(`[{"id":"billy","name":"Billy","persona":"Du bist ein Fisch."},{"id":"robo","name":"Robo"}]`)
	file := read(t, path)
	if !strings.Contains(file, "characters:\n    - id: billy\n      name: Billy\n      persona: Du bist ein Fisch.\n    - id: robo\n      name: Robo\n") &&
		!strings.Contains(file, "characters:\n  - id: billy\n    name: Billy\n    persona: Du bist ein Fisch.\n  - id: robo\n    name: Robo\n") {
		t.Errorf("file:\n%s", file)
	}
	if !strings.HasPrefix(file, strings.TrimSuffix(before, "\n")) {
		t.Errorf("the rest of the file changed:\n%s", file)
	}
	if live := a.liveConfig().Characters; len(live) != 2 || live[0].Persona != "Du bist ein Fisch." {
		t.Errorf("live %+v", live)
	}
	// Renamed and one removed
	save(`[{"id":"billy","name":"Billy Bass","persona":"Du bist ein Fisch."}]`)
	if cfg, err := config.Load(path); err != nil || len(cfg.Characters) != 1 || cfg.Characters[0].Name != "Billy Bass" {
		t.Errorf("file reads %+v %v", cfg.Characters, err)
	}
	if live := a.liveConfig().Characters; len(live) != 1 || live[0].Name != "Billy Bass" {
		t.Errorf("live %+v", live)
	}
	// A wrong one is not written and the running one stays
	if err := u.SetSections(ctx, map[string]json.RawMessage{"characters": json.RawMessage(`[{"id":"mira","name":"X"}]`)}); err == nil ||
		!strings.Contains(err.Error(), "is Mira herself") {
		t.Errorf("refused: %v", err)
	}
	if live := a.liveConfig().Characters; len(live) != 1 || live[0].ID != "billy" {
		t.Errorf("live after a refusal %+v", live)
	}
	// All removed: no entry left
	save(`[]`)
	if file := read(t, path); strings.Contains(file, "characters") {
		t.Errorf("file still has characters:\n%s", file)
	}
}

// CR-20 Mira is a character of her own: her persona and her voice agent's model
func TestCR20_MirasPersonaAndModelGoIntoTheFileAndHoldAtOnce(t *testing.T) {
	a, u, path := sectionsApp(t)
	ctx := context.Background()
	if err := u.SetSections(ctx, map[string]json.RawMessage{
		"persona":     json.RawMessage(`"Du bist Mira."`),
		"voice_model": json.RawMessage(`"main"`)}); err != nil {
		t.Fatal(err)
	}
	file := read(t, path)
	if !strings.Contains(file, "conversation.voice:\n    model: main\n") || !strings.Contains(file, "persona: Du bist Mira.") ||
		!strings.Contains(file, "  helfer:\n") {
		t.Errorf("file:\n%s", file)
	}
	if live := a.liveConfig(); live.Prompt.Persona != "Du bist Mira." || live.Agents.Defined[config.VoiceAgent].Kind == 0 {
		t.Errorf("live %q %v", live.Prompt.Persona, live.Agents.Defined[config.VoiceAgent])
	}
	if err := u.SetSections(ctx, map[string]json.RawMessage{"voice_model": json.RawMessage(`"gone"`)}); err == nil ||
		!strings.Contains(err.Error(), `"gone" is not one of the models`) {
		t.Errorf("unknown model: %v", err)
	}
	// No model: the line goes, conversation.voice with it, the other agents stay
	if err := u.SetSections(ctx, map[string]json.RawMessage{"voice_model": json.RawMessage(`""`)}); err != nil {
		t.Fatal(err)
	}
	file = read(t, path)
	if strings.Contains(file, "conversation.voice") || !strings.Contains(file, "agents:\n") || !strings.Contains(file, "  helfer:\n") {
		t.Errorf("file:\n%s", file)
	}
	if _, ok := a.liveConfig().Agents.Defined[config.VoiceAgent]; ok {
		t.Error("the running config still has an entry for conversation.voice")
	}
}

// placesApp is an app with the fake Home Assistant: the living room's
// satellite on the pipeline "Billy", Mira's and Billy's agents, the
// pipeline list as given; its places are kept until the test ends.
func placesApp(t *testing.T, pipelines string) (*app, *fakeha.Server, *logcap.Lines) {
	t.Helper()
	logger, lines := logcap.Logger()
	ha := fakeha.New()
	t.Cleanup(ha.Close)
	ha.SetRegistry([]haws.Area{{AreaID: "wohnzimmer", Name: "Wohnzimmer"}},
		[]haws.Device{{ID: "sat-wz", AreaID: "wohnzimmer"}},
		[]haws.Entity{
			{EntityID: "assist_satellite.wz", DeviceID: "sat-wz"},
			{EntityID: "select.wz_assistant", DeviceID: "sat-wz", TranslationKey: "pipeline", EntityCat: "config"},
			{EntityID: "conversation.mira", Platform: "mira", UniqueID: "entry1"},
			{EntityID: "conversation.billy", Platform: "mira", UniqueID: "entry1:character:billy"},
		})
	ha.SetStates([]haws.State{{EntityID: "select.wz_assistant", State: "Billy"}})
	ha.SetRawList("assist_pipeline/pipeline/list", pipelines)
	client, err := haws.New(haws.Options{URL: ha.URL, Token: ha.Token, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go client.Run(ctx)
	if err := client.WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Characters = []config.Character{{ID: "billy", Name: "Billy", Persona: "Ein Fisch."}}
	a := &app{places: newCharacterPlaces(), log: logger, ha: client, cfg: cfg, live: cfg}
	a.structure = structure.NewCache(structure.Options{Source: client, Logger: logger})
	if _, err := a.structure.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() { a.runCharacterPlaces(ctx, a.structure.Snapshot); close(stopped) }()
	t.Cleanup(func() { cancel(); <-stopped })
	return a, ha, lines
}

const twoPipelines = `{"pipelines":[
	{"id":"p1","name":"Mira","conversation_engine":"conversation.mira"},
	{"id":"p2","name":"Billy","conversation_engine":"conversation.billy"}],"preferred_pipeline":"p1"}`

// CR-12 A changed select is the signal: the pipeline list is read once and
// the places change, without reading anything else.
func TestCR12_AChangedSelectIsTheSignal(t *testing.T) {
	a, ha, lines := placesApp(t, twoPipelines)
	<-lines.Await("characters: places read", "satellites=1")
	if got := a.places.At("sat-wz"); got != "billy" {
		t.Fatalf("at the living room: %q", got)
	}
	if name, _ := a.characterOfSatellite("assist_satellite.wz"); name != "Billy" {
		t.Errorf("the satellite's character %q", name)
	}
	before := ha.Count("assist_pipeline/pipeline/list")
	next := lines.AwaitN(2, "characters: places read")
	ha.SetState("select.wz_assistant", "preferred", nil)
	<-next
	if got := a.places.At("sat-wz"); got != "" {
		t.Errorf("after the change: %q", got)
	}
	if n := ha.Count("assist_pipeline/pipeline/list") - before; n != 1 {
		t.Errorf("%d reads of the pipelines for one change", n)
	}
	if n := ha.Count("get_states"); n != 0 {
		t.Errorf("%d reads of all states", n)
	}
}

// CR-16 Reading the places fails: worded as Mira, with a trace
func TestCR16_ReadingThePlacesFailsWordedAsMiraWithATrace(t *testing.T) {
	a, _, lines := placesApp(t, `{"pipelines":"kaputt"}`)
	<-lines.Await("characters: the places stay as they were", "kaputt")
	if name, persona := a.characterOfSatellite("assist_satellite.wz"); name != "" || persona != "" {
		t.Errorf("worded as %q", name)
	}
}

// CR-31 A bot Home Assistant does not have is logged
func TestCR31_ABotHomeAssistantDoesNotHaveIsLogged(t *testing.T) {
	a, ha, lines := placesApp(t, twoPipelines)
	ha.SetRawList("config_entries/get", `[{"entry_id":"01ENTRYMIRA","domain":"telegram_bot","title":"Mira"},{"entry_id":"01ENTRYJULIE","domain":"telegram_bot","title":"Julie"}]`)
	ctx := context.Background()
	setChars := func(c []config.Character) { a.liveMu.Lock(); a.live.Characters = c; a.liveMu.Unlock() }
	// A bot Home Assistant has: no line.
	setChars([]config.Character{{ID: "julie", Name: "Julie", TelegramBot: "01ENTRYJULIE"}})
	before := ha.Count("config_entries/get")
	a.checkCharacterBots(ctx)
	if ha.Count("config_entries/get") != before+1 || strings.Contains(lines.String(), "no bot in Home Assistant") {
		t.Errorf("a known bot:\n%s", lines)
	}
	// Without a bot at any character nothing is read.
	setChars([]config.Character{{ID: "billy", Name: "Billy"}})
	a.checkCharacterBots(ctx)
	if ha.Count("config_entries/get") != before+1 {
		t.Errorf("read without a bot")
	}
	setChars([]config.Character{{ID: "lisa", Name: "Lisa", TelegramBot: "01ENTRYLISA"}})
	a.checkCharacterBots(ctx)
	if line := lines.Line("no bot in Home Assistant", "character=lisa", "telegram_bot=01ENTRYLISA"); line == "" {
		t.Errorf("no line:\n%s", lines)
	}
	// A list that cannot be read: one line, nothing else happens.
	ha.SetRawList("config_entries/get", `{"kaputt":1}`)
	a.checkCharacterBots(ctx)
	if line := lines.Line("not checked this time", "kaputt"); line == "" {
		t.Errorf("no line for the broken list:\n%s", lines)
	}
}
