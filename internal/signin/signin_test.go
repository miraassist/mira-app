package signin_test

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/signin"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/fakecodex"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

type env struct {
	clk     *clock.Fake
	fake    *fakecodex.Server
	st      *store.Store
	m       *signin.Manager
	logs    *logcap.Lines
	changes chan string
}

func newEnv(t *testing.T, steps ...fakecodex.Step) *env {
	t.Helper()
	e := &env{clk: clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)), changes: make(chan string, 8)}
	e.fake = fakecodex.New(steps...)
	e.fake.Now = e.clk.Now
	t.Cleanup(e.fake.Close)
	var err error
	e.st, err = store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: e.clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.st.Close() })
	lg, lines := logcap.Logger()
	e.logs = lines
	e.m = signin.New(context.Background(), signin.Options{Store: e.st, Secrets: config.Secrets{Key: "schluessel"},
		HTTP: &http.Client{Transport: e.fake.Transport()}, Clock: e.clk, Log: lg,
		OnChange: func(model string) { e.changes <- model }}, []string{"chatgpt"})
	t.Cleanup(e.m.Close)
	return e
}

// signIn runs a sign-in through the fake, the user signing in after
// pending polls.
func (e *env) signIn(t *testing.T, pending int) {
	t.Helper()
	e.fake.Pending(pending)
	st, err := e.m.Start(context.Background(), "chatgpt")
	if err != nil {
		t.Fatal(err)
	}
	if st.State != signin.StateWaiting || st.Code != "ABCD-12345" || st.URL != signin.DeviceURL {
		t.Fatalf("start: %+v", st)
	}
	for i := 0; i <= pending; i++ {
		<-e.clk.AwaitWaiters(1)
		e.clk.Advance(5 * time.Second)
	}
	if got := <-e.changes; got != "chatgpt" {
		t.Fatalf("changed: %s", got)
	}
}

// client is a model client for the codex endpoint through the sign-in.
func (e *env) client() *llm.Client {
	return llm.New(llm.Options{BaseURL: llm.CodexEndpoint, Model: "gpt-6.3-astra", Clock: e.clk,
		HTTPClient: &http.Client{Transport: e.m.Transport("chatgpt", e.fake.Transport())}})
}

func ask(c *llm.Client) (*llm.ChatResponse, error) {
	return c.Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: llm.RoleUser, Content: "Hallo"}}})
}

// SG-06: the sign-in stores the tokens after the user signed in.
func TestSG06_TheSignInStoresTheTokens(t *testing.T) {
	e := newEnv(t, fakecodex.Step{Text: []string{"ok"}})
	e.signIn(t, 2)
	if s := e.m.Status("chatgpt"); s.State != signin.StateSignedIn {
		t.Fatalf("status: %+v", s)
	}
	if e.fake.Exchanges() != 1 {
		t.Errorf("exchanges: %d", e.fake.Exchanges())
	}
	raw, err := e.st.GetSignIn(context.Background(), "chatgpt")
	if err != nil || raw == "" || len(raw) < 20 || containsAny(raw, "rt-", "eyJ") {
		t.Errorf("stored not sealed: %v", err)
	}
	// A new manager reads it, and the model's calls carry the token.
	m2 := signin.New(context.Background(), signin.Options{Store: e.st, Secrets: config.Secrets{Key: "schluessel"},
		HTTP: &http.Client{Transport: e.fake.Transport()}, Clock: e.clk}, []string{"chatgpt"})
	defer m2.Close()
	if m2.Status("chatgpt").State != signin.StateSignedIn {
		t.Errorf("read again: %+v", m2.Status("chatgpt"))
	}
	resp, err := ask(e.client())
	if err != nil || resp.Message().Content != "ok" {
		t.Fatalf("call: %v %v", resp, err)
	}
	if h := e.fake.Requests()[0].Header; h.Get("ChatGPT-Account-Id") != "acct-1" {
		t.Errorf("headers: %v", h)
	}
	models, err := e.m.Models(context.Background(), "chatgpt")
	if err != nil || len(models) != 2 || models[0] != "gpt-6.3-astra" {
		t.Errorf("models: %v %v", models, err)
	}
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		for i := 0; i+len(p) <= len(s); i++ {
			if s[i:i+len(p)] == p {
				return true
			}
		}
	}
	return false
}

// SG-07: a sign-in the user does not finish in 15 minutes ends, and so does
// one whose code OpenAI calls expired.
func TestSG07_ASignInNotFinishedIn15MinutesEnds(t *testing.T) {
	e := newEnv(t)
	e.fake.Pending(1000)
	failed := e.logs.Await("sign-in: failed")
	if _, err := e.m.Start(context.Background(), "chatgpt"); err != nil {
		t.Fatal(err)
	}
	polls := 0
	for ended := false; !ended; {
		select {
		case <-failed:
			ended = true
		case <-e.clk.AwaitWaiters(1):
			e.clk.Advance(5 * time.Second)
			polls++
		}
	}
	if polls != 180 {
		t.Errorf("polls: %d", polls)
	}
	s := e.m.Status("chatgpt")
	if s.State != signin.StateFailed || s.Error == "" {
		t.Fatalf("status: %+v", s)
	}
	if e.logs.Line("sign-in: failed", "15 minutes") == "" {
		t.Errorf("log: %s", e.logs.String())
	}
	if _, err := e.st.GetSignIn(context.Background(), "chatgpt"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("stored: %v", err)
	}

	e2 := newEnv(t)
	e2.fake.Expire()
	if _, err := e2.m.Start(context.Background(), "chatgpt"); err != nil {
		t.Fatal(err)
	}
	<-e2.clk.AwaitWaiters(1)
	e2.clk.Advance(5 * time.Second)
	<-e2.logs.Await("sign-in: failed", "deviceauth_user_code_expired")
	if s := e2.m.Status("chatgpt"); s.State != signin.StateFailed {
		t.Errorf("expired code: %+v", s)
	}
}

// SG-08: two calls at once with a token that runs out renew it once.
func TestSG08_ATokenRunningOutIsRenewedOnceForTwoCalls(t *testing.T) {
	e := newEnv(t, fakecodex.Step{Text: []string{"ok"}})
	e.fake.SetExpiresIn(4 * time.Minute)
	e.signIn(t, 0)
	e.fake.SetExpiresIn(10 * 24 * time.Hour)
	before := e.fake.Requests()
	release, seen := e.fake.HoldRenewals()
	c := e.client()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, errs[i] = ask(c) }()
	}
	<-seen
	release()
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if e.fake.Renewals() != 1 {
		t.Errorf("renewals: %d", e.fake.Renewals())
	}
	reqs := e.fake.Requests()[len(before):]
	if len(reqs) != 2 || reqs[0].Header.Get("Authorization") != reqs[1].Header.Get("Authorization") {
		t.Errorf("tokens: %d requests", len(reqs))
	}
	// The new refresh token is stored: the next renewal takes it.
	e.clk.Advance(10 * 24 * time.Hour)
	release2, seen2 := e.fake.HoldRenewals()
	go func() { <-seen2; release2() }()
	if _, err := ask(c); err != nil || e.fake.Renewals() != 2 {
		t.Errorf("second renewal: %v %d", err, e.fake.Renewals())
	}
}

// SG-09: a refused renewal signs the model out.
func TestSG09_ARefusedRenewalSignsTheModelOut(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, 0)
	e.fake.RefuseRefresh()
	e.clk.Advance(10 * 24 * time.Hour)
	_, err := ask(e.client())
	var se *llm.SignInError
	if !errors.As(err, &se) || !se.Expired || llm.Cause(err) != llm.CauseSignIn {
		t.Fatalf("error: %v", err)
	}
	if s := e.m.Status("chatgpt"); s.State != signin.StateExpired || s.Error == "" {
		t.Errorf("status: %+v", s)
	}
	if _, err := e.st.GetSignIn(context.Background(), "chatgpt"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("stored: %v", err)
	}
	if e.logs.Line("refused the renewal", "400") == "" {
		t.Errorf("log: %s", e.logs.String())
	}
	if <-e.changes != "chatgpt" {
		t.Error("no change")
	}
	// Not signed in at all is the same cause.
	e2 := newEnv(t)
	if _, err := ask(e2.client()); llm.Cause(err) != llm.CauseSignIn {
		t.Errorf("none: %v", err)
	}
}

// SG-10: a renewal that cannot reach OpenAI keeps the tokens.
func TestSG10_ARenewalThatCannotReachOpenAIKeepsTheTokens(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, 0)
	e.fake.Down(true)
	e.clk.Advance(10 * 24 * time.Hour)
	_, err := ask(e.client())
	if err == nil || llm.Cause(err) != llm.CauseUnreachable {
		t.Fatalf("error: %v (%s)", err, llm.Cause(err))
	}
	if s := e.m.Status("chatgpt"); s.State != signin.StateSignedIn {
		t.Errorf("status: %+v", s)
	}
	if _, err := e.st.GetSignIn(context.Background(), "chatgpt"); err != nil {
		t.Errorf("stored: %v", err)
	}
}

// A 401 of the endpoint renews once and repeats the call once.
func TestA401RenewsAndRepeatsOnce(t *testing.T) {
	e := newEnv(t, fakecodex.Step{Text: []string{"ok"}})
	e.signIn(t, 0)
	e.fake.ExpireAccess()
	resp, err := ask(e.client())
	if err != nil || resp.Message().Content != "ok" || e.fake.Renewals() != 1 {
		t.Fatalf("%v %v renewals %d", resp, err, e.fake.Renewals())
	}
}

// The token goes to the codex endpoint and nowhere else.
func TestTheTokenGoesOnlyToTheCodexEndpoint(t *testing.T) {
	e := newEnv(t)
	e.signIn(t, 0)
	hc := &http.Client{Transport: e.m.Transport("chatgpt", e.fake.Transport())}
	if _, err := hc.Get("https://example.com/backend-api/codex/models"); err == nil {
		t.Error("token sent elsewhere")
	}
}
