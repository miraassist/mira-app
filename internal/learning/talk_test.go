package learning_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

type fakeJudge struct {
	answer string
	err    error
	asked  []string
}

func (f *fakeJudge) Ask(_ context.Context, _, instruction string, _ json.RawMessage) (string, error) {
	f.asked = append(f.asked, instruction)
	return f.answer, f.err
}

func talkSetup(t *testing.T, clk *fakeclock.Fake, j *fakeJudge) (*learning.Talk, *store.Store, *logcap.Lines) {
	st := open(t, clk)
	log, lines := logcap.Logger()
	return &learning.Talk{Store: st, Judge: j, Now: clk.Now, Loc: time.UTC, Lang: i18n.DE, Log: log,
		Quiet: func(t time.Time) bool { return t.Hour() >= 22 || t.Hour() < 7 }}, st, lines
}

func keep(t *testing.T, st *store.Store, person string, tps ...store.TalkingPoint) {
	t.Helper()
	if err := st.ApplyLearned(context.Background(), store.Learned{Person: person, TalkingPoints: tps}); err != nil {
		t.Fatal(err)
	}
}

// KN-03 At most one talking point a day per person
func TestKN03_AtMostOneTalkingPointADayPerPerson(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	talk, st, _ := talkSetup(t, clk, &fakeJudge{answer: `{"raised":true}`})
	// Given two due talking points for Anna
	keep(t, st, "anna",
		store.TalkingPoint{ID: "a", Line: "Gartenfest", Source: store.TalkingPointTold, From: thursday.Add(-time.Hour), Until: thursday.Add(48 * time.Hour)},
		store.TalkingPoint{ID: "b", Line: "Musik", Source: store.TalkingPointCuriosity, From: thursday, Until: thursday.Add(48 * time.Hour)})
	id, line, ok := talk.Due(ctx, "anna")
	if !ok || id != "a" || line != "Gartenfest" {
		t.Fatalf("due %q %q %v", id, line, ok)
	}
	// When the first is brought up
	if err := talk.Check(ctx, id, line, "Wie war eigentlich das Gartenfest?"); err != nil {
		t.Fatal(err)
	}
	// Then no talking point stands in another turn that day; the second comes the next day
	if id, _, ok := talk.Due(ctx, "anna"); ok {
		t.Errorf("a second talking point today: %s", id)
	}
	clk.Advance(14 * time.Hour) // Friday 08:30
	if id, _, ok := talk.Due(ctx, "anna"); !ok || id != "b" {
		t.Errorf("the next day: %q %v", id, ok)
	}
	// And none in the quiet hours
	clk.Advance(14 * time.Hour) // Friday 22:30
	if _, _, ok := talk.Due(ctx, "anna"); ok {
		t.Error("a talking point in the quiet hours")
	}
}

// KN-21 Brought up, a talking point is done; left, it stays
func TestKN21_BroughtUpItIsDoneLeftItStays(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	j := &fakeJudge{answer: `{"raised":false}`}
	talk, st, _ := talkSetup(t, clk, j)
	keep(t, st, "anna", store.TalkingPoint{ID: "a", Line: "Gartenfest", Source: store.TalkingPointTold, From: thursday, Until: thursday.Add(48 * time.Hour)})
	// When the check after the turn answers raised false
	if err := talk.Check(ctx, "a", "Gartenfest", "Ist aus."); err != nil {
		t.Fatal(err)
	}
	// Then it stands in her next turn
	if id, _, ok := talk.Due(ctx, "anna"); !ok || id != "a" {
		t.Fatalf("after false: %q %v", id, ok)
	}
	if !strings.Contains(j.asked[0], "Gartenfest") || !strings.Contains(j.asked[0], "„Ist aus.“") {
		t.Errorf("asked %s", j.asked[0])
	}
	// When it answers raised true, it does not come again
	j.answer = `{"raised":true}`
	talk.Answered(ctx, "a", "Gartenfest", "Sonnig. Wie war eigentlich das Gartenfest?")
	talk.Wait()
	if tps, _ := st.TalkingPoints(ctx, "anna"); len(tps) != 0 {
		t.Errorf("still open %+v", tps)
	}
}

// KN-33 A failed check leaves the talking point open
func TestKN33_AFailedCheckLeavesTheTalkingPointOpen(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	j := &fakeJudge{err: errors.New("model unreachable")}
	talk, st, lines := talkSetup(t, clk, j)
	keep(t, st, "anna", store.TalkingPoint{ID: "a", Line: "Gartenfest", Source: store.TalkingPointTold, From: thursday, Until: thursday.Add(48 * time.Hour)})
	if err := talk.Check(ctx, "a", "Gartenfest", "Wie war das Gartenfest?"); err == nil {
		t.Error("no error")
	}
	j.err, j.answer = nil, "kein JSON"
	if err := talk.Check(ctx, "a", "Gartenfest", "Wie war das Gartenfest?"); err == nil {
		t.Error("no error for an unusable answer")
	}
	// Then a warning names the talking point and the error, and it stands in her next turn
	if !strings.Contains(lines.String(), "talking point check failed") || !strings.Contains(lines.String(), "talking_point=a") ||
		!strings.Contains(lines.String(), "kein JSON") {
		t.Errorf("log %s", lines.String())
	}
	if id, _, ok := talk.Due(ctx, "anna"); !ok || id != "a" {
		t.Errorf("not open: %q %v", id, ok)
	}
}
