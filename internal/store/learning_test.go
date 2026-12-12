package store_test

import (
	"context"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// KN-28 (the store's part) Rows no learning run read go after 24 hours
func TestKN28_LearningRowsGoAfter24Hours(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	clk := fakeclock.NewFake(now)
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	// Given a row older than 24 hours and one of an hour ago
	for _, at := range []time.Time{now.Add(-25 * time.Hour), now.Add(-time.Hour)} {
		if err := st.AddLearningRow(ctx, store.LearningRow{At: at, Person: "anna", Source: store.LearningSourceTurn, Said: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	// When finished rows are pruned
	p, err := st.PruneFinished(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Then the old one went, counted, and the new one stays
	rows, _ := st.LearningRows(ctx, "anna")
	if p.LearningLog != 1 || len(rows) != 1 || !rows[0].At.Equal(now.Add(-time.Hour)) {
		t.Errorf("pruned %d, left %+v", p.LearningLog, rows)
	}
	// And rows a run read are deleted by their ids
	if err := st.DeleteLearningRows(ctx, []int64{rows[0].ID}); err != nil {
		t.Fatal(err)
	}
	if rows, _ := st.LearningRows(ctx, ""); len(rows) != 0 {
		t.Errorf("left %+v", rows)
	}
}

// KN-14 The facts so far stay certain: a fact saved without a certainty is
// certain and keeps its author; a presumption reads back as one, and saving
// it again (an edit on the page) keeps it a presumption.
func TestKN14_TheFactsSoFarStayCertain(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.SaveFact(ctx, store.Fact{ID: "a", Text: "Der Sicherungskasten ist im Keller.", Author: "anna"}); err != nil {
		t.Fatal(err)
	}
	if err := st.ReplaceFacts(ctx, []store.Fact{{ID: "b", Text: "Importiert.", Owner: store.OwnerHouse}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveFact(ctx, store.Fact{ID: "c", Text: "Anna mag Jazz.", Owner: "anna", Author: store.AuthorMira,
		Certainty: store.CertaintyPresumed}); err != nil {
		t.Fatal(err)
	}
	all, err := st.AllFacts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]store.Fact{}
	for _, f := range all {
		got[f.ID] = f
	}
	if got["a"].Certainty != store.CertaintyCertain || got["a"].Author != "anna" || got["b"].Certainty != store.CertaintyCertain {
		t.Errorf("certain facts %+v %+v", got["a"], got["b"])
	}
	c := got["c"]
	if !c.Presumed() || c.Author != store.AuthorMira {
		t.Fatalf("presumption %+v", c)
	}
	c.Text = "Anna mag Jazz sehr."
	if _, err := st.SaveFact(ctx, c); err != nil {
		t.Fatal(err)
	}
	if again, _ := st.GetFact(ctx, "c"); !again.Presumed() {
		t.Errorf("edited presumption %+v", again)
	}
}
