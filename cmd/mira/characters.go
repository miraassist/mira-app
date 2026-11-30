package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"

	"github.com/miraassist/mira-app/internal/characters"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/prompt"
)

// Where each character stands (docs/spec/characters.md, step 4): a state
// subscription filtered to the satellites' selects "Assistant"; a change
// reads Home Assistant's pipeline list once. Nothing is read per turn.

// characterPlaces holds the places as last read: satellite device id →
// character id (characters.Mira for Mira).
type characterPlaces struct {
	mu     sync.Mutex
	places map[string]string
	// kick asks the loop to read again: a select changed, or the
	// structure (a satellite came or went).
	kick chan struct{}
}

func newCharacterPlaces() *characterPlaces {
	return &characterPlaces{places: map[string]string{}, kick: make(chan struct{}, 1)}
}

// signal asks for a new read without blocking (it runs on the connection's
// read loop or in the structure's callback).
func (p *characterPlaces) signal() {
	if p == nil {
		return
	}
	select {
	case p.kick <- struct{}{}:
	default:
	}
}

// At is the character of the satellite device; characters.Mira when it
// stands for Mira or is not known.
func (p *characterPlaces) At(device string) string {
	if p == nil {
		return characters.Mira
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.places[device]
}

// All is a copy of the places.
func (p *characterPlaces) All() map[string]string {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.places)
}

func (p *characterPlaces) set(places map[string]string) {
	p.mu.Lock()
	p.places = places
	p.mu.Unlock()
}

// runCharacterPlaces keeps the places: it watches the selects of the
// satellites it knows, and watches anew when they change.
func (a *app) runCharacterPlaces(ctx context.Context, snapshot func() structure.Snapshot) error {
	p := a.places
	var watch *haws.StateWatch
	var watched map[string]string
	defer func() {
		if watch != nil {
			watch.Stop()
		}
	}()
	for {
		selects := characters.Selects(snapshot())
		if !maps.Equal(selects, watched) {
			if watch != nil {
				watch.Stop()
				watch = nil
			}
			watched = selects
			if len(selects) > 0 {
				ids := make([]string, 0, len(selects))
				for id := range selects {
					ids = append(ids, id)
				}
				w, err := a.ha.WatchStates(ctx, haws.StateFilter{EntityIDs: ids}, p.signal)
				if err != nil {
					a.log.Warn("characters: cannot watch the satellites' assistants; the places stay as they were until the next change of the house",
						"selects", len(ids), "error", err)
					watched = nil
				} else {
					watch = w
				}
			} else {
				p.set(map[string]string{})
			}
		}
		// The first message of a watch signals too: a read only on a
		// signal is one read per change.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.kick:
		}
		if watch != nil && watch.Ready() && maps.Equal(characters.Selects(snapshot()), watched) {
			a.readPlaces(ctx, snapshot(), watched, watch)
		}
	}
}

// readPlaces reads the pipeline list once and works out the places from
// the selects' states. A list that cannot be read keeps the places as they
// were.
func (a *app) readPlaces(ctx context.Context, snap structure.Snapshot, selects map[string]string, watch *haws.StateWatch) {
	raw, err := a.ha.Call(ctx, map[string]any{"type": "assist_pipeline/pipeline/list"})
	if err != nil {
		a.log.Warn("characters: cannot read Home Assistant's pipelines; the places stay as they were", "error", err)
		return
	}
	pipelines, preferred, err := characters.Pipelines(raw)
	if err != nil {
		a.log.Warn("characters: the places stay as they were", "error", err)
		return
	}
	states := map[string]string{}
	for _, s := range watch.States() {
		states[s.EntityID] = s.State
	}
	places, problems := characters.Places(selects, states, pipelines, preferred, characters.Agents(snap))
	for _, problem := range problems {
		a.log.Warn("characters: a satellite's assistant is not known; it counts for no character", "problem", problem)
	}
	a.places.set(places)
	a.log.Info("characters: places read", "satellites", len(places), "pipelines", len(pipelines))
}

// characterOfSatellite is the character that words what is said unasked at
// a satellite, by its entity or device id (docs/spec/characters.md,
// decision 3): its name and persona; "" for Mira, or when its place is not
// known.
func (a *app) characterOfSatellite(satellite string) (name, persona string) {
	device := satellite
	if a.structure != nil {
		if e, ok := a.structure.Snapshot().Entities[satellite]; ok {
			device = e.DeviceID
		}
	}
	id := a.places.At(device)
	if id == characters.Mira {
		return "", ""
	}
	for _, c := range a.liveConfig().Characters {
		if c.ID == id {
			return c.Name, c.Persona
		}
	}
	return "", ""
}

// pageLang is the language the page asks in ("" or unknown: Mira's).
func (a *app) pageLang(lang string) i18n.Lang {
	if lang == "" {
		return a.lang
	}
	return i18n.Of(lang)
}

// startPersona is the persona's starting text (docs/spec/characters.md,
// decision 13).
func (a *app) startPersona(lang string) string { return prompt.StartPersona(a.pageLang(lang)) }

// characterStart is the persona a new character starts with (decision 15):
// its template and the others where they stand now.
func (a *app) characterStart(lang, name, template string) (string, error) {
	snap := structure.Snapshot{}
	if a.structure != nil {
		snap = a.structure.Snapshot()
	}
	return characters.StartText(a.pageLang(lang), name, template, a.liveConfig().Characters, a.places.All(), snap)
}

// telegramBots are Home Assistant's Telegram bots, for the page and the
// check of the characters' bots (docs/spec/characters.md, decision 18).
func (a *app) telegramBots(ctx context.Context) ([]characters.Bot, error) {
	if a.ha == nil {
		return nil, errors.New("no connection to Home Assistant")
	}
	raw, err := a.ha.Call(ctx, characters.BotsRequest)
	if err != nil {
		return nil, fmt.Errorf("reading Home Assistant's Telegram bots: %w", err)
	}
	return characters.Bots(raw)
}

// checkCharacterBots logs every character whose Telegram bot Home Assistant
// does not have: nothing reaches it on Telegram (docs/spec/characters.md,
// Error paths). Nothing is read when no character names a bot.
func (a *app) checkCharacterBots(ctx context.Context) error {
	chars := a.liveConfig().Characters
	if len(characters.UnknownBots(chars, nil)) == 0 {
		return nil
	}
	bots, err := a.telegramBots(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err() // the service stops
		}
		a.log.Warn("characters: the Telegram bots are not checked this time", "error", err)
		return nil
	}
	for _, c := range characters.UnknownBots(chars, bots) {
		a.log.Warn("characters: the Telegram bot of a character is no bot in Home Assistant; nothing reaches it on Telegram",
			"character", c.ID, "telegram_bot", c.TelegramBot, "bots", len(bots))
	}
	return nil
}
