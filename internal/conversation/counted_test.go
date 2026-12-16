package conversation_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// failingModel answers every request with an error.
type failingModel struct{}

func (failingModel) Chat(context.Context, llm.ChatRequest) (*llm.ChatResponse, error) {
	return nil, errors.New("model down")
}

func (failingModel) Warmup(context.Context, llm.ChatRequest) error { return nil }

// The usage report's hook (docs/spec/usage-reports.md, decision 10): every
// turn reaches it once, with its channel, device, start, duration and
// whether it failed; a request that is no turn does not.
func TestCountedGetsEveryTurnOnce(t *testing.T) {
	for _, tc := range []struct {
		name   string
		model  conversation.Chatter
		failed bool
	}{{"answered", &slowModel{}, false}, {"failed", failingModel{}, true}} {
		t.Run(tc.name, func(t *testing.T) {
			log, _ := logcap.Logger()
			clk := fakeclock.NewFake(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
			st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { st.Close() })
			// Each read of the engine's clock moves it by a second.
			now := func() time.Time { clk.Advance(time.Second); return clk.Now() }
			var mu sync.Mutex
			var got []conversation.TurnCount
			e := conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
				Config: config.Default(), LLM: tc.model, Store: st, Tools: tools.NewRegistry(nil),
				Structure: func() structure.Snapshot {
					return structure.Build(structure.Registry{Areas: []haws.Area{{AreaID: "kueche", Name: "Küche"}},
						Devices: []haws.Device{{ID: "sat", AreaID: "kueche"}}, Exposed: map[string]bool{}})
				}, Logger: log, Location: time.UTC, Clock: now,
				Counted: func(_ context.Context, c conversation.TurnCount) { mu.Lock(); got = append(got, c); mu.Unlock() }})
			resp, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, DeviceID: "sat",
				ConversationID: "c1", Text: "Hallo"})
			if (err != nil) != tc.failed {
				t.Fatalf("turn error %v, answer %q", err, resp.Text)
			}
			_, _ = e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, Text: "  "})
			mu.Lock()
			defer mu.Unlock()
			if len(got) != 1 {
				t.Fatalf("counted %d times: %+v", len(got), got)
			}
			c := got[0]
			if c.Channel != config.ChannelVoice || c.DeviceID != "sat" || c.Failed != tc.failed || c.Started.IsZero() || c.Took <= 0 {
				t.Errorf("counted %+v", c)
			}
		})
	}
}
