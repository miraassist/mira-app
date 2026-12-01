package diag

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// logger writes into a ring; the time of each record is now.
func logger(r *Ring) *slog.Logger {
	return slog.New(r.Handler(slog.NewTextHandler(&bytes.Buffer{}, &slog.HandlerOptions{Level: slog.LevelInfo})))
}

func TestDG01_WarningsAndErrorsSinceTheStartAreKeptInARing(t *testing.T) {
	r := NewRing()
	log := logger(r).With("component", "notifier")
	for i := range 10 {
		log.Info("fine", "n", i)
	}
	log.Warn("first", "skill", "x")
	log.Warn("second")
	log.Error("third", "error", "boom")
	log.Warn("fourth")
	lines, dropped := r.Lines()
	if len(lines) != 4 || dropped != 0 || lines[0].Msg != "fourth" || lines[3].Msg != "first" ||
		lines[3].Fields["skill"] != "x" || lines[3].Fields["component"] != "notifier" || lines[1].Level != "ERROR" {
		t.Fatalf("lines %+v, dropped %d", lines, dropped)
	}
	// Beyond RingSize the oldest go, and their number is told.
	for range RingSize {
		log.Warn("more")
	}
	lines, dropped = r.Lines()
	if len(lines) != RingSize || dropped != 4 || lines[len(lines)-1].Msg != "more" {
		t.Errorf("%d lines, dropped %d, oldest %q", len(lines), dropped, lines[len(lines)-1].Msg)
	}
}

// sources are a running Mira's parts, as the app gives them.
func sources(r *Ring) Sources {
	return Sources{
		Mira: Mira{Version: "0.45.0", MinIntegration: "0.40.0", Started: now.Add(-time.Hour)},
		Outline: func() Outline {
			return Outline{Models: []Model{{Name: "main", Privacy: "cloud", Model: "gemini", ContextTokens: 1048576}},
				Skills:  SkillsOf([]string{"briefing", "x-recherche"}, func(n string) bool { return n == "briefing" }, func(string) bool { return false }),
				Persons: 2, AlarmVolume: 60}
		},
		Problems: func() []Problem {
			return []Problem{{Source: "skill", Name: "recherche", Text: "Hermes unter http://192.168.1.20:8000 antwortet nicht"}}
		},
		Counts: func(context.Context) (map[string]int, error) { return map[string]int{"threads_open": 1}, nil },
		Runs: func(context.Context, time.Time) ([]Run, error) {
			return []Run{{Agent: "skill.task", Origin: "schedule", Skill: "x-recherche", Status: "done", Started: now, MS: 2627,
				Model: "main", ModelCalls: 2, Tokens: 49539, Error: "anna@example.com refused"}}, nil
		},
		Ring:    r,
		Persons: func() []string { return []string{"anna", "Anna Berg", "Ben"} },
		Now:     func() time.Time { return now },
	}
}

func file(t *testing.T, s Sources) (File, string) {
	t.Helper()
	f, failed := Build(context.Background(), s)
	if len(failed) > 0 && s.Runs != nil {
		t.Logf("failed parts: %v", failed)
	}
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return f, string(b)
}

func TestDG02_TheFileHoldsVersionsTheConfigurationProblemsRunsAndTheLog(t *testing.T) {
	r := NewRing()
	logger(r).Warn("could not show waiting messages on the screen", "component", "notifier")
	_, out := file(t, sources(r))
	for _, want := range []string{`"version":"0.45.0"`, `"min_integration":"0.40.0"`, `"models":[{"name":"main","privacy":"cloud","model":"gemini","context_tokens":1048576}]`,
		`"problems":[{"source":"skill","name":"recherche","text":"Hermes unter [url] antwortet nicht"}]`,
		`"threads_open":1`, `"agent":"skill.task"`, `"msg":"could not show waiting messages on the screen"`, `"persons":2`} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in\n%s", want, out)
		}
	}
	if strings.Contains(out, "192.168") {
		t.Errorf("an address in the file:\n%s", out)
	}
}

func TestDG03_LogLinesInTheFileKeepOnlyTheSafeFieldsAndAreCleaned(t *testing.T) {
	r := NewRing()
	logger(r).Warn("could not switch", "component", "notifier", "text", "Anna, dein Paket ist da",
		"error", "Anna Berg: light.wohnzimmer_decke at 192.168.178.61:6053 and http://ha.local:8123/api, mail ben@example.org, host nas.fritz.box")
	f, _ := file(t, sources(r))
	if len(f.Log) != 1 {
		t.Fatalf("log %+v", f.Log)
	}
	l := f.Log[0]
	if _, ok := l.Fields["text"]; ok || l.Fields["component"] != "notifier" {
		t.Errorf("fields %v", l.Fields)
	}
	want := "[person]: light.[entity] at [address] and [url], mail [email], host [host]"
	if l.Fields["error"] != want {
		t.Errorf("error %q, want %q", l.Fields["error"], want)
	}
}

func TestDG04_RunsInTheFileHaveNoTexts(t *testing.T) {
	_, out := file(t, sources(NewRing()))
	if !strings.Contains(out, `"error":"[email] refused"`) || !strings.Contains(out, `"tokens":49539`) {
		t.Errorf("runs:\n%s", out)
	}
	// Run has no field for input, steps or output: the type itself keeps them out.
	b, _ := json.Marshal(Run{})
	for _, field := range []string{"input", "output", "steps"} {
		if strings.Contains(string(b), field) {
			t.Errorf("a run has %s: %s", field, b)
		}
	}
}

func TestDG05_TheUsersOwnSkillsAreCountedNotNamed(t *testing.T) {
	_, out := file(t, sources(NewRing()))
	if !strings.Contains(out, `"skills":{"shipped":["briefing"],"own":1,"from_source":0}`) || strings.Contains(out, "x-recherche\"]") {
		t.Errorf("skills:\n%s", out)
	}
}

func TestDG06_APartThatCannotBeReadDoesNotStopTheFile(t *testing.T) {
	s := sources(NewRing())
	s.Runs = func(context.Context, time.Time) ([]Run, error) { return nil, errors.New("database is locked") }
	f, failed := Build(context.Background(), s)
	b, _ := json.Marshal(f)
	if failed["runs"] == nil || !strings.Contains(string(b), `"runs":{"error":"database is locked"}`) ||
		!strings.Contains(string(b), `"version":"0.45.0"`) || !strings.Contains(string(b), `"threads_open":1`) {
		t.Errorf("file %s, failed %v", b, failed)
	}
}

// Log lines older than a day stay out of the file.
func TestTheFilesLogIsTheLastDay(t *testing.T) {
	r := NewRing()
	r.add(Line{Time: now.Add(-25 * time.Hour), Level: "WARN", Msg: "old"})
	r.add(Line{Time: now.Add(-time.Hour), Level: "WARN", Msg: "new"})
	f, _ := file(t, sources(r))
	if len(f.Log) != 1 || f.Log[0].Msg != "new" {
		t.Errorf("log %+v", f.Log)
	}
}

// Times, versions and Mira's own words stay; addresses of every form go.
func TestCleanKeepsWhatIsNoPersonalData(t *testing.T) {
	c := NewCleaner([]string{"Ben", "Al"})
	for in, want := range map[string]string{
		"timeout at 12:00:00 after 30s":                       "timeout at 12:00:00 after 30s",
		"version 0.45.0, main.go:12, mira.yaml line 3":        "version 0.45.0, main.go:12, mira.yaml line 3",
		"fe80::1 and 2001:db8:0:0:1:0:0:1 refused":            "[address] and [address] refused",
		"Benjamin asked; Ben did not; also Al and Alpha":      "Benjamin asked; [person] did not; also Al and Alpha",
		"sensor.temperatur_bad is unavailable":                "sensor.[entity] is unavailable",
		"no folder in skills, /home/anna/git/skills, /data/x": "no folder in skills, [path], [path]",
		"1/2 done, a/b": "1/2 done, a/b",
	} {
		if got := c.Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}
