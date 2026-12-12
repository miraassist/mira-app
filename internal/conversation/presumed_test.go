package conversation_test

import (
	"context"
	"strings"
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

// KN-13 A presumed fact is marked in the turn
func TestKN13_APresumedFactIsMarkedInTheTurn(t *testing.T) {
	ctx := context.Background()
	log, _ := logcap.Logger()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	// Given Anna's memory with a fact she said and a presumed fact of Mira's that both match her words
	if _, err := st.SaveFact(ctx, store.Fact{ID: "f1", Text: "Anna ist im Gartenverein.", Owner: "anna", Author: "anna"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveFact(ctx, store.Fact{ID: "f2", Text: "Anna fährt zum Gartenverein meist mit dem Fahrrad.", Owner: "anna",
		Author: store.AuthorMira, Certainty: store.CertaintyPresumed}); err != nil {
		t.Fatal(err)
	}
	model := &slowModel{}
	snapshot := func() structure.Snapshot {
		return structure.Build(structure.Registry{Areas: []haws.Area{{AreaID: "kueche", Name: "Küche"}},
			Devices: []haws.Device{{ID: "sat-kueche", AreaID: "kueche"}}, Exposed: map[string]bool{}})
	}
	e := conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
		Config: config.Default(), LLM: model, Store: st, Tools: tools.NewRegistry(nil), Structure: snapshot,
		Identify: func(context.Context, conversation.Request) (string, string) { return "anna", "" },
		Logger:   log, Location: time.UTC})
	// When Anna's turn is built
	if _, err := e.Handle(ctx, conversation.Request{Channel: config.ChannelVoice, DeviceID: "sat-kueche", ConversationID: "c1",
		Text: "Wann ist der Gartenverein dran?"}); err != nil {
		t.Fatal(err)
	}
	// Then the presumed fact stands with "(Vermutung)" before it, the other without
	got := model.last()
	if !strings.Contains(got, "(Vermutung) Anna fährt zum Gartenverein meist mit dem Fahrrad.") {
		t.Errorf("presumption not marked:\n%s", got)
	}
	if !strings.Contains(got, "Anna ist im Gartenverein.") || strings.Contains(got, "(Vermutung) Anna ist im Gartenverein.") {
		t.Errorf("certain fact:\n%s", got)
	}
}
