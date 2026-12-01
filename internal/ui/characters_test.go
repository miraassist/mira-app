package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

// docs/spec/characters.md, step 9: the page's starting texts.

func charactersServer(t *testing.T) *httptest.Server {
	t.Helper()
	_, _, st := setup(t)
	cfg := &fakeConfig{sections: map[string]json.RawMessage{"persona": json.RawMessage(`""`)}, written: map[string]bool{}, fromHA: map[string]bool{}}
	h := New(Options{Token: "secret", Sections: []string{"persona"}, Config: cfg, Store: st,
		StartPersona: func(lang string) string {
			if lang == "en" {
				return "You are Mira, the voice assistant of this household."
			}
			return "Du bist Mira, die Sprachassistentin dieses Haushalts."
		},
		CharacterStart: func(lang, name, template string) (string, error) {
			if template == "pirat" {
				return "", errors.New(`no such template: "pirat"`)
			}
			return "Du bist " + name + " (" + template + "/" + lang + ").", nil
		}})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

// CR-23 (the page) The section persona carries its starting text as its default
func TestCR23_ThePersonaCarriesItsStartingText(t *testing.T) {
	srv := charactersServer(t)
	if _, body := call(t, srv, "GET", "/v1/ui/config", "secret", ""); !strings.Contains(body, `"default":"Du bist Mira, die Sprachassistentin dieses Haushalts."`) {
		t.Errorf("config: %s", body)
	}
	if _, body := call(t, srv, "GET", "/v1/ui/config?lang=en", "secret", ""); !strings.Contains(body, `"default":"You are Mira`) {
		t.Errorf("config in English: %s", body)
	}
}

// CR-24 (the page) The starting text of a new character
func TestCR24_ThePageAsksForTheStartingTextOfANewCharacter(t *testing.T) {
	srv := charactersServer(t)
	if code, body := call(t, srv, "GET", "/v1/ui/characters/start?name=Billy&template=kumpel&lang=de", "secret", ""); code != 200 ||
		!strings.Contains(body, `"persona":"Du bist Billy (kumpel/de)."`) {
		t.Errorf("%d %s", code, body)
	}
	if code, body := call(t, srv, "GET", "/v1/ui/characters/start?name=Billy&template=pirat", "secret", ""); code != 400 || !strings.Contains(body, "pirat") {
		t.Errorf("unknown template: %d %s", code, body)
	}
	if code, _ := call(t, srv, "GET", "/v1/ui/characters/start?template=kumpel", "secret", ""); code != 400 {
		t.Errorf("without a name: %d", code)
	}
}

// CR-30 The page offers Home Assistant's Telegram bots
func TestCR30_ThePageOffersHomeAssistantsTelegramBots(t *testing.T) {
	_, _, st := setup(t)
	cfg := &fakeConfig{sections: map[string]json.RawMessage{}, written: map[string]bool{}, fromHA: map[string]bool{}}
	var fail error
	h := New(Options{Token: "secret", Config: cfg, Store: st,
		TelegramBots: func(context.Context) ([]TelegramBot, error) {
			return []TelegramBot{{ID: "01ENTRYMIRA", Title: "Mira"}, {ID: "01ENTRYLISA", Title: "Lisa"}}, fail
		}})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	if code, body := call(t, srv, "GET", "/v1/ui/characters/telegram_bots", "secret", ""); code != 200 ||
		body != `{"bots":[{"id":"01ENTRYMIRA","title":"Mira"},{"id":"01ENTRYLISA","title":"Lisa"}]}`+"\n" {
		t.Errorf("%d %s", code, body)
	}
	fail = errors.New("reading Home Assistant's Telegram bots: no connection")
	if code, body := call(t, srv, "GET", "/v1/ui/characters/telegram_bots", "secret", ""); code != 502 || !strings.Contains(body, "no connection") {
		t.Errorf("a failed read: %d %s", code, body)
	}
	// The tab asks for them and writes the entry's id at the character.
	for _, want := range []string{`/v1/ui/characters/telegram_bots`, `data-f="telegram_bot"`, `telegram_bot: v.telegram_bot`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}
