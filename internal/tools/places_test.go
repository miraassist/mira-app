package tools

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// placeSend is message_send in a house with the Küche on the Erdgeschoss,
// the Bad with the label Wohnung oben, the Garten without a satellite, and
// the person Anna; a person, a room, a floor and a label are all named
// "Studio" or "Oben" for the order of names.
func placeSend(t *testing.T) (InternalTool, *store.Store) {
	t.Helper()
	now := time.Date(2026, 10, 15, 18, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	snap := structure.Build(structure.Registry{
		Areas: []haws.Area{{AreaID: "kueche", Name: "Küche", FloorID: "erdgeschoss"},
			{AreaID: "bad", Name: "Bad", FloorID: "oben", Labels: []string{"wohnung_oben", "oben_label"}},
			{AreaID: "studio", Name: "Studio", FloorID: "erdgeschoss"}, {AreaID: "garten", Name: "Garten"}},
		Floors: []haws.Floor{{FloorID: "erdgeschoss", Name: "Erdgeschoss"}, {FloorID: "oben", Name: "Oben"}},
		Labels: []haws.Label{{LabelID: "wohnung_oben", Name: "Wohnung oben"}, {LabelID: "oben_label", Name: "Oben"}},
	})
	persons := map[string]config.Person{"anna": {Name: "Anna"}, "studio": {Name: "Studio"}}
	for _, it := range Reminders(ReminderOptions{Lang: i18n.DE, Store: st, Clock: func() time.Time { return now },
		Location: time.UTC, Persons: func() map[string]config.Person { return persons },
		Places: func() places.Places { return places.New([]string{"kueche", "bad", "studio"}, snap) }}) {
		if it.Name == ToolMessageSend {
			return it, st
		}
	}
	t.Fatal("no message_send")
	return InternalTool{}, nil
}

// receiverOf is the receiver of the message whose text has text.
func receiverOf(t *testing.T, st *store.Store, text string) store.Receiver {
	t.Helper()
	list, err := st.ListMessages(context.Background(), store.MessageFilter{States: []string{store.MessagePending}})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range list {
		if strings.Contains(m.Spoken, text) {
			return m.Receiver
		}
	}
	t.Fatalf("no message with %q", text)
	return ""
}

func TestRE11_InConversationToARoom(t *testing.T) {
	send, st := placeSend(t)
	anna := Invocation{Channel: config.ChannelVoice, Person: "anna", Area: "bad"}
	out, err := run(t, send, anna, `{"to":"Küche","text":"Das Essen ist fertig"}`)
	if err != nil || !strings.Contains(out, "Küche") {
		t.Fatalf("to the Küche: %q, %v", out, err)
	}
	list, _ := st.ListMessages(context.Background(), store.MessageFilter{States: []string{store.MessagePending}})
	if len(list) != 1 || list[0].Receiver != "area:kueche" || list[0].Sender != "person:anna" ||
		!strings.Contains(list[0].Spoken, "Anna") {
		t.Fatalf("message: %+v", list)
	}
	if _, err := run(t, send, anna, `{"to":"Wohnung oben","text":"Paket ist da"}`); err != nil {
		t.Fatal(err)
	}
	if got := receiverOf(t, st, "Paket ist da"); got != "label:wohnung_oben" {
		t.Errorf("receiver %q", got)
	}
	if _, err := run(t, send, anna, `{"to":"Gartenhaus","text":"x"}`); err == nil || !strings.Contains(err.Error(), "Gartenhaus") {
		t.Errorf("an unknown name: %v", err)
	}
	if _, err := run(t, send, anna, `{"to":"Garten","text":"x"}`); err == nil || !strings.Contains(err.Error(), "Garten") {
		t.Errorf("an area without a satellite: %v", err)
	}
}

func TestRE12_TheOrderOfNamesInMessageSend(t *testing.T) {
	send, st := placeSend(t)
	anna := Invocation{Channel: config.ChannelTelegram, Person: "anna"}
	if _, err := run(t, send, anna, `{"to":"Studio","text":"Erster Text"}`); err != nil {
		t.Fatal(err)
	}
	if got := receiverOf(t, st, "Erster Text"); got != "studio" {
		t.Errorf("Studio: %q, want the person", got)
	}
	if _, err := run(t, send, anna, `{"to":"Oben","text":"Zweiter Text"}`); err != nil {
		t.Fatal(err)
	}
	if got := receiverOf(t, st, "Zweiter Text"); got != "floor:oben" {
		t.Errorf("Oben: %q, want the floor", got)
	}
}
