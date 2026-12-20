package store

import (
	"context"
	"testing"
)

func TestReceiverKinds(t *testing.T) {
	for r, want := range map[Receiver]struct {
		kind ReceiverKind
		id   string
	}{
		"": {ToHouse, ""}, "house": {ToHouse, ""}, "anna": {ToPerson, "anna"}, "area:kueche": {ToArea, "kueche"},
		"floor:og": {ToFloor, "og"}, "label:wohnung_oben": {ToLabel, "wohnung_oben"}, "street:x": {ToUnknown, ""},
		"area:": {ToUnknown, ""},
	} {
		if r.Kind() != want.kind || r.ID() != want.id {
			t.Errorf("%q: kind %d id %q, want %d %q", r, r.Kind(), r.ID(), want.kind, want.id)
		}
	}
}

func TestRE04_TheSameReceiverGathers(t *testing.T) {
	ctx := context.Background()
	s, _ := newStore(t)
	put := func(id string, to Receiver) Message {
		m, _, err := s.PutMessage(ctx, Message{ID: id, Kind: KindSimple, Source: SourceExternal, Importance: 1, Receiver: to,
			Spoken: "Text " + id})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	first := put("a", AreaReceiver("kueche"))
	second := put("b", AreaReceiver("kueche"))
	floor := put("c", FloorReceiver("erdgeschoss"))
	if second.ID != first.ID {
		t.Errorf("a second text for the Küche is a message of its own (%s, %s)", first.ID, second.ID)
	}
	if floor.ID == first.ID {
		t.Error("a text for the floor joined the Küche's message")
	}
	got, err := s.GetMessage(ctx, first.ID)
	if err != nil || len(got.Entries) != 2 || got.Receiver != "area:kueche" {
		t.Fatalf("the Küche's message: %+v, %v", got, err)
	}
}
