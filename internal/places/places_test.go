package places

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
)

// house is the house of docs/spec/room-receiver.feature: the rooms Küche and
// Wohnzimmer on the Erdgeschoss, the Bad on the Obergeschoss; the Garten
// without a satellite (on the Keller floor, which has no other area); the
// label Wohnung oben on the Bad and the Gästezimmer, which has no satellite.
func house() Places {
	snap := structure.Build(structure.Registry{
		Areas: []haws.Area{
			{AreaID: "kueche", Name: "Küche", FloorID: "erdgeschoss"},
			{AreaID: "wohnzimmer", Name: "Wohnzimmer", FloorID: "erdgeschoss"},
			{AreaID: "bad", Name: "Bad", FloorID: "obergeschoss", Labels: []string{"wohnung_oben"}},
			{AreaID: "gaestezimmer", Name: "Gästezimmer", FloorID: "obergeschoss", Labels: []string{"wohnung_oben"}},
			{AreaID: "garten", Name: "Garten", FloorID: "keller", Labels: []string{"draussen"}},
		},
		Floors: []haws.Floor{{FloorID: "erdgeschoss", Name: "Erdgeschoss"}, {FloorID: "obergeschoss", Name: "Obergeschoss"},
			{FloorID: "keller", Name: "Keller"}},
		Labels: []haws.Label{{LabelID: "wohnung_oben", Name: "Wohnung oben"}, {LabelID: "draussen", Name: "Draußen"}},
	})
	return New([]string{"kueche", "wohnzimmer", "bad"}, snap)
}

func TestRE07_WhatCannotBeAReceiver(t *testing.T) {
	p := house()
	for _, c := range []struct {
		r    store.Receiver
		want string
	}{
		{store.AreaReceiver("garten"), "area garten (Garten) has no satellite"},
		{store.FloorReceiver("keller"), "floor keller (Keller) has no room with a satellite"},
		{store.LabelReceiver("draussen"), "label draussen (Draußen) has no room with a satellite"},
		{store.AreaReceiver("dachboden"), "area dachboden is not known to Home Assistant"},
		{store.FloorReceiver("mond"), "floor mond is not known"},
		{store.LabelReceiver("nirgends"), "label nirgends is not known"},
	} {
		err := p.Check(c.r)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Check(%s) = %v, want %q", c.r, err, c.want)
		}
	}
	for _, r := range []store.Receiver{store.AreaReceiver("kueche"), store.FloorReceiver("obergeschoss"),
		store.LabelReceiver("wohnung_oben"), store.ReceiverHouse, "anna"} {
		if err := p.Check(r); err != nil {
			t.Errorf("Check(%s) = %v", r, err)
		}
	}
	if got := p.Rooms(store.LabelReceiver("wohnung_oben")); strings.Join(got, ",") != "bad" {
		t.Errorf("the label's rooms: %v (the Gästezimmer has no satellite)", got)
	}
	if got := p.Rooms(store.FloorReceiver("erdgeschoss")); strings.Join(got, ",") != "kueche,wohnzimmer" {
		t.Errorf("the floor's rooms: %v", got)
	}
}

func TestRE08_OnePlaceNotWithAPersonOrAConfidentialMessage(t *testing.T) {
	p := house()
	for _, c := range []struct {
		n    Named
		want string
	}{
		{Named{Area: "kueche", Floor: "erdgeschoss"}, "one place only: area kueche and floor erdgeschoss"},
		{Named{Area: "kueche", Receiver: "anna"}, "area kueche cannot go with the receiver anna"},
		{Named{Area: "kueche", Confidentiality: store.ConfidentialityConfidential}, "area kueche cannot go with confidentiality confidential"},
		{Named{Receiver: "area:kueche"}, "the receiver is house or a person; a place goes in area, floor or label"},
	} {
		if _, err := p.Choose(c.n); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Choose(%+v) = %v, want %q", c.n, err, c.want)
		}
	}
	for _, c := range []struct {
		n    Named
		want store.Receiver
	}{
		{Named{Area: "kueche", Receiver: "house"}, "area:kueche"},
		{Named{Floor: "obergeschoss", Confidentiality: store.ConfidentialityNormal}, "floor:obergeschoss"},
		{Named{Label: "wohnung_oben"}, "label:wohnung_oben"},
		{Named{}, store.ReceiverHouse},
		{Named{Receiver: "anna"}, "anna"},
	} {
		if got, err := p.Choose(c.n); err != nil || got != c.want {
			t.Errorf("Choose(%+v) = %q, %v, want %q", c.n, got, err, c.want)
		}
	}
}

// The names message_send finds: a room, else a floor, else a label, by name
// or id; an area without a satellite is no room.
func TestRE12_TheOrderOfNames(t *testing.T) {
	snap := structure.Build(structure.Registry{
		Areas:  []haws.Area{{AreaID: "studio", Name: "Studio", FloorID: "oben"}, {AreaID: "garten", Name: "Garten"}},
		Floors: []haws.Floor{{FloorID: "oben", Name: "Oben"}},
		Labels: []haws.Label{{LabelID: "oben_label", Name: "Oben"}, {LabelID: "wohnung_oben", Name: "Wohnung oben"}},
	})
	p := New([]string{"studio"}, snap)
	for name, want := range map[string]store.Receiver{
		"Studio": "area:studio", "studio": "area:studio", "Oben": "floor:oben", "wohnung oben": "label:wohnung_oben",
		"Wohnung_oben": "label:wohnung_oben",
	} {
		if got, ok := p.Find(name); !ok || got != want {
			t.Errorf("Find(%q) = %q, %v, want %q", name, got, ok, want)
		}
	}
	if got, ok := p.Find("Garten"); ok {
		t.Errorf("Find(Garten) = %q: an area without a satellite is no room", got)
	}
}
