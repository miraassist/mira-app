package announce

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/retry"
	"gopkg.in/yaml.v3"
)

// fakeSupervisor answers POST /discovery with the given statuses in turn
// (the last one repeated) and keeps what it got.
type fakeSupervisor struct {
	mu       sync.Mutex
	statuses []int
	bodies   []map[string]any
	auth     []string
}

func (f *fakeSupervisor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method != http.MethodPost || r.URL.Path != "/discovery" {
		http.Error(w, "wrong request", http.StatusNotFound)
		return
	}
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.bodies = append(f.bodies, body)
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	status := f.statuses[min(len(f.bodies), len(f.statuses))-1]
	if status >= 300 {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"result":"error","message":"Apps must list services they provide via discovery in their config!"}`))
		return
	}
	_, _ = w.Write([]byte(`{"result":"ok","data":{"uuid":"0123"}}`))
}

func (f *fakeSupervisor) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

func supervisorFor(t *testing.T, statuses ...int) (*Supervisor, *fakeSupervisor, *clock.Fake) {
	fake := &fakeSupervisor{statuses: statuses}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	clk := clock.NewFake(time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC))
	p := supervisorPolicy
	p.Clock = clk
	return &Supervisor{Base: srv.URL, Token: "sv-token", Client: srv.Client(), Host: "1a2b3c4d-mira", Policy: p}, fake, clk
}

var appOptions = Options{Instance: "Mira", ID: "01agent", Version: "dev", Listen: "0.0.0.0:8787"}

// AP-01: the app tells the Supervisor the service mira, its host name on the
// Supervisor's network, the port of server.listen and its instance id.
func TestAP01_TheAppAnnouncesItselfToTheSupervisor(t *testing.T) {
	sv, fake, _ := supervisorFor(t, http.StatusOK)
	if err := sv.Announce(context.Background(), appOptions); err != nil {
		t.Fatal(err)
	}
	if fake.calls() != 1 {
		t.Fatalf("calls = %d, want 1", fake.calls())
	}
	got, _ := json.Marshal(fake.bodies[0])
	want := `{"config":{"host":"1a2b3c4d-mira","id":"01agent","port":8787},"service":"mira"}`
	if string(got) != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if fake.auth[0] != "Bearer sv-token" {
		t.Errorf("Authorization = %q", fake.auth[0])
	}
}

// AP-01: without what the message needs nothing is sent, and the error says
// what is missing.
func TestAP01_NothingIsSentWithoutHostPortOrID(t *testing.T) {
	for name, c := range map[string]struct {
		host string
		opts Options
		want string
	}{
		"no host": {"", appOptions, "host name"},
		"no id":   {"1a2b3c4d-mira", Options{Listen: "0.0.0.0:8787"}, "instance id"},
		"no port": {"1a2b3c4d-mira", Options{ID: "01agent", Listen: "0.0.0.0:0"}, "no fixed port"},
	} {
		t.Run(name, func(t *testing.T) {
			sv, fake, _ := supervisorFor(t, http.StatusOK)
			sv.Host = c.host
			err := sv.Announce(context.Background(), c.opts)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want one naming %q", err, c.want)
			}
			if fake.calls() != 0 {
				t.Errorf("calls = %d, want 0", fake.calls())
			}
		})
	}
}

// AP-02: a Supervisor that answers 500 or 503 (restarting) is tried again
// after the policy's wait.
func TestAP02_ASupervisorNotReachedIsTriedAgain(t *testing.T) {
	sv, fake, clk := supervisorFor(t, http.StatusInternalServerError, http.StatusServiceUnavailable, http.StatusOK)
	var err error
	start := clk.Now()
	clk.Drive(func() { err = sv.Announce(context.Background(), appOptions) })
	if err != nil {
		t.Fatal(err)
	}
	if fake.calls() != 3 {
		t.Fatalf("calls = %d, want 3", fake.calls())
	}
	if waited := clk.Since(start); waited != 6*time.Second {
		t.Errorf("waited %v, want 2 s + 4 s", waited)
	}
}

// AP-02: the retry is bounded; giving up names the Supervisor's answer.
func TestAP02_TheRetryGivesUp(t *testing.T) {
	sv, fake, clk := supervisorFor(t, http.StatusBadGateway)
	var err error
	clk.Drive(func() { err = sv.Announce(context.Background(), appOptions) })
	var gave *retry.GaveUp
	if !errors.As(err, &gave) || !strings.Contains(err.Error(), "502") {
		t.Fatalf("err = %v, want a GaveUp naming the 502", err)
	}
	if fake.calls() != supervisorPolicy.Attempts {
		t.Errorf("calls = %d, want %d", fake.calls(), supervisorPolicy.Attempts)
	}
}

// AP-02: a refusal (the service not listed in config.yaml) is not tried
// again, and the error carries the Supervisor's answer and the URL.
func TestAP02_ARefusalIsNotTriedAgain(t *testing.T) {
	sv, fake, _ := supervisorFor(t, http.StatusForbidden)
	err := sv.Announce(context.Background(), appOptions)
	if err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "must list services") ||
		!strings.Contains(err.Error(), "/discovery") {
		t.Fatalf("err = %v, want the 403 with its answer and the URL", err)
	}
	if fake.calls() != 1 {
		t.Errorf("calls = %d, want 1", fake.calls())
	}
}

// AP-02: an answer of 300 is no success either, and not tried again.
func TestAP02_AnAnswerOf300IsNoSuccess(t *testing.T) {
	sv, fake, _ := supervisorFor(t, http.StatusMultipleChoices)
	err := sv.Announce(context.Background(), appOptions)
	if err == nil || !strings.Contains(err.Error(), "300") {
		t.Fatalf("err = %v, want the 300", err)
	}
	if fake.calls() != 1 {
		t.Errorf("calls = %d, want 1", fake.calls())
	}
}

// AP-03: outside an app, or with server.announce off, there is no Supervisor
// to tell.
func TestAP03_OutsideAnAppNothingIsSent(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "")
	if SupervisorFromEnv(true) != nil {
		t.Error("a Supervisor without SUPERVISOR_TOKEN")
	}
	t.Setenv("SUPERVISOR_TOKEN", "sv-token")
	if SupervisorFromEnv(false) != nil {
		t.Error("a Supervisor with server.announce off")
	}
	sv := SupervisorFromEnv(true)
	if sv == nil || sv.Base != "http://supervisor" || sv.Token != "sv-token" {
		t.Fatalf("in an app: %+v", sv)
	}
	if h, _ := os.Hostname(); sv.Host != h {
		t.Errorf("host = %q, want the container's %q", sv.Host, h)
	}
}

// AP-04: the Supervisor accepts only a service the app lists; the app's
// page names the integration and leads to the guide.
func TestAP04_TheAppMaySendWhatTheServiceSends(t *testing.T) {
	raw, err := os.ReadFile("../../app/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var app struct {
		Description string   `yaml:"description"`
		URL         string   `yaml:"url"`
		Discovery   []string `yaml:"discovery"`
	}
	if err := yaml.Unmarshal(raw, &app); err != nil {
		t.Fatalf("app/config.yaml: %v", err)
	}
	if len(app.Discovery) != 1 || app.Discovery[0] != SupervisorService {
		t.Errorf("discovery = %v, want [%s]", app.Discovery, SupervisorService)
	}
	if !strings.Contains(app.Description, "integration") {
		t.Errorf("description %q does not name the integration", app.Description)
	}
	if !strings.Contains(app.URL, "docs/guide") {
		t.Errorf("url %q does not lead to the guide", app.URL)
	}
}
