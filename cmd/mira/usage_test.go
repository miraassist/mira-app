package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/usage"
)

// UR-02 Turns are counted by where they come from
func TestUR02_TurnsAreCountedByWhereTheyComeFrom(t *testing.T) {
	a, _, _ := editApp(t)
	ctx := context.Background()
	a.usage, _ = a.newUsage(config.Config{})
	if err := a.usage.Set(ctx, true); err != nil {
		t.Fatal(err)
	}
	snap := structure.Snapshot{SatelliteDevices: []string{"sat-kueche"}, AskingDevices: []string{"phone", "sat-kueche"}}
	started := a.store.Now()
	for _, tc := range []struct {
		turn conversation.TurnCount
		want usage.Source
	}{
		{conversation.TurnCount{Channel: config.ChannelVoice, DeviceID: "sat-kueche"}, usage.Satellite},
		{conversation.TurnCount{Channel: config.ChannelVoice, DeviceID: "phone"}, usage.App},
		{conversation.TurnCount{Channel: config.ChannelVoice}, usage.Browser},
		{conversation.TurnCount{Channel: config.ChannelTelegram}, usage.Telegram},
	} {
		got := usageSource(tc.turn, snap)
		if got != tc.want {
			t.Errorf("%+v: %s, want %s", tc.turn, got, tc.want)
		}
		a.usage.Count(ctx, got, started, time.Second, false)
	}
	v := a.usage.View(ctx)
	if v.Report == nil || v.Report.Turns != (usage.Turns{Satellite: 1, App: 1, Browser: 1, Telegram: 1}) {
		t.Errorf("today's report %+v", v.Report)
	}
}

// UR-11 (the service's part) The answer is written into mira.yaml, keeps the
// rest, holds without a restart and is read back at the next start.
func TestUR11_TheAnswerIsWrittenIntoMiraYaml(t *testing.T) {
	a, e, path := editApp(t)
	ctx := context.Background()
	a.usage, _ = a.newUsage(config.Config{})
	if err := a.usage.Set(ctx, false); err != nil {
		t.Fatal(err)
	}
	out := read(t, path)
	if !strings.Contains(out, "usage_reports:") || !strings.Contains(out, "send: false") || !strings.Contains(out, "# test house") {
		t.Errorf("file:\n%s", out)
	}
	if e.State(ctx).RestartNeeded {
		t.Error("the answer asks for a restart")
	}
	cfg, err := config.Load(path)
	if err != nil || cfg.UsageReports.Send == nil || *cfg.UsageReports.Send {
		t.Fatalf("loaded %+v %v", cfg.UsageReports, err)
	}
	if v := a.usage.View(ctx); !v.Asked || v.Send {
		t.Errorf("view %+v", v)
	}
}
