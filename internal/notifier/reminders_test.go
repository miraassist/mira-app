package notifier

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/store"
)

// Tests for docs/spec/messages.md, Sender and receiver: who sees which
// reminders, and what one sent.

// scheduled schedules a reminder in an hour; sender "" is nobody's.
func (e *env) scheduled(id string, receiver store.Receiver, sender string, mutate func(*store.Message)) {
	e.t.Helper()
	m := store.Message{ID: id, Kind: store.KindReminder, Source: store.SourceReminder, Importance: 2,
		Receiver: receiver, Sender: sender, Spoken: "Erinnerung " + id, DeliverAt: e.clk.Now().Add(time.Hour)}
	if mutate != nil {
		mutate(&m)
	}
	if _, err := e.st.ScheduleMessage(context.Background(), m); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) reminders(area string, receiver store.Receiver) ([]string, []string) {
	e.t.Helper()
	list, others, err := e.n.Reminders(context.Background(), area, receiver)
	if err != nil {
		e.t.Fatal(err)
	}
	var ids []string
	for _, m := range list {
		ids = append(ids, m.ID)
	}
	return ids, others
}

func (e *env) sent(person string, scheduled bool) []string {
	e.t.Helper()
	list, err := e.n.Sent(context.Background(), person, scheduled)
	if err != nil {
		e.t.Fatal(err)
	}
	var ids []string
	for _, m := range list {
		ids = append(ids, m.ID)
	}
	return ids
}

func TestMS52_AnUnknownVoiceGetsAnotherPersonsReminderOnlyAsTheRoutesAllow(t *testing.T) {
	e := newEnv(t, withAnna)
	// Given reminders for the house and for Anna, Anna away
	e.ha.set("person.anna", "not_home", nil)
	e.ha.set("person.ben", "home", nil)
	e.scheduled("house", store.ReceiverHouse, "", nil)
	e.scheduled("anna", "anna", "person:anna", func(m *store.Message) { m.DeliverAt = m.DeliverAt.Add(time.Minute) })
	// When reminder_list runs at the kitchen's satellite without a recognised speaker
	// Then the house's is listed, Anna's not
	if got, _ := e.reminders("kueche", ""); !slices.Equal(got, []string{"house"}) {
		t.Errorf("Anna away: %v", got)
	}
	// And once Anna is home hers is listed too, as it would be spoken there
	e.ha.set("person.anna", "home", nil)
	if got, _ := e.reminders("kueche", ""); !slices.Equal(got, []string{"house", "anna"}) {
		t.Errorf("Anna home: %v", got)
	}
}

func TestMS53_ARecognisedSpeakerGetsTheirOwnAndTheHousesTheOthersOnlyNamed(t *testing.T) {
	e := newEnv(t, withAnna)
	e.ha.set("person.anna", "home", nil)
	e.ha.set("person.ben", "home", nil)
	// Given reminders for the house, for Anna and for Ben, the routes allowing both in the kitchen
	e.scheduled("ben", "ben", "", func(m *store.Message) { m.DeliverAt = m.DeliverAt.Add(time.Minute) })
	e.scheduled("house", store.ReceiverHouse, "", func(m *store.Message) { m.DeliverAt = m.DeliverAt.Add(2 * time.Minute) })
	e.scheduled("anna", "anna", "", func(m *store.Message) { m.DeliverAt = m.DeliverAt.Add(3 * time.Minute) })
	// When reminder_list runs at the kitchen's satellite with Anna recognised
	got, others := e.reminders("kueche", "anna")
	// Then the house's and Anna's are listed, by delivery time, and Ben is only named
	if !slices.Equal(got, []string{"house", "anna"}) || !slices.Equal(others, []string{"ben"}) {
		t.Errorf("listed %v, named %v", got, others)
	}
}

func TestMS54_APersonsOwnChatListsTheHousesAndThePersonsOwnReminders(t *testing.T) {
	e := newEnv(t, withAnna)
	// Given reminders for the house, for Anna and for Ben, nobody at home
	e.scheduled("house", store.ReceiverHouse, "", nil)
	e.scheduled("anna", "anna", "", func(m *store.Message) { m.DeliverAt = m.DeliverAt.Add(time.Minute) })
	e.scheduled("ben", "ben", "", nil)
	// When reminder_list runs in Anna's chat
	// Then the house's and Anna's are listed, Ben's not
	if got, others := e.reminders("", "anna"); !slices.Equal(got, []string{"house", "anna"}) || len(others) != 0 {
		t.Errorf("listed %v, named %v", got, others)
	}
}

func TestMS55_WithoutARoomOrAPersonOnlyTheHousesRemindersAreListed(t *testing.T) {
	e := newEnv(t, withAnna)
	// Given reminders for the house and for Anna
	e.scheduled("house", store.ReceiverHouse, "", nil)
	e.scheduled("anna", "anna", "", nil)
	// When reminder_list runs in an agent's run
	// Then only the house's is listed
	if got, _ := e.reminders("", ""); !slices.Equal(got, []string{"house"}) {
		t.Errorf("listed %v", got)
	}
}

func TestMS57_TheSenderSeesWhatTheySentToAnotherPerson(t *testing.T) {
	e := newEnv(t, withAnna)
	// Given Anna set a reminder for Ben, one for herself, and sent Ben a message
	e.scheduled("for-ben", "ben", "person:anna", nil)
	e.scheduled("for-herself", "anna", "person:anna", nil)
	e.scheduled("bens", "ben", "person:ben", nil)
	e.message("msg-ben", 2, func(m *store.Message) { m.Receiver = "ben"; m.Sender = "person:anna" })
	// When reminder_list runs in Anna's chat
	// Then Anna's reminder for Ben is among what she sent; her own is hers as receiver
	if got := e.sent("anna", true); !slices.Equal(got, []string{"for-ben"}) {
		t.Errorf("sent reminders: %v", got)
	}
	if got := e.sent("anna", false); !slices.Equal(got, []string{"msg-ben"}) {
		t.Errorf("sent messages: %v", got)
	}
	// A turn without a person has sent nothing
	if got := e.sent("", true); len(got) != 0 {
		t.Errorf("nobody's: %v", got)
	}
}
