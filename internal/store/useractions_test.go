package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// RO-03 Old voice actions go: the nightly cleanup deletes what is older than
// 6 weeks and keeps the rest.
func TestRO03_OldVoiceActionsGo(t *testing.T) {
	now := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	for _, age := range []time.Duration{43 * 24 * time.Hour, 41 * 24 * time.Hour} {
		if err := st.AddUserAction(ctx, store.UserAction{At: now.Add(-age), EntityID: "light.kueche", Action: "off"}); err != nil {
			t.Fatal(err)
		}
	}
	p, err := st.PruneFinished(ctx)
	if err != nil {
		t.Fatal(err)
	}
	left, err := st.UserActions(ctx, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if p.UserActions != 1 || len(left) != 1 || !left[0].At.Equal(now.Add(-41*24*time.Hour)) {
		t.Errorf("pruned %d, left %+v", p.UserActions, left)
	}
}
