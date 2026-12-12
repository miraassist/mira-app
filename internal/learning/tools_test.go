package learning_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

func tool(t *testing.T, st *store.Store, name string) tools.InternalTool {
	t.Helper()
	for _, tl := range learning.Tools(i18n.DE, st) {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("no tool %s", name)
	return tools.InternalTool{}
}

func call(t *testing.T, tl tools.InternalTool, person string, on bool) (string, error) {
	t.Helper()
	args, _ := json.Marshal(map[string]bool{"on": on})
	return tl.Run(context.Background(), tools.Invocation{Person: person, Args: args})
}

// KN-10 Quiet deletes and refuses
func TestKN10_QuietDeletesAndRefuses(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	// Given Ben with two open talking points
	keep(t, st, "ben",
		store.TalkingPoint{ID: "a", Line: "Fußballspiel", Source: store.TalkingPointTold, From: thursday, Until: thursday.Add(48 * time.Hour)},
		store.TalkingPoint{ID: "b", Line: "Lieblingsessen", Source: store.TalkingPointCuriosity, From: thursday, Until: thursday.Add(48 * time.Hour)})
	// When Ben's talking points are switched quiet
	out, err := call(t, tool(t, st, learning.ToolTalkingPointsQuiet), "ben", true)
	if err != nil || !strings.Contains(out, "abgeschaltet") {
		t.Fatalf("%q %v", out, err)
	}
	// Then both are deleted
	if tps, _ := st.TalkingPoints(ctx, "ben"); len(tps) != 0 {
		t.Errorf("open %+v", tps)
	}
	// And none stands in his turns
	talk, _, _ := talkSetupOn(t, clk, st)
	keep(t, st, "ben", store.TalkingPoint{ID: "c", Line: "Neu", Source: store.TalkingPointTold, From: thursday, Until: thursday.Add(48 * time.Hour)})
	if _, _, ok := talk.Due(ctx, "ben"); ok {
		t.Error("a talking point for a quiet person")
	}
	// And a learning run refuses a new one, while his turns are still logged
	log, _ := logcap.Logger()
	(&learning.Log{Store: st, Log: log}).Note(ctx, conversation.LearnTurn{At: thursday, Person: "ben", Channel: config.ChannelVoice,
		Said: "Am Samstag spiele ich Fußball.", Answer: "Viel Spaß!"})
	rows, _ := st.LearningRows(ctx, "ben")
	if len(rows) != 1 {
		t.Fatalf("not logged %+v", rows)
	}
	ag := &fakeAgent{answers: map[string]string{"Ben": `{"said":[],"presumptions":[],"drop":[],"confirm":[],
		"talking_points":[{"line":"Ben spielt am Samstag Fußball","day":"2026-12-12"}],"curiosity":[{"line":"Was Ben gern isst"}]}`}}
	l, _ := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	if len(ag.steps) != 1 || strings.Count(ag.steps[0], "switched talking points quiet") != 2 {
		t.Errorf("steps %v", ag.steps)
	}
	// An unknown speaker cannot switch anything
	if _, err := call(t, tool(t, st, learning.ToolTalkingPointsQuiet), "", true); err == nil {
		t.Error("an unknown speaker switched")
	}
}

// KN-11 Quiet can be switched off again
func TestKN11_QuietCanBeSwitchedOffAgain(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	if err := st.SetQuiet(ctx, "ben", true); err != nil {
		t.Fatal(err)
	}
	if _, err := call(t, tool(t, st, learning.ToolTalkingPointsQuiet), "ben", false); err != nil {
		t.Fatal(err)
	}
	row(t, st, "ben", "Am Samstag spiele ich Fußball.", "Viel Spaß!", thursday)
	ag := &fakeAgent{answers: map[string]string{"Ben": `{"said":[],"presumptions":[],"drop":[],"confirm":[],
		"talking_points":[{"line":"Ben spielt am Samstag Fußball","day":"2026-12-12"}],"curiosity":[]}`}}
	l, _ := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	if tps, _ := st.TalkingPoints(ctx, "ben"); len(tps) != 1 {
		t.Errorf("talking points %+v", tps)
	}
}

// KN-18 Learning off deletes Mira's presumptions
func TestKN18_LearningOffDeletesMirasPresumptions(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	// Given Anna's memory with her own facts and two presumed facts of Mira's, and log rows of Anna
	st.SaveFact(ctx, store.Fact{ID: "own", Owner: "anna", Author: "anna", Text: "Anna mag Tee."})
	for _, id := range []string{"p1", "p2"} {
		st.SaveFact(ctx, store.Fact{ID: id, Owner: "anna", Author: store.AuthorMira, Certainty: store.CertaintyPresumed, Text: "Vermutung " + id})
	}
	row(t, st, "anna", "Hallo", "Hallo", thursday)
	// When Anna switches learning off
	out, err := call(t, tool(t, st, learning.ToolLearningOff), "anna", true)
	if err != nil || !strings.Contains(out, "abgeschaltet") {
		t.Fatalf("%q %v", out, err)
	}
	// Then the two presumed facts and her log rows are deleted, her own facts stay
	facts, _ := st.AllFacts(ctx, "anna")
	if len(facts) != 1 || facts[0].ID != "own" {
		t.Errorf("facts %+v", facts)
	}
	if rows, _ := st.LearningRows(ctx, "anna"); len(rows) != 0 {
		t.Errorf("rows %+v", rows)
	}
	// And her next turn is not logged, and a first run asks nothing
	log, _ := logcap.Logger()
	(&learning.Log{Store: st, Log: log}).Note(ctx, conversation.LearnTurn{At: thursday, Person: "anna", Channel: config.ChannelVoice, Said: "x", Answer: "y"})
	if rows, _ := st.LearningRows(ctx, "anna"); len(rows) != 0 {
		t.Errorf("logged after off %+v", rows)
	}
	ag := &fakeAgent{answers: map[string]string{}}
	l, _ := learner(t, st, clk, ag)
	if err := l.First(ctx, "anna"); err != nil || len(ag.asked) != 0 {
		t.Errorf("first run: %v, asked %d", err, len(ag.asked))
	}
	// Switched on again, her turns are logged again
	if _, err := call(t, tool(t, st, learning.ToolLearningOff), "anna", false); err != nil {
		t.Fatal(err)
	}
	(&learning.Log{Store: st, Log: log}).Note(ctx, conversation.LearnTurn{At: thursday, Person: "anna", Channel: config.ChannelVoice, Said: "x", Answer: "y"})
	if rows, _ := st.LearningRows(ctx, "anna"); len(rows) != 1 {
		t.Errorf("not logged after on %+v", rows)
	}
}

// talkSetupOn is a Talk on an existing store.
func talkSetupOn(t *testing.T, clk *fakeclock.Fake, st *store.Store) (*learning.Talk, *store.Store, *logcap.Lines) {
	log, lines := logcap.Logger()
	return &learning.Talk{Store: st, Judge: &fakeJudge{}, Now: clk.Now, Loc: time.UTC, Lang: i18n.DE, Log: log}, st, lines
}
