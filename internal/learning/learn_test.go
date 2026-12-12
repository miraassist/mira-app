package learning_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// thursday 18:30; the event of the tests is on Saturday.
var thursday = time.Date(2026, 12, 10, 18, 30, 0, 0, time.UTC)

// fakeAgent answers the learning run per person and notes what it was asked.
type fakeAgent struct {
	mu      sync.Mutex
	answers map[string]string // person (by a word of the instruction) → answer
	fail    map[string]bool
	asked   []string
	steps   []string
}

func (f *fakeAgent) AskRun(_ context.Context, _, instruction string, _ json.RawMessage) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, instruction)
	for who, a := range f.answers {
		if strings.Contains(instruction, "Person: "+who+".") {
			if f.fail[who] {
				return "", "call-" + who, errors.New("model unreachable")
			}
			return a, "call-" + who, nil
		}
	}
	return `{"said":[],"presumptions":[],"drop":[],"confirm":[],"talking_points":[],"curiosity":[]}`, "call-x", nil
}

func (f *fakeAgent) step(_ context.Context, callID, kind string, body json.RawMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.steps = append(f.steps, callID+" "+kind+" "+string(body))
	return nil
}

func learner(t *testing.T, st *store.Store, clk *fakeclock.Fake, ag *fakeAgent) (*learning.Learner, *logcap.Lines) {
	log, lines := logcap.Logger()
	return &learning.Learner{Store: st, Ask: ag, Step: ag.step, Now: clk.Now, Loc: time.UTC, Lang: i18n.DE, Log: log,
		Name: func(p string) string { return map[string]string{"anna": "Anna", "ben": "Ben"}[p] }}, lines
}

func row(t *testing.T, st *store.Store, person, said, answer string, at time.Time) int64 {
	t.Helper()
	if err := st.AddLearningRow(context.Background(), store.LearningRow{At: at, Person: person, Source: store.LearningSourceTurn,
		Channel: "voice", Said: said, Answer: answer}); err != nil {
		t.Fatal(err)
	}
	rows, _ := st.LearningRows(context.Background(), person)
	return rows[len(rows)-1].ID
}

// KN-06 The code sets the time of a talking point
func TestKN06_TheCodeSetsTheTimeOfATalkingPoint(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	// Given a log row of Anna on Thursday
	r := row(t, st, "anna", "Am Samstag ist Gartenfest bei unserem Verein.", "Schön!", thursday)
	ag := &fakeAgent{answers: map[string]string{"Anna": `{"said":[],"presumptions":[],"drop":[],"confirm":[],
		"talking_points":[{"line":"Anna ist am Samstag beim Gartenfest ihres Vereins","day":"2026-12-12"}],"curiosity":[]}`}}
	l, _ := learner(t, st, clk, ag)
	// When the learning run answers a talking point for the event on Saturday
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then it is Anna's, from Sunday until Tuesday at the end of the day
	tps, _ := st.TalkingPoints(ctx, "anna")
	if len(tps) != 1 {
		t.Fatalf("talking points %+v", tps)
	}
	tp := tps[0]
	if tp.Source != store.TalkingPointTold || tp.About != "2026-12-12" ||
		!tp.From.Equal(time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)) || !tp.Until.Equal(time.Date(2026, 12, 15, 23, 59, 59, 0, time.UTC)) {
		t.Errorf("talking point %+v", tp)
	}
	// And the row it read is gone
	if rows, _ := st.LearningRows(ctx, ""); len(rows) != 0 {
		t.Errorf("rows left %+v (read %d)", rows, r)
	}
	// And the same line kept again replaces it
	row(t, st, "anna", "Das Gartenfest ist doch erst Sonntag.", "Ah, gut.", thursday)
	ag.answers["Anna"] = `{"said":[],"presumptions":[],"drop":[],"confirm":[],
		"talking_points":[{"line":"Anna ist am Samstag beim Gartenfest ihres Vereins","day":"2026-12-13"}],"curiosity":[]}`
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	tps, _ = st.TalkingPoints(ctx, "anna")
	if len(tps) != 1 || tps[0].About != "2026-12-13" {
		t.Errorf("after the second run %+v", tps)
	}
}

// KN-07 A talking point is refused when it cannot be (a day in the past, not
// a date; the quiet person comes with step 5)
func TestKN07_ATalkingPointIsRefusedWhenItCannotBe(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	row(t, st, "anna", "Gestern war Gartenfest, nächste Woche fahre ich weg.", "Schön!", thursday)
	ag := &fakeAgent{answers: map[string]string{"Anna": `{"said":[{"text":"Anna ist im Gartenverein.","row":1}],"presumptions":[],"drop":[],"confirm":[],
		"talking_points":[{"line":"Gartenfest","day":"2026-12-09"},{"line":"Anna fährt weg","day":"nächste Woche"}],"curiosity":[]}`}}
	l, lines := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then each is refused with its reason, and the rest of the answer is written
	if tps, _ := st.TalkingPoints(ctx, "anna"); len(tps) != 0 {
		t.Errorf("talking points kept %+v", tps)
	}
	if facts, _ := st.AllFacts(ctx, "anna"); len(facts) != 1 || facts[0].Author != "anna" || facts[0].Presumed() {
		t.Errorf("facts %+v", facts)
	}
	if !strings.Contains(lines.String(), "the day is past") || !strings.Contains(lines.String(), "is not a date") {
		t.Errorf("log %s", lines.String())
	}
	if len(ag.steps) != 1 || !strings.Contains(ag.steps[0], "call-Anna refused") || !strings.Contains(ag.steps[0], "the day is past") {
		t.Errorf("steps %v", ag.steps)
	}
}

// KN-17 The learning run touches only Mira's own facts
func TestKN17_TheLearningRunTouchesOnlyMirasOwnFacts(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday.Add(-24 * time.Hour))
	st := open(t, clk)
	// Given Anna's fact she said, a presumed fact of Mira's (kept yesterday), and log rows of Anna
	st.SaveFact(ctx, store.Fact{ID: "said1", Owner: "anna", Author: "anna", Text: "Anna mag Tee."})
	st.SaveFact(ctx, store.Fact{ID: "mira1", Owner: "anna", Author: store.AuthorMira, Certainty: store.CertaintyPresumed,
		Text: "Anna steht früh auf."})
	clk.Set(thursday)
	r1 := row(t, st, "anna", "Ich hab zwei Katzen, Mimi und Momo.", "Wie schön!", thursday)
	r2 := row(t, st, "anna", "Ich spiele Cembalo.", "Toll!", thursday)
	// When the run answers to drop both, six new presumptions and two facts Anna said plainly
	ag := &fakeAgent{answers: map[string]string{"Anna": `{"said":[{"text":"Anna hat zwei Katzen, Mimi und Momo.","row":` + itoa(r1) + `},
		{"text":"Anna spielt Cembalo.","row":` + itoa(r2) + `}],
		"presumptions":[{"text":"P1"},{"text":"P2"},{"text":"P3"},{"text":"P4"},{"text":"P5"},{"text":"P6"}],
		"drop":["said1","mira1"],"confirm":[],"talking_points":[],"curiosity":[]}`}}
	l, _ := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then dropping Anna's fact and the sixth presumption are refused with their reason
	facts, _ := st.AllFacts(ctx, "anna")
	byText := map[string]store.Fact{}
	presumed := 0
	for _, f := range facts {
		byText[f.Text] = f
		if f.Presumed() {
			presumed++
		}
	}
	if _, ok := byText["Anna mag Tee."]; !ok {
		t.Error("Anna's own fact was dropped")
	}
	if _, ok := byText["Anna steht früh auf."]; ok {
		t.Error("Mira's contradicted presumption stayed")
	}
	if presumed != 5 {
		t.Errorf("%d presumptions kept, want 5", presumed)
	}
	for _, said := range []string{"Anna hat zwei Katzen, Mimi und Momo.", "Anna spielt Cembalo."} {
		if f, ok := byText[said]; !ok || f.Author != "anna" || f.Presumed() || f.Source != learning.SourceLearning {
			t.Errorf("said %q: %+v", said, f)
		}
	}
	if len(ag.steps) != 1 || !strings.Contains(ag.steps[0], "not one of Mira's presumptions") || !strings.Contains(ag.steps[0], "more than 5 presumptions") {
		t.Errorf("steps %v", ag.steps)
	}
	// And a later run the same day keeps no more presumptions
	row(t, st, "anna", "Noch was.", "Ja?", thursday)
	ag.answers["Anna"] = `{"said":[],"presumptions":[{"text":"P7"}],"drop":[],"confirm":[],"talking_points":[],"curiosity":[]}`
	l.Hour(ctx)
	if f, _ := st.AllFacts(ctx, "anna"); len(f) != len(facts) {
		t.Errorf("a presumption beyond the day's bound was kept: %d facts", len(f))
	}
}

// KN-19 A presumption confirmed becomes the person's
func TestKN19_APresumptionConfirmedBecomesThePersons(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	st.SaveFact(ctx, store.Fact{ID: "mira1", Owner: "anna", Author: store.AuthorMira, Certainty: store.CertaintyPresumed,
		Text: "Anna fährt werktags früh mit dem Auto los."})
	st.SaveFact(ctx, store.Fact{ID: "mira2", Owner: "anna", Author: store.AuthorMira, Certainty: store.CertaintyPresumed,
		Text: "Anna hört abends Jazz."})
	r := row(t, st, "anna", "Ja, ich fahr jeden Morgen um sieben mit dem Auto zur Arbeit.", "Gut zu wissen.", thursday)
	// When the run confirms one naming that row, and one naming no row of Anna
	ag := &fakeAgent{answers: map[string]string{"Anna": `{"said":[],"presumptions":[],"drop":[],
		"confirm":[{"id":"mira1","row":` + itoa(r) + `},{"id":"mira2","row":999}],"talking_points":[],"curiosity":[]}`}}
	l, _ := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then the first is certain with Anna as its author; the second is refused
	f1, _ := st.GetFact(ctx, "mira1")
	f2, _ := st.GetFact(ctx, "mira2")
	if f1.Presumed() || f1.Author != "anna" {
		t.Errorf("confirmed %+v", f1)
	}
	if !f2.Presumed() || f2.Author != store.AuthorMira {
		t.Errorf("refused %+v", f2)
	}
}

// KN-24 Talking points go when done or past
func TestKN24_TalkingPointsGoWhenDoneOrPast(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	// Given a talking point whose time ran out and one still due (one brought up comes with step 4)
	err := st.ApplyLearned(ctx, store.Learned{Person: "anna", TalkingPoints: []store.TalkingPoint{
		{ID: "old", Line: "Alt", Source: store.TalkingPointTold, From: thursday.Add(-96 * time.Hour), Until: thursday.Add(-time.Hour)},
		{ID: "due", Line: "Fällig", Source: store.TalkingPointCuriosity, From: thursday, Until: thursday.Add(72 * time.Hour)}}})
	if err != nil {
		t.Fatal(err)
	}
	// When finished rows are pruned
	p, err := st.PruneFinished(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Then the past one is deleted, the due one stays
	tps, _ := st.TalkingPoints(ctx, "")
	if p.TalkingPoints != 1 || len(tps) != 1 || tps[0].ID != "due" {
		t.Errorf("pruned %d, left %+v", p.TalkingPoints, tps)
	}
}

// KN-26 Learning runs every hour only when something is new
func TestKN26_LearningRunsOnlyForWhatIsNew(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	ag := &fakeAgent{answers: map[string]string{}}
	l, _ := learner(t, st, clk, ag)
	// With no rows at all, no run
	if out, err := l.Hour(ctx); err != nil || len(ag.asked) != 0 || out != "nichts Neues" {
		t.Fatalf("%q %v %d", out, err, len(ag.asked))
	}
	// Given log rows of Anna and none of Ben
	row(t, st, "anna", "Ich mag Jazz.", "Schön.", thursday)
	row(t, st, "anna", "Mach Musik an.", "Läuft.", thursday)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then one run for Anna, with her two rows, and her rows are deleted
	if len(ag.asked) != 1 || !strings.Contains(ag.asked[0], "Person: Anna.") || !strings.Contains(ag.asked[0], "„Ich mag Jazz.“ → „Schön.“") ||
		!strings.Contains(ag.asked[0], "„Mach Musik an.“") {
		t.Errorf("asked %v", ag.asked)
	}
	if rows, _ := st.LearningRows(ctx, ""); len(rows) != 0 {
		t.Errorf("rows left %+v", rows)
	}
	// And when a run fails, its person's rows stay for the next hour while the others go on
	row(t, st, "anna", "Noch was.", "Ja?", thursday)
	row(t, st, "ben", "Ich spiele Fußball.", "Super.", thursday)
	ag.answers["Anna"] = "x"
	ag.fail = map[string]bool{"Anna": true}
	if _, err := l.Hour(ctx); err == nil {
		t.Error("a failed run was not reported")
	}
	if rows, _ := st.LearningRows(ctx, "anna"); len(rows) != 1 {
		t.Errorf("Anna's rows %+v", rows)
	}
	if rows, _ := st.LearningRows(ctx, "ben"); len(rows) != 0 {
		t.Errorf("Ben's rows %+v", rows)
	}
}

// KN-29 At most one curiosity question a day
func TestKN29_AtMostOneCuriosityQuestionADay(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	row(t, st, "anna", "Ich höre abends gern Radio.", "Schön.", thursday)
	ag := &fakeAgent{answers: map[string]string{"Anna": `{"said":[],"presumptions":[],"drop":[],"confirm":[],"talking_points":[],
		"curiosity":[{"line":"Welche Musik Anna am liebsten hört"},{"line":"Zweite Frage"}]}`}}
	l, _ := learner(t, st, clk, ag)
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	tps, _ := st.TalkingPoints(ctx, "anna")
	if len(tps) != 1 || tps[0].Source != store.TalkingPointCuriosity || !tps[0].From.Equal(thursday) ||
		!tps[0].Until.Equal(time.Date(2026, 12, 13, 23, 59, 59, 0, time.UTC)) {
		t.Fatalf("curiosity %+v", tps)
	}
	// Given a curiosity question of Anna kept today; when a later run answers another one
	row(t, st, "anna", "Und Jazz.", "Gut.", thursday)
	ag.answers["Anna"] = `{"said":[],"presumptions":[],"drop":[],"confirm":[],"talking_points":[],"curiosity":[{"line":"Noch eine"}]}`
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then it is refused, and the instruction said there was one today
	if tps, _ := st.TalkingPoints(ctx, "anna"); len(tps) != 1 {
		t.Errorf("talking points %+v", tps)
	}
	if !strings.Contains(ag.asked[1], "heute gab es schon eine") {
		t.Errorf("instruction %s", ag.asked[1])
	}
}

// KN-31 Switching on gives each person a first curiosity question at once
func TestKN31_TheFirstRunGivesACuriosityQuestionAtOnce(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	st.SaveFact(ctx, store.Fact{ID: "a1", Owner: "anna", Author: "anna", Text: "Anna gärtnert gern."})
	ag := &fakeAgent{answers: map[string]string{
		"Anna": `{"said":[],"presumptions":[],"drop":[],"confirm":[],"talking_points":[],"curiosity":[{"line":"Was Anna gerade anbaut"}]}`,
		"Ben":  `{"said":[],"presumptions":[],"drop":[],"confirm":[],"talking_points":[],"curiosity":[{"line":"Was Ben am Wochenende am liebsten macht"}]}`}}
	l, _ := learner(t, st, clk, ag)
	// When the property is switched on: one run per person
	for _, p := range []string{"anna", "ben"} {
		if done, _ := st.FirstRunDone(ctx, p); done {
			t.Fatalf("%s done before", p)
		}
		if err := l.First(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	// Then each keeps one curiosity question, due at once, and the run is noted
	for _, p := range []string{"anna", "ben"} {
		tps, _ := st.TalkingPoints(ctx, p)
		if len(tps) != 1 || tps[0].Source != store.TalkingPointCuriosity || tps[0].From.After(thursday) {
			t.Errorf("%s: %+v", p, tps)
		}
		if done, _ := st.FirstRunDone(ctx, p); !done {
			t.Errorf("%s: first run not noted", p)
		}
	}
	// The first run's instruction says there are no conversations yet and asks only for the question
	if !strings.Contains(ag.asked[0], "Es gibt noch keine Gespräche.") || !strings.Contains(ag.asked[0], "Alle Listen bleiben leer außer curiosity") ||
		!strings.Contains(ag.asked[0], "Anna gärtnert gern.") {
		t.Errorf("instruction %s", ag.asked[0])
	}
	// Switched off and on again, each person gets one again
	if err := (&learning.Log{Store: st, Log: l.Log}).SwitchedOff(ctx); err != nil {
		t.Fatal(err)
	}
	if done, _ := st.FirstRunDone(ctx, "anna"); done {
		t.Error("the first run is still noted after switching off")
	}
	if tps, _ := st.TalkingPoints(ctx, ""); len(tps) != 0 {
		t.Errorf("open talking points after switching off %+v", tps)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// KN-36 The learning run is told what the rows from the house are
func TestKN36_TheLearningRunIsToldWhatTheRowsFromTheHouseAre(t *testing.T) {
	ctx := context.Background()
	clk := fakeclock.NewFake(thursday)
	st := open(t, clk)
	// Given rows with what Mira did and a thread's summary
	if err := st.AddLearningRow(ctx, store.LearningRow{At: thursday, Person: "anna", Source: store.LearningSourceTurn, Channel: "voice",
		Said: "Spiel was von Miles Davis.", Answer: "Läuft.", Did: `music_play {"media_id":"Miles Davis","area":"Wohnzimmer"}`}); err != nil {
		t.Fatal(err)
	}
	if err := st.AddLearningRow(ctx, store.LearningRow{At: thursday, Person: "anna", Source: store.LearningSourceThread,
		Said: "Vorgang „kochen“ erledigt. Bitte: Lasagne."}); err != nil {
		t.Fatal(err)
	}
	ag := &fakeAgent{answers: map[string]string{}}
	l, _ := learner(t, st, clk, ag)
	// When the learning run's instruction is built
	if _, err := l.Hour(ctx); err != nil {
		t.Fatal(err)
	}
	// Then it shows them as such and says to keep interests, never switching times, never said as an observation
	got := ag.asked[0]
	for _, want := range []string{`Mira tat dabei: music_play {"media_id":"Miles Davis","area":"Wohnzimmer"}`,
		"Ein Vorgang endete: Vorgang „kochen“ erledigt. Bitte: Lasagne.", "nie Uhrzeiten, wann etwas geschaltet wird",
		"sagt nie, dass Mira etwas gesehen oder bemerkt hat"} {
		if !strings.Contains(got, want) {
			t.Errorf("instruction lacks %q:\n%s", want, got)
		}
	}
}
