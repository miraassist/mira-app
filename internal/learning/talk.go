package learning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// Judge asks the agent talking_point.check one question with a JSON answer.
type Judge interface {
	Ask(ctx context.Context, system, instruction string, schema json.RawMessage) (string, error)
}

// Talk gives a voice turn its talking point and hears whether the answer
// brought it up (docs/spec/getting-to-know.md, decisions 5, 6, 28).
type Talk struct {
	Store *store.Store
	Judge Judge
	Now   func() time.Time
	Loc   *time.Location
	Lang  i18n.Lang
	// Quiet says whether a time is in the quiet hours: no talking point then.
	Quiet func(time.Time) bool
	Log   *slog.Logger

	wg sync.WaitGroup
}

// Due is the talking point for a voice turn of person now: none in the quiet
// hours, none for a person who switched them quiet, none when one was brought
// up today. A talking point that cannot be read leaves a warning; the turn
// goes on without one.
func (t *Talk) Due(ctx context.Context, person string) (string, string, bool) {
	now := t.Now().In(t.Loc)
	if t.Quiet != nil && t.Quiet(now) {
		return "", "", false
	}
	quiet, err := t.Store.PersonQuiet(ctx, person)
	if err != nil {
		t.Log.Warn("talking points: could not read whether the person is quiet; the turn goes on without one", "person", person, "error", err)
		return "", "", false
	}
	if quiet {
		return "", "", false
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, t.Loc)
	tp, ok, err := t.Store.DueTalkingPoint(ctx, person, now, start)
	if err != nil {
		t.Log.Warn("talking points: could not be read; the turn goes on without one", "person", person, "error", err)
		return "", "", false
	}
	if !ok {
		return "", "", false
	}
	return tp.ID, tp.Line, true
}

// Answered checks in the background whether the answer brought the talking
// point up; the turn does not wait.
func (t *Talk) Answered(ctx context.Context, id, line, answer string) {
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		_ = t.Check(ctx, id, line, answer)
	}()
}

// Wait waits for the checks on their way (at the service's stop, and in tests).
func (t *Talk) Wait() { t.wg.Wait() }

var checkSchema = json.RawMessage(`{"type":"object","properties":{"raised":{"type":"boolean"}},"required":["raised"]}`)

// Check asks talking_point.check whether the answer brought the talking point
// up and, when it did, marks it (decision 28). A failed check leaves the
// talking point open, with a warning: at worst it is asked a second time.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (t *Talk) Check(ctx context.Context, id, line, answer string) error {
	tx := i18n.PickIn(ctx, checkCatalog, t.Lang)
	raw, err := t.Judge.Ask(ctx, tx.system, fmt.Sprintf(tx.instruction, line, answer), checkSchema)
	if err != nil {
		t.Log.Warn("talking point check failed; it stays open and stands in the next turn", "talking_point", id, "error", err)
		return err
	}
	var out struct {
		Raised *bool `json:"raised"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out.Raised == nil {
		t.Log.Warn("talking point check: the answer has no raised; it stays open", "talking_point", id, "answer", excerpt.Of(raw), "error", err)
		return fmt.Errorf("unusable answer %q", excerpt.Of(raw))
	}
	if !*out.Raised {
		t.Log.Info("talking point not brought up; it stays open", "talking_point", id)
		return nil
	}
	if err := t.Store.RaiseTalkingPoint(ctx, id); err != nil && !errors.Is(err, store.ErrNotFound) {
		t.Log.Warn("talking point brought up, but not marked; it stays open", "talking_point", id, "error", err)
		return err
	}
	t.Log.Info("talking point brought up", "talking_point", id)
	return nil
}

type checkTexts struct{ system, instruction string }

var checkCatalog = map[i18n.Lang]checkTexts{
	i18n.DE: {
		system: "Du beurteilst genau eine Frage über eine Antwort einer Sprachassistentin. Antworte nur mit JSON.",
		instruction: "Die Assistentin wollte bei passender Gelegenheit diesen Gesprächspunkt ansprechen:\n%s\n\n" +
			"Ihre Antwort war:\n„%s“\n\nHat die Antwort diesen Gesprächspunkt angesprochen, etwa mit einer Frage dazu? " +
			"Antworte mit {\"raised\": true} oder {\"raised\": false}.",
	},
	i18n.EN: {
		system: "You judge exactly one question about an answer of a voice assistant. Answer only with JSON.",
		instruction: "The assistant wanted to bring up this talking point when it fits:\n%s\n\n" +
			"Its answer was:\n\"%s\"\n\nDid the answer bring this talking point up, for example with a question about it? " +
			"Answer with {\"raised\": true} or {\"raised\": false}.",
	},
	i18n.IT: {
		system: "Valuti esattamente una domanda su una risposta di un'assistente vocale. Rispondi solo con JSON.",
		instruction: "L'assistente voleva sollevare questo argomento di conversazione quando fosse stato opportuno:\n%s\n\n" +
			"La sua risposta è stata:\n\"%s\"\n\nLa risposta ha sollevato questo argomento, per esempio con una domanda al riguardo? " +
			"Rispondi con {\"raised\": true} o {\"raised\": false}.",
	},
}
