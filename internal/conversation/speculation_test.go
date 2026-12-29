package conversation_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/sidechannel"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// Speculative turns (docs/spec/speculative-turns.md): the kitchen satellite
// sat-kueche, a side-channel turn "s1".

const sat = "sat-kueche"

func reading(turn string, rev int, text string, complete float64) sidechannel.Event {
	return sidechannel.Event{Kind: sidechannel.Reading, Turn: turn, Rev: rev, Text: text, Complete: &complete, AudioS: 2.5}
}

// atSatellite is a turn Home Assistant sends from the kitchen satellite.
func atSatellite(t *testing.T, h *harness, conv, text string, stream func(conversation.Piece)) conversation.Response {
	t.Helper()
	resp, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
		ConversationID: conv, DeviceID: sat, Text: text, Language: "de", Stream: stream})
	if err != nil {
		t.Fatalf("Handle(%q): %v", text, err)
	}
	return resp
}

// warm is an earlier turn at the satellite, longer ago than Home
// Assistant keeps its conversation: the language Home Assistant sends there
// is known from it (decision 1), and the next turn is a new conversation
// (decision 8).
func warm(t *testing.T, h *harness) {
	t.Helper()
	h.llm.Push(fakellm.Step{Content: "Gern."})
	atSatellite(t, h, "c0", "Danke", nil)
	h.llm.Forget()
	h.clock.Advance(6 * time.Minute)
}

func requestsWith(h *harness, text string) int {
	n := 0
	for _, r := range h.llm.Requests() {
		if strings.Contains(lastContent(r.Request.Messages), text) {
			n++
		}
	}
	return n
}

func TestSC06_AFinishedSoundingReadingStartsARun(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken := make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr.", Taken: taken})
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-taken
	layer7 := lastContent(h.llm.Last().Request.Messages)
	if !strings.Contains(layer7, "Wie spät ist es?") || !strings.Contains(layer7, "Küche") {
		t.Fatalf("the run's turn:\n%s", layer7)
	}
}

func TestSC20_EveryReadingStartsARun(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken := make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Welches Zimmer?", Taken: taken})
	h.engine.Speculate(reading("s1", 1, "Schalte das Licht im", 0.2), sat)
	<-taken
	if requestsWith(h, "Schalte das Licht im") != 1 {
		t.Fatal("no run on the unfinished reading")
	}
}

func TestSC08_AStaleReadingEndsItsRun(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken, hold := make(chan struct{}), make(chan struct{})
	defer close(hold)
	h.llm.Push(fakellm.Step{Content: "Welches Zimmer?", Taken: taken, Hold: hold})
	h.engine.Speculate(reading("s1", 1, "Schalte das Licht im", 0.8), sat)
	<-taken
	ended := h.logs.Await("speculation", "ended=stale")
	h.engine.Speculate(sidechannel.Event{Kind: sidechannel.ReadingStale, Turn: "s1", Rev: 1}, sat)
	<-ended

	// Nothing is kept: the turn asks the model itself.
	h.llm.Push(fakellm.Step{Content: "Licht ist an."})
	atSatellite(t, h, "c1", "Schalte das Licht im", nil)
	if n := requestsWith(h, "Schalte das Licht im"); n != 2 {
		t.Fatalf("%d requests, want the run's and the turn's", n)
	}
}

func TestSC09_ARunStopsAtAToolThatDoesNotOnlyRead(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__intent__HassTurnOn", `{"name":"Küchenlicht"}`)}})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Mach das Licht in der Küche an", 0.8), sat)
	<-ready
	if n := len(h.haCalls("intent__HassTurnOn")); n != 0 {
		t.Fatalf("the run turned the light on %d times", n)
	}
	if n := len(h.llm.Requests()); n != 1 {
		t.Fatalf("%d requests; the run went on after a writing call", n)
	}
}

func TestSC10_ARunRunsAReadOnlyTool(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__homeassistant__GetLiveContext", `{}`)}},
		fakellm.Step{Content: "Das Küchenlicht ist aus."},
	)
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Ist das Licht in der Küche an?", 0.8), sat)
	<-ready
	if n := len(h.haCalls("homeassistant__GetLiveContext")); n != 1 {
		t.Fatalf("homeassistant__GetLiveContext ran %d times", n)
	}
	if got := lastToolMessage(h.llm.Last().Request); !strings.Contains(got, "Küchenlicht aus") {
		t.Fatalf("the second round lacks the result: %q", got)
	}
}

func TestSC11_NoRunWhileAConfirmationWaits(t *testing.T) {
	h := newHarness(t)
	h.llm.Push(fakellm.Step{Content: "Soll ich die Haustür aufschließen?"})
	if !atSatellite(t, h, "c1", "Schließ die Haustür auf", nil).ContinueConversation {
		t.Fatal("the question did not keep the satellite listening")
	}
	ctx := context.Background()
	if err := h.store.PutConfirmation(ctx, store.Confirmation{ID: "k1", SessionKey: "voice:c1", ToolName: "ha__intent__HassTurnOn",
		Arguments: `{}`, Summary: "Haustür aufschließen"}, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	h.llm.Forget()
	skipped := h.logs.Await("speculation", "ended=\"skipped: a confirmation waits\"")
	h.engine.Speculate(reading("s1", 1, "Ja", 0.9), sat)
	<-skipped
	if has, err := h.store.HasConfirmation(ctx, "voice:c1"); err != nil || !has {
		t.Fatalf("the confirmation is gone (%v)", err)
	}
	if n := len(h.llm.Requests()); n != 0 {
		t.Fatalf("%d model requests", n)
	}
}

func TestSC12_TheSameRequestTakesTheRunsRound(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-ready

	var mu sync.Mutex
	var streamed strings.Builder
	taken := h.logs.Await("speculation", "ended=taken", "rounds_taken=1")
	resp := atSatellite(t, h, "c1", "Wie spät ist es?", func(p conversation.Piece) {
		mu.Lock()
		streamed.WriteString(p.Text)
		mu.Unlock()
	})
	if resp.Text != "Es ist 7:12 Uhr." {
		t.Fatalf("answer %q", resp.Text)
	}
	if n := len(h.llm.Requests()); n != 1 {
		t.Fatalf("%d model requests, want only the run's", n)
	}
	mu.Lock()
	if got := streamed.String(); !strings.Contains(got, "Es ist 7:12 Uhr.") {
		t.Fatalf("streamed %q", got)
	}
	mu.Unlock()
	<-taken
}

func TestSC13_ADifferentTextCallsTheModel(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(fakellm.Step{Content: "Welches Zimmer?"}, fakellm.Step{Content: "Licht ist an."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Schalte das Licht im", 0.8), sat)
	<-ready
	ended := h.logs.Await("speculation", "ended=no_match")
	resp := atSatellite(t, h, "c1", "Schalte das Licht im Wohnzimmer an", nil)
	if resp.Text != "Licht ist an." || len(h.llm.Requests()) != 2 {
		t.Fatalf("answer %q after %d requests", resp.Text, len(h.llm.Requests()))
	}
	<-ended
}

func TestSC14_ATakenRoundsWritingCallRunsInTheTurn(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__intent__HassTurnOn", `{"name":"Küchenlicht"}`)}},
		fakellm.Step{Content: "Das Küchenlicht ist an."},
	)
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Mach das Licht in der Küche an", 0.8), sat)
	<-ready
	resp := atSatellite(t, h, "c1", "Mach das Licht in der Küche an", nil)
	if resp.Text != "Das Küchenlicht ist an." {
		t.Fatalf("answer %q", resp.Text)
	}
	if n := len(h.haCalls("intent__HassTurnOn")); n != 1 {
		t.Fatalf("the light was turned on %d times", n)
	}
	if n := len(h.llm.Requests()); n != 2 {
		t.Fatalf("%d requests, want the run's first round and the turn's second", n)
	}
}

func TestSC15_TheTurnWaitsForARoundOnItsWay(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken, hold := make(chan struct{}), make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr.", Taken: taken, Hold: hold})
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-taken
	got := make(chan conversation.Response)
	go func() { got <- atSatellite(t, h, "c1", "Wie spät ist es?", nil) }()
	<-h.logs.Await("turn")
	close(hold)
	resp := <-got
	if resp.Text != "Es ist 7:12 Uhr." || len(h.llm.Requests()) != 1 {
		t.Fatalf("answer %q after %d requests", resp.Text, len(h.llm.Requests()))
	}
}

func TestSC16_AnotherPersonsRequestIsNotTaken(t *testing.T) {
	h := newHarness(t)
	voice := "anna"
	h.identify = func(ctx context.Context, req conversation.Request) (string, string) {
		if req.Speculative {
			return req.Voice, prompt.ByVoice
		}
		return voice, prompt.ByVoice
	}
	warm(t, h) // anna's voice at the satellite
	voice = "ben"
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr, Anna."}, fakellm.Step{Content: "Es ist 7:12 Uhr, Ben."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-ready
	if l := lastContent(h.llm.Last().Request.Messages); !strings.Contains(l, "anna") {
		t.Fatalf("the run did not guess anna:\n%s", l)
	}
	resp := atSatellite(t, h, "c1", "Wie spät ist es?", nil)
	if resp.Text != "Es ist 7:12 Uhr, Ben." {
		t.Fatalf("answer %q", resp.Text)
	}
}

func TestSC17_ATurnWaitingForTheModelsPlaceEndsTheRun(t *testing.T) {
	h := newHarnessWith(t, func(c *config.Config) {
		m := c.Main()
		m.Parallel = 1
		c.Models[config.MainModel] = m
	})
	warm(t, h)
	taken, hold := make(chan struct{}), make(chan struct{})
	defer close(hold)
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr.", Taken: taken, Hold: hold}, fakellm.Step{Content: "Hallo."})
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-taken
	yielded := h.logs.Await("speculation", "ended=yielded")
	resp := h.say(t, config.ChannelTelegram, "42", "Hallo")
	if resp.Text != "Hallo." {
		t.Fatalf("answer %q", resp.Text)
	}
	<-yielded
}

func TestSC18_AReadingOfTheWakeWordsTailStartsNothing(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken := make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr.", Taken: taken})
	tail := reading("s1", 1, "irá.", 0.9)
	tail.AudioS = 0.6
	h.engine.Speculate(tail, sat)
	h.engine.Speculate(reading("s1", 2, "Wie spät ist es?", 0.9), sat)
	<-taken
	if n := requestsWith(h, "irá."); n != 0 {
		t.Fatalf("the wake word's tail started %d runs", n)
	}
}

func TestSC19_ADifferingRequestSaysWhere(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	h.llm.Push(fakellm.Step{Content: "Welches Zimmer?"}, fakellm.Step{Content: "Licht ist an."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Schalte das Licht im", 0.8), sat)
	<-ready
	differed := h.logs.Await("speculation request differed", "round=0", "Schalte das Licht im Wohnzimmer")
	atSatellite(t, h, "c1", "Schalte das Licht im Wohnzimmer an", nil)
	<-differed
}

func TestSC21_TheSatellitesVoiceIsKeptAcrossARestart(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	// What an earlier Mira kept: anna's voice, German.
	if err := h.store.SetKV(ctx, "speculation."+sat, `{"voice":"anna","lang":"de"}`); err != nil {
		t.Fatal(err)
	}
	h.identify = func(ctx context.Context, req conversation.Request) (string, string) {
		if req.Speculative {
			return req.Voice, prompt.ByVoice
		}
		return "anna", prompt.ByVoice
	}
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr, Anna."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.9), sat)
	<-ready
	resp := atSatellite(t, h, "c1", "Wie spät ist es?", nil)
	if resp.Text != "Es ist 7:12 Uhr, Anna." || len(h.llm.Requests()) != 1 {
		t.Fatalf("answer %q after %d requests: the kept voice was not used", resp.Text, len(h.llm.Requests()))
	}

	// A turn whose voice names ben keeps ben for the next restart.
	h.identify = func(ctx context.Context, req conversation.Request) (string, string) { return "ben", prompt.ByVoice }
	h.llm.Push(fakellm.Step{Content: "Gern."})
	atSatellite(t, h, "c2", "Danke", nil)
	got, err := h.store.GetKV(ctx, "speculation."+sat)
	if err != nil || got != `{"voice":"ben","lang":"de"}` {
		t.Fatalf("kept %q (%v)", got, err)
	}
}

// A turn whose answer did not leave the satellite listening, and the next
// turn there within Home Assistant's five minutes: Home Assistant sends it in
// the same conversation, so the run builds on that conversation's history
// and is taken. More than five minutes on, a new conversation.
func TestSC22_ARunBuildsOnTheConversationHomeAssistantKeeps(t *testing.T) {
	h := newHarness(t)
	h.llm.Push(fakellm.Step{Content: "Läuft."})
	if atSatellite(t, h, "c0", "Spiel SWR drei", nil).ContinueConversation {
		t.Fatal("the answer left the satellite listening")
	}
	h.llm.Forget()
	h.clock.Advance(16 * time.Second)

	h.llm.Push(fakellm.Step{Content: "Läuft schon."})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Spiel SWR drei", 0.8), sat)
	<-ready
	taken := h.logs.Await("speculation", "ended=taken", "rounds_taken=1")
	if resp := atSatellite(t, h, "c0", "Spiel SWR drei", nil); resp.Text != "Läuft schon." {
		t.Fatalf("answer %q", resp.Text)
	}
	if n := len(h.llm.Requests()); n != 1 {
		t.Fatalf("%d model requests, want only the run's", n)
	}
	<-taken
	if got := requestsWith(h, "Spiel SWR drei"); got != 1 {
		t.Fatalf("%d requests end with the text", got)
	}
	if msgs := h.llm.Requests()[0].Request.Messages; !hasContent(msgs, "Läuft.") {
		t.Fatal("the run's request lacks the conversation's first answer")
	}

	h.llm.Forget()
	h.clock.Advance(5*time.Minute + time.Second)
	h.llm.Push(fakellm.Step{Content: "Es ist 7:18 Uhr."})
	ready = h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s2", 1, "Wie spät ist es?", 0.8), sat)
	<-ready
	taken = h.logs.Await("speculation", "ended=taken", "rounds_taken=1")
	atSatellite(t, h, "c1", "Wie spät ist es?", nil)
	<-taken
	if msgs := h.llm.Requests()[0].Request.Messages; hasContent(msgs, "Läuft.") {
		t.Fatal("more than five minutes on, the run still built on the old conversation")
	}
}

func hasContent(msgs []llm.Message, text string) bool {
	for _, m := range msgs {
		if strings.Contains(m.Content, text) {
			return true
		}
	}
	return false
}

func TestSC23_ATakenRunsLineSaysWhatItSaved(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	taken, hold := make(chan struct{}), make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Es ist 7:12 Uhr.", Taken: taken, Hold: hold})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(reading("s1", 1, "Wie spät ist es?", 0.8), sat)
	<-taken
	h.clock.Advance(400 * time.Millisecond) // the model's time of the run's round
	close(hold)
	<-ready
	h.clock.Advance(100 * time.Millisecond) // the turn begins 500 ms after the run started
	logged := h.logs.Await("speculation", "ended=taken")
	atSatellite(t, h, "c1", "Wie spät ist es?", nil)
	<-logged
	line := h.logs.Line("msg=speculation", "ended=taken")
	for _, want := range []string{"rounds_taken=1", "waited_ms=0", "run_round_ms=400", "saved_ms=400", "lead_ms=500"} {
		if !strings.Contains(line, want) {
			t.Fatalf("%s missing in:\n%s", want, line)
		}
	}
}

// turnDone is the last "turn done" line.
func turnDone(t *testing.T, h *harness) string {
	t.Helper()
	last := ""
	for _, l := range strings.Split(h.logs.String(), "\n") {
		if strings.Contains(l, `msg="turn done"`) {
			last = l
		}
	}
	if last == "" {
		t.Fatal("no turn done line")
	}
	return last
}

func TestSC24_AVoiceTurnsLineNamesItsSideChannelTurnAndItsFirstText(t *testing.T) {
	h := newHarness(t)
	warm(t, h)
	// The side channel's final transcript at the kitchen satellite starts a
	// run; the turn's text differs from it, so the turn asks the model.
	h.llm.Push(fakellm.Step{Content: "Welches Licht?"})
	ready := h.logs.Await("speculative run ready")
	h.engine.Speculate(sidechannel.Event{Kind: sidechannel.TurnFinal, Turn: "s1", Rev: 1, Text: "Licht an",
		Source: "speculative"}, sat)
	<-ready
	began := h.clock.Now()
	taken, hold := make(chan struct{}), make(chan struct{})
	h.llm.Push(fakellm.Step{Content: "Das Licht in der Küche ist an.", Taken: taken, Hold: hold})
	got := make(chan conversation.Response)
	go func() { got <- atSatellite(t, h, "c1", "Mach das Licht in der Küche an", func(conversation.Piece) {}) }()
	<-taken
	h.clock.Advance(300 * time.Millisecond) // the model's first text comes 300 ms after the turn began
	close(hold)
	<-got
	line := turnDone(t, h)
	for _, want := range []string{"side_turn=s1", "first_text_ms=300", "began=" + began.Format("2006-01-02T15:04:05.000Z07:00")} {
		if !strings.Contains(line, want) {
			t.Fatalf("%s missing in:\n%s", want, line)
		}
	}

	// More than 10 seconds after the last final transcript: no side_turn.
	h.clock.Advance(11 * time.Second)
	h.llm.Push(fakellm.Step{Content: "Gern."})
	atSatellite(t, h, "c1", "Danke", func(conversation.Piece) {})
	if line := turnDone(t, h); strings.Contains(line, "side_turn=") {
		t.Fatalf("a side_turn without a final transcript in the last 10 seconds:\n%s", line)
	}
}
