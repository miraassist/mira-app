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
	"github.com/miraassist/mira-app/internal/tasks"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// The offer of a routine (docs/spec/routines.md, steps 4 and 5): after the
// nightly job, one routine a day gets its task written by code from the
// night's draft, saved as one of Mira's tasks switched off, and an entry
// that offers it in the night's words: what the person does, what Mira
// would do and why (decisions 2 and 3); a yes switches the task on, a no deletes it and is kept
// (decision 8).

// FieldRoutine is the offer thread's field with the routine's key.
const FieldRoutine = "routine"

// routineOfferTime is how long an offer's entry stays (decision 2).
const routineOfferTime = 12 * time.Hour

// routineTasks is what the offer needs: the house its conditions are
// written with, and of Mira's tasks (tasks.Manager) saving switched off,
// switching on and deleting.
type routineTasks interface {
	House(ctx context.Context) (routines.House, error)
	SaveOff(ctx context.Context, d tasks.Draft) (string, error)
	Enable(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

// managerTasks are Mira's tasks as the offer uses them.
type managerTasks struct {
	m     *tasks.Manager
	house func(ctx context.Context) (routines.House, error)
}

func (t managerTasks) House(ctx context.Context) (routines.House, error) { return t.house(ctx) }

// SaveOff saves the task with the integration's check and the label "Mira"
// and switches it off at once; one that cannot be switched off is deleted
// again.
func (t managerTasks) SaveOff(ctx context.Context, d tasks.Draft) (string, error) {
	id := tasks.NewAutomationID()
	if err := t.m.SaveDraft(ctx, id, d); err != nil {
		return "", err
	}
	if err := t.m.SetEnabled(ctx, id, false); err != nil {
		if derr := t.m.Delete(ctx, id); derr != nil {
			return "", fmt.Errorf("switching the task %s off: %w; deleting it again: %w", id, err, derr)
		}
		return "", fmt.Errorf("switching the task %s off: %w; it is deleted again", id, err)
	}
	return id, nil
}

func (t managerTasks) Enable(ctx context.Context, id string) error {
	return t.m.SetEnabled(ctx, id, true)
}
func (t managerTasks) Delete(ctx context.Context, id string) error { return t.m.Delete(ctx, id) }

// offerTasks are the tasks the offer works with: a test's, else Mira's.
func (a *app) offerTasks() (routineTasks, error) {
	if a.routineTaskHooks != nil {
		return a.routineTaskHooks, nil
	}
	if a.tasks == nil || a.ha == nil {
		return nil, errors.New("no tasks or no connection to Home Assistant")
	}
	return managerTasks{m: a.tasks, house: a.routineHouse}, nil
}

// offerable says whether a routine may be offered: no answer, no task
// waiting for one, found by the last search (decision 23), and found again
// since it was last offered (decision 8).
func offerable(r store.FoundRoutine, searched time.Time) bool {
	return !searched.IsZero() && !r.FoundAt.Before(searched) && r.Answer == "" && r.Automation == "" && (r.OfferedAt.IsZero() || r.FoundAt.After(r.OfferedAt))
}

func routineDraft(r store.FoundRoutine) (routines.Draft, error) {
	var d routines.Draft
	if err := json.Unmarshal([]byte(r.Draft), &d); err != nil {
		return d, fmt.Errorf("the draft of the routine %s %q: %w", r.Key, excerpt.Of(r.Draft), err)
	}
	return d, nil
}

// afterJob is what follows a skill's job: after the nightly search of
// routine-anbieten, the routines of entities gone are dropped, the tasks of
// offers nobody answered are deleted, and one routine is offered.
func (a *app) afterJob(ctx context.Context, skill string) {
	if skill != RoutineSkill {
		return
	}
	tk, err := a.offerTasks()
	if err != nil {
		a.log.Warn("routines: no tasks; nothing offered tonight", "error", err)
		return
	}
	found, err := a.store.Routines(ctx)
	if err != nil {
		a.log.Warn("routines: could not read the routines found; nothing offered tonight", "error", err)
		return
	}
	now := a.store.Now()
	found = a.dropGoneRoutines(ctx, tk, found)
	a.dropUnanswered(ctx, tk, found, now)
	a.offerRoutine(ctx, tk, now)
}

// dropGoneRoutines deletes the routines whose entity is gone from Home
// Assistant, with a task waiting for their answer (decision 16).
func (a *app) dropGoneRoutines(ctx context.Context, tk routineTasks, found []store.FoundRoutine) []store.FoundRoutine {
	if a.structure == nil {
		return found
	}
	entities := a.structure.Snapshot().Entities
	if len(entities) == 0 {
		return found // no registry read yet: nothing is known to be gone
	}
	var kept []store.FoundRoutine
	for _, r := range found {
		if _, ok := entities[r.Entity]; ok {
			kept = append(kept, r)
			continue
		}
		if r.Automation != "" && r.Answer == "" {
			if err := tk.Delete(ctx, r.Automation); err != nil {
				a.log.Warn("routines: the task of a routine whose entity is gone could not be deleted; tried again next night",
					"routine", r.Key, "automation", r.Automation, "error", err)
				kept = append(kept, r)
				continue
			}
		}
		if err := a.store.DeleteRoutine(ctx, r.Key); err != nil {
			a.log.Warn("routines: a routine whose entity is gone could not be deleted; tried again next night", "routine", r.Key, "error", err)
			kept = append(kept, r)
			continue
		}
		a.log.Info("routines: a routine deleted, its entity is gone", "routine", r.Key)
	}
	return kept
}

// dropUnanswered deletes the switched-off tasks of offers nobody answered
// in their 12 hours (decision 8).
func (a *app) dropUnanswered(ctx context.Context, tk routineTasks, found []store.FoundRoutine, now time.Time) {
	for _, r := range found {
		if r.Answer != "" || r.Automation == "" || now.Before(r.OfferedAt.Add(routineOfferTime)) {
			continue
		}
		if err := tk.Delete(ctx, r.Automation); err != nil {
			a.log.Warn("routines: the task of an unanswered offer could not be deleted; it stays switched off, tried again next night",
				"routine", r.Key, "automation", r.Automation, "error", err)
			continue
		}
		if err := a.store.RoutineTaskGone(ctx, r.Key); err != nil {
			a.log.Warn("routines: an unanswered offer's task is deleted but not noted", "routine", r.Key, "error", err)
			continue
		}
		a.log.Info("routines: an offer nobody answered; its task deleted", "routine", r.Key, "automation", r.Automation)
	}
}

// offerRoutine offers the oldest offerable routine, unless one was offered
// today (decision 2): its task written and saved switched off, its thread,
// its entry. A routine whose task the code cannot write is kept as cannot
// and the next is tried; one whose task cannot be saved waits for the next
// night, and the next is tried.
func (a *app) offerRoutine(ctx context.Context, tk routineTasks, now time.Time) {
	last, err := a.store.LastRoutineOffer(ctx)
	if err != nil {
		a.log.Warn("routines: could not read the last offer; nothing offered tonight", "error", err)
		return
	}
	if !last.IsZero() && last.In(time.Local).Format("2006-01-02") == now.In(time.Local).Format("2006-01-02") {
		a.log.Info("routines: a routine was offered today; the next waits for tomorrow")
		return
	}
	found, err := a.store.Routines(ctx)
	if err != nil {
		a.log.Warn("routines: could not read the routines found; nothing offered tonight", "error", err)
		return
	}
	searched := a.routineNight.searchedAt()
	var house *routines.House
	for _, r := range found {
		if !offerable(r, searched) {
			continue
		}
		d, err := routineDraft(r)
		if err != nil {
			a.log.Warn("routines: a routine not offered", "error", err)
			continue
		}
		if house == nil {
			h, err := tk.House(ctx)
			if err != nil {
				a.log.Warn("routines: the house could not be read; nothing offered tonight", "error", err)
				return
			}
			house = &h
		}
		title := a.entityName(r.Entity)
		cfg, err := routines.Task(r.Entity, r.Action, title, d, *house)
		if err != nil {
			a.log.Warn("routines: no task can be written for a routine; it is not offered again", "routine", r.Key, "reason", err)
			if err := a.store.RoutineAnswered(ctx, r.Key, store.RoutineCannot); err != nil {
				a.log.Warn("routines: could not keep that a routine cannot be a task; tried again next night", "routine", r.Key, "error", err)
			}
			continue
		}
		task := tasks.Draft{Title: title, Summary: a.routineSummary(d), Automation: cfg}
		if a.postRoutineOffer(ctx, tk, r, d, task, now) {
			return
		}
	}
}

// entityName is an entity's name in Home Assistant, else its id.
func (a *app) entityName(id string) string {
	if a.structure != nil {
		if name := a.structure.Snapshot().EntityLabel[id]; name != "" {
			return name
		}
	}
	return id
}

// routineSummary says when the task switches, for the task's summary on
// Mira's page of tasks.
func (a *app) routineSummary(d routines.Draft) string {
	t := i18n.Pick(routineOfferTexts, a.lang)
	var when string
	switch d.Trigger.Kind {
	case "time":
		when = fmt.Sprintf(t.at, d.Trigger.Time)
	case "sun":
		when = fmt.Sprintf(t.sun, d.Trigger.Offset, d.Trigger.Sun)
	case "event":
		id, state, _ := strings.Cut(strings.TrimPrefix(d.Trigger.Event, "user "), " → ")
		when = fmt.Sprintf(t.event, a.entityName(id), state)
	}
	switch d.Days {
	case "", "daily":
	case "workdays":
		when += t.workdays
	case "weekends":
		when += t.weekends
	default:
		when += fmt.Sprintf(t.weekdays, d.Days)
	}
	return when + "."
}

// postRoutineOffer saves the task switched off and makes the thread and the
// entry; false when it could not, with what was made undone.
func (a *app) postRoutineOffer(ctx context.Context, tk routineTasks, r store.FoundRoutine, d routines.Draft, task tasks.Draft,
	now time.Time) bool {
	if a.threads == nil {
		a.log.Warn("routines: no threads; the routine waits", "routine", r.Key)
		return false
	}
	id, err := tk.SaveOff(ctx, task)
	if err != nil {
		a.log.Warn("routines: the routine's task could not be saved switched off; it waits for the next night", "routine", r.Key, "error", err)
		return false
	}
	undo := func(step string, err error) {
		a.log.Warn("routines: the offer could not be made; its task is deleted again, the routine waits for the next night",
			"routine", r.Key, "step", step, "error", err)
		if err := tk.Delete(ctx, id); err != nil {
			a.log.Warn("routines: the task of a failed offer could not be deleted; it stays switched off", "automation", id, "error", err)
		}
	}
	th, err := a.threads.StartAt(ctx, threads.Begin{Target: RoutineSkill, Person: r.Person, Request: d.Wording,
		Fields: map[string]string{FieldRoutine: r.Key}})
	if err != nil {
		undo("thread", err)
		return false
	}
	receiver := store.PersonReceiver(r.Person)
	if receiver == "" {
		receiver = store.ReceiverHouse
	}
	spoken := fmt.Sprintf(i18n.Pick(routineOfferTexts, a.lang).entry, d.Wording, d.Proposal)
	if _, _, err := a.store.PutMessage(ctx, store.Message{
		ID: ulid.Make().String(), Kind: store.KindSimple, Source: store.SourceTask,
		DedupeKey: "routine:" + r.Key, Importance: 1, Receiver: receiver, Spoken: spoken, ThreadID: th.ID,
		ExpiresAt: now.Add(routineOfferTime),
	}); err != nil {
		if cerr := a.threads.CancelThread(ctx, th.ID); cerr != nil {
			a.log.Warn("routines: the thread of a failed offer could not be cancelled; it ends at its time", "thread", th.ID, "error", cerr)
		}
		undo("entry", err)
		return false
	}
	if err := a.store.RoutineOffered(ctx, r.Key, th.ID, id, now); err != nil {
		a.log.Warn("routines: the offer is out but not noted; its task stays switched off", "routine", r.Key, "automation", id, "error", err)
		return true
	}
	a.log.Info("routines: a routine offered", "routine", r.Key, "receiver", receiver, "thread", th.ID, "automation", id)
	return true
}

// currentOffer is the offer the turn answers: the turn's thread of
// routine-anbieten, else the open offer of the key, taken up for the turn.
func (a *app) currentOffer(ctx context.Context, inv tools.Invocation, key string) (store.FoundRoutine, store.Thread, error) {
	t := i18n.Pick(routineOfferTexts, a.lang)
	if a.threads == nil {
		return store.FoundRoutine{}, store.Thread{}, errors.New("no threads")
	}
	th, ok := a.threads.TurnThreadOf(ctx, inv, RoutineSkill)
	if !ok || (key != "" && th.Fields[FieldRoutine] != key) {
		if key == "" {
			return store.FoundRoutine{}, store.Thread{}, errors.New(t.noOffer)
		}
		id, ok, err := a.threads.TakeItem(ctx, inv, RoutineSkill, FieldRoutine, key)
		if err != nil {
			return store.FoundRoutine{}, store.Thread{}, err
		}
		if !ok {
			return store.FoundRoutine{}, store.Thread{}, errors.New(t.noOffer)
		}
		if th, err = a.store.GetThread(ctx, id); err != nil {
			return store.FoundRoutine{}, store.Thread{}, err
		}
	}
	r, err := a.store.Routine(ctx, th.Fields[FieldRoutine])
	if err != nil {
		return r, th, fmt.Errorf("the routine %q of the offer: %w", th.Fields[FieldRoutine], err)
	}
	if r.Automation == "" || r.Answer != "" {
		return r, th, errors.New(t.noOffer)
	}
	return r, th, nil
}

// routineAnswerTools are the answers to an offer (RO-10): routine_accept
// switches the task on and ends the offer as done; routine_decline deletes
// it, keeps the no and ends the offer.
//
// Their texts follow the turn's language (docs/spec/i18n.md, step 5).
func (a *app) routineAnswerTools() []tools.InternalTool {
	return tools.PerLang(a.lang, a.routineAnswerToolsIn)
}

func (a *app) routineAnswerToolsIn(l i18n.Lang) []tools.InternalTool {
	t := i18n.Pick(routineOfferTexts, l)
	schema := `{"type":"object","properties":{"key":{"type":"string","description":"The routine's key; only when the turn has no offer of its own."}}}`
	answer := func(yes bool) func(context.Context, tools.Invocation) (string, error) {
		return func(ctx context.Context, inv tools.Invocation) (string, error) {
			var in struct {
				Key string `json:"key"`
			}
			if len(inv.Args) > 0 {
				if err := json.Unmarshal(inv.Args, &in); err != nil {
					return "", fmt.Errorf("%q not understood: %w", excerpt.Bytes(inv.Args), err)
				}
			}
			tk, err := a.offerTasks()
			if err != nil {
				return "", err
			}
			r, th, err := a.currentOffer(ctx, inv, strings.TrimSpace(in.Key))
			if err != nil {
				return "", err
			}
			if yes {
				if err := tk.Enable(ctx, r.Automation); err != nil {
					a.log.Warn("routines: the task could not be switched on; the offer stays open", "routine", r.Key, "automation", r.Automation, "error", err)
					return "", fmt.Errorf(t.enableFailed, err)
				}
				if err := a.store.RoutineAnswered(ctx, r.Key, store.RoutineYes); err != nil {
					a.log.Warn("routines: the yes is not noted; the task is on", "routine", r.Key, "error", err)
				}
				a.threads.Finish(ctx, th.ID)
				a.log.Info("routines: an offer accepted, its task switched on", "routine", r.Key, "automation", r.Automation)
				return t.accepted, nil
			}
			if err := tk.Delete(ctx, r.Automation); err != nil {
				a.log.Warn("routines: the task could not be deleted; the offer stays open", "routine", r.Key, "automation", r.Automation, "error", err)
				return "", fmt.Errorf(t.deleteFailed, err)
			}
			if err := a.store.RoutineAnswered(ctx, r.Key, store.RoutineNo); err != nil {
				return "", fmt.Errorf("keeping the no to %s: %w", r.Key, err)
			}
			if err := a.threads.CancelThread(ctx, th.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
				a.log.Warn("routines: the offer's thread could not be ended; it ends at its time", "thread", th.ID, "error", err)
			}
			a.log.Info("routines: an offer declined, its task deleted", "routine", r.Key, "automation", r.Automation)
			return t.declined, nil
		}
	}
	return []tools.InternalTool{
		{Name: "routine_accept", Description: t.acceptDesc, Skill: RoutineSkill, Schema: schema, Run: answer(true)},
		{Name: "routine_decline", Description: t.declineDesc, Skill: RoutineSkill, Schema: schema, Run: answer(false)},
	}
}

type offerTexts struct {
	at, sun, event, workdays, weekends, weekdays, entry                              string
	acceptDesc, declineDesc, accepted, declined, noOffer, enableFailed, deleteFailed string
}

var routineOfferTexts = map[i18n.Lang]offerTexts{
	i18n.DE: {
		at:           "Jeden Tag um %s Uhr",
		sun:          "%d Minuten nach %s",
		event:        "Wenn %s auf %s wechselt",
		workdays:     ", an Arbeitstagen",
		weekends:     ", am Wochenende",
		weekdays:     ", an den Tagen %s",
		entry:        "Mir ist aufgefallen: %s %s Passt das?",
		acceptDesc:   "Ja zum Angebot einer Routine: schaltet die vorbereitete Aufgabe ein und beendet das Angebot.",
		declineDesc:  "Nein zum Angebot einer Routine: löscht die vorbereitete Aufgabe; Mira schlägt diese Routine nie wieder vor.",
		accepted:     "Die Aufgabe ist eingeschaltet. Sag in einem Satz, dass du das ab jetzt machst.",
		declined:     "Die Aufgabe ist gelöscht; Mira schlägt diese Routine nicht wieder vor.",
		noOffer:      "Hier ist kein offenes Angebot einer Routine.",
		enableFailed: "Die Aufgabe ließ sich nicht einschalten: %v",
		deleteFailed: "Die Aufgabe ließ sich nicht löschen: %v",
	},
	i18n.EN: {
		at:           "Every day at %s",
		sun:          "%d minutes after %s",
		event:        "When %s changes to %s",
		workdays:     ", on workdays",
		weekends:     ", at weekends",
		weekdays:     ", on %s",
		entry:        "I noticed: %s %s Is that all right?",
		acceptDesc:   "Yes to a routine's offer: switches the prepared task on and ends the offer.",
		declineDesc:  "No to a routine's offer: deletes the prepared task; Mira never suggests this routine again.",
		accepted:     "The task is on. Say in one sentence that you will do it from now on.",
		declined:     "The task is deleted; Mira will not suggest this routine again.",
		noOffer:      "There is no open offer of a routine here.",
		enableFailed: "The task could not be switched on: %v",
		deleteFailed: "The task could not be deleted: %v",
	},
	i18n.IT: {
		at:           "Ogni giorno alle %s",
		sun:          "%d minuti dopo %s",
		event:        "Quando %s passa a %s",
		workdays:     ", nei giorni feriali",
		weekends:     ", nel fine settimana",
		weekdays:     ", di %s",
		entry:        "Ho notato una cosa: %s %s Va bene così?",
		acceptDesc:   "Sì all'offerta di una routine: attiva il compito preparato e chiude l'offerta.",
		declineDesc:  "No all'offerta di una routine: elimina il compito preparato; Mira non propone mai più questa routine.",
		accepted:     "Il compito è attivo. Di' in una frase che d'ora in poi lo farai tu.",
		declined:     "Il compito è stato eliminato; Mira non proporrà più questa routine.",
		noOffer:      "Qui non c'è nessuna offerta aperta di una routine.",
		enableFailed: "Non è stato possibile attivare il compito: %v",
		deleteFailed: "Non è stato possibile eliminare il compito: %v",
	},
}
