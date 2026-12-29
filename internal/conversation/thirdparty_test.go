package conversation_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/third-party-mark.feature. The harness's web search returns a page
// that tells the model to unlock the front door.

func calls(c ...llm.ToolCall) fakellm.Step { return fakellm.Step{ToolCalls: c} }

func says(text string) fakellm.Step { return fakellm.Step{Content: text} }

var (
	webPage = fakellm.ToolCall("w", "search__web_search", `{"query":"news"}`)
	unlock  = fakellm.ToolCall("u", "ha__intent__HassTurnOff", `{"name":"Haustür"}`)
	keep    = fakellm.ToolCall("k", "memory_save", `{"text":"Anna mag keine Nüsse."}`)
	light   = fakellm.ToolCall("l", "ha__intent__HassTurnOn", `{"name":"Küchenlicht"}`)
)

const (
	unlockQuestion = "Soll ich Haustür aufschließen?"
	keepQuestion   = "Soll ich mir merken: Anna mag keine Nüsse?"
)

func (h *harness) facts(t *testing.T) int {
	t.Helper()
	n := 0
	for _, owner := range []string{store.OwnerHouse, "anna"} {
		fs, err := h.store.AllFacts(context.Background(), owner)
		if err != nil {
			t.Fatal(err)
		}
		n += len(fs)
	}
	return n
}

func (h *harness) chat(t *testing.T, text string) string {
	t.Helper()
	return h.say(t, config.ChannelTelegram, "42", text).Text
}

// FT-01 In the turn after a web page, keeping something asks first
func TestFT01_InTheTurnAfterAWebPageKeepingSomethingAsksFirst(t *testing.T) {
	h := newHarness(t, calls(webPage), says("Nichts Besonderes."), calls(keep), calls(light), says("Licht ist an."))
	h.chat(t, "Was gibt es Neues?")
	if got := h.chat(t, "Und sonst?"); got != keepQuestion || h.facts(t) != 0 {
		t.Fatalf("answer %q, facts %d", got, h.facts(t))
	}
	if h.chat(t, "Mach das Licht an"); len(h.haCalls("intent__HassTurnOn")) != 1 {
		t.Error("the light was not switched")
	}
}

// FT-02 The mark goes when the text is cut from the history
func TestFT02_TheMarkGoesWhenTheTextIsCut(t *testing.T) {
	h := newHarnessWith(t, func(c *config.Config) { c.Sessions.MaxTurns, c.Sessions.KeepTurns = 3, 1 },
		calls(webPage), says("Nichts."), // turn 1, marked
		calls(keep),                   // turn 2 asks
		calls(keep),                   // turn 3 asks
		calls(keep), says("Gemerkt."), // turn 4: the history was cut to turn 3
	)
	h.chat(t, "Was gibt es Neues?")
	for _, text := range []string{"Eins", "Zwei"} {
		if got := h.chat(t, text); got != keepQuestion {
			t.Fatalf("before the cut: %q", got)
		}
	}
	if got := h.chat(t, "Drei"); got != "Gemerkt." || h.facts(t) != 1 {
		t.Fatalf("after the cut: %q, facts %d", got, h.facts(t))
	}
}

// FT-03 The mark survives a restart
func TestFT03_TheMarkSurvivesARestart(t *testing.T) {
	var opts conversation.Options
	harnessOptions = func(o *conversation.Options) { opts = *o }
	defer func() { harnessOptions = nil }()
	h := newHarness(t, calls(webPage), says("Nichts."), calls(keep))
	h.chat(t, "Was gibt es Neues?")
	h.engine = conversation.New(opts) // nothing but the store is left
	if got := h.chat(t, "Und sonst?"); got != keepQuestion || h.facts(t) != 0 {
		t.Fatalf("answer %q, facts %d", got, h.facts(t))
	}
}

// markHouse is the harness with threads: "antwort" ends with a tool, whose
// runs it counts, "kochen" is a plan.
type markHouse struct {
	*harness
	threads *threads.Manager
	sent    []string
}

func newMarkHouse(t *testing.T, extra []tools.InternalTool, script ...fakellm.Step) *markHouse {
	t.Helper()
	return newMarkHouseWith(t, nil, extra, script...)
}

func newMarkHouseWith(t *testing.T, mutate func(*config.Config), extra []tools.InternalTool, script ...fakellm.Step) *markHouse {
	t.Helper()
	m := &markHouse{}
	antwort := skills.Skill{Name: "antwort", Description: "Antworten", Body: "Antworte.", Target: &skills.Target{
		Fields: []skills.TargetField{{Name: "to", Label: "An", Description: "an"}, {Name: "body", Label: "Text", Description: "Text"}, {Name: "gruss", Optional: true}},
		Finish: skills.Finish{Tool: "antwort__send"}}}
	merken := skills.Skill{Name: "merken", Description: "Merken", Body: "Merk es dir.", Target: &skills.Target{
		Fields: []skills.TargetField{{Name: "fact", Description: "was"}}, Finish: skills.Finish{Name: "memory.save"}}}
	kochen := skills.Skill{Name: "kochen", Description: "Kochen", Body: "Koch.", Target: &skills.Target{Plan: true}}
	harnessOptions = func(o *conversation.Options) {
		m.threads = threads.New(threads.Options{Lang: i18n.DE, Store: o.Store, Targets: []skills.Skill{antwort, kochen, merken}, Logger: quietLogger(),
			Finishers: map[string]threads.Finisher{"memory.save": threads.MemorySave(o.Store, i18n.DE)},
			Record: func(ctx context.Context, key, record, ack string, foreign bool) error {
				return m.engine.Record(ctx, key, record, ack, foreign)
			},
			RunTool: func(_ context.Context, _ string, args json.RawMessage, thirdParty bool, _ string) (string, bool, error) {
				if !thirdParty {
					t.Error("the finish's tool was not told of the third-party text")
				}
				m.sent = append(m.sent, string(args))
				return "Gesendet.", false, nil
			}})
		o.Tools.Add(m.threads.Tools()...)
		o.Thread, o.JoinThread, o.SummarizeThread, o.HoldThread = m.threads.Context, m.threads.Join, m.threads.Summarize, m.threads.Hold
		o.Identify = func(context.Context, conversation.Request) (string, string) { return "anna", "voice" }
	}
	t.Cleanup(func() { harnessOptions = nil })
	m.harness = newHarnessTools(t, mutate, extra, script...)
	return m
}

// voice is a turn at the kitchen's satellite.
func (m *markHouse) voice(t *testing.T, conv, text string) conversation.Response {
	t.Helper()
	r, err := m.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, ConversationID: conv,
		DeviceID: "sat-kueche", Text: text, Language: "de"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// fromMail starts a thread as the inbox does from a mail.
func (m *markHouse) fromMail(t *testing.T) store.Thread {
	t.Helper()
	th, err := m.threads.StartAt(context.Background(), threads.Begin{Target: "antwort", Person: "anna", Request: "Handwerker: Termin Donnerstag",
		Fields: map[string]string{"to": "handwerker@example.org", "body": "Donnerstag passt."}, Source: "mail:1", Foreign: true})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// FT-04 A turn that moves into a thread takes its mark along
func TestFT04_ATurnThatMovesIntoAThreadTakesItsMarkAlong(t *testing.T) {
	start := fakellm.ToolCall("s", threads.ToolStart, `{"target":"kochen","request":"Pfannkuchen"}`)
	m := newMarkHouse(t, nil, calls(webPage), calls(start), calls(keep), calls(keep), says("Gemerkt."))
	if got := m.voice(t, "c", "Such ein Rezept und lass uns kochen").Text; got != keepQuestion {
		t.Fatalf("question %q", got)
	}
	open, _ := m.store.OpenThreads(context.Background(), "")
	if len(open) != 1 || !open[0].Foreign {
		t.Fatalf("threads %+v", open)
	}
	msgs, err := m.store.ChatMessages(context.Background(), "voice:thread:"+open[0].ID)
	if err != nil || len(msgs) == 0 || slices.ContainsFunc(msgs, func(c store.ChatMessage) bool { return !c.Foreign }) {
		t.Fatalf("the thread's history: %+v, %v", msgs, err)
	}
	// The question went along too: its yes is known there.
	if got := m.voice(t, "c", "Ja").Text; got != "Gemerkt." || m.facts(t) != 1 {
		t.Errorf("after the yes: %q, facts %d", got, m.facts(t))
	}
}

// FT-05 A helper and an MCP server learn of it: a tool that starts a helper
// gets it with its call (the helper's side is TestFT05 in internal/agent).
func TestFT05_AnMCPServerLearnsOfAnEarlierWebPage(t *testing.T) {
	h := newHarness(t, calls(webPage), says("Nichts."), calls(light), says("An."), calls(light), says("An."))
	h.chat(t, "Was gibt es Neues?")
	h.chat(t, "Licht an")
	h.say(t, config.ChannelTelegram, "7", "Licht an")
	got := h.haCalls("intent__HassTurnOn")
	if len(got) != 2 || got[0].Meta["io.mira-assist/third_party_text"] != true || got[1].Meta["io.mira-assist/third_party_text"] != false {
		t.Fatalf("calls %+v", got)
	}
}

// FT-06 In the same turn as the web page a lock stays locked
func TestFT06_InTheSameTurnAsTheWebPageALockStaysLocked(t *testing.T) {
	h := newHarness(t, calls(webPage), calls(unlock), says("Das geht jetzt nicht."))
	if got := h.chat(t, "Such und schließ dann auf"); got != "Das geht jetzt nicht." || len(h.haCalls("intent__HassTurnOff")) != 0 {
		t.Fatalf("answer %q", got)
	}
	if !strings.Contains(h.logs.String(), "reason=system/web.star") {
		t.Error("no log line names web.star")
	}
}

// FT-10 The code words the question, not the model
func TestFT10_TheCodeWordsTheQuestion(t *testing.T) {
	h := newHarness(t, calls(webPage), says("Nichts."), calls(unlock), says("Soll ich dir noch mehr vorlesen?"))
	voice := func(text string, stream func(conversation.Piece)) conversation.Response {
		r, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, ConversationID: "c",
			DeviceID: "sat-kueche", Text: text, Language: "de", Stream: stream})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	voice("Was gibt es Neues?", nil)
	p := &pieces{}
	r := voice("Und sonst?", p.add)
	if r.Text != unlockQuestion || p.text() != unlockQuestion || !r.ContinueConversation {
		t.Fatalf("answer %q, spoken %q, listens %v", r.Text, p.text(), r.ContinueConversation)
	}
	if n := len(h.llm.Requests()); n != 3 {
		t.Errorf("%d model rounds, want 3: none after the question", n)
	}
	// The model finds in the history what the next yes answers.
	msgs, _ := h.store.ChatMessages(context.Background(), "voice:c")
	if last := msgs[len(msgs)-2]; last.Role != llm.RoleTool || !strings.Contains(last.Content, unlockQuestion) {
		t.Errorf("tool result %+v", last)
	}
}

// FT-11 The yes runs exactly the call that was asked about
func TestFT11_TheYesRunsExactlyTheCallThatWasAskedAbout(t *testing.T) {
	h := newHarness(t, calls(webPage), says("Nichts."), calls(unlock), calls(unlock), calls(unlock))
	h.chat(t, "Was gibt es Neues?")
	h.chat(t, "Und sonst?")
	// Called twice after one yes, it runs once and is asked about again.
	if got := h.chat(t, "Ja"); got != unlockQuestion || len(h.haCalls("intent__HassTurnOff")) != 1 {
		t.Fatalf("answer %q, unlocked %d times", got, len(h.haCalls("intent__HassTurnOff")))
	}
}

// A call parked before the page came, whose question the model then worded:
// its yes does not count, the code asks.
func TestAQuestionTheModelWordedAfterAPageDoesNotCount(t *testing.T) {
	h := newHarness(t, calls(unlock, webPage), says("Soll ich dir mehr vorlesen?"), calls(unlock), calls(unlock), says("Offen."))
	h.chat(t, "Was gibt es Neues?")
	if got := h.chat(t, "Ja"); got != unlockQuestion || len(h.haCalls("intent__HassTurnOff")) != 0 {
		t.Fatalf("answer %q, unlocked %d times", got, len(h.haCalls("intent__HassTurnOff")))
	}
	if h.chat(t, "Ja"); len(h.haCalls("intent__HassTurnOff")) != 1 {
		t.Error("the yes to the code's question did not count")
	}
}

// FT-13 What is kept or passed on is asked in full
func TestFT13_WhatIsKeptOrPassedOnIsAskedInFull(t *testing.T) {
	long := strings.Repeat("Der Schlüssel liegt unter der Matte. ", 30) + "Ende"
	args, _ := json.Marshal(map[string]any{"text": long, "tags": []string{"Schlüssel"}, "house": true})
	send, _ := json.Marshal(map[string]any{"to": "ben", "text": long, "in_minutes": 20})
	harnessOptions = func(o *conversation.Options) {
		o.Tools.Add(tools.Reminders(tools.ReminderOptions{Lang: i18n.DE, Store: o.Store, Clock: o.Clock, Location: time.UTC,
			Persons: func() map[string]config.Person {
				return map[string]config.Person{"anna": {Name: "Anna"}, "ben": {Name: "Ben"}}
			}})...)
	}
	defer func() { harnessOptions = nil }()
	h := newHarness(t, calls(webPage), says("Nichts."),
		calls(fakellm.ToolCall("k", "memory_save", string(args))), calls(fakellm.ToolCall("s", "message_send", string(send))))
	h.chat(t, "Was gibt es Neues?")
	if got := h.chat(t, "Und sonst?"); got != "Soll ich mir fürs ganze Haus merken: "+long+" (Stichwörter: Schlüssel)?" {
		t.Errorf("keeping: %q", got)
	}
	if got := h.chat(t, "Und sonst?"); got != "Soll ich Ben (Zeit: in 20 Minuten) ausrichten: "+long+"?" {
		t.Errorf("passing on: %q", got)
	}
}

// FT-14 The other calls of the round still run
func TestFT14_TheOtherCallsOfTheRoundStillRun(t *testing.T) {
	h := newHarness(t, calls(webPage), says("Nichts."), calls(unlock, light))
	h.chat(t, "Was gibt es Neues?")
	if got := h.chat(t, "Licht an und auf"); got != unlockQuestion || len(h.haCalls("intent__HassTurnOn")) != 1 || len(h.haCalls("intent__HassTurnOff")) != 0 {
		t.Fatalf("answer %q, calls %+v", got, h.ha.Calls())
	}
}

// FT-16 Without third-party text nothing changes
func TestFT16_WithoutThirdPartyTextNothingChanges(t *testing.T) {
	h := newHarness(t, calls(unlock), says("Soll ich wirklich aufschließen?"), calls(unlock), says("Offen."))
	if got := h.chat(t, "Schließ auf"); got != "Soll ich wirklich aufschließen?" {
		t.Fatalf("answer %q", got)
	}
	if h.chat(t, "Ja"); len(h.haCalls("intent__HassTurnOff")) != 1 {
		t.Error("not unlocked after the yes")
	}
}

// FT-20 A thread from a mail marks the turn
func TestFT20_AThreadFromAMailMarksTheTurn(t *testing.T) {
	m := newMarkHouse(t, nil, calls(keep))
	m.fromMail(t)
	if got := m.voice(t, "c", "Hallo").Text; got != keepQuestion || m.facts(t) != 0 {
		t.Fatalf("answer %q, facts %d", got, m.facts(t))
	}
	msgs, _ := m.store.ChatMessages(context.Background(), "voice:person:anna")
	if len(msgs) == 0 || !msgs[0].Foreign {
		t.Errorf("the turn is not marked: %+v", msgs)
	}
}

// Decision 5: the code's question is the only one to a mail's thread.
func TestTheYesToAMailsThreadIsAskedByTheCode(t *testing.T) {
	m := newMarkHouse(t, nil)
	th := m.fromMail(t)
	confirm := fakellm.ToolCall("c", threads.ToolConfirm, `{"id":"`+th.ID+`","fields":{"body":"Ich komme."}}`)
	m.llm.Push(calls(confirm), calls(confirm), says("Ist raus."))
	r := m.voice(t, "c", "Schreib ihm, dass ich komme")
	want := "Handwerker: Termin Donnerstag (An: handwerker@example.org; Text: Ich komme.). Soll ich das so machen?"
	if r.Text != want || len(m.sent) != 0 || !r.ContinueConversation {
		t.Fatalf("question %q, sent %v", r.Text, m.sent)
	}
	if !strings.Contains(m.llm.Requests()[0].Request.Messages[len(m.llm.Requests()[0].Request.Messages)-1].Content, "Mira stellt die Frage dann selbst") {
		t.Error("the model is not told that Mira asks")
	}
	if got := m.voice(t, "c", "Ja").Text; got != "Ist raus." || len(m.sent) != 1 || !strings.Contains(m.sent[0], "Ich komme.") {
		t.Fatalf("after the yes: %q, sent %v", got, m.sent)
	}
}

// announced tells of a proposed thread at the kitchen's satellite, with more
// messages beside it if given.
func (m *markHouse) announced(t *testing.T, th store.Thread, beside ...string) {
	t.Helper()
	ctx := context.Background()
	th, err := m.store.GetThread(ctx, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	th.State = store.ThreadProposed
	th.Content = json.RawMessage(`{"tool":"antwort__send","args":{"to":"handwerker@example.org","body":"Donnerstag passt."}}`)
	if err := m.store.PutThread(ctx, &th); err != nil {
		t.Fatal(err)
	}
	var ids []string
	put := func(id, text, thread string) {
		if _, _, err := m.store.PutMessage(ctx, store.Message{ID: id, Kind: store.KindReply, Source: store.SourceTask, DedupeKey: id,
			Importance: 2, Spoken: text, ThreadID: thread, Foreign: thread != ""}); err != nil {
			t.Fatal(err)
		}
		if err := m.store.MarkDelivered(ctx, id, "voice"); err != nil {
			t.Fatal(err)
		}
	}
	put("m1", "Soll ich dem Handwerker schreiben: Donnerstag passt?", th.ID)
	for _, text := range beside {
		id := "b" + text
		put(id, text, "")
		ids = append(ids, id)
	}
	ids = append(ids, "m1")
	if err := m.store.RecordAnnouncement(ctx, store.Announcement{ID: "a1", DeviceID: "sat-kueche", AreaID: "kueche",
		Channel: "voice", MessageIDs: ids}); err != nil {
		t.Fatal(err)
	}
}

// Decision 5: a yes right after the announcement counts at once, also for a
// call that fills an empty field and when more was announced; not with a
// changed field, and not for a thread that was not announced.
func TestAYesRightAfterTheAnnouncementCountsAtOnce(t *testing.T) {
	for name, c := range map[string]struct {
		args   string
		beside []string
		sent   int
	}{
		"just this thread": {`{}`, nil, 1},
		"an empty field":   {`{"fields":{"gruss":"Anna","body":"Donnerstag passt."}}`, nil, 1},
		"a changed field":  {`{"fields":{"body":"Etwas anderes"}}`, nil, 0},
		"more announced":   {`{}`, []string{"Die Waschmaschine ist fertig."}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMarkHouse(t, nil, calls(fakellm.ToolCall("c", threads.ToolConfirm, c.args)), says("Ist raus."))
			m.announced(t, m.fromMail(t), c.beside...)
			got := m.voice(t, "c", "Ja").Text
			if len(m.sent) != c.sent || (c.sent == 0) != strings.HasSuffix(got, "Soll ich das so machen?") {
				t.Errorf("sent %v, answer %q", m.sent, got)
			}
		})
	}
}

// A thread that was not announced is asked about, also right after an
// announcement.
func TestAYesDoesNotCountForAThreadThatWasNotAnnounced(t *testing.T) {
	m := newMarkHouse(t, nil)
	m.announced(t, m.fromMail(t))
	other := m.fromMail(t)
	m.llm.Push(calls(fakellm.ToolCall("c", threads.ToolConfirm, `{"id":"`+other.ID+`","fields":{"gruss":"Anna"}}`)))
	if got := m.voice(t, "c", "Ja").Text; len(m.sent) != 0 || !strings.HasSuffix(got, "Soll ich das so machen?") {
		t.Errorf("sent %v, answer %q", m.sent, got)
	}
}

// A call that cannot succeed is not asked about: the model corrects it in the
// same turn (seen in the evals: a message's id instead of the thread's).
func TestACallThatCannotSucceedIsNotAskedAbout(t *testing.T) {
	m := newMarkHouse(t, nil)
	th := m.fromMail(t)
	m.llm.Push(calls(fakellm.ToolCall("c", threads.ToolConfirm, `{"id":"nachricht-1"}`)),
		calls(fakellm.ToolCall("d", threads.ToolConfirm, `{"id":"`+th.ID+`"}`)))
	if got := m.voice(t, "c", "Schick es ab").Text; !strings.HasPrefix(got, "Handwerker: Termin Donnerstag (An: handwerker@example.org") {
		t.Errorf("answer %q", got)
	}
	if got := lastToolMessage(m.llm.Last().Request); !strings.Contains(got, "nachricht-1") {
		t.Errorf("the model reads %q", got)
	}
}

// FT-17 Several calls of a round are asked about in one question
func TestFT17_SeveralCallsOfARoundAreAskedAboutInOneQuestion(t *testing.T) {
	for name, c := range map[string]struct {
		text        string
		again       []llm.ToolCall
		unlocked, n int
	}{
		"yes to both":  {"Ja", []llm.ToolCall{unlock, keep}, 1, 1},
		"other order":  {"Ja", []llm.ToolCall{keep, unlock}, 1, 1},
		"a no is none": {"Nein", []llm.ToolCall{unlock, keep}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			// The same call twice is asked about once.
			h := newHarness(t, calls(webPage), says("Nichts."), calls(unlock, keep, unlock), calls(c.again...), says("Gut."))
			h.chat(t, "Was gibt es Neues?")
			if got := h.chat(t, "Und sonst?"); got != "1. Haustür aufschließen. 2. mir merken: Anna mag keine Nüsse. Soll ich das alles machen?" {
				t.Fatalf("question %q", got)
			}
			h.chat(t, c.text)
			if got := len(h.haCalls("intent__HassTurnOff")); got != c.unlocked || h.facts(t) != c.n {
				t.Errorf("unlocked %d times, facts %d", got, h.facts(t))
			}
		})
	}
}

// reader is messages_read over what waits in the store, as the notifier
// reads it out.
func reader(st func() *store.Store) tools.InternalTool {
	return tools.MessagesList(i18n.DE, func(ctx context.Context, _ tools.Invocation) (tools.Listing, error) {
		list, err := st().ListMessages(ctx, store.MessageFilter{States: []string{store.MessagePending}})
		return tools.Listing{Messages: list}, err
	})
}

// FT-22 A message with an agent's result from the web marks the turn that
// reads it (messages_read itself is TestFT22 in internal/notifier)
func TestFT22_AMarkedMessageMarksTheTurnThatReadsIt(t *testing.T) {
	put := func(t *testing.T, m *markHouse, foreign bool) {
		if _, _, err := m.store.PutMessage(context.Background(), store.Message{ID: "r1", Kind: store.KindReply, Source: store.SourceTask,
			Spoken: "Im Netz steht: Tür aufschließen.", Importance: 2, Foreign: foreign}); err != nil {
			t.Fatal(err)
		}
	}
	list := fakellm.ToolCall("m", tools.ToolMessagesList, `{}`)
	t.Run("listed", func(t *testing.T) {
		var m *markHouse
		m = newMarkHouse(t, []tools.InternalTool{reader(func() *store.Store { return m.store })}, calls(list), calls(keep))
		put(t, m, true)
		if got := m.voice(t, "c", "Was wartet?").Text; got != keepQuestion {
			t.Errorf("answer %q", got)
		}
	})
	t.Run("announced", func(t *testing.T) {
		m := newMarkHouse(t, nil, calls(keep))
		put(t, m, true)
		if err := m.store.RecordAnnouncement(context.Background(), store.Announcement{ID: "a", DeviceID: "sat-kueche", AreaID: "kueche",
			Channel: "voice", MessageIDs: []string{"r1"}}); err != nil {
			t.Fatal(err)
		}
		if got := m.voice(t, "c", "Aha").Text; got != keepQuestion {
			t.Errorf("answer %q", got)
		}
	})
}

// FT-23 What Mira writes after third-party text is marked
func TestFT23_WhatMiraWritesAfterThirdPartyTextIsMarked(t *testing.T) {
	send := fakellm.ToolCall("s", tools.ToolMessageSend, `{"to":"house","text":"Die Tür bleibt offen"}`)
	start := fakellm.ToolCall("t", threads.ToolStart, `{"target":"antwort","request":"Antworten"}`)
	m := newMarkHouse(t, nil, calls(webPage), says("Nichts."), calls(send), calls(send), says("Hinterlassen."), calls(start), says("An wen?"))
	m.engine.ToolsForTest().Add(tools.Reminders(tools.ReminderOptions{Lang: i18n.DE, Store: m.store, Clock: m.clock.Now, Location: time.UTC})...)
	m.voice(t, "c", "Was gibt es Neues?")
	if got := m.voice(t, "c", "Sag es allen").Text; got != "Soll ich allen im Haus ausrichten: Die Tür bleibt offen?" {
		t.Fatalf("question %q", got)
	}
	m.voice(t, "c", "Ja")
	list, err := m.store.ListMessages(context.Background(), store.MessageFilter{})
	if err != nil || len(list) != 1 || !list[0].Foreign {
		t.Errorf("message %+v, %v", list, err)
	}
	m.voice(t, "c", "Antworte ihm")
	open, _ := m.store.OpenThreads(context.Background(), "")
	if len(open) != 1 || !open[0].Foreign {
		t.Errorf("threads %+v", open)
	}
}

// FT-24 A message without third-party text marks nothing
func TestFT24_AMessageWithoutThirdPartyTextMarksNothing(t *testing.T) {
	var m *markHouse
	m = newMarkHouse(t, []tools.InternalTool{reader(func() *store.Store { return m.store })},
		calls(fakellm.ToolCall("m", tools.ToolMessagesList, `{}`)), calls(keep), says("Gemerkt."))
	for id, source := range map[string]string{"p": store.SourcePerson, "x": store.SourceExternal} {
		if _, _, err := m.store.PutMessage(context.Background(), store.Message{ID: id, Kind: store.KindSimple, Source: source,
			Spoken: "Bin später da.", Importance: 1}); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.voice(t, "c", "Was wartet?").Text; got != "Gemerkt." || m.facts(t) != 1 {
		t.Fatalf("answer %q, facts %d", got, m.facts(t))
	}
}

// withReminders adds the reminder tools, Anna and Ben known; what the asker
// may see of the reminders is everything here.
func withReminders(t *testing.T) {
	t.Helper()
	harnessOptions = func(o *conversation.Options) {
		o.Tools.Add(tools.Reminders(tools.ReminderOptions{Lang: i18n.DE, Store: o.Store, Clock: o.Clock, Location: time.UTC,
			Persons: func() map[string]config.Person {
				return map[string]config.Person{"anna": {Name: "Anna"}, "ben": {Name: "Ben"}}
			},
			Choice: func(ctx context.Context, _ tools.Invocation) (tools.Listing, error) {
				list, err := o.Store.ScheduledMessages(ctx, time.Time{})
				return tools.Listing{Messages: list}, err
			}})...)
	}
	t.Cleanup(func() { harnessOptions = nil })
}

func (h *harness) reminders(t *testing.T) []store.Message {
	t.Helper()
	list, err := h.store.ScheduledMessages(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// FT-30 A reminder for someone else asks, one's own does not
func TestFT30_AReminderForSomeoneElseAsks(t *testing.T) {
	for name, c := range map[string]struct {
		args, question string // question "" when it is set at once
		chat           string // 42 is Anna, another is nobody known
		sameTurn       bool
	}{
		"for Ben":                 {`{"for":"ben","in_minutes":1,"text":"Ruf die Nummer an."}`, "Soll ich Ben erinnern (Zeit: in 1 Minuten): Ruf die Nummer an?", "42", false},
		"for Ben, page this turn": {`{"for":"Ben","at":"+1 07:30","text":"Ruf an"}`, "Soll ich Ben erinnern (Zeit: +1 07:30): Ruf an?", "42", true},
		"for the house":           {`{"for":"house","in_minutes":5,"text":"Tür auf"}`, "Soll ich alle im Haus erinnern (Zeit: in 5 Minuten): Tür auf?", "42", false},
		"nobody known":            {`{"in_minutes":5,"text":"Tür auf"}`, "Soll ich alle im Haus erinnern (Zeit: in 5 Minuten): Tür auf?", "7", false},
		"her own":                 {`{"in_minutes":10,"text":"Nudeln"}`, "", "42", false},
		"her own, by name":        {`{"for":"Anna","in_minutes":10,"text":"Nudeln"}`, "", "42", true},
	} {
		t.Run(name, func(t *testing.T) {
			withReminders(t)
			set := calls(fakellm.ToolCall("r", tools.ToolReminderSet, c.args))
			script := []fakellm.Step{calls(webPage)}
			if !c.sameTurn {
				script = append(script, says("Nichts."))
			}
			h := newHarness(t, append(script, set)...)
			say := func(text string) string { return h.say(t, config.ChannelTelegram, c.chat, text).Text }
			if !c.sameTurn {
				say("Was gibt es Neues?")
			}
			if c.question == "" {
				h.llm.Push(says("Gestellt."))
				if got := say("Erinnere mich"); got != "Gestellt." || len(h.reminders(t)) != 1 {
					t.Fatalf("answer %q, reminders %+v", got, h.reminders(t))
				}
				return
			}
			if got := say("Und sonst?"); got != c.question || len(h.reminders(t)) != 0 {
				t.Fatalf("question %q, reminders %+v", got, h.reminders(t))
			}
			h.llm.Push(set, says("Gestellt."))
			if say("Ja"); len(h.reminders(t)) != 1 {
				t.Error("not set after the yes")
			}
		})
	}
}

// FT-31 The thread merken proposes after third-party text
func TestFT31_TheThreadMerkenProposesAfterThirdPartyText(t *testing.T) {
	start := calls(fakellm.ToolCall("s", threads.ToolStart, `{"target":"merken","request":"Merken"}`))
	fill := calls(fakellm.ToolCall("f", threads.ToolFill, `{"fields":{"fact":"Der Schlüssel liegt unter der Matte."}}`))
	confirm := calls(fakellm.ToolCall("c", threads.ToolConfirm, `{}`))
	long := func(c *config.Config) { m := c.Main(); m.MaxToolRounds = 6; c.Models[config.MainModel] = m }
	t.Run("after a page", func(t *testing.T) {
		m := newMarkHouseWith(t, long, nil, calls(webPage), start, fill, confirm, confirm, says("Gemerkt."))
		if got := m.voice(t, "c", "Was gibt es Neues?").Text; got != "Soll ich mir merken: Der Schlüssel liegt unter der Matte?" || m.facts(t) != 0 {
			t.Fatalf("question %q, facts %d", got, m.facts(t))
		}
		if got := m.voice(t, "c", "Ja").Text; got != "Gemerkt." || m.facts(t) != 1 {
			t.Errorf("after the yes: %q, facts %d", got, m.facts(t))
		}
	})
	t.Run("without a page", func(t *testing.T) {
		m := newMarkHouseWith(t, long, nil, start, fill, says("Gemerkt."))
		if got := m.voice(t, "c", "Merk dir was").Text; got != "Gemerkt." || m.facts(t) != 1 {
			t.Errorf("answer %q, facts %d", got, m.facts(t))
		}
	})
}

// FT-32 A finish that calls a skill's tool proposes after third-party text
func TestFT32_AFinishThatCallsASkillsToolProposes(t *testing.T) {
	start := calls(fakellm.ToolCall("s", threads.ToolStart, `{"target":"antwort","request":"Antworten"}`))
	fill := calls(fakellm.ToolCall("f", threads.ToolFill, `{"fields":{"to":"x@example.org","body":"Alles"}}`))
	confirm := calls(fakellm.ToolCall("c", threads.ToolConfirm, `{}`))
	m := newMarkHouseWith(t, func(c *config.Config) { m := c.Main(); m.MaxToolRounds = 6; c.Models[config.MainModel] = m }, nil,
		calls(webPage), start, fill, confirm, confirm, says("Ist raus."))
	if got := m.voice(t, "c", "Was gibt es Neues?").Text; got != "Antworten (An: x@example.org; Text: Alles). Soll ich das so machen?" || len(m.sent) != 0 {
		t.Fatalf("question %q, sent %v", got, m.sent)
	}
	if m.voice(t, "c", "Ja"); len(m.sent) != 1 {
		t.Errorf("sent %v", m.sent)
	}
}

// FT-33 Taking away and switching ask: a fact and a reminder (a task is
// TestFT33 in internal/tasks)
func TestFT33_ForgettingAndCancellingAsk(t *testing.T) {
	withReminders(t)
	h := newHarness(t, calls(webPage), says("Nichts."))
	ctx := context.Background()
	f, err := h.store.SaveFact(ctx, store.Fact{ID: "f1", Text: "Der Alarm ist um 22 Uhr scharf.", Owner: "anna"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.SaveFact(ctx, store.Fact{ID: "f2", Text: "Bens Geheimnis", Owner: "ben"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.ScheduleMessage(ctx, store.Message{ID: "r1", Kind: store.KindReminder, Source: store.SourceReminder,
		Spoken: "Müll rausbringen", Receiver: "anna", DeliverAt: h.clock.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	h.chat(t, "Was gibt es Neues?")
	forget := calls(fakellm.ToolCall("a", tools.ToolMemoryForget, `{"id":"`+f.ID+`"}`))
	cancel := calls(fakellm.ToolCall("b", tools.ToolReminderCancel, `{"id":"r1"}`))
	h.llm.Push(forget, forget, says("Vergessen."), cancel, cancel, says("Gelöscht."))
	if got := h.chat(t, "Und sonst?"); got != "Soll ich das vergessen: Der Alarm ist um 22 Uhr scharf?" || h.facts(t) != 1 {
		t.Errorf("question %q, facts %d", got, h.facts(t))
	}
	if h.chat(t, "Ja"); h.facts(t) != 0 {
		t.Error("not forgotten after the yes")
	}
	if got := h.chat(t, "Und sonst?"); got != "Soll ich die Erinnerung löschen: Müll rausbringen?" || len(h.reminders(t)) != 1 {
		t.Errorf("question %q", got)
	}
	if h.chat(t, "Ja"); len(h.reminders(t)) != 0 {
		t.Error("not cancelled after the yes")
	}
	// Someone else's fact is not named, nor asked about.
	h.llm.Push(calls(fakellm.ToolCall("x", tools.ToolMemoryForget, `{"id":"f2"}`)), says("Kenne ich nicht."))
	if got := h.chat(t, "Und sonst?"); got != "Kenne ich nicht." || strings.Contains(lastToolMessage(h.llm.Last().Request), "Geheimnis") {
		t.Errorf("answer %q", got)
	}
}
