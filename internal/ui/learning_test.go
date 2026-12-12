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
