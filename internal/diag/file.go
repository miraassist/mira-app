package diag

import (
	"context"
	"slices"
	"strings"
	"time"
)

// The diagnostics file (docs/spec/diagnostics.md): what a developer needs to
// reproduce a problem, without personal data. Each part that cannot be read
// says its error instead (decision 9).

const (
	// maxRuns and maxLog bound the file's runs and log lines.
	maxRuns = 200
	maxLog  = 200
	// logWindow is how far back the file's log lines go.
	logWindow = 24 * time.Hour
	// runWindow is how far back the file's runs go: as long as they are kept.
	runWindow = 3 * 24 * time.Hour
)

// safeFields are the only fields of a log line that go into the file.
var safeFields = []string{"component", "skill", "job", "agent", "call_id", "status", "attempt", "ms", "model",
	"tool", "kind", "code", "error"}

// File is the diagnostics file of the service.
type File struct {
	Mira       Mira      `json:"mira"`
	Config     any       `json:"config"`
	Problems   any       `json:"problems"`
	Counts     any       `json:"counts"`
	Runs       any       `json:"runs"`
	Log        []Line    `json:"log"`
	LogDropped int       `json:"log_dropped"`
	Cleaned    []string  `json:"cleaned"`
	Written    time.Time `json:"written"`
}

// Mira is the service's version and start.
type Mira struct {
	Version        string    `json:"version"`
	MinIntegration string    `json:"min_integration"`
	Started        time.Time `json:"started"`
	Go             string    `json:"go"`
	OS             string    `json:"os"`
	Language       string    `json:"language"`
	TimeZone       string    `json:"time_zone"`
}

// Outline is the configuration in outline: no names, addresses or keys.
type Outline struct {
	Models      []Model        `json:"models"`
	Skills      SkillsOutline  `json:"skills"`
	Jobs        int            `json:"jobs"`
	Persons     int            `json:"persons"`
	Satellites  int            `json:"satellites"`
	Areas       int            `json:"areas"`
	Characters  int            `json:"characters"`
	MCPServers  int            `json:"mcp_servers"`
	SpeakerID   bool           `json:"speaker_id"`
	AlarmVolume int            `json:"alarm_volume"`
	Notifier    map[string]any `json:"notifier"`
}

// Model is one model's entry without its address or key.
type Model struct {
	Name          string `json:"name"`
	Privacy       string `json:"privacy"`
	Model         string `json:"model"`
	ContextTokens int    `json:"context_tokens"`
}

// SkillsOutline names the shipped skills that are on and counts the others,
// whose names are the user's.
type SkillsOutline struct {
	Shipped    []string `json:"shipped"`
	Own        int      `json:"own"`
	FromSource int      `json:"from_source"`
}

// Problem is one open problem, its text cleaned.
type Problem struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	Text   string `json:"text"`
}

// Run is one stored agent run without its texts.
type Run struct {
	Agent      string    `json:"agent"`
	Origin     string    `json:"origin"`
	Skill      string    `json:"skill,omitempty"`
	Status     string    `json:"status"`
	Started    time.Time `json:"started"`
	MS         int64     `json:"ms"`
	Model      string    `json:"model"`
	ModelCalls int       `json:"model_calls"`
	Tokens     int       `json:"tokens"`
	Error      string    `json:"error,omitempty"`
}

// Sources are where the file's parts come from.
type Sources struct {
	Mira    Mira
	Outline func() Outline
	// Problems are the open problems; Counts what Mira keeps, by kind.
	Problems func() []Problem
	Counts   func(ctx context.Context) (map[string]int, error)
	// Runs are the stored runs started since a time, newest first.
	Runs    func(ctx context.Context, since time.Time) ([]Run, error)
	Ring    *Ring
	Persons func() []string
	Now     func() time.Time
}

// partError is a part that could not be read (decision 9).
type partError struct {
	Error string `json:"error"`
}

// Build writes the file; a part that fails says so in its place. failed
// names the parts that failed, for the caller's log.
func Build(ctx context.Context, s Sources) (f File, failed map[string]error) {
	now := s.Now()
	clean := NewCleaner(s.Persons())
	failed = map[string]error{}
	f = File{Mira: s.Mira, Written: now, Log: []Line{},
		Cleaned: []string{"addresses", "urls", "host names", "e-mail addresses", "person names", "entity ids"}}
	f.Config = s.Outline()
	problems := s.Problems()
	for i := range problems {
		problems[i].Text = clean.Clean(problems[i].Text)
	}
	f.Problems = problems
	if counts, err := s.Counts(ctx); err != nil {
		failed["counts"] = err
		f.Counts = partError{err.Error()}
	} else {
		f.Counts = counts
	}
	if runs, err := s.Runs(ctx, now.Add(-runWindow)); err != nil {
		failed["runs"] = err
		f.Runs = partError{err.Error()}
	} else {
		if len(runs) > maxRuns {
			runs = runs[:maxRuns]
		}
		for i := range runs {
			runs[i].Error = clean.Clean(runs[i].Error)
		}
		f.Runs = runs
	}
	lines, dropped := s.Ring.Lines()
	f.LogDropped = dropped
	for _, l := range lines {
		if now.Sub(l.Time) > logWindow {
			break
		}
		if len(f.Log) == maxLog {
			f.LogDropped++
			continue
		}
		fields := map[string]string{}
		for _, k := range safeFields {
			if v, ok := l.Fields[k]; ok {
				fields[k] = v
			}
		}
		if e, ok := fields["error"]; ok {
			fields["error"] = clean.Clean(e)
		}
		f.Log = append(f.Log, Line{Time: l.Time, Level: l.Level, Msg: l.Msg, Fields: fields})
	}
	return f, failed
}

// SkillsOf sorts the skills that are on into the outline: shipped names, the
// rest counted.
func SkillsOf(names []string, shipped func(string) bool, fromSource func(string) bool) SkillsOutline {
	out := SkillsOutline{Shipped: []string{}}
	for _, n := range names {
		switch {
		case fromSource(n):
			out.FromSource++
		case shipped(n):
			out.Shipped = append(out.Shipped, n)
		default:
			out.Own++
		}
	}
	slices.SortFunc(out.Shipped, strings.Compare)
	return out
}
