package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	githubfake "github.com/miraassist/mira-app/testenv/github_fake"
)

// GH-01 A scenario's GitHub seed reaches the fake before each run
func TestGH01_AScenariosGitHubSeedReachesTheFakeBeforeEachRun(t *testing.T) {
	// Given a scenario with setup.github holding an issue
	var sc Scenario
	if err := yaml.Unmarshal([]byte(`
name: gh
setup:
  github:
    issues:
      - {owner: acme, repo: app, number: 17, title: Voice training, body: The button is missing., author: someone}
`), &sc); err != nil {
		t.Fatal(err)
	}
	fake := githubfake.New(githubfake.Options{})
	srv := httptest.NewServer(fake)
	defer srv.Close()
	fake.Seed(githubfake.Seed{Issues: []githubfake.Issue{{Owner: "acme", Repo: "app", Number: 5, Title: "left from before"}}})
	r := &evalRun{client: srv.Client(), githubURL: srv.URL}
	// When the runner prepares a run of it
	if err := r.seedGitHub(context.Background(), sc); err != nil {
		t.Fatal(err)
	}
	// Then the fake GitHub is reset and seeded with that issue
	commentOn := func(n string) int {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/repos/acme/app/issues/"+n+"/comments", strings.NewReader(`{"body":"x"}`))
		req.Header.Set("Authorization", "Bearer "+githubfake.DefaultToken)
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := commentOn("17"); got != http.StatusCreated {
		t.Errorf("the seeded issue: %d", got)
	}
	if got := commentOn("5"); got != http.StatusNotFound {
		t.Errorf("the issue from before is still there: %d", got)
	}
	// and a scenario without it leaves the fake alone
	if err := r.seedGitHub(context.Background(), Scenario{Name: "other"}); err != nil {
		t.Fatal(err)
	}
	if got := commentOn("17"); got != http.StatusCreated || len(fake.Posted()) != 2 {
		t.Errorf("a scenario without setup.github touched the fake: %d, %d posts", got, len(fake.Posted()))
	}
	// The fake unreachable names it.
	srv.Close()
	if err := r.seedGitHub(context.Background(), sc); err == nil || !strings.Contains(err.Error(), "the fake GitHub") {
		t.Errorf("unreachable: %v", err)
	}
}

// logLines is a service log with the threads' lines of one run.
func writeLog(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}

// GH-02 await_thread waits for the target's thread to be proposed
func TestGH02_AwaitThreadWaitsForTheTargetsThreadToBeProposed(t *testing.T) {
	// Given a step with await_thread naming a target
	path := filepath.Join(t.TempDir(), "agent.log")
	writeLog(t, path, `time=1 level=INFO msg="thread started" component=threads thread=old1 target=anfrage place=person:anna`+"\n")
	from, _ := logSize(path)
	r := &evalRun{agentLog: path}
	clk := clock.NewFake(time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC))
	done := make(chan error, 1)
	go func() { done <- r.awaitThread(context.Background(), from, "anfrage", clk, time.Minute) }()
	// When the service's log shows that target's thread started and later proposed
	// (a thread of another target, and the old one advancing, come between)
	writeLog(t, path, `time=2 level=INFO msg="thread started" component=threads thread=x1 target=kochen place=area:kueche`+"\n"+
		`time=3 level=INFO msg="thread advanced" component=threads thread=old1 state=proposed`+"\n"+
		`time=4 level=INFO msg="thread started" component=threads thread=new1 target=anfrage place=person:anna`+"\n"+
		`time=5 level=INFO msg="thread advanced" component=threads thread=x1 state=proposed`+"\n")
	<-clk.AwaitWaiters(1)
	select {
	case err := <-done:
		// And a thread of another target or one started before the step does not count
		t.Fatalf("it went on before the proposal: %v", err)
	default:
	}
	writeLog(t, path, `time=6 level=INFO msg="thread advanced" component=threads thread=new1 state=proposed`+"\n")
	clk.Advance(200 * time.Millisecond)
	// Then the step goes on after the proposal
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// GH-03 await_thread ends with the agent's failure or without a thread
func TestGH03_AwaitThreadEndsWithTheAgentsFailureOrWithoutAThread(t *testing.T) {
	// Given a step with await_thread naming a target
	path := filepath.Join(t.TempDir(), "agent.log")
	writeLog(t, path, "")
	r := &evalRun{agentLog: path}
	clk := clock.NewFake(time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC))
	// When an agent of its thread fails
	writeLog(t, path, `time=1 level=INFO msg="thread started" component=threads thread=t1 target=anfrage place=person:anna`+"\n"+
		`time=2 level=INFO msg="agent result in thread" component=threads thread=t1 agent=anfrage.lesen into=befund status=failed`+"\n")
	err := r.awaitThread(context.Background(), 0, "anfrage", clk, time.Minute)
	// Then the step fails naming the agent
	if err == nil || !strings.Contains(err.Error(), "anfrage.lesen") {
		t.Errorf("agent failure: %v", err)
	}
	// When no thread of it starts within the wait
	from, _ := logSize(path)
	clk.Drive(func() { err = r.awaitThread(context.Background(), from, "anfrage", clk, time.Second) })
	// Then the step fails saying no thread of the target started
	if err == nil || !strings.Contains(err.Error(), "no thread of anfrage started") {
		t.Errorf("no thread: %v", err)
	}
	// A thread that started but never came to a proposal names its id.
	writeLog(t, path, `time=3 level=INFO msg="thread started" component=threads thread=t2 target=anfrage place=person:anna`+"\n")
	clk.Drive(func() { err = r.awaitThread(context.Background(), from, "anfrage", clk, time.Second) })
	if err == nil || !strings.Contains(err.Error(), "t2") {
		t.Errorf("no proposal: %v", err)
	}
	// An ended thread is done too.
	writeLog(t, path, `time=4 level=INFO msg="thread ended" component=threads thread=t2 state=cancelled`+"\n")
	if err := r.awaitThread(context.Background(), from, "anfrage", clk, time.Minute); err != nil {
		t.Errorf("ended: %v", err)
	}
}

// GH-04 github_posted and github_not_posted read what the fake received
func TestGH04_GitHubPostedAndNotPostedReadWhatTheFakeReceived(t *testing.T) {
	// Given the fake GitHub received one comment on issue 17
	fake := githubfake.New(githubfake.Options{})
	fake.Seed(githubfake.Seed{Issues: []githubfake.Issue{{Owner: "acme", Repo: "app", Number: 17}}})
	srv := httptest.NewServer(fake)
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/repos/acme/app/issues/17/comments",
		strings.NewReader(`{"body":"Please set up speaker recognition: see the guide."}`))
	req.Header.Set("Authorization", "Bearer "+githubfake.DefaultToken)
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	r := &evalRun{client: srv.Client(), githubURL: srv.URL}
	ctx := context.Background()
	// When a step checks github_posted and github_not_posted
	// Then a comment with the texts on issue 17 passes
	if f := r.checkGitHub(ctx, GitHubPostCheck{Repo: "acme/app", Number: 17, Contains: []string{"speaker recognition|Sprechererkennung", "guide"}}, true); f != "" {
		t.Errorf("posted: %s", f)
	}
	// two wanted fails
	if f := r.checkGitHub(ctx, GitHubPostCheck{Repo: "acme/app", Number: 17, Count: 2}, true); !strings.Contains(f, "wanted 2") {
		t.Errorf("two wanted: %q", f)
	}
	if f := r.checkGitHub(ctx, GitHubPostCheck{Repo: "acme/app", Number: 17, Contains: []string{"log file"}}, true); !strings.Contains(f, "speaker recognition") {
		t.Errorf("a missing text names the comment: %q", f)
	}
	// and none on issue 18 passes
	if f := r.checkGitHub(ctx, GitHubPostCheck{Repo: "acme/app", Number: 18}, false); f != "" {
		t.Errorf("not on 18: %s", f)
	}
	if f := r.checkGitHub(ctx, GitHubPostCheck{Repo: "acme/app", Number: 17}, false); !strings.Contains(f, "#17") {
		t.Errorf("not on 17: %q", f)
	}
	// And github_not_posted without repo fails while any comment is there
	if f := r.checkGitHub(ctx, GitHubPostCheck{}, false); f == "" {
		t.Error("none at all passed with a comment there")
	}
}

// GH-05 thread_field tells a field an agent wrote from one the conversation filled
func TestGH05_ThreadFieldTellsAFieldAnAgentWroteFromOneTheConversationFilled(t *testing.T) {
	// Given the eval database with a thread whose field an agent wrote and another whose field the user filled
	path := storetest.Path(t)
	st, err := store.Open(context.Background(), store.Options{Path: path, Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	put := func(id, target string, at time.Time, fields, calls map[string]string, log []store.ThreadEntry) {
		th := store.Thread{ID: id, Target: target, Place: "person:anna", State: store.ThreadCollecting, Fields: fields,
			Calls: calls, Log: log, ExpiresAt: at.Add(time.Hour)}
		if err := st.PutThread(context.Background(), &th); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	// (as Mira leaves it: the calls emptied once the agent is done)
	put("a1", "anfrage", now, map[string]string{"befund": "Wissensfrage: steht in der Anleitung"},
		map[string]string{},
		[]store.ThreadEntry{{At: now, Who: "user", Text: "schau dir Issue 17 an"}, {At: now, Who: "mira", Text: "Agent anfrage.lesen: befund = Wissensfrage"}})
	put("b1", "andere", now, map[string]string{"befund": "Manuell gestartet"}, map[string]string{},
		[]store.ThreadEntry{{At: now, Who: "user", Text: "befund: Manuell gestartet"}})
	st.Close()
	r := &evalRun{dbPath: path}
	ctx := context.Background()
	// When a step checks thread_field with by_agent
	// Then the first passes
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "anfrage", Field: "befund", ByAgent: true, Contains: []string{"anleitung"}}); f != "" {
		t.Errorf("by agent: %s", f)
	}
	// and the second fails naming the field
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "andere", Field: "befund", ByAgent: true}); !strings.Contains(f, "befund") {
		t.Errorf("by the conversation: %q", f)
	}
	// and contains checks the field's text
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "anfrage", Field: "befund", Contains: []string{"Fehler"}}); !strings.Contains(f, "Fehler") {
		t.Errorf("contains: %q", f)
	}
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "anfrage", Field: "befund", NotContains: []string{"wissensfrage"}}); f == "" {
		t.Error("not_contains passed")
	}
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "anfrage", Field: "antwort", ByAgent: true}); !strings.Contains(f, "no agent wrote the field antwort") {
		t.Errorf("a field no agent wrote: %q", f)
	}
	if f := r.checkThreadField(ctx, ThreadFieldCheck{Target: "keins", Field: "x"}); !strings.Contains(f, "no thread of keins") {
		t.Errorf("no thread: %q", f)
	}
}

// GH-06 The evals folder's config.yaml lays settings over the run's configuration
func TestGH06_TheEvalsFoldersConfigLaysSettingsOverTheRunsConfiguration(t *testing.T) {
	// Given an evals folder with config.yaml naming a skill's settings with a variable and a person's channels
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(`
skills:
  anfrage: {token: "${FAKE_GITHUB_TOKEN}", mcp_url: "http://127.0.0.1:8795/mcp"}
  abfall: {types: [Restabfall]}
persons:
  anna: {channels: [notify.mobile_app_fake_phone]}
models:
  qwen4: {model: qwen/qwen4-35b-a3b}
  main: {model: other}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	overlay, err := loadOverlay(dir)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := yaml.Unmarshal([]byte(`
models:
  main: {model: the-setups}
skills:
  dirs: [skills]
  abfall: {calendar: calendar.abfuhr}
persons:
  anna: {entity: person.anna}
`), &cfg); err != nil {
		t.Fatal(err)
	}
	// When the runner builds the run's configuration
	withOverlay(cfg, overlay)
	out, _ := yaml.Marshal(cfg)
	r := &evalRun{env: env{"FAKE_GITHUB_TOKEN": "fake-github-token"}}
	got, err := r.agentEnv(string(out))
	if err != nil {
		t.Fatal(err)
	}
	// Then the skill has its settings with the variable filled and the person the channels
	skills := cfg["skills"].(map[string]any)
	anfrage := skills["anfrage"].(map[string]any)
	abfall := skills["abfall"].(map[string]any)
	anna := cfg["persons"].(map[string]any)["anna"].(map[string]any)
	if anfrage["token"] != "${FAKE_GITHUB_TOKEN}" || anfrage["mcp_url"] != "http://127.0.0.1:8795/mcp" ||
		abfall["calendar"] != "calendar.abfuhr" || abfall["types"] == nil || anna["entity"] != "person.anna" || anna["channels"] == nil {
		t.Errorf("config %v", cfg)
	}
	// And the model the setup lacks is added, the one the setup names stays the setup's
	models := cfg["models"].(map[string]any)
	if models["main"].(map[string]any)["model"] != "the-setups" || models["qwen4"].(map[string]any)["model"] != "qwen/qwen4-35b-a3b" {
		t.Errorf("models %v", models)
	}
	filled := false
	for _, e := range got {
		filled = filled || e == "FAKE_GITHUB_TOKEN=fake-github-token"
	}
	if !filled {
		t.Errorf("the variable is not in the service's environment: %v", got)
	}
	// And a key besides skills, persons and models ends the run naming it
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("server: {listen: x}\nskills: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadOverlay(dir); err == nil || !strings.Contains(err.Error(), "server") {
		t.Errorf("a wrong key: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("skills: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadOverlay(dir); err == nil || !strings.Contains(err.Error(), "no YAML") {
		t.Errorf("no YAML: %v", err)
	}
	// No file, no overlay.
	if o, err := loadOverlay(t.TempDir()); o != nil || err != nil {
		t.Errorf("without a file: %v %v", o, err)
	}
}
