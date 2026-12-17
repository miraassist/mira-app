package main

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/signin"
	"github.com/miraassist/mira-app/internal/testsupport/fakecodex"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/ui"
)

// SG-12: the page signs a new model in with a ChatGPT subscription, lists
// its models, checks one, saves it with token subscription (no secret),
// moves the sign-in with a new name and signs it out.
func TestSG12_ThePageSignsAModelInAndSavesIt(t *testing.T) {
	a, e, path := editApp(t)
	var logs *logcap.Lines
	a.log, logs = logcap.Logger()
	ctx := context.Background()
	clk := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	fake := fakecodex.New(fakecodex.Step{Text: []string{"ok"}})
	fake.Now = clk.Now
	t.Cleanup(fake.Close)
	changed := make(chan string, 4)
	a.signin = signin.New(ctx, signin.Options{Store: a.store, Secrets: config.DefaultSecrets(),
		HTTP: &http.Client{Transport: fake.Transport()}, Clock: clk, OnChange: func(m string) { changed <- m }}, nil)
	t.Cleanup(a.signin.Close)

	st, err := e.SignIn(ctx, "abo")
	if err != nil || st.State != signin.StateWaiting || st.Code == "" || st.URL != signin.DeviceURL {
		t.Fatalf("start: %+v %v", st, err)
	}
	<-clk.AwaitWaiters(1)
	clk.Advance(5 * time.Second)
	<-changed
	if s := e.SignInState("abo"); s.State != signin.StateSignedIn {
		t.Fatalf("state: %+v", s)
	}

	req := ui.ModelRequest{Name: "abo", Endpoint: config.CodexEndpoint, Token: config.TokenSubscription, Model: "gpt-6.3-astra", Privacy: "cloud"}
	if list := e.ModelList(ctx, req); strings.Join(list.Models, ",") != "gpt-6.3-astra,gpt-6-luna" {
		t.Errorf("list: %+v", list)
	}
	if res := e.ModelCheck(ctx, req); !res.OK {
		t.Errorf("check: %+v", res)
	}
	// A model the subscription refuses is not saved, and the log says why.
	locked := req
	locked.Model = fakecodex.RefusedModel
	if res := e.ModelCheck(ctx, locked); res.OK || !strings.Contains(res.Error, "model_not_in_accessible_catalog") {
		t.Errorf("refused check: %+v", res)
	}
	if logs.Line("model check failed", "name="+fakecodex.RefusedModel, "model_not_in_accessible_catalog") == "" {
		t.Errorf("log: %s", logs.String())
	}
	if err := e.SaveModel(ctx, "abo", ui.ModelEdit{Endpoint: config.CodexEndpoint, Model: "gpt-6.3-astra", Privacy: "cloud",
		Token: config.TokenSubscription}); err != nil {
		t.Fatal(err)
	}
	file := read(t, path)
	if !strings.Contains(file, "token: subscription") || strings.Contains(file, "MIRA_MODEL_ABO_TOKEN") {
		t.Errorf("file:\n%s", file)
	}
	if all, _ := config.DefaultSecrets().Load(); all["MIRA_MODEL_ABO_TOKEN"] != "" {
		t.Error("the subscription went into the secrets")
	}
	if m := e.State(ctx).Models["abo"]; !m.Subscription {
		t.Errorf("state: %+v", m)
	}
	// A new name takes the sign-in along.
	if err := e.SaveModel(ctx, "abo", ui.ModelEdit{Name: "chatgpt", Endpoint: config.CodexEndpoint, Model: "gpt-6.3-astra",
		Privacy: "cloud", Token: config.TokenSubscription}); err != nil {
		t.Fatal(err)
	}
	if e.SignInState("chatgpt").State != signin.StateSignedIn || e.SignInState("abo").State != signin.StateNone {
		t.Errorf("renamed: %+v %+v", e.SignInState("chatgpt"), e.SignInState("abo"))
	}
	if err := e.SignOut(ctx, "chatgpt"); err != nil || e.SignInState("chatgpt").State != signin.StateNone {
		t.Errorf("signed out: %v %+v", err, e.SignInState("chatgpt"))
	}
}
