package characters

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
)

// Bot is one of Home Assistant's Telegram bots: a config entry of
// telegram_bot (docs/spec/characters.md, decision 18).
type Bot struct {
	// ID is the config entry's id, what a character's telegram_bot names.
	ID string `json:"id"`
	// Title is the entry's title, the bot's display name.
	Title string `json:"title"`
}

// BotsRequest reads Home Assistant's Telegram bots over the WebSocket.
var BotsRequest = map[string]any{"type": "config_entries/get", "domain": "telegram_bot"}

// Bots reads the answer of BotsRequest. An entry without an id is left
// out: no character can name it.
func Bots(raw json.RawMessage) ([]Bot, error) {
	var entries []struct {
		EntryID string `json:"entry_id"`
		Domain  string `json:"domain"`
		Title   string `json:"title"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("Home Assistant's Telegram bots: %q not understood: %w", excerpt.Bytes(raw), err)
	}
	out := []Bot{}
	for _, e := range entries {
		if e.EntryID == "" || (e.Domain != "" && e.Domain != "telegram_bot") {
			continue
		}
		title := strings.TrimSpace(e.Title)
		if title == "" {
			title = e.EntryID
		}
		out = append(out, Bot{ID: e.EntryID, Title: title})
	}
	return out, nil
}

// UnknownBots are the characters whose telegram_bot is none of bots.
func UnknownBots(chars []config.Character, bots []Bot) []config.Character {
	have := map[string]bool{}
	for _, b := range bots {
		have[b.ID] = true
	}
	var out []config.Character
	for _, c := range chars {
		if bot := strings.TrimSpace(c.TelegramBot); bot != "" && !have[bot] {
			out = append(out, c)
		}
	}
	return out
}
