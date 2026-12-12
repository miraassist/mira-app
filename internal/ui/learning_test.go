package ui

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// KN-32 The learning is visible on the tab Agenten (the waiting rows; the
// learning runs come with their step)
func TestKN32_TheLearningLogIsVisibleOnTheTabAgenten(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	at := time.Date(2026, 12, 10, 18, 30, 0, 0, time.UTC)
	// Given waiting log rows of Anna
	for _, ch := range []string{"voice", "telegram"} {
		if err := st.AddLearningRow(ctx, store.LearningRow{At: at, Person: "anna", Source: store.LearningSourceTurn,
			Channel: ch, Said: "geheim", Answer: "auch"}); err != nil {
			t.Fatal(err)
		}
	}
	h := New(Options{Token: "secret", Store: st, GettingToKnow: true, Location: time.UTC,
		People: func() []PersonInfo { return []PersonInfo{{Key: "anna", Name: "Anna"}} }})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	// When an admin opens the tab Agenten
	code, body := asHA(t, srv, "GET", "/v1/ui/learning-log", "u-admin", true, "")
	// Then the waiting rows stand with person, time and source, newest first
	var out LearningLog
	if err := json.Unmarshal([]byte(body), &out); err != nil || code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	if !out.On || len(out.Rows) != 2 || out.Rows[0].Person != "Anna" || out.Rows[0].At != "2026-12-10 18:30" ||
		out.Rows[0].Source != "turn" || out.Rows[0].Channel != "telegram" {
		t.Errorf("%+v", out)
	}
	// And someone not an admin gets nothing
	if code, _ := asHA(t, srv, "GET", "/v1/ui/learning-log", "u-anna", false, ""); code != 403 {
		t.Errorf("non-admin got %d", code)
	}
}

// KN-20 The memory's tab shows a presumption as one
func TestKN20_TheMemoryTabShowsAPresumptionAsOne(t *testing.T) {
	srv, _, st := setup(t)
	ctx := context.Background()
	// Given Anna's memory with a fact she said and a presumed fact of Mira's
	st.SaveFact(ctx, store.Fact{ID: "a1", Owner: "anna", Author: "anna", Text: "Anna ist im Gartenverein."})
	st.SaveFact(ctx, store.Fact{ID: "a2", Owner: "anna", Author: store.AuthorMira, Certainty: store.CertaintyPresumed,
		Text: "Anna hört abends Jazz."})
	// When the tab Gedächtnis lists Anna's facts
	code, body := call(t, srv, "GET", "/v1/ui/memory", "secret", "")
	var out Memories
	if err := json.Unmarshal([]byte(body), &out); err != nil || code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	// Then the presumed fact carries the author "Mira" and the mark, the other neither
	seen := 0
	for _, m := range out.Memories {
		for _, f := range m.Facts {
			switch f.ID {
			case "a2":
				seen++
				if !f.Presumed || f.Author != "Mira" {
					t.Errorf("presumption %+v", f)
				}
			case "a1":
				seen++
				if f.Presumed || f.Author == "Mira" {
					t.Errorf("fact %+v", f)
				}
			}
		}
	}
	if seen != 2 {
		t.Errorf("facts not listed: %s", body)
	}
}

// KN-23 The tab Gedächtnis shows a person's talking points, and each can be
// deleted
func TestKN23_TheMemoryTabShowsAPersonsTalkingPoints(t *testing.T) {
	srv, _, st := setup(t)
	ctx := context.Background()
	now := st.Now()
	// Given two open talking points for Anna and one for Ben
	if err := st.ApplyLearned(ctx, store.Learned{Person: "anna", TalkingPoints: []store.TalkingPoint{
		{ID: "t1", Line: "Anna war beim Gartenfest", Source: store.TalkingPointTold, From: now, Until: now.Add(72 * time.Hour)},
		{ID: "t2", Line: "Welche Musik Anna mag", Source: store.TalkingPointCuriosity, From: now, Until: now.Add(72 * time.Hour)}}}); err != nil {
		t.Fatal(err)
	}
	if err := st.ApplyLearned(ctx, store.Learned{Person: "ben", TalkingPoints: []store.TalkingPoint{
		{ID: "t3", Line: "Bens Spiel", Source: store.TalkingPointTold, From: now, Until: now.Add(72 * time.Hour)}}}); err != nil {
		t.Fatal(err)
	}
	// When Anna opens the tab Gedächtnis inside Home Assistant
	code, body := asHA(t, srv, "GET", "/v1/ui/memory", "u-anna", false, "")
	var out Memories
	if err := json.Unmarshal([]byte(body), &out); err != nil || code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	// Then her talking points stand under her memory, with their line and until when; Ben's are not there
	var got []TalkingPointView
	for _, m := range out.Memories {
		if m.Owner == "anna" {
			got = m.TalkingPoints
		}
		if m.Owner == "ben" {
			t.Errorf("Ben's memory shown to Anna")
		}
	}
	if len(got) != 2 || got[0].Line == "" || got[0].Until == "" {
		t.Fatalf("talking points %+v", got)
	}
	// And each can be deleted: hers by her, Ben's not
	if code, _ := asHA(t, srv, "DELETE", "/v1/ui/talking-points/t3", "u-anna", false, ""); code != 404 {
		t.Errorf("Anna deleted Ben's: %d", code)
	}
	if code, _ := asHA(t, srv, "DELETE", "/v1/ui/talking-points/t1", "u-anna", false, ""); code != 200 {
		t.Errorf("Anna could not delete hers: %d", code)
	}
	if tps, _ := st.TalkingPoints(ctx, "anna"); len(tps) != 1 || tps[0].ID != "t2" {
		t.Errorf("left %+v", tps)
	}
}
