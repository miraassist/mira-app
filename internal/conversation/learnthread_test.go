package conversation_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// KN-35 How a thread ended goes into the log: for Anna, none for Ben whose
// learning is off, and none at all for a thread in a private area.
func TestKN35_HowAThreadEndedGoesIntoTheLog(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	lg := &learning.Log{Store: st, Log: quiet}
	private := map[string]bool{"gaeste": true}
	var mu sync.Mutex
	var told [][]string
	kochen := skills.Skill{Name: "kochen", Description: "Kochen", Body: "Koch.", Target: &skills.Target{Plan: true, Bound: skills.BoundRoom}}
	m := threads.New(threads.Options{Lang: i18n.DE, Store: st, Targets: []skills.Skill{kochen}, Logger: quiet,
		Record: func(context.Context, string, string, string, bool) error { return nil },
		Summarized: func(ctx context.Context, th store.Thread, persons []string, summary string) {
			mu.Lock()
			told = append(told, persons)
			mu.Unlock()
			area, _ := strings.CutPrefix(th.Place, "area:")
			lg.NoteThread(ctx, time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC), th.ID, private[area], persons, summary)
		}})
	// Given Ben with learning off
	if err := st.SetLearningOff(ctx, "ben", true); err != nil {
		t.Fatal(err)
	}
	// And a thread of Anna and Ben in the kitchen, and one of Anna in the private guest room
	end := func(area string, participants ...string) {
		t.Helper()
		key := "voice:" + area
		if _, err := st.UpsertSession(ctx, store.Session{Key: key, Channel: "voice", AreaID: area}, time.Hour); err != nil {
			t.Fatal(err)
		}
		if _, err := m.Start(ctx, tools.Invocation{SessionKey: key, Channel: config.ChannelVoice, Area: area, Place: "area:" + area},
			"kochen", "Lasagne"); err != nil {
			t.Fatal(err)
		}
		open, _ := st.OpenThreads(ctx, "")
		id := open[0].ID
		for _, p := range participants {
			if err := st.AddThreadParticipant(ctx, id, p); err != nil {
				t.Fatal(err)
			}
		}
		// When the thread ends
		if err := m.CancelThread(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	end("kueche", "voice:person:anna", "telegram:person:ben", "voice:kueche")
	end("gaeste", "voice:person:anna")
	// Then a row with its summary, source "thread", is in the log for Anna, none for Ben
	rows, _ := st.LearningRows(ctx, "")
	if len(rows) != 1 || rows[0].Person != "anna" || rows[0].Source != store.LearningSourceThread ||
		!strings.Contains(rows[0].Said, "Lasagne") || strings.Contains(rows[0].Said, "festgehalten von Mira") {
		t.Fatalf("rows %+v", rows)
	}
	if len(told) != 2 || strings.Join(told[0], ",") != "anna,ben" {
		t.Errorf("persons told %v", told)
	}
}
