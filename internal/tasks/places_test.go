package tasks

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/store"
)

func TestRE10_ATasksMessageToAFloor(t *testing.T) {
	e := setup(t)
	snap := structure.Build(structure.Registry{
		Areas:  []haws.Area{{AreaID: "bad", Name: "Bad", FloorID: "obergeschoss"}},
		Floors: []haws.Floor{{FloorID: "obergeschoss", Name: "Obergeschoss"}},
	})
	e.m.opts.Places = func() places.Places { return places.New([]string{"bad"}, snap) }
	e.model.answers = []string{`{"importance":2,"spoken":"Die Waschmaschine ist fertig.","details":""}`}
	v, err := e.m.Assess(context.Background(), Request{Goal: "Sag Bescheid, wenn die Waschmaschine fertig ist.",
		Task: "mira_wm", Floor: "obergeschoss"})
	if err != nil || v.MessageID == "" {
		t.Fatalf("verdict %+v, %v", v, err)
	}
	m, _ := e.st.GetMessage(context.Background(), v.MessageID)
	if m.Receiver != store.FloorReceiver("obergeschoss") {
		t.Errorf("receiver %q", m.Receiver)
	}

	// A wrong place is the caller's error before the model judges.
	asked := len(e.model.instructions)
	if _, err := e.m.Assess(context.Background(), Request{Goal: "x", Area: "bad", Floor: "obergeschoss"}); err == nil ||
		!strings.Contains(err.Error(), "one place only") {
		t.Errorf("two places: %v", err)
	}
	if len(e.model.instructions) != asked {
		t.Error("the model judged a request with a wrong receiver")
	}
}

// The drafting model is told the fields and the ids of the parts of the
// house (docs/spec/room-receiver.md, What the model is told).
func TestTheDraftNamesThePartsOfTheHouse(t *testing.T) {
	e := setup(t)
	snap := structure.Build(structure.Registry{
		Areas:  []haws.Area{{AreaID: "bad", Name: "Bad", FloorID: "obergeschoss", Labels: []string{"wohnung_oben"}}},
		Floors: []haws.Floor{{FloorID: "obergeschoss", Name: "Obergeschoss"}},
		Labels: []haws.Label{{LabelID: "wohnung_oben", Name: "Wohnung oben"}},
	})
	e.m.opts.Places = func() places.Places { return places.New([]string{"bad"}, snap) }
	got := e.m.draftInstruction("Sag oben Bescheid, wenn die Waschmaschine fertig ist.", nil, "")
	for _, want := range []string{"area, floor oder label: optional, höchstens eines", "Räume: Bad (bad)",
		"Etagen: Obergeschoss (obergeschoss)", "Labels: Wohnung oben (wohnung_oben)"} {
		if !strings.Contains(got, want) {
			t.Errorf("the draft lacks %q", want)
		}
	}
}
