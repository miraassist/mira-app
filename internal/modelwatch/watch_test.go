package modelwatch_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/modelwatch"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// server is a model server whose answer to GET /v1/models the test sets.
type server struct {
	*httptest.Server
	status atomic.Int32
	asked  chan string
}

func newServer(t *testing.T) *server {
	t.Helper()
	s := &server{asked: make(chan string, 16)}
	s.status.Store(http.StatusOK)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.asked <- r.URL.Path + " " + r.Header.Get("Authorization")
		w.WriteHeader(int(s.status.Load()))
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	t.Cleanup(s.Close)
	return s
}

// warms records the warmups and answers each with the next error given.
type warms struct {
	mu     sync.Mutex
	models []string
	errs   []error
}

func (w *warms) warm(_ context.Context, model string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.models = append(w.models, model)
	if len(w.errs) == 0 {
		return nil
	}
	err := w.errs[0]
	w.errs = w.errs[1:]
	return err
}

func (w *warms) count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.models)
}

type fixture struct {
	srv   *server
	clk   *clock.Fake
	logs  *logcap.Lines
	warms *warms
	watch *modelwatch.Watch
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{srv: newServer(t), clk: clock.NewFake(time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC)), warms: &warms{}}
	logger, lines := logcap.Logger()
	f.logs = lines
	f.watch = modelwatch.New(modelwatch.Options{
		Models: []modelwatch.Model{{Name: "mac", Endpoint: f.srv.URL + "/v1/", Token: "secret"}},
		Clock:  f.clk, Logger: logger, Warm: f.warms.warm,
	})
	return f
}

func (f *fixture) check(t *testing.T, status int) {
	t.Helper()
	f.srv.status.Store(int32(status))
	f.watch.Check(context.Background())
	<-f.srv.asked
}

// MO-64 Only warmed local models are asked, every 30 seconds of the clock.
func TestMO64_OnlyWarmedLocalModelsAreAsked(t *testing.T) {
	cfg := config.Config{Models: map[string]config.LLM{
		"cloud":   {BaseURL: "https://cloud/v1", Privacy: config.PrivacyCloud, WarmupOnPrefixChange: true},
		"cold":    {BaseURL: "http://cold/v1", Privacy: config.PrivacyLocal},
		"warmed":  {BaseURL: "http://warmed/v1", Privacy: config.PrivacyLocal, WarmupOnPrefixChange: true},
		"slots":   {BaseURL: "http://slots/v1", Privacy: config.PrivacyLocal, WarmSlots: true},
		"atstart": {BaseURL: "http://atstart/v1", Privacy: config.PrivacyLocal, WarmupOnStart: true},
	}}
	got := map[string]bool{}
	for _, m := range modelwatch.Watched(cfg) {
		got[m.Name] = true
	}
	if len(got) != 3 || !got["warmed"] || !got["slots"] || !got["atstart"] {
		t.Fatalf("watched %v", got)
	}

	f := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- f.watch.Run(ctx) }()
	for range 2 {
		<-f.clk.AwaitWaiters(1)
		f.clk.Advance(29 * time.Second)
		select {
		case a := <-f.srv.asked:
			t.Fatalf("asked before 30 s: %s", a)
		default:
		}
		f.clk.Advance(time.Second)
		if a := <-f.srv.asked; a != "/v1/models Bearer secret" {
			t.Fatalf("asked %q", a)
		}
	}
	cancel()
	<-done
}

// MO-65 Going down is logged once, naming the model, the address and the error.
func TestMO65_GoingDownIsLoggedOnce(t *testing.T) {
	f := newFixture(t)
	f.check(t, http.StatusOK)
	for range 3 {
		f.check(t, http.StatusServiceUnavailable)
	}
	if n := strings.Count(f.logs.String(), `msg="model not reachable"`); n != 1 {
		t.Fatalf("%d lines:\n%s", n, f.logs)
	}
	line := f.logs.Line(`msg="model not reachable"`)
	for _, want := range []string{"model=mac", "endpoint=" + f.srv.URL, "status 503", "/v1/models"} {
		if !strings.Contains(line, want) {
			t.Errorf("line lacks %q: %s", want, line)
		}
	}

	// No answer at all counts as down too.
	g := newFixture(t)
	g.srv.Close()
	g.watch.Check(context.Background())
	if !strings.Contains(g.logs.Line(`msg="model not reachable"`), "connect") {
		t.Errorf("no connection not named: %s", g.logs)
	}
}

// MO-66 Back again, the model is warmed once; a model up from the start is
// not (the start's warmup does that), one down at the start is.
func TestMO66_BackAgainTheModelIsWarmed(t *testing.T) {
	f := newFixture(t)
	f.check(t, http.StatusOK)
	if f.warms.count() != 0 {
		t.Fatal("warmed although up from the start")
	}
	f.check(t, http.StatusServiceUnavailable)
	f.clk.Advance(90 * time.Second)
	f.check(t, http.StatusOK)
	if f.warms.count() != 1 {
		t.Fatalf("%d warmups after the return", f.warms.count())
	}
	if !strings.Contains(f.logs.Line(`msg="model reachable again"`), "down_for=1m30s") {
		t.Errorf("no return line: %s", f.logs)
	}
	f.check(t, http.StatusOK)
	if f.warms.count() != 1 {
		t.Fatalf("%d warmups while it stays up", f.warms.count())
	}

	g := newFixture(t)
	g.check(t, http.StatusServiceUnavailable)
	g.check(t, http.StatusOK)
	if g.warms.count() != 1 {
		t.Fatalf("%d warmups for a model down at the start", g.warms.count())
	}
}

// MO-67 A warmup after the return that fails is tried again only for a
// retryable error.
func TestMO67_AFailedWarmupIsTriedAgainOnlyWhenRetryable(t *testing.T) {
	f := newFixture(t)
	f.warms.errs = []error{&llm.Error{StatusCode: http.StatusServiceUnavailable, Body: "Loading model"}}
	f.check(t, http.StatusServiceUnavailable)
	f.check(t, http.StatusOK)
	if !strings.Contains(f.logs.Line(`msg="warmup failed"`), "tried again at the model's next answer") {
		t.Errorf("no warmup line: %s", f.logs)
	}
	f.check(t, http.StatusOK)
	if f.warms.count() != 2 {
		t.Fatalf("%d warmups after a 503", f.warms.count())
	}

	g := newFixture(t)
	g.warms.errs = []error{&llm.Error{StatusCode: http.StatusBadRequest, Body: "bad request"}}
	g.check(t, http.StatusServiceUnavailable)
	g.check(t, http.StatusOK)
	g.check(t, http.StatusOK)
	if g.warms.count() != 1 {
		t.Fatalf("%d warmups after a 400", g.warms.count())
	}
	if !strings.Contains(g.logs.Line(`msg="warmup failed"`), "when it is down and back again") {
		t.Errorf("no warmup line: %s", g.logs)
	}
	g.check(t, http.StatusServiceUnavailable)
	g.check(t, http.StatusOK)
	if g.warms.count() != 2 {
		t.Fatalf("%d warmups after down and back", g.warms.count())
	}
}

// MO-68 A turn that cannot reach the model sets it down: the next answer
// warms it.
func TestMO68_ATurnSetsTheModelDown(t *testing.T) {
	f := newFixture(t)
	f.check(t, http.StatusOK)
	f.watch.Down("mac", context.DeadlineExceeded)
	f.watch.Down("other", context.DeadlineExceeded) // not watched: nothing
	if !strings.Contains(f.logs.Line(`msg="model not reachable"`), "model=mac") {
		t.Errorf("no line: %s", f.logs)
	}
	f.check(t, http.StatusOK)
	if f.warms.count() != 1 {
		t.Fatalf("%d warmups", f.warms.count())
	}
}
