package conversation_test

import (
	"context"
	"strings"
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

// fakeTalk has one talking point for anna and notes the answers it heard.
type fakeTalk struct {
	mu       sync.Mutex
	answered []string
}

func (f *fakeTalk) Due(_ context.Context, person string) (string, string, bool) {
	if person != "anna" {
		return "", "", false
	}
	return "tp1", "Anna war am Samstag beim Gartenfest ihres Vereins", true
}

func (f *fakeTalk) Answered(_ context.Context, id, line, answer string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answered = append(f.answered, id+"|"+answer)
}

func talkHouse(t *testing.T, person *string, talk conversation.TalkingPoints) (*conversation.Engine, *slowModel) {
	t.Helper()
	log, _ := logcap.Logger()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	model := &slowModel{}
	snapshot := func() structure.Snapshot {
		return structure.Build(structure.Registry{Areas: []haws.Area{{AreaID: "kueche", Name: "Küche"}},
			Devices: []haws.Device{{ID: "sat-kueche", AreaID: "kueche"}}, Exposed: map[string]bool{}})
	}
	e := conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
		Config: config.Default(), LLM: model, Store: st, Tools: tools.NewRegistry(nil), Structure: snapshot,
		Identify:      func(context.Context, conversation.Request) (string, string) { return *person, "" },
		TalkingPoints: talk, Logger: log, Location: time.UTC})
	return e, model
}

// KN-01 A due talking point stands in its person's voice turn, and the
// answer goes to the check
func TestKN01_ADueTalkingPointStandsInItsPersonsVoiceTurn(t *testing.T) {
	person := "anna"
	talk := &fakeTalk{}
	e, model := talkHouse(t, &person, talk)
	if _, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, DeviceID: "sat-kueche",
		ConversationID: "c1", Text: "Wie wird das Wetter morgen?"}); err != nil {
		t.Fatal(err)
	}
	got := model.last()
	if !strings.Contains(got, "Gesprächspunkt: Anna war am Samstag beim Gartenfest ihres Vereins") || !strings.Contains(got, "Lass es weg bei einer eiligen Bitte") {
		t.Errorf("turn:\n%s", got)
	}
	if len(talk.answered) != 1 || talk.answered[0] != "tp1|Hallo." {
		t.Errorf("answered %v", talk.answered)
	}
}

// KN-05 A talking point waits for its person
func TestKN05_ATalkingPointWaitsForItsPerson(t *testing.T) {
	noTalkingPoint(t, []talkCase{{"", config.ChannelVoice}, {"ben", config.ChannelVoice}})
}

// KN-22 Talking points come only in voice turns
func TestKN22_TalkingPointsComeOnlyInVoiceTurns(t *testing.T) {
	noTalkingPoint(t, []talkCase{{"anna", config.ChannelTelegram}})
}

type talkCase struct {
	who string
	ch  config.Channel
}

// noTalkingPoint wants no talking point in the turns of these cases.
func noTalkingPoint(t *testing.T, cases []talkCase) {
	t.Helper()
	person := ""
	talk := &fakeTalk{}
	e, model := talkHouse(t, &person, talk)
	for i, c := range cases {
		person = c.who
		req := conversation.Request{Channel: c.ch, ConversationID: "c" + string(rune('a'+i)), Text: "Wie wird das Wetter?"}
		if c.ch == config.ChannelVoice {
			req.DeviceID = "sat-kueche"
		}
		if _, err := e.Handle(context.Background(), req); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(model.last(), "Gesprächspunkt:") {
			t.Errorf("%s on %s got the talking point", c.who, c.ch)
		}
	}
	if len(talk.answered) != 0 {
		t.Errorf("answered %v", talk.answered)
	}
}
