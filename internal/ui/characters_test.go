package ui

import (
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
