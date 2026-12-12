package learning_test

import (
	"context"
	"strings"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

var day = time.Date(2026, 12, 10, 18, 30, 0, 0, time.UTC)

func open(t *testing.T, clk *fakeclock.Fake) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// KN-16 The learning log takes only what it may
func TestKN16_TheLearningLogTakesOnlyWhatItMay(t *testing.T) {
	ctx := context.Background()
	st := open(t, fakeclock.NewFake(day))
	log, _ := logcap.Logger()
	l := &learning.Log{Store: st, Log: log}
	// Given turns of Anna, one of them in a private area, and a turn of an unknown speaker
	l.Note(ctx, conversation.LearnTurn{At: day, Person: "anna", Channel: config.ChannelVoice, Area: "kueche",
		Said: "Am Samstag ist Gartenfest.", Answer: "Schön! Bringst du was mit?"})
	l.Note(ctx, conversation.LearnTurn{At: day, Person: "anna", Channel: config.ChannelVoice, Area: "gaeste", Private: true,
		Said: "Geheim.", Answer: "Gut."})
	l.Note(ctx, conversation.LearnTurn{At: day, Person: "", Channel: config.ChannelVoice, Area: "kueche", Said: "Licht an.", Answer: "Ist an."})
	l.Note(ctx, conversation.LearnTurn{At: day, Person: "anna", Channel: config.ChannelTelegram, Said: "Ich mag Jazz.", Answer: "Notiert."})
	// Then the log has Anna's turns outside the private area, with her words and Mira's answer, source "turn"
	rows, err := st.LearningRows(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows %+v", rows)
	}
	r := rows[0]
	if r.Person != "anna" || r.Source != store.LearningSourceTurn || r.Channel != "voice" || r.Area != "kueche" ||
		r.Said != "Am Samstag ist Gartenfest." || r.Answer != "Schön! Bringst du was mit?" || !r.At.Equal(day) {
		t.Errorf("row %+v", r)
	}
	if rows[1].Channel != "telegram" || rows[1].Said != "Ich mag Jazz." {
		t.Errorf("telegram row %+v", rows[1])
	}
}

// KN-27 Switching off deletes the log (the talking points and the
// presumptions come with their steps)
func TestKN27_SwitchingOffDeletesTheLog(t *testing.T) {
	ctx := context.Background()
	st := open(t, fakeclock.NewFake(day))
	log, lines := logcap.Logger()
	l := &learning.Log{Store: st, Log: log}
	// Given log rows
	for _, p := range []string{"anna", "ben"} {
		l.Note(ctx, conversation.LearnTurn{At: day, Person: p, Channel: config.ChannelVoice, Said: "Hallo", Answer: "Hallo"})
	}
	// When the property is switched off (Mira starts with it off)
	if err := l.SwitchedOff(ctx); err != nil {
		t.Fatal(err)
	}
	// Then the log is deleted, and a log line says how many rows went
	rows, _ := st.LearningRows(ctx, "")
	if len(rows) != 0 {
		t.Errorf("rows left %+v", rows)
	}
	if !strings.Contains(lines.String(), "the learning log and the open talking points are deleted") || !strings.Contains(lines.String(), "rows=2") {
		t.Errorf("log %s", lines.String())
	}
}
