package main

import (
	"context"
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/diag"
	"github.com/miraassist/mira-app/internal/ha/updates"
	"github.com/miraassist/mira-app/internal/store"
)

// The diagnostics (docs/spec/diagnostics.md): the file for an issue, and the
// tab "Diagnose".

func (a *app) diagMira() diag.Mira {
	return diag.Mira{Version: version, MinIntegration: updates.MinIntegration, Started: a.startedAt,
		Go: runtime.Version(), OS: runtime.GOOS + "/" + runtime.GOARCH, Language: string(a.lang), TimeZone: clock.Or(a.clock).Now().Format("MST -07:00")}
}

// diagnosticsFile is the file; a part that failed is logged here.
func (a *app) diagnosticsFile(ctx context.Context) any {
	f, failed := diag.Build(ctx, diag.Sources{
		Mira: a.diagMira(), Outline: a.diagOutline, Problems: a.diagProblems, Counts: a.diagCounts, Runs: a.diagRuns,
		Ring: a.ring, Persons: a.personNames, Now: clock.Or(a.clock).Now,
	})
	for part, err := range failed {
		a.log.Warn("a part of the diagnostics file could not be read; it says its error instead", "part", part, "error", err)
	}
	return f
}

// personNames are the names to clean out of the file: every person's key and
// name.
func (a *app) personNames() []string {
	var out []string
	for key, p := range a.persons() {
		out = append(out, key, p.Name)
	}
	return out
}

func (a *app) diagProblems() []diag.Problem {
	out := []diag.Problem{}
	for _, p := range a.allProblems() {
		out = append(out, diag.Problem{Source: p.Source, Name: p.Name, Text: p.Text})
	}
	return out
}

// diagOutline is the configuration without names, addresses or keys.
func (a *app) diagOutline() diag.Outline {
	cfg := a.liveConfig()
	o := diag.Outline{Models: []diag.Model{}, Persons: len(a.persons()), Areas: len(cfg.Satellites),
		Characters: len(cfg.Characters), MCPServers: len(cfg.MCPServers), SpeakerID: cfg.SpeakerID.URL != "",
		AlarmVolume: cfg.Alarm.Volume,
		Notifier: map[string]any{"quiet_hours": cfg.Notifier.QuietHours.From != cfg.Notifier.QuietHours.To,
			"morning_trigger_areas": len(cfg.Notifier.MorningTrigger.Areas)}}
	for name, m := range cfg.Models {
		o.Models = append(o.Models, diag.Model{Name: name, Privacy: m.Privacy, Model: m.Model, ContextTokens: m.ContextTokens})
	}
	slices.SortFunc(o.Models, func(x, y diag.Model) int { return strings.Compare(x.Name, y.Name) })
	for _, sats := range cfg.Satellites {
		o.Satellites += len(sats)
	}
	var names []string
	source := map[string]bool{}
	shipped := map[string]bool{}
	if a.skills != nil {
		for _, sk := range a.skills.Skills {
			names = append(names, sk.Name)
			o.Jobs += len(sk.Schedules)
			source[sk.Name] = sk.Source != ""
			shipped[sk.Name] = sk.Dir != "" && bundled(sk.Dir)
		}
	}
	o.Skills = diag.SkillsOf(names, func(n string) bool { return shipped[n] }, func(n string) bool { return source[n] })
	return o
}

// diagCounts are what Mira keeps, counted.
func (a *app) diagCounts(ctx context.Context) (map[string]int, error) {
	threads, err := a.store.OpenThreads(ctx, "")
	if err != nil {
		return nil, err
	}
	waiting, err := a.store.CountPendingMessages(ctx)
	if err != nil {
		return nil, err
	}
	own, err := a.store.CountOwnAutomations(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]int{"threads_open": len(threads), "messages_waiting": waiting}
	for kind, n := range own {
		out["automations_"+kind] = n
	}
	return out, nil
}

// diagRuns are the stored runs without their texts.
func (a *app) diagRuns(ctx context.Context, since time.Time) ([]diag.Run, error) {
	recs, err := a.store.RecentAgentRuns(ctx, since)
	if err != nil {
		return nil, err
	}
	out := []diag.Run{}
	for _, r := range recs {
		var cc agent.CallContext
		_ = json.Unmarshal(r.Call, &cc) // a call that does not read leaves origin and skill empty
		run := diag.Run{Agent: r.Agent, Origin: string(cc.Origin), Skill: cc.Skill, Status: r.Status, Started: r.StartedAt,
			Model: r.Usage.Model, ModelCalls: r.Usage.ModelCalls, Tokens: r.Usage.PromptTokens + r.Usage.CompletionTokens, Error: r.Error}
		if !r.EndedAt.IsZero() {
			run.MS = r.EndedAt.Sub(r.StartedAt).Milliseconds()
		}
		out = append(out, run)
	}
	return out, nil
}

// diagnoseView is what the tab "Diagnose" shows, as it is (decision 8).
func (a *app) diagnoseView(ctx context.Context) any {
	v := diag.View{Mira: a.diagMira(), Problems: a.diagProblems(), Threads: []diag.ViewThread{},
		Messages: []diag.ViewMessage{}, Assessments: []diag.ViewAssessment{}, Errors: map[string]string{}}
	lines, dropped := a.ring.Lines()
	v.Log, v.LogDropped = diag.Cut(&v, "log", lines), dropped
	failed := func(part string, err error) {
		v.Errors[part] = err.Error()
		a.log.Warn("a part of the tab Diagnose could not be read", "part", part, "error", err)
	}
	if threads, err := a.store.OpenThreads(ctx, ""); err != nil {
		failed("threads", err)
	} else {
		for _, t := range diag.Cut(&v, "threads", threads) {
			filled := 0
			for _, f := range t.Fields {
				if f != "" {
					filled++
				}
			}
			v.Threads = append(v.Threads, diag.ViewThread{ID: t.ID, Target: t.Target, Person: t.Person, Area: t.Area,
				State: t.State, Filled: filled, Fields: len(t.Fields), Updated: t.UpdatedAt, Expires: t.ExpiresAt})
		}
	}
	if msgs, err := a.store.ListMessages(ctx, store.MessageFilter{States: []string{store.MessagePending}, NewestFirst: true,
		Limit: diag.ViewRows + 1}); err != nil {
		failed("messages", err)
	} else {
		for _, m := range diag.Cut(&v, "messages", msgs) {
			v.Messages = append(v.Messages, diag.ViewMessage{ID: m.ID, Kind: m.Kind, Importance: m.Importance,
				Receiver: m.Receiver.String(), Text: m.Spoken, Created: m.CreatedAt, Expires: m.ExpiresAt})
		}
	}
	if as, err := a.store.RecentAssessments(ctx, diag.ViewRows+1); err != nil {
		failed("assessments", err)
	} else {
		for _, x := range diag.Cut(&v, "assessments", as) {
			v.Assessments = append(v.Assessments, diag.ViewAssessment{Time: x.CreatedAt, Task: x.Task, Kind: x.Kind,
				Goal: x.Goal, Importance: x.Importance, Answer: x.Answer, Spoken: x.Spoken})
		}
	}
	return v
}
