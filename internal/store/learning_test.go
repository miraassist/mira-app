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
