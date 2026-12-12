package conversation_test

import (
	"context"
	"sync"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// learnHouse is an engine whose turns go to a learning hook
// (docs/spec/getting-to-know.md, decision 11).
func learnHouse(t *testing.T, person string, learn func(context.Context, conversation.LearnTurn)) *conversation.Engine {
	t.Helper()
	log, _ := logcap.Logger()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	snapshot := func() structure.Snapshot {
		snap := structure.Build(structure.Registry{
			Areas:   []haws.Area{{AreaID: "kueche", Name: "Küche"}, {AreaID: "gaeste", Name: "Gästezimmer"}},
			Devices: []haws.Device{{ID: "sat-kueche", AreaID: "kueche"}, {ID: "sat-gaeste", AreaID: "gaeste"}},
			Exposed: map[string]bool{},
		})
		snap.Private["gaeste"] = true
		return snap
	}
	return conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
		Config: config.Default(), LLM: &slowModel{}, Store: st, Tools: tools.NewRegistry(nil), Structure: snapshot,
		Identify: func(context.Context, conversation.Request) (string, string) { return person, "" },
		Learn:    learn, Logger: log, Location: time.UTC,
	})
}

// KN-16 (the engine's part) Every turn with an answer goes to the learning
// hook with who spoke, where, whether the area is private, the words and the
// answer; the hook decides what it keeps.
func TestKN16_TheEngineHandsEveryTurnToTheLearningLog(t *testing.T) {
	var mu sync.Mutex
	var got []conversation.LearnTurn
	e := learnHouse(t, "anna", func(_ context.Context, lt conversation.LearnTurn) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, lt)
	})
	// Given turns of Anna in the kitchen and in the private guest room
	for _, dev := range []string{"sat-kueche", "sat-gaeste"} {
		if _, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, DeviceID: dev,
			ConversationID: "c-" + dev, Text: "Am Samstag ist Gartenfest."}); err != nil {
			t.Fatal(err)
		}
	}
	// Then the hook got both, with person, area, privacy, words and answer
	if len(got) != 2 {
		t.Fatalf("got %d turns, want 2", len(got))
	}
	k, g := got[0], got[1]
	if k.Person != "anna" || k.Area != "kueche" || k.Private || k.Channel != config.ChannelVoice ||
		k.Said != "Am Samstag ist Gartenfest." || k.Answer != "Hallo." || k.At.IsZero() {
		t.Errorf("kitchen turn %+v", k)
	}
	if g.Area != "gaeste" || !g.Private {
		t.Errorf("guest room turn %+v", g)
	}
}

// KN-25 (the engine's part) Off, nothing of it runs: without the hook the
// turn goes as always.
func TestKN25_OffTheTurnGoesAsAlways(t *testing.T) {
	e := learnHouse(t, "anna", nil)
	resp, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, DeviceID: "sat-kueche",
		ConversationID: "c1", Text: "Wie spät ist es?"})
	if err != nil || resp.Text != "Hallo." {
		t.Fatalf("%+v %v", resp, err)
	}
}
