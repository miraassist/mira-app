package config

import (
	"os"
	"strings"
	"testing"
)

// docs/spec/characters.md, step 1.

func charactersConfig(t *testing.T, characters string) (Config, error) {
	t.Helper()
	dir := t.TempDir()
	path := dir + "/mira.yaml"
	text := `models:
  main:
    endpoint: http://localhost:1234/v1
    model: qwen
    privacy: local
  lite:
    endpoint: http://localhost:1234/v1
    model: qwen-small
    privacy: local
` + characters
	if err := writeFile(path, text); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

// CR-01 Characters are read from mira.yaml
func TestCR01_CharactersAreReadFromMiraYaml(t *testing.T) {
	cfg, err := charactersConfig(t, `characters:
  - id: billy
    name: Billy
    persona: Du bist ein Fisch.
  - id: robo
    name: Robo
    persona: Du bist ein Roboter.
    model: lite
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []Character{{ID: "billy", Name: "Billy", Persona: "Du bist ein Fisch."}, {ID: "robo", Name: "Robo", Persona: "Du bist ein Roboter.", Model: "lite"}}
	if len(cfg.Characters) != 2 || cfg.Characters[0] != want[0] || cfg.Characters[1] != want[1] {
		t.Errorf("characters %+v", cfg.Characters)
	}
}

// CR-02 A wrong character is refused
func TestCR02_AWrongCharacterIsRefused(t *testing.T) {
	long := strings.Repeat("x", MaxPersonaChars+1)
	for _, c := range []struct{ yaml, want string }{
		{"  - {id: billy, name: Billy}\n  - {id: billy, name: Bill}\n", `characters[billy].id: "billy" is there twice`},
		{"  - {id: big billy, name: Billy}\n", `"big billy" must be lower-case letters`},
		{"  - {id: Billy, name: Billy}\n", `"Billy" must be lower-case letters`},
		{"  - {id: mira, name: Zweite}\n", `"mira" is Mira herself`},
		{"  - {id: billy, name: ' '}\n", "characters[billy].name is empty"},
		{"  - {id: billy, name: MIRA}\n", `"MIRA" is the name of Mira already`},
		{"  - {id: billy, name: Billy}\n  - {id: bob, name: billy}\n", `"billy" is the name of Billy already`},
		{"  - {id: billy, name: Billy, persona: " + long + "}\n", "characters[billy].persona is 4001 characters long"},
	} {
		_, err := charactersConfig(t, "characters:\n"+c.yaml)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v", c.yaml, err)
		}
	}
}

// CR-17 A character's model must be one of the models
func TestCR17_ACharactersModelMustBeOneOfTheModels(t *testing.T) {
	_, err := charactersConfig(t, "characters:\n  - {id: billy, name: Billy, model: lite}\n  - {id: robo, name: Robo, model: gone}\n")
	if err == nil || !strings.Contains(err.Error(), `characters[robo].model: "gone" is not one of the models`) || strings.Contains(err.Error(), "billy") {
		t.Errorf("%v", err)
	}
}

// CR-20 (config part) Mira's model is her voice agent's, set as a section;
// a model the config does not have is refused, and setting it does not
// change the config it was copied from.
func TestCR20_MirasModelIsHerVoiceAgents(t *testing.T) {
	cfg, err := charactersConfig(t, "agents:\n  conversation.voice:\n    privacy: local\n")
	if err != nil {
		t.Fatal(err)
	}
	next := cfg
	if err := next.ApplySection("voice_model", []byte("lite")); err != nil {
		t.Fatal(err)
	}
	if next.ModelFor(VoiceAgent) != "lite" || cfg.ModelFor(VoiceAgent) != MainModel {
		t.Errorf("next %s, before %s", next.ModelFor(VoiceAgent), cfg.ModelFor(VoiceAgent))
	}
	if next.PrivacyFor(VoiceAgent) != PrivacyLocal {
		t.Error("the entry lost its privacy")
	}
	if got, _ := next.SectionJSON("voice_model"); string(got) != `"lite"` {
		t.Errorf("section %s", got)
	}
	if err := next.ApplySection("voice_model", []byte("gone")); err == nil || !strings.Contains(err.Error(), `"gone" is not one of the models`) {
		t.Errorf("unknown model: %v", err)
	}
}

func writeFile(path, text string) error { return os.WriteFile(path, []byte(text), 0o644) }

// CR-26 The switch is read from mira.yaml, on when absent
func TestCR26_TheSwitchIsReadOnWhenAbsent(t *testing.T) {
	cfg, err := charactersConfig(t, "characters:\n  - {id: billy, name: Billy, device_control: false}\n  - {id: robo, name: Robo}\n")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Characters[0].ControlsHouse() || !cfg.Characters[1].ControlsHouse() {
		t.Errorf("%+v", cfg.Characters)
	}
}

// CR-29 A character names its Telegram bot
func TestCR29_ACharacterNamesItsTelegramBot(t *testing.T) {
	cfg, err := charactersConfig(t, `characters:
  - id: lisa
    name: Lisa
    telegram_bot: 01ENTRYLISA
`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Characters[0].TelegramBot != "01ENTRYLISA" {
		t.Errorf("telegram_bot %q", cfg.Characters[0].TelegramBot)
	}
	_, err = charactersConfig(t, `characters:
  - {id: lisa, name: Lisa, telegram_bot: 01ENTRYLISA}
  - {id: billy, name: Billy, telegram_bot: 01ENTRYLISA}
`)
	if err == nil || !strings.Contains(err.Error(), `characters[billy].telegram_bot: "01ENTRYLISA" is the bot of Lisa already`) {
		t.Errorf("the same bot twice: %v", err)
	}
}
