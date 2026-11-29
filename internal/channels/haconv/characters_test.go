package haconv

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// docs/spec/characters.md, step 2.

// CR-07 The status lists the characters
func TestCR07_TheStatusListsTheCharacters(t *testing.T) {
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	conv := &fakeConversation{}
	srv := httptest.NewServer(New(Options{Token: "secret", Conversation: conv, Store: st,
		Characters: func() []config.Character {
			return []config.Character{{ID: "billy", Name: "Billy", Persona: "geheim genug", Model: "lite"}}
		}}))
	t.Cleanup(srv.Close)
	_, status := do(t, srv, "GET", "/v1/status", "secret", "")
	if got := fmt.Sprint(status["characters"]); got != "[map[id:billy name:Billy]]" {
		t.Errorf("characters %s", got)
	}
	// CR-29: the character's Telegram bot goes with it.
	srvBot := httptest.NewServer(New(Options{Token: "secret", Conversation: conv, Store: st,
		Characters: func() []config.Character {
			return []config.Character{{ID: "lisa", Name: "Lisa", TelegramBot: "01ENTRYLISA"}}
		}}))
	t.Cleanup(srvBot.Close)
	if _, status := do(t, srvBot, "GET", "/v1/status", "secret", ""); fmt.Sprint(status["characters"]) != "[map[id:lisa name:Lisa telegram_bot:01ENTRYLISA]]" {
		t.Errorf("with a bot: %v", status["characters"])
	}
	// A turn names its character; it reaches the conversation trimmed.
	if code, _ := do(t, srv, "POST", "/v1/conversation", "secret", `{"text":"Hallo","character":" billy "}`); code != 200 {
		t.Fatalf("code %d", code)
	}
	if conv.got.Character != "billy" {
		t.Errorf("character %q", conv.got.Character)
	}
	// Without characters the list is empty, not missing.
	srv2, _, _ := setup(t)
	if _, status := do(t, srv2, "GET", "/v1/status", "secret", ""); fmt.Sprint(status["characters"]) != "[]" {
		t.Errorf("without: %v", status["characters"])
	}
}
