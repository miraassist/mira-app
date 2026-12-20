package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/excerpt"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/phone"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/ui"
	"github.com/miraassist/mira-app/internal/urgentcall"
)

// Calls for urgent messages through Mira FRITZ!Box's line
// (docs/spec/urgent-calls.md).

// lineCallsSuffix ends the unique id of the line's event entity "Calls"
// (Mira FRITZ!Box 0.6.0, line.md decision 37): <entry_id>_line-calls.
const lineCallsSuffix = "_line-calls"

func (a *app) newUrgentCalls() *urgentcall.Calls {
	return urgentcall.New(urgentcall.Options{
		Clock: a.clock, Log: a.log,
		Line:      a.urgentLine,
		Subscribe: a.subscribeCallEnds,
		Persons: func() []urgentcall.Person {
			var out []urgentcall.Person
			for key, p := range a.persons() {
				out = append(out, urgentcall.Person{Key: key, Name: p.Name})
			}
			return out
		},
		Contacts: func(ctx context.Context) ([]phone.Contact, error) {
			pb, err := a.readPhonebook(ctx)
			return pb.Contacts, err
		},
		Word: func(ctx context.Context, m urgentcall.Message, p urgentcall.Person, lang i18n.Lang) (string, error) {
			return a.notifyCompose(ctx, urgentcall.WordInstruction(lang, p.Name, m.Text), nil)
		},
		Lang: a.langs.ForPerson,
		Call: a.callOut,
		Fire: a.fireUrgent,
		Open: func(ctx context.Context, id string) (bool, error) {
			m, err := a.store.GetMessage(ctx, id)
			if errors.Is(err, store.ErrNotFound) {
				return false, nil
			}
			if err != nil {
				return false, err
			}
			return m.State != store.MessageAcked && m.State != store.MessageExpired, nil
		},
		Pending: func(ctx context.Context) ([]urgentcall.Message, error) {
			list, err := a.store.ListMessages(ctx, store.MessageFilter{States: []string{store.MessageDelivered}})
			if err != nil {
				return nil, err
			}
			var out []urgentcall.Message
			for _, m := range list {
				if m.Kind == store.KindUrgent {
					out = append(out, urgentMessage(m))
				}
			}
			return out, nil
		},
	})
}

func urgentMessage(m store.Message) urgentcall.Message {
	return urgentcall.Message{ID: m.ID, Receiver: m.Receiver.String(), Text: m.Spoken, Delivered: m.DeliveredAt}
}

// urgentLine finds the line's event entity of its calls in the registry, by
// platform and unique id (line.md, decision 37), and that Home Assistant
// has mira_fritz.call.
func (a *app) urgentLine(ctx context.Context) (string, bool, error) {
	if err := a.ha.WaitReady(ctx); err != nil {
		return "", false, err
	}
	entities, err := a.ha.Entities(ctx)
	if err != nil {
		return "", false, err
	}
	i := slices.IndexFunc(entities, func(e haws.Entity) bool {
		return e.Platform == "mira_fritz" && strings.HasPrefix(e.EntityID, "event.") &&
			strings.HasSuffix(string(e.UniqueID), lineCallsSuffix) && e.DisabledBy == ""
	})
	if i < 0 {
		return "", false, nil
	}
	if !a.hasAction(ctx, "mira_fritz", "call") {
		return "", false, nil
	}
	return entities[i].EntityID, true, nil
}

// subscribeCallEnds follows the line's event entity: every call_ended, its
// data from the state's attributes. The handler runs on the read loop and
// only passes it on.
func (a *app) subscribeCallEnds(ctx context.Context, entity string, ended func(urgentcall.End)) (func(), error) {
	return a.ha.SubscribeTrigger(ctx, map[string]any{"trigger": "state", "entity_id": []string{entity}}, func(ev haws.Event) {
		var v haws.TriggerVariables
		if err := json.Unmarshal(ev.Variables, &v); err != nil || v.Trigger.ToState == nil {
			a.log.Warn("a change of the line's calls could not be read; its end is missed", "entity", entity,
				"event", excerpt.Bytes(ev.Variables), "error", err)
			return
		}
		attrs := v.Trigger.ToState.Attributes
		if s, _ := attrs["event_type"].(string); s != "call_ended" {
			return
		}
		e := urgentcall.End{}
		e.CallID, _ = attrs["call_id"].(string)
		e.Direction, _ = attrs["direction"].(string)
		e.Reason, _ = attrs["reason"].(string)
		if f, ok := attrs["seconds"].(float64); ok {
			e.Seconds = int(f)
		}
		ended(e)
	})
}

// callOut is mira_fritz.call with the conversation on (decision 2 of the
// spec: the callee talks with Mira).
func (a *app) callOut(ctx context.Context, number, words string) (urgentcall.Dialed, error) {
	raw, err := a.ha.CallServiceResponse(ctx, "mira_fritz", "call",
		map[string]any{"number": number, "message": words, "conversation": true})
	if err != nil {
		return urgentcall.Dialed{}, err
	}
	var d urgentcall.Dialed
	if err := json.Unmarshal(raw, &d); err != nil {
		return urgentcall.Dialed{}, fmt.Errorf("mira_fritz.call answered %q: %w", excerpt.Bytes(raw), err)
	}
	return d, nil
}

// fireUrgent fires the event for automations of an urgent message still
// open (docs/spec/urgent-calls.md, decisions 12 and 13).
func (a *app) fireUrgent(ctx context.Context, e urgentcall.Event) error {
	return fireUrgent(ctx, a.ha, e)
}

func fireUrgent(ctx context.Context, ha caller, e urgentcall.Event) error {
	_, err := ha.Call(ctx, map[string]any{"type": "fire_event", "event_type": urgentcall.EventUnacknowledged,
		"event_data": map[string]any{"message_id": e.MessageID, "text": e.Text, "receiver": e.Receiver,
			"language": string(e.Language)}})
	return err
}

// urgentProblems are the persons Mira cannot phone, for the repairs.
func (a *app) urgentProblems() []haconv.Problem {
	if a.urgentCalls == nil {
		return nil
	}
	var out []haconv.Problem
	for _, p := range a.urgentCalls.Problems() {
		out = append(out, urgentProblem(p, a.lang))
	}
	return out
}

// urgentProblem is the repair of a person Mira cannot phone: the text in
// Mira's language for an older integration, and the case with its words, so
// the integration writes it in the user's language (docs/spec/urgent-calls.md,
// The repair).
func urgentProblem(p urgentcall.PersonProblem, lang i18n.Lang) haconv.Problem {
	t := i18n.Pick(urgentTexts, lang)
	out := haconv.Problem{Source: "urgent_call", Name: p.Person.Name, Kind: p.Number.Problem}
	switch p.Number.Problem {
	case phone.NoContact:
		out.Text = fmt.Sprintf(t.noContact, p.Person.Name)
	case phone.Several:
		names := strings.Join(p.Number.Names, ", ")
		out.Text = fmt.Sprintf(t.several, p.Person.Name, names)
		out.Args = map[string]string{"names": names}
	default:
		out.Kind = phone.NoNumber
		out.Text = fmt.Sprintf(t.noNumber, p.Person.Name, p.Number.Contact)
		out.Args = map[string]string{"contact": p.Number.Contact}
	}
	return out
}

var urgentTexts = map[i18n.Lang]struct{ noContact, several, noNumber string }{
	i18n.DE: {
		noContact: "Bei einer dringenden Nachricht ruft Mira an, doch für „%s“ steht kein Kontakt im Telefonbuch der FRITZ!Box. Lege dort einen Kontakt mit diesem Namen an.",
		several:   "Bei einer dringenden Nachricht ruft Mira an, doch für „%s“ passen mehrere Kontakte im Telefonbuch der FRITZ!Box (%s). Benenne sie so, dass nur einer passt.",
		noNumber:  "Bei einer dringenden Nachricht ruft Mira an, doch der Kontakt von „%s“ im Telefonbuch der FRITZ!Box („%s“) hat keine Nummer, die man anrufen kann.",
	},
	i18n.EN: {
		noContact: "For an urgent message Mira phones, but there is no contact for \"%s\" in the FRITZ!Box's phone book. Add a contact with that name there.",
		several:   "For an urgent message Mira phones, but several contacts in the FRITZ!Box's phone book fit \"%s\" (%s). Name them so that only one fits.",
		noNumber:  "For an urgent message Mira phones, but the contact of \"%s\" in the FRITZ!Box's phone book (\"%s\") has no number that can be called.",
	},
	i18n.IT: {
		noContact: "Per un messaggio urgente Mira telefona, ma nella rubrica della FRITZ!Box non c'è nessun contatto per «%s». Aggiungi lì un contatto con questo nome.",
		several:   "Per un messaggio urgente Mira telefona, ma nella rubrica della FRITZ!Box più contatti corrispondono a «%s» (%s). Rinominali in modo che ne corrisponda uno solo.",
		noNumber:  "Per un messaggio urgente Mira telefona, ma il contatto di «%s» nella rubrica della FRITZ!Box («%s») non ha un numero che si possa chiamare.",
	},
}

// callNote is the note a turn of an urgent call's conversation gets.
func (a *app) callNote(conversationID string) string {
	if a.urgentCalls == nil {
		return ""
	}
	return a.urgentCalls.Note(conversationID)
}

// urgentCallsView is each person's contact for an urgent call, for the page
// (docs/spec/urgent-calls.md, The person's number on the page).
func (a *app) urgentCallsView(ctx context.Context) any {
	out := ui.UrgentCalls{Persons: []ui.UrgentPhone{}}
	if a.urgentCalls == nil {
		return out
	}
	numbers, line, err := a.urgentCalls.Numbers(ctx)
	out.Line = line
	if err != nil {
		a.log.Warn("could not read the phone book for the page's urgent calls", "error", err)
		out.Error = err.Error()
		return out
	}
	for key, p := range a.persons() {
		n, ok := numbers[key]
		if !ok {
			continue
		}
		out.Persons = append(out.Persons, ui.UrgentPhone{Key: key, Name: p.Name, Contact: n.Contact, Mobile: n.Mobile,
			Problem: n.Problem, Names: n.Names})
	}
	slices.SortFunc(out.Persons, func(x, y ui.UrgentPhone) int { return strings.Compare(x.Name, y.Name) })
	return out
}
