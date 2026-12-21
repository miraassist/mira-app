package bulletins_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/bulletins"
	iclock "github.com/miraassist/mira-app/internal/clock"
)

var testNow = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

const file = `{"schema": 1, "bulletins": [
 {"id": "a", "kind": "release", "published": "2026-12-20", "title": {"en": "A"}, "text": {"en": "a"}},
 {"id": "b", "kind": "info", "published": "2026-12-19", "title": {"en": "B"}, "text": {"en": "b"}}]}`

type answer struct {
	status int
	body   string
}

// site is a fake website: it answers from a list, the last one again when
// the list is used up, and records when each call came and its User-Agent.
type site struct {
	clk     *iclock.Fake
	mu      sync.Mutex
	answers []answer
	at      []time.Duration
	agents  []string
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	n := len(s.at)
	s.at = append(s.at, s.clk.Now().Sub(testNow))
	s.agents = append(s.agents, r.Header.Get("User-Agent"))
	a := s.answers[min(n, len(s.answers)-1)]
	s.mu.Unlock()
	w.WriteHeader(a.status)
	_, _ = w.Write([]byte(a.body))
}

func (s *site) set(a ...answer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.answers = a
}

func (s *site) calls() []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]time.Duration(nil), s.at...)
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func start(t *testing.T, answers ...answer) (*bulletins.Watch, *site, *iclock.Fake, *lockedBuffer) {
	t.Helper()
	clk := iclock.NewFake(testNow)
	s := &site{clk: clk, answers: answers}
	srv := httptest.NewServer(s)
	logs := &lockedBuffer{}
	w := bulletins.New(bulletins.Options{Version: "0.56.0", URL: srv.URL, Clock: clk, Log: slog.New(slog.NewTextHandler(logs, nil))})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); w.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done; srv.Close() })
	return w, s, clk, logs
}

func next(clk *iclock.Fake) time.Duration {
	<-clk.AwaitWaiters(1)
	return clk.AdvanceToNext()
}

func ids(list []bulletins.Bulletin) string {
	var out []string
	for _, b := range list {
		out = append(out, b.ID)
	}
	return strings.Join(out, ",")
}

func parse(t *testing.T, s string) []bulletins.Bulletin {
	t.Helper()
	list, err := bulletins.Parse([]byte(s), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// BU-01 The service reads the bulletins at the start and once a day
func TestBU01_TheServiceReadsTheBulletinsAtTheStartAndOnceADay(t *testing.T) {
	w, s, clk, logs := start(t, answer{200, file})
	<-clk.AwaitWaiters(1)
	if list, ok := w.Bulletins(); !ok || ids(list) != "a,b" {
		t.Fatalf("%v %v", ids(list), ok)
	}
	if calls := s.calls(); len(calls) != 1 || calls[0] != 0 || s.agents[0] != "Mira/0.56.0" {
		t.Errorf("calls %v, agents %v", calls, s.agents)
	}
	for i := 1; i <= 2; i++ {
		if d := next(clk); d != 24*time.Hour {
			t.Fatalf("wait %d: %v", i, d)
		}
	}
	<-clk.AwaitWaiters(1)
	if calls := s.calls(); len(calls) != 3 || calls[2] != 48*time.Hour {
		t.Errorf("calls %v", calls)
	}
	if !strings.Contains(logs.String(), "bulletins read") || bulletins.URL != "https://mira-assist.com/bulletins.json" {
		t.Errorf("%s %s", logs.String(), bulletins.URL)
	}
}

// BU-02 (the matching's part) A build that is no release: a condition on
// its own version does not match, one on models does.
func TestBU02_ABuildThatIsNoReleaseMatchesNoVersion(t *testing.T) {
	list := parse(t, `{"schema":1,"bulletins":[
	 {"id":"v","kind":"release","published":"2026-12-20","applies":[{"component":"service","below":"9.0.0"}],"title":{"en":"V"},"text":{"en":"v"}},
	 {"id":"m","kind":"model","published":"2026-12-20","applies":[{"model":"x","uses":false}],"title":{"en":"M"},"text":{"en":"m"}}]}`)
	h := bulletins.House{Versions: map[string]string{"service": "dev"}}
	if got := ids(bulletins.Applying(list, h, testNow, nil)); got != "m" {
		t.Errorf("dev: %s", got)
	}
}

// BU-03 A release bulletin vanishes after the update
func TestBU03_AReleaseBulletinVanishesAfterTheUpdate(t *testing.T) {
	b := bulletins.Bulletin{Applies: []bulletins.Condition{{Component: "service", Below: "0.57.0"}}}
	if !b.Matches(bulletins.House{Versions: map[string]string{"service": "0.56.0"}}) {
		t.Error("0.56.0")
	}
	if b.Matches(bulletins.House{Versions: map[string]string{"service": "0.57.0"}}) {
		t.Error("0.57.0")
	}
}

// BU-04 from is included, below is not
func TestBU04_FromIsIncludedBelowIsNot(t *testing.T) {
	b := bulletins.Bulletin{Applies: []bulletins.Condition{{Component: "integration", From: "0.50.0", Below: "0.56.1"}}}
	for v, want := range map[string]bool{"0.50.0": true, "0.56.0": true, "v0.55.9": true, "0.49.9": false, "0.56.1": false,
		"0.100.0": false, "0.9.0": false, "": false, "0.56": false, "0.55.0-dev": false} {
		if got := b.Matches(bulletins.House{Versions: map[string]string{"integration": v}}); got != want {
			t.Errorf("%q: %v", v, got)
		}
	}
	if b.Matches(bulletins.House{}) {
		t.Error("no integration")
	}
}

// BU-05 Conditions: one of the list, all fields of one
func TestBU05_ConditionsOneOfTheListAllFieldsOfOne(t *testing.T) {
	b := bulletins.Bulletin{Applies: []bulletins.Condition{{Component: "app", Below: "0.57.0"}, {Component: "fritz", Below: "0.9.0"}}}
	app := bulletins.House{Versions: map[string]string{"service": "0.56.0", "app": "0.56.0"}}
	withFritz := bulletins.House{Versions: map[string]string{"service": "0.56.0", "fritz": "0.8.0"}}
	without := bulletins.House{Versions: map[string]string{"service": "0.56.0"}}
	if !b.Matches(app) || !b.Matches(withFritz) || b.Matches(without) {
		t.Errorf("app %v, with fritz %v, without %v", b.Matches(app), b.Matches(withFritz), b.Matches(without))
	}
}

// BU-06 Models: who uses one, who does not
func TestBU06_ModelsWhoUsesOneWhoDoesNot(t *testing.T) {
	yes, no := true, false
	retired := bulletins.Bulletin{Applies: []bulletins.Condition{{Model: "gemini-2.5-flash", Uses: &yes}}}
	good := bulletins.Bulletin{Applies: []bulletins.Condition{{Model: "qwen/qwen4-35b", Host: "openrouter.ai", Uses: &no}}}
	h := bulletins.House{Models: []bulletins.Model{{ID: "gemini-2.5-flash"}}}
	if !retired.Matches(h) || !good.Matches(h) {
		t.Fatalf("retired %v, good %v", retired.Matches(h), good.Matches(h))
	}
	other := h
	other.Models = append(other.Models, bulletins.Model{ID: "qwen/qwen4-35b", Host: "lmstudio.example"})
	if !good.Matches(other) {
		t.Error("the model at another host counts as used")
	}
	h.Models = append(h.Models, bulletins.Model{ID: "qwen/qwen4-35b", Host: bulletins.HostOf("https://openrouter.ai/api/v1")})
	if good.Matches(h) {
		t.Error("used at openrouter.ai, still recommended")
	}
	if !(bulletins.Bulletin{Applies: []bulletins.Condition{{Model: "gemini-2.5-flash"}}}).Matches(h) {
		t.Error("without uses: who uses it")
	}
}

// BU-07 until, the newest first, the page's language
func TestBU07_UntilTheNewestFirstThePagesLanguage(t *testing.T) {
	list := parse(t, `{"schema":1,"bulletins":[
	 {"id":"old","kind":"info","published":"2026-12-01","title":{"en":"Old","it":"Vecchio"},"text":{"en":"old"}},
	 {"id":"gone","kind":"info","published":"2026-12-20","until":"2026-12-21","title":{"en":"Gone"},"text":{"en":"gone"}},
	 {"id":"new","kind":"info","published":"2026-12-10","title":{"en":"New"},"text":{"en":"new","it":"nuovo"}}]}`)
	shown := bulletins.Show(bulletins.Applying(list, bulletins.House{}, testNow, nil), "it")
	if len(shown) != 2 || shown[0].ID != "new" || shown[0].Title != "New" || shown[0].Text != "nuovo" ||
		shown[1].Title != "Vecchio" || shown[1].Text != "old" || shown[0].Tone != "info" || !shown[0].Dismissable {
		t.Errorf("%+v", shown)
	}
}

// BU-09 (the list's part) A dismissed bulletin is left out, never a
// security bulletin.
func TestBU09_ADismissedBulletinIsLeftOutNeverASecurityBulletin(t *testing.T) {
	list := parse(t, `{"schema":1,"bulletins":[
	 {"id":"s","kind":"security","tone":"good","published":"2026-12-20","title":{"en":"S"},"text":{"en":"s"}},
	 {"id":"m","kind":"model","published":"2026-12-19","title":{"en":"M"},"text":{"en":"m"}}]}`)
	got := bulletins.Applying(list, bulletins.House{}, testNow, map[string]bool{"s": true, "m": true})
	shown := bulletins.Show(got, "de")
	if len(shown) != 1 || shown[0].ID != "s" || shown[0].Dismissable || shown[0].Tone != "warning" {
		t.Errorf("%+v", shown)
	}
}

// BU-10 A wrong file keeps the last good list
func TestBU10_AWrongFileKeepsTheLastGoodList(t *testing.T) {
	for name, tc := range map[string]struct {
		a     answer
		retry bool
		says  string
	}{
		"404":      {answer{404, "not here"}, false, "answered 404"},
		"too big":  {answer{200, `{"schema":1,"bulletins":[],"x":"` + strings.Repeat("x", bulletins.MaxSize) + `"}`}, false, "larger than"},
		"no json":  {answer{200, "<html>"}, false, "does not parse"},
		"schema 2": {answer{200, `{"schema":2,"bulletins":[]}`}, false, "its schema is 2"},
		"503":      {answer{503, "down"}, true, "answered 503"},
	} {
		w, s, clk, logs := start(t, answer{200, file})
		<-clk.AwaitWaiters(1)
		s.set(tc.a)
		if d := next(clk); d != 24*time.Hour {
			t.Fatalf("%s: %v", name, d)
		}
		if tc.retry {
			if d1, d2 := next(clk), next(clk); d1 != time.Minute || d2 != 2*time.Minute {
				t.Fatalf("%s: waits %v %v", name, d1, d2)
			}
		}
		<-clk.AwaitWaiters(1)
		calls := len(s.calls())
		if want := map[bool]int{true: 4, false: 2}[tc.retry]; calls != want {
			t.Errorf("%s: %d calls, want %d", name, calls, want)
		}
		if list, _ := w.Bulletins(); ids(list) != "a,b" || !strings.Contains(logs.String(), "could not read the bulletins; the last good ones stay") ||
			!strings.Contains(logs.String(), tc.says) || !strings.Contains(logs.String(), "url=http://127.0.0.1") {
			t.Errorf("%s: %s\n%s", name, ids(list), logs.String())
		}
	}
}

// BU-11 A wrong bulletin is left out, the rest kept
func TestBU11_AWrongBulletinIsLeftOutTheRestKept(t *testing.T) {
	var logs bytes.Buffer
	list, err := bulletins.Parse([]byte(`{"schema":1,"bulletins":[
	 {"id":"good","kind":"info","published":"2026-12-20","title":{"en":"G"},"text":{"en":"g"}},
	 {"id":"notext","kind":"info","published":"2026-12-20","title":{"en":"N"},"text":{"de":"n"}},
	 {"id":"news","kind":"newsletter","published":"2026-12-20","title":{"en":"N"},"text":{"en":"n"}},
	 {"id":"robot","kind":"release","published":"2026-12-20","applies":[{"component":"robot"}],"title":{"en":"R"},"text":{"en":"r"}},
	 {"id":"foreign","kind":"info","published":"2026-12-20","link":"https://example.com/x","title":{"en":"F"},"text":{"en":"f"}},
	 {"id":"both","kind":"info","published":"2026-12-20","applies":[{"component":"service","model":"x"}],"title":{"en":"B"},"text":{"en":"b"}},
	 {"id":"good","kind":"info","published":"2026-12-21","title":{"en":"Again"},"text":{"en":"again"}},
	 {"id":"gh","kind":"info","published":"2026-12-20","link":"https://github.com/miraassist/mira-app/releases","title":{"en":"H"},"text":{"en":"h"}}]}`),
		slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(list); got != "good,robot,foreign,gh" {
		t.Errorf("kept %s", got)
	}
	h := bulletins.House{Versions: map[string]string{"service": "0.56.0"}}
	if got := ids(bulletins.Applying(list, h, testNow, nil)); got != "good,foreign,gh" {
		t.Errorf("applying %s", got)
	}
	if list[2].Link != "" || list[3].Link == "" {
		t.Errorf("links %q %q", list[2].Link, list[3].Link)
	}
	for _, want := range []string{"id=notext field=text.en", "id=news", "id=robot", "id=foreign", "id=both", "id=good"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("no log line with %q:\n%s", want, logs.String())
		}
	}
}

// BU-11 (the links) Only https to mira-assist.com and github.com/miraassist.
func TestBU11_OnlyLinksToTheAllowedHosts(t *testing.T) {
	for link, want := range map[string]bool{
		"https://mira-assist.com/models":                  true,
		"https://github.com/miraassist/mira-fritz/issues": true,
		"http://mira-assist.com/models":                   false,
		"https://github.com/someone/mira":                 false,
		"https://mira-assist.com.example.com/":            false,
		"https://user@mira-assist.com/":                   false,
		"javascript:alert(1)":                             false,
	} {
		if got := bulletins.LinkAllowed(link); got != want {
			t.Errorf("%s: %v", link, got)
		}
	}
}

// BU-11 (the log) A file read again unchanged does not log its faults again.
func TestBU11_AnUnchangedFileDoesNotLogAgain(t *testing.T) {
	bad := `{"schema":1,"bulletins":[{"id":"x","kind":"info","published":"never","title":{"en":"X"},"text":{"en":"x"}}]}`
	_, _, clk, logs := start(t, answer{200, bad})
	next(clk)
	<-clk.AwaitWaiters(1)
	if n := strings.Count(logs.String(), "a bulletin is wrong"); n != 1 {
		t.Errorf("logged %d times:\n%s", n, logs.String())
	}
}
