package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/bulletins"
	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/speakerid"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

var bulletinNow = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

const bulletinFile = `{"schema":1,"bulletins":[
 {"id":"sec","kind":"security","published":"2026-12-21","applies":[{"component":"service","below":"9.0.0"}],"title":{"en":"Security","de":"Sicherheit"},"text":{"en":"Update."}},
 {"id":"app","kind":"release","published":"2026-12-20","applies":[{"component":"app","below":"9.0.0"}],"title":{"en":"App"},"text":{"en":"a"}},
 {"id":"int","kind":"release","published":"2026-12-19","applies":[{"component":"integration","below":"0.57.0"}],"title":{"en":"Integration"},"text":{"en":"i"}},
 {"id":"model","kind":"model","tone":"good","published":"2026-12-18","applies":[{"model":"qwen/qwen4-35b","host":"openrouter.ai","uses":false}],"title":{"en":"Qwen"},"text":{"en":"q"}}]}`

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// bulletinApp is an app whose bulletins come from a fake website, read once.
func bulletinApp(t *testing.T, cfg config.Config) (*app, *syncBuffer, *int) {
	t.Helper()
	clk := iclock.NewFake(bulletinNow)
	calls := 0
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		calls++
		mu.Unlock()
		_, _ = w.Write([]byte(bulletinFile))
	}))
	if cfg.Bulletins.URL == "" {
		cfg.Bulletins.URL = srv.URL
	}
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	logs := &syncBuffer{}
	a := &app{log: slog.New(slog.NewTextHandler(logs, nil)), clock: clk, store: st, live: cfg}
	ctx, cancel := context.WithCancel(context.Background())
	a.startBulletins(ctx)
	if a.bulletins != nil {
		<-clk.AwaitWaiters(1)
	}
	t.Cleanup(func() { cancel(); a.background.Wait(); srv.Close(); _ = st.Close() })
	return a, logs, &calls
}

func shownIDs(list []bulletins.Shown) string {
	var out []string
	for _, b := range list {
		out = append(out, b.ID)
	}
	return strings.Join(out, ",")
}

// BU-02 The HA app and a build that is no release read them too
func TestBU02_TheHAAppAndABuildThatIsNoReleaseReadThemToo(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "supervisor")
	was := version
	version = "dev"
	t.Cleanup(func() { version = was })
	a, _, calls := bulletinApp(t, config.Config{})
	if a.bulletins == nil || *calls != 1 {
		t.Fatalf("not read: %v %d", a.bulletins, *calls)
	}
	// dev: no condition on the service's or the app's version matches.
	got, err := bulletinBoard{a}.List(context.Background(), "", "en")
	if err != nil || shownIDs(got) != "model" {
		t.Errorf("%s %v", shownIDs(got), err)
	}
}

// BU-08 Only admins see them, and the house decides which: the HA app, the
// integration's version from its status call, the models of mira.yaml.
func TestBU08_TheHouseDecidesWhichApply(t *testing.T) {
	was := version
	version = "0.56.0"
	t.Cleanup(func() { version = was })
	cfg := config.Config{Models: map[string]config.LLM{"main": {Model: "qwen/qwen4-35b", BaseURL: "https://openrouter.ai/api/v1"}}}
	a, _, _ := bulletinApp(t, cfg)
	b := bulletinBoard{a}
	got, _ := b.List(context.Background(), "", "de")
	if shownIDs(got) != "sec" || got[0].Title != "Sicherheit" {
		t.Errorf("a container without integration: %+v", got)
	}
	a.integrationVersions("0.56.0", "", "")
	t.Setenv("SUPERVISOR_TOKEN", "supervisor")
	got, _ = b.List(context.Background(), "", "en")
	if shownIDs(got) != "sec,app,int" {
		t.Errorf("the HA app with the integration 0.56.0: %s", shownIDs(got))
	}
	a.live.Models = nil
	got, _ = b.List(context.Background(), "", "en")
	if shownIDs(got) != "sec,app,int,model" {
		t.Errorf("without qwen: %s", shownIDs(got))
	}
}

// BU-09 Dismissing, per admin, never a security bulletin
func TestBU09_DismissingPerAdminNeverASecurityBulletin(t *testing.T) {
	a, _, _ := bulletinApp(t, config.Config{})
	b := bulletinBoard{a}
	ctx := context.Background()
	if err := b.Dismiss(ctx, "anna", "model"); err != nil {
		t.Fatal(err)
	}
	mine, _ := b.List(ctx, "anna", "en")
	other, _ := b.List(ctx, "ben", "en")
	if strings.Contains(shownIDs(mine), "model") || !strings.Contains(shownIDs(other), "model") {
		t.Errorf("anna %s, ben %s", shownIDs(mine), shownIDs(other))
	}
	if err := b.Dismiss(ctx, "anna", "sec"); !errors.Is(err, bulletins.ErrSecurity) {
		t.Errorf("security: %v", err)
	}
	if err := b.Dismiss(ctx, "anna", "nothing"); !errors.Is(err, bulletins.ErrUnknown) {
		t.Errorf("unknown: %v", err)
	}
	// Kept in the database: a new board over the same store still leaves it out.
	if d, err := a.store.DismissedBulletins(ctx, "anna"); err != nil || !d["model"] || d["sec"] {
		t.Errorf("stored %v %v", d, err)
	}
}

// BU-18 bulletins.url replaces the address
func TestBU18_BulletinsURLReplacesTheAddress(t *testing.T) {
	a, _, calls := bulletinApp(t, config.Config{})
	if list, ok := a.bulletins.Bulletins(); !ok || len(list) != 4 || *calls != 1 {
		t.Fatalf("read from the url: %d %v %d", len(list), ok, *calls)
	}
	a, logs, _ := bulletinApp(t, config.Config{Bulletins: config.Bulletins{URL: "ftp://example.com/b.json"}})
	if a.bulletins != nil || !strings.Contains(logs.String(), "bulletins.url is no http or https address") ||
		!strings.Contains(logs.String(), "ftp://example.com/b.json") {
		t.Errorf("a wrong url: %v\n%s", a.bulletins, logs.String())
	}
}

// BU-14 The service keeps Mira FRITZ!Box's version from the status read
func TestBU14_TheServiceKeepsMiraFritzBoxsVersion(t *testing.T) {
	a := &app{}
	a.integrationVersions("0.57.0", "", "0.8.0")
	if v := a.house().Versions; v["fritz"] != "0.8.0" || v["integration"] != "0.57.0" {
		t.Errorf("with fritz: %v", v)
	}
	a.integrationVersions("0.57.0", "", "")
	if v, ok := a.house().Versions["fritz"]; ok {
		t.Errorf("without fritz: %q", v)
	}
}

// BU-16 The service reads speaker-id's version
func TestBU16_TheServiceReadsSpeakerIDsVersion(t *testing.T) {
	answer := `{"version":"0.13.0"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/version" || r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		if answer == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	logs := &syncBuffer{}
	a := &app{log: slog.New(slog.NewTextHandler(logs, nil)), speaker: speakerid.New(srv.URL, "tok")}
	a.readSpeakerIDVersion(context.Background())
	if v := a.house().Versions["speaker_id"]; v != "0.13.0" {
		t.Fatalf("version %q\n%s", v, logs.String())
	}
	answer = ""
	a.readSpeakerIDVersion(context.Background())
	a.readSpeakerIDVersion(context.Background())
	if v := a.house().Versions["speaker_id"]; v != "0.11.0" || strings.Count(logs.String(), "older than /api/version") != 1 {
		t.Errorf("an older speaker-id: %v\n%s", a.house().Versions, logs.String())
	}
	h := a.house()
	below := bulletins.Bulletin{Applies: []bulletins.Condition{{Component: "speaker_id", Below: "0.13.0"}}}
	from := bulletins.Bulletin{Applies: []bulletins.Condition{{Component: "speaker_id", From: "0.12.0"}}}
	if !below.Matches(h) || from.Matches(h) {
		t.Errorf("an older speaker-id is 0.11.0: below 0.13.0 matches, from 0.12.0 does not")
	}
	srv.Close()
	a.readSpeakerIDVersion(context.Background())
	if v, ok := a.house().Versions["speaker_id"]; ok {
		t.Errorf("a speaker-id not reached has no version, got %q", v)
	}
}
