package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

func reminderTools(t *testing.T) (map[string]InternalTool, *store.Store, time.Time) {
	t.Helper()
	now := time.Date(2026, 10, 15, 18, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	persons := map[string]config.Person{"ben": {Name: "Ben"}, "anna": {Name: "Anna"}}
	byName := map[string]InternalTool{}
	for _, it := range Reminders(ReminderOptions{Lang: i18n.DE, Store: st, Clock: func() time.Time { return now },
		Location: time.UTC, Persons: func() map[string]config.Person { return persons },
		// The tools' own test sees every reminder; who may see which is the
		// notifier's (internal/notifier, MS-52 to MS-57).
		Choice: func(ctx context.Context, _ Invocation) (Listing, error) {
			all, err := st.ScheduledMessages(ctx, time.Time{})
			return Listing{Messages: all}, err
		}}) {
		byName[it.Name] = it
	}
	return byName, st, now
}

func run(t *testing.T, it InternalTool, inv Invocation, args string) (string, error) {
	t.Helper()
	inv.Args = json.RawMessage(args)
	return it.Run(context.Background(), inv)
}

func TestReminderSet(t *testing.T) {
	tl, st, now := reminderTools(t)
	set := tl[ToolReminderSet]
	voice := Invocation{Channel: config.ChannelVoice, SessionKey: "voice:v1"}
	st.UpsertSession(context.Background(), store.Session{Key: "voice:v1", Channel: "voice", ConversationID: "v1", AreaID: "kueche", DeviceID: "dev-essen"}, time.Hour)

	out, err := run(t, set, voice, `{"text":"Nudeln abgießen","in_minutes":10}`)
	if err != nil || !strings.Contains(out, "Donnerstag, 15. Oktober 2026, 18:10 Uhr") {
		t.Fatalf("timer: %q %v", out, err)
	}
	if _, err := run(t, set, Invocation{Channel: config.ChannelTelegram, SessionKey: "telegram:42", Person: "ben"}, `{"text":"Müll","at":"2026-10-16 19:00"}`); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, set, voice, `{"text":"Arzt","at":"2026-10-17T08:30","for":"Anna"}`); err != nil {
		t.Fatal(err)
	}
	list, _ := st.ScheduledMessages(context.Background(), time.Time{})
	if len(list) != 3 {
		t.Fatalf("reminders: %+v", list)
	}
	timer, trash, doctor := list[0], list[1], list[2]
	// spoken in the room and at the satellite it was asked at
	if !timer.DeliverAt.Equal(now.Add(10*time.Minute)) || timer.AreaID != "kueche" || timer.OriginDevice != "dev-essen" || timer.Receiver != "house" {
		t.Errorf("timer: %+v", timer)
	}
	if trash.Receiver != "ben" || trash.AreaID != "" {
		t.Errorf("telegram reminder should go to the asking person: %+v", trash)
	}
	if doctor.Receiver != "anna" || doctor.DeliverAt.Hour() != 8 {
		t.Errorf("named person: %+v", doctor)
	}

	for args, want := range map[string]string{
		`{"text":"x","at":"2026-10-15 17:00"}`:                "Vergangenheit",
		`{"text":"x","at":"+1"}`:                              "Zeit nicht verstanden",
		`{"text":"x"}`:                                        "Zeit nicht verstanden",
		`{"text":"x","at":"2026-10-16 08:00","in_minutes":5}`: "either",
		// a person nobody knows: refused, not sent to the asker or the house
		`{"text":"x","at":"2026-10-16 08:00","for":"Bernd"}`: "niemanden namens Bernd",
	} {
		if _, err := run(t, set, voice, args); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", args, err)
		}
	}

	out, _ = run(t, tl[ToolReminderList], voice, `{}`)
	if !strings.Contains(out, "Nudeln abgießen") || !strings.Contains(out, "(Anna)") {
		t.Errorf("list: %s", out)
	}
	if out, err := run(t, tl[ToolReminderCancel], voice, `{"id":"`+timer.ID+`"}`); err != nil || out != "Erinnerung gelöscht." {
		t.Errorf("cancel: %q %v", out, err)
	}
	if _, err := run(t, tl[ToolReminderCancel], voice, `{"id":"`+timer.ID+`"}`); err == nil {
		t.Error("cancelled twice")
	}
}

func TestReminderTextsComplete(t *testing.T) {
	for _, l := range i18n.All {
		for _, it := range Reminders(ReminderOptions{Lang: l}) {
			if it.Description == "" || !json.Valid([]byte(it.Schema)) {
				t.Errorf("%s %s: bad description or schema", l, it.Name)
			}
		}
	}
}

// A message names its sender, goes to the house or a person, and follows the
// receiver's setting whose messages they take (docs/spec/messages.md).
func TestMessageSend(t *testing.T) {
	now := time.Date(2026, 10, 15, 18, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	persons := map[string]config.Person{
		"anna": {Name: "Anna"},
		"ben":  {Name: "Ben", AcceptFrom: config.AcceptPersons},
		"oma":  {Name: "Oma", AcceptFrom: config.AcceptNone},
	}
	var send InternalTool
	for _, it := range Reminders(ReminderOptions{Lang: i18n.DE, Store: st, Clock: func() time.Time { return now },
		Location: time.UTC, Persons: func() map[string]config.Person { return persons },
		AreaName: func(id string) string { return map[string]string{"kueche": "Küche"}[id] }}) {
		if it.Name == ToolMessageSend {
			send = it
		}
	}
	anna := Invocation{Channel: config.ChannelTelegram, Person: "anna"}
	someone := Invocation{Channel: config.ChannelVoice, Area: "kueche"}

	if _, err := run(t, send, anna, `{"to":"Ben","text":"Es wird später."}`); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, send, someone, `{"to":"house","text":"Der Schornsteinfeger kommt um 10"}`); err != nil {
		t.Fatal(err)
	}
	// Ben takes messages from persons only; Oma none at all.
	if _, err := run(t, send, someone, `{"to":"ben","text":"x"}`); err == nil || !strings.Contains(err.Error(), "Ben nimmt nur") {
		t.Errorf("anonymous to ben: %v", err)
	}
	if _, err := run(t, send, anna, `{"to":"oma","text":"x"}`); err == nil || !strings.Contains(err.Error(), "Oma nimmt gerade keine") {
		t.Errorf("to oma: %v", err)
	}
	if _, err := run(t, send, anna, `{"to":"Zoe","text":"x"}`); err == nil {
		t.Error("unknown receiver accepted")
	}
	// With a time it waits until then.
	if _, err := run(t, send, anna, `{"to":"ben","text":"Müll rausbringen","at":"2026-10-16 07:00"}`); err != nil {
		t.Fatal(err)
	}

	msgs, _ := st.ListMessages(context.Background(), store.MessageFilter{States: []string{store.MessagePending}})
	got := map[string]store.Message{}
	for _, m := range msgs {
		got[m.Receiver.String()] = m
	}
	if m := got["ben"]; m.Spoken != "Anna lässt dir ausrichten: Es wird später." || m.Sender != "person:anna" {
		t.Errorf("to ben: %+v", m)
	}
	if m := got["house"]; m.Spoken != "Jemand im Bereich Küche lässt ausrichten: Der Schornsteinfeger kommt um 10." || m.Sender != "area:kueche" {
		t.Errorf("to the house: %+v", m)
	}
	// The room it was left in is kept (it does not wait there at first); a
	// message from Telegram has none.
	if got["house"].OriginArea != "kueche" || got["ben"].OriginArea != "" {
		t.Errorf("origin areas: house %q, ben %q", got["house"].OriginArea, got["ben"].OriginArea)
	}
	scheduled, _ := st.ScheduledMessages(context.Background(), time.Time{})
	if len(scheduled) != 1 || scheduled[0].Receiver != "ben" || scheduled[0].DeliverAt.Hour() != 7 {
		t.Errorf("scheduled: %+v", scheduled)
	}
}

// RC-09 (docs/spec/calculating.md): reminder_set takes a time expression;
// the code works out the time.
func TestRC09_ReminderSetTakesATimeExpression(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 21, 10, 0, 0, loc) // Tuesday
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	tl := map[string]InternalTool{}
	for _, it := range Reminders(ReminderOptions{Lang: i18n.DE, Store: st, Clock: func() time.Time { return now }, Location: loc}) {
		tl[it.Name] = it
	}
	set, inv := tl[ToolReminderSet], Invocation{Channel: config.ChannelTelegram, SessionKey: "telegram:42"}
	for at, want := range map[string]string{
		"+1 07:30": "2026-12-02 07:30", "07:30": "2026-12-02 07:30", "fri 18:00": "2026-12-04 18:00", "+20m": "2026-12-01 21:30",
		"2026-12-24 18:00": "2026-12-24 18:00", "2026-12-24T18:00:00": "2026-12-24 18:00",
	} {
		out, err := run(t, set, inv, `{"text":"Müll","at":"`+at+`"}`)
		if err != nil {
			t.Errorf("at %q: %v", at, err)
			continue
		}
		list, _ := st.ScheduledMessages(context.Background(), time.Time{})
		got := list[len(list)-1]
		if s := got.DeliverAt.In(loc).Format("2006-01-02 15:04"); s != want {
			t.Errorf("at %q is due %s, want %s (%s)", at, s, want, out)
		}
		if err := st.CancelScheduled(context.Background(), got.ID); err != nil {
			t.Fatal(err)
		}
	}
	// A time with a day that has passed stays on it and is refused as past.
	if _, err := run(t, set, inv, `{"text":"Müll","at":"+0 07:30"}`); err == nil || !strings.Contains(err.Error(), "Vergangenheit") {
		t.Errorf("at heute 07:30 at 21:10: %v, want refused as past", err)
	}
	// Not understood: the error names the input and the forms.
	_, err = run(t, set, inv, `{"text":"Müll","at":"morgen früh"}`)
	if err == nil || !strings.Contains(err.Error(), `Zeitangabe "morgen früh" nicht verstanden`) || !strings.Contains(err.Error(), "+Nm") {
		t.Errorf("at \"morgen früh\": %v", err)
	}
}

// The house is the identifier "house"; "Haus" is no receiver (i18n
// decision 18), a person is found by key or name.
func TestResolveReceiverTakesTheHouseByItsIdentifier(t *testing.T) {
	persons := map[string]config.Person{"anna": {Name: "Anna"}}
	for in, want := range map[string]store.Receiver{"": store.ReceiverHouse, "house": store.ReceiverHouse, " House ": store.ReceiverHouse,
		"Haus": "", "household": "", "anna": "anna", "Anna": "anna"} {
		if got := resolveReceiver(in, persons); got != want {
			t.Errorf("resolveReceiver(%q) = %q, want %q", in, got, want)
		}
	}
}

// MS-56 A reminder the asker may not see cannot be cancelled: an id outside
// the choice is answered as an unknown one and the reminder stays.
func TestMS56_AReminderTheAskerMayNotSeeCannotBeCancelled(t *testing.T) {
	now := time.Date(2026, 10, 15, 18, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	if _, err := st.ScheduleMessage(ctx, store.Message{ID: "r-anna", Receiver: store.PersonReceiver("anna"), Spoken: "Zahnarzt",
		Kind: store.KindReminder, DeliverAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	var cancel InternalTool
	for _, it := range Reminders(ReminderOptions{Lang: i18n.DE, Store: st, Clock: func() time.Time { return now },
		Choice: func(context.Context, Invocation) (Listing, error) { return Listing{}, nil }}) {
		if it.Name == ToolReminderCancel {
			cancel = it
		}
	}
	if _, err := run(t, cancel, Invocation{Person: "ben"}, `{"id":"r-anna"}`); err == nil || err.Error() != "keine offene Erinnerung mit dieser id" {
		t.Fatalf("cancelled: %v", err)
	}
	if list, _ := st.ScheduledMessages(ctx, time.Time{}); len(list) != 1 {
		t.Errorf("the reminder is gone: %+v", list)
	}
}

// MS-58 A message the asker may not see cannot be quitted; one the choice
// grants (their own, or the urgent call's in its turn, MS-59) can.
func TestMS58_AMessageTheAskerMayNotSeeCannotBeQuitted(t *testing.T) {
	now := time.Date(2026, 10, 15, 18, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ctx := context.Background()
	m, _, err := st.PutMessage(ctx, store.Message{ID: "m-anna", Receiver: "anna", Spoken: "Paket", Kind: store.KindSimple,
		Importance: 1, Source: store.SourceHATrigger, ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	var granted []store.Message
	ack := MessageAck(i18n.DE, func(context.Context, Invocation) (Listing, error) { return Listing{Messages: granted}, nil }, st)
	if _, err := run(t, ack, Invocation{Person: "ben"}, `{"id":"m-anna"}`); err == nil || err.Error() != "keine Nachricht mit dieser id" {
		t.Fatalf("quitted: %v", err)
	}
	if got, _ := st.GetMessage(ctx, "m-anna"); got.State != store.MessagePending {
		t.Errorf("state %q", got.State)
	}
	granted = []store.Message{m}
	if _, err := run(t, ack, Invocation{}, `{"id":"m-anna"}`); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.GetMessage(ctx, "m-anna"); got.State != store.MessageAcked {
		t.Errorf("state %q", got.State)
	}
}
