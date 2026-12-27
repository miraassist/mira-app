package releasewatch_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/releasewatch"
)

var testNow = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

const release = `{"tag_name":"v0.55.0","name":"0.55.0: Something new","html_url":"https://github.com/miraassist/mira-app/releases/tag/v0.55.0","body":"…"}`

// answer is one answer of the fake GitHub.
type answer struct {
	status  int
	body    string
	headers map[string]string
}

// fakeGitHub answers from a list, the last one again when the list is used
// up, and records when each call came and its User-Agent.
type fakeGitHub struct {
	clk     *iclock.Fake
	answers []answer
	mu      sync.Mutex
	at      []time.Duration // since testNow
	agents  []string
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	n := len(f.at)
	f.at = append(f.at, f.clk.Now().Sub(testNow))
	f.agents = append(f.agents, r.Header.Get("User-Agent"))
	a := f.answers[min(n, len(f.answers)-1)]
	f.mu.Unlock()
	for k, v := range a.headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(a.status)
	_, _ = w.Write([]byte(a.body))
}

func (f *fakeGitHub) calls() []time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Duration(nil), f.at...)
}

// start runs a watch against the fake; the test steps it with step.
func start(t *testing.T, answers ...answer) (*releasewatch.Watch, *fakeGitHub, *iclock.Fake, *bytes.Buffer, context.CancelFunc) {
	t.Helper()
	clk := iclock.NewFake(testNow)
	gh := &fakeGitHub{clk: clk, answers: answers}
	srv := httptest.NewServer(gh)
	var logs bytes.Buffer
	var mu sync.Mutex
	w := releasewatch.New(releasewatch.Options{Version: "0.54.0", URL: srv.URL, Clock: clk,
		Log: slog.New(slog.NewTextHandler(&lockedWriter{w: &logs, mu: &mu}, nil))})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done; srv.Close() })
	return w, gh, clk, &logs, cancel
}

type lockedWriter struct {
	w  *bytes.Buffer
	mu *sync.Mutex
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// next waits until the watch waits on the clock, then moves the clock to
// that wait's end; the move made.
func next(clk *iclock.Fake) time.Duration {
	<-clk.AwaitWaiters(1)
	return clk.AdvanceToNext()
}

// NV-01 The service reads the newest release
func TestNV01_TheServiceReadsTheNewestRelease(t *testing.T) {
	w, gh, clk, _, _ := start(t, answer{status: 200, body: release})
	<-clk.AwaitWaiters(1) // the first read ended, the watch waits
	got, ok := w.Latest()
	if !ok || got != (releasewatch.Release{Version: "0.55.0", Title: "0.55.0: Something new",
		URL: "https://github.com/miraassist/mira-app/releases/tag/v0.55.0"}) {
		t.Fatalf("%+v %v", got, ok)
	}
	if calls := gh.calls(); len(calls) != 1 || calls[0] != 0 || gh.agents[0] != "Mira/0.54.0" {
		t.Errorf("calls %v, agents %v", calls, gh.agents)
	}
	if releasewatch.LatestURL != "https://api.github.com/repos/miraassist/mira-app/releases/latest" {
		t.Errorf("url %s", releasewatch.LatestURL)
	}
}

// NV-02 Once a day
func TestNV02_OnceADay(t *testing.T) {
	_, gh, clk, _, _ := start(t, answer{status: 200, body: release})
	for i := 1; i <= 3; i++ {
		if d := next(clk); d != 24*time.Hour {
			t.Fatalf("wait %d: %v", i, d)
		}
	}
	<-clk.AwaitWaiters(1)
	if calls := gh.calls(); len(calls) != 4 || calls[3] != 72*time.Hour {
		t.Errorf("calls %v", calls)
	}
}

// NV-03 (the service's part) Not in a build that is no release
func TestNV03_NotInABuildThatIsNoRelease(t *testing.T) {
	for v, want := range map[string]bool{"0.54.0": true, "v0.54.0": true, "dev": false, "main-2b4e5bf": false, "0.54": false, "": false} {
		if got := releasewatch.Releasable(v); got != want {
			t.Errorf("%q: %v", v, got)
		}
	}
}

// NV-04 GitHub not reached
func TestNV04_GitHubNotReached(t *testing.T) {
	w, gh, clk, logs, _ := start(t, answer{status: 503, body: "down"}, answer{status: 503, body: "down"}, answer{status: 200, body: release})
	if d1, d2 := next(clk), next(clk); d1 != time.Minute || d2 != 2*time.Minute {
		t.Fatalf("waits %v %v", d1, d2)
	}
	<-clk.AwaitWaiters(1)
	if _, ok := w.Latest(); !ok || len(gh.calls()) != 3 || strings.Count(logs.String(), "reading the newest Mira release failed, trying again") != 2 {
		t.Fatalf("after two retries: %v %v\n%s", ok, gh.calls(), logs.String())
	}
	// Given up: the last release stays, the next try in 24 hours.
	gh.mu.Lock()
	gh.answers = []answer{{status: 503, body: "down"}}
	gh.mu.Unlock()
	if d := next(clk); d != 24*time.Hour {
		t.Fatalf("to the next day: %v", d)
	}
	if d1, d2 := next(clk), next(clk); d1 != time.Minute || d2 != 2*time.Minute {
		t.Fatalf("waits %v %v", d1, d2)
	}
	<-clk.AwaitWaiters(1)
	if got, ok := w.Latest(); !ok || got.Version != "0.55.0" || !strings.Contains(logs.String(), "could not read the newest Mira release; the last one known stays") {
		t.Errorf("given up: %+v %v\n%s", got, ok, logs.String())
	}
	if d := next(clk); d != 24*time.Hour {
		t.Errorf("after giving up: %v", d)
	}
}

// NV-05 A wrong answer is fatal
func TestNV05_AWrongAnswerIsFatal(t *testing.T) {
	for name, a := range map[string]answer{
		"404":         {status: 404, body: `{"message":"Not Found"}`},
		"no json":     {status: 200, body: "<html>"},
		"no version":  {status: 200, body: `{"tag_name":"nightly","name":"x"}`},
		"403 no wait": {status: 403, body: `{"message":"Forbidden"}`},
	} {
		w, gh, clk, logs, _ := start(t, a)
		<-clk.AwaitWaiters(1) // looked at before the clock moves: then the next read runs
		if _, ok := w.Latest(); ok || len(gh.calls()) != 1 || !strings.Contains(logs.String(), "could not read the newest Mira release") ||
			!strings.Contains(logs.String(), "url=http://127.0.0.1") {
			t.Errorf("%s: %v %v\n%s", name, ok, gh.calls(), logs.String())
		}
		if d := next(clk); d != 24*time.Hour {
			t.Errorf("%s: waited %v before the next try", name, d)
		}
	}
}

// NV-06 A wait GitHub names
func TestNV06_AWaitGitHubNames(t *testing.T) {
	reset := strconv.FormatInt(testNow.Add(10*time.Minute).Unix(), 10)
	limited := answer{status: 403, body: `{"message":"API rate limit exceeded"}`,
		headers: map[string]string{"X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": reset}}
	w, _, clk, _, _ := start(t, limited, answer{status: 200, body: release})
	if d := next(clk); d != 10*time.Minute {
		t.Fatalf("waited %v", d)
	}
	<-clk.AwaitWaiters(1)
	if _, ok := w.Latest(); !ok {
		t.Fatal("not read after the named wait")
	}
	// A wait of more than an hour is not waited for.
	far := answer{status: 429, body: "slow down", headers: map[string]string{"Retry-After": "7200"}}
	w, gh, clk, _, _ := start(t, far)
	<-clk.AwaitWaiters(1)
	if _, ok := w.Latest(); ok || len(gh.calls()) != 1 {
		t.Errorf("a far wait: read %v, calls %v", ok, gh.calls())
	}
	if d := next(clk); d != 24*time.Hour {
		t.Errorf("a far wait: %v", d)
	}
}
