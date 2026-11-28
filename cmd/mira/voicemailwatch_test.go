package main

import (
	"context"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/testsupport/fakeha"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// docs/spec/voicemail.md, decision 12: the eval service watches the
// answering machine without the notifier.

func TestAB43_TheEvalServiceWatchesTheAnsweringMachineWithoutTheNotifier(t *testing.T) {
	const msgs = "sensor.anrufbeantworter_neue_nachrichten"
	b := voicemailKindApp(t)
	logger, lines := logcap.Logger()
	b.a.log = logger
	ha := fakeha.New()
	t.Cleanup(ha.Close)
	ha.SetRegistry(nil, nil, []haws.Entity{
		{EntityID: msgs, Platform: "mira_fritz", UniqueID: "box_new_messages"},
		{EntityID: "sensor.anrufbeantworter_verpasste_anrufe", Platform: "mira_fritz", UniqueID: "box_missed_calls"},
	})
	ha.SetStates([]haws.State{{EntityID: msgs, State: "0"}})
	client, err := haws.New(haws.Options{URL: ha.URL, Token: ha.Token, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go client.Run(ctx)
	if err := client.WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	b.a.ha = client
	b.a.structure = structure.NewCache(structure.Options{Source: client, Logger: logger})
	if _, err := b.a.structure.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}

	// Given the watch runs without a notifier, as in the eval service
	stopped := make(chan struct{})
	go func() { b.a.watchPhone(ctx, nil); close(stopped) }()
	t.Cleanup(func() { cancel(); <-stopped })
	<-lines.Await("watching the answering machine")

	// When the count of new recordings rises
	b.box.record("0:12", "Oma", b.now.Add(-time.Hour))
	ha.SetState(msgs, "1", nil)
	<-lines.Await("answering machine thread kept", "recordings=1")
	b.box.record("0:13", "Ben", b.now.Add(-time.Minute))
	ha.SetState(msgs, "2", nil)

	// Then the answering machine's thread and message are kept
	<-lines.Await("answering machine thread kept", "recordings=2")
	if _, ok := b.houseThread(t); !ok {
		t.Fatal("no thread")
	}
	if ms := b.voicemailMessages(t); len(ms) != 1 || len(ms[0].Entries) != 2 {
		t.Fatalf("messages = %+v", ms)
	}
}
