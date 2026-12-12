package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// The offer of a routine (docs/spec/routines.md, step 4): a voice routine
// at the end of the turn that repeats it (decision 12), a routine by hand
// in an entry after the nightly job (decision 13); at most one a day in the
// whole house (decision 9).

// FieldRoutine is the offer thread's field with the routine's key.
const FieldRoutine = "routine"

// routineOfferDays is how long an entry of an offer stays (decision 13).
const routineOfferDays = 7

// offeredToday says whether a routine was offered on the local day of now.
func (a *app) offeredToday(ctx context.Context, now time.Time) (bool, error) {
	last, err := a.store.LastRoutineOffer(ctx)
	if err != nil || last.IsZero() {
		return false, err
	}
	return last.In(time.Local).Format("2006-01-02") == now.In(time.Local).Format("2006-01-02"), nil
}

func routineDraft(r store.FoundRoutine) (routines.Draft, error) {
	var d routines.Draft
	if err := json.Unmarshal([]byte(r.Draft), &d); err != nil {
		return d, fmt.Errorf("the draft of the routine %s %q: %w", r.Key, excerpt.Of(r.Draft), err)
	}
	return d, nil
}

// routineHint is the line a turn's switching gets when it repeats a voice
// routine found the night before and not yet offered (RO-07): the same
// entity and action, the routine's person or one of the house's, within its
// moment, and no offer yet today. It opens the skill routine-anbieten in
// the conversation, so routine_offer is there in the next round.
func (a *app) routineHint(ctx context.Context, ts *tools.TurnState, entity, action string, at time.Time) string {
	found, err := a.store.Routines(ctx)
	if err != nil {
		a.log.Warn("routines: could not read the routines found; no offer in this turn", "entity", entity, "error", err)
		return ""
	}
	hhmm := at.In(time.Local).Format("15:04")
	for _, r := range found {
		if r.Entity != entity || r.Action != action || !r.Voice || !r.OfferedAt.IsZero() ||
			(r.Person != "" && r.Person != ts.Person) || !routines.InMoment(r.Moment, r.MomentMinutes, hhmm) {
			continue
		}
		today, err := a.offeredToday(ctx, at)
		if err != nil {
			a.log.Warn("routines: could not read the last offer; no offer in this turn", "routine", r.Key, "error", err)
			return ""
		}
		if today {
			a.log.Info("routines: a turn repeats a routine; an offer was made today, it waits", "routine", r.Key)
			return ""
		}
		d, err := routineDraft(r)
		if err != nil {
			a.log.Warn("routines: no offer in this turn", "error", err)
			return ""
		}
		if err := a.store.AddSessionSkill(ctx, ts.SessionKey, RoutineSkill); err != nil {
			a.log.Warn("routines: could not open the skill for the offer; no offer in this turn", "routine", r.Key, "error", err)
			return ""
		}
		a.log.Info("routines: a turn repeats a routine; the model may offer it", "routine", r.Key, "session", ts.SessionKey)
		return fmt.Sprintf(i18n.Pick(routineOfferTexts, a.lang).hint, d.Wording, r.Key, d.Offer)
	}
	return ""
}

// routineOfferTool is routine_offer: the model offers the routine of its
// turn's line; it starts the offer's thread at the turn's place.
func (a *app) routineOfferTool() tools.InternalTool {
	t := i18n.Pick(routineOfferTexts, a.lang)
	return tools.InternalTool{
		Name: "routine_offer", Description: t.desc, Skill: RoutineSkill,
		Schema: `{"type":"object","properties":{"key":{"type":"string","description":"The routine's key from the line of the switching."}},"required":["key"]}`,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			var in struct {
				Key string `json:"key"`
			}
			if err := json.Unmarshal(inv.Args, &in); err != nil {
				return "", fmt.Errorf("%q not understood: %w", excerpt.Bytes(inv.Args), err)
			}
			r, err := a.store.Routine(ctx, strings.TrimSpace(in.Key))
			if errors.Is(err, store.ErrNotFound) {
				return "", fmt.Errorf("no routine %q was found", in.Key)
			}
			if err != nil {
				return "", err
			}
			if !r.OfferedAt.IsZero() {
				return "", fmt.Errorf("the routine %s was offered already; leave the offer out", r.Key)
			}
			now := a.store.Now()
			if today, err := a.offeredToday(ctx, now); err != nil {
				return "", err
			} else if today {
				return "", errors.New("a routine was offered today already; leave the offer out")
			}
			d, err := routineDraft(r)
			if err != nil {
				return "", err
			}
			if a.threads == nil {
				return "", errors.New("no threads")
			}
			th, err := a.threads.StartHere(ctx, inv, threads.Begin{Target: RoutineSkill, Request: d.Wording,
				Fields: map[string]string{FieldRoutine: r.Key}})
			if err != nil {
				return "", fmt.Errorf("the offer's thread of %s: %w", r.Key, err)
			}
			if err := a.store.RoutineOffered(ctx, r.Key, th.ID, now); err != nil {
				return "", fmt.Errorf("noting the offer of %s: %w", r.Key, err)
			}
			a.log.Info("routines: a routine offered at the end of a turn", "routine", r.Key, "thread", th.ID)
			return fmt.Sprintf(t.offered, d.Offer), nil
		},
	}
}

// offerHandRoutine offers the oldest routine by hand not yet offered, as an
// entry to whose it is, with its thread waiting for the answer (RO-08);
// none when one was offered today (RO-09). It runs after the nightly job.
// What fails leaves a warning, and the routine waits for the next night.
func (a *app) offerHandRoutine(ctx context.Context) {
	now := a.store.Now()
	today, err := a.offeredToday(ctx, now)
	if err != nil {
		a.log.Warn("routines: could not read the last offer; no offer tonight", "error", err)
		return
	}
	if today {
		a.log.Info("routines: an offer was made today; the next waits for tomorrow")
		return
	}
	found, err := a.store.Routines(ctx)
	if err != nil {
		a.log.Warn("routines: could not read the routines found; no offer tonight", "error", err)
		return
	}
	for _, r := range found {
		if r.Voice || !r.OfferedAt.IsZero() {
			continue
		}
		d, err := routineDraft(r)
		if err != nil {
			a.log.Warn("routines: a routine not offered", "error", err)
			continue
		}
		a.postRoutineOffer(ctx, r, d, now)
		return
	}
}

func (a *app) postRoutineOffer(ctx context.Context, r store.FoundRoutine, d routines.Draft, now time.Time) {
	if a.threads == nil {
		a.log.Warn("routines: no threads; the routine waits", "routine", r.Key)
		return
	}
	th, err := a.threads.StartAt(ctx, threads.Begin{Target: RoutineSkill, Person: r.Person, Request: d.Wording,
		Fields: map[string]string{FieldRoutine: r.Key}})
	if err != nil {
		a.log.Warn("routines: the offer's thread could not start; the routine waits for the next night", "routine", r.Key, "error", err)
		return
	}
	receiver := r.Person
	if receiver == "" {
		receiver = store.ReceiverHouse
	}
	spoken := fmt.Sprintf(i18n.Pick(routineOfferTexts, a.lang).entry, d.Wording, d.Offer)
	if _, _, err := a.store.PutMessage(ctx, store.Message{
		ID: ulid.Make().String(), Kind: store.KindSimple, Source: store.SourceTask,
		DedupeKey: "routine:" + r.Key, Importance: 1, Receiver: receiver, Spoken: spoken, ThreadID: th.ID,
		ExpiresAt: now.Add(routineOfferDays * 24 * time.Hour),
	}); err != nil {
		a.log.Warn("routines: the offer's entry could not be kept; its thread is cancelled, the routine waits for the next night",
			"routine", r.Key, "error", err)
		if err := a.threads.CancelThread(ctx, th.ID); err != nil {
			a.log.Warn("routines: the offer's thread could not be cancelled; it ends at its time", "thread", th.ID, "error", err)
		}
		return
	}
	if err := a.store.RoutineOffered(ctx, r.Key, th.ID, now); err != nil {
		a.log.Warn("routines: the offer is out but not noted; it may come again", "routine", r.Key, "error", err)
		return
	}
	a.log.Info("routines: a routine offered in an entry", "routine", r.Key, "receiver", receiver, "thread", th.ID)
}

// afterJob is what follows a skill's job: the nightly search of
// routine-anbieten offers a routine by hand.
func (a *app) afterJob(ctx context.Context, skill string) {
	if skill == RoutineSkill {
		a.offerHandRoutine(ctx)
	}
}

type offerTexts struct{ hint, desc, offered, entry string }

var routineOfferTexts = map[i18n.Lang]offerTexts{
	i18n.DE: {
		hint:    "Routine aus der Nacht: %s Am Ende deiner Antwort darfst du anbieten, sie zu übernehmen: ruf routine_offer mit key %q und stell dann diese Frage: „%s“ Lass das Angebot weg, wenn die Antwort eilt oder etwas anderes offen ist.",
		desc:    "Eine Routine anbieten, die dieser Zug wiederholt: nur mit dem key aus der Zeile nach der Schaltung. Startet den Vorgang des Angebots; danach stellst du die Frage des Angebots.",
		offered: "Angebot begonnen. Stell jetzt am Ende deiner Antwort die Frage: „%s“",
		entry:   "Mir ist aufgefallen: %s %s",
	},
	i18n.EN: {
		hint:    "Routine found last night: %s At the end of your answer you may offer to take it over: call routine_offer with key %q, then ask: \"%s\" Leave the offer out when the answer is hurried or something else is open.",
		desc:    "Offer a routine this turn repeats: only with the key from the line after the switching. Starts the offer's thread; then you ask the offer's question.",
		offered: "Offer started. Now ask at the end of your answer: \"%s\"",
		entry:   "I noticed: %s %s",
	},
}
