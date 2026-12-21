package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/ui"
	"github.com/miraassist/mira-app/internal/usage"
	"gopkg.in/yaml.v3"
)

// The usage reports (docs/spec/usage-reports.md): the reporter counts the
// turns while the owner agrees and sends a report a day to Mira Cloud.

// newUsage makes the reporter; ok is false when usage_reports.url is no
// address, and then nothing is sent (the log says why).
func (a *app) newUsage(cfg config.Config) (r *usage.Reporter, ok bool) {
	ok = true
	addr := cfg.UsageReports.URL
	if addr != "" {
		u, err := url.Parse(addr)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			a.log.Error("usage_reports.url is no http or https address; no usage report is sent", "url", addr)
			ok = false
		}
	}
	return usage.New(usage.Options{Store: a.store, Clock: a.clock, Loc: time.Local, Log: a.log.With("component", "usage"),
		URL: addr, Send: cfg.UsageReports.Send, Save: a.saveUsage, Facts: a.usageFacts,
		UserAgent: "Mira/" + version}), ok
}

// saveUsage writes usage_reports.send; it holds at once, without a restart
// (decision 8).
func (a *app) saveUsage(_ context.Context, on bool) error {
	if a.configPath == "" {
		return errors.New("Mira runs without a mira.yaml; the answer cannot be kept")
	}
	a.editor()
	return a.edit.write(nil, func(top *yaml.Node) error {
		config.MapSet(config.MapChild(top, "usage_reports"), "send", config.Scalar(strconv.FormatBool(on)))
		return nil
	}, false)
}

// usageSource is where a turn came from (decision 10).
func usageSource(t conversation.TurnCount, snap structure.Snapshot) usage.Source {
	switch {
	case t.Channel == config.ChannelTelegram:
		return usage.Telegram
	case t.DeviceID == "":
		return usage.Browser
	case slices.Contains(snap.SatelliteDevices, t.DeviceID):
		return usage.Satellite
	default:
		return usage.App
	}
}

// usageFacts are the report's parts that are not counted, as the
// diagnostics file reads them.
func (a *app) usageFacts(ctx context.Context) (usage.Facts, error) {
	cfg := a.liveConfig()
	o := a.diagOutline()
	f := usage.Facts{Mira: version, HA: a.haVersion, Install: "container", OS: runtime.GOOS + "/" + runtime.GOARCH,
		Language: string(a.serverLang), Country: a.country, Satellites: o.Satellites, Persons: o.Persons,
		Characters: len(cfg.Characters), Companions: []string{}}
	if os.Getenv("SUPERVISOR_TOKEN") != "" {
		f.Install = "app"
	}
	for _, m := range o.Models {
		f.Models = append(f.Models, usage.Model{Name: m.Name, Privacy: m.Privacy, Model: m.Model})
	}
	f.Skills = usage.Skills{Shipped: o.Skills.Shipped, Own: o.Skills.Own, Source: []string{}}
	if a.skills != nil {
		for _, sk := range a.skills.Skills {
			if sk.Source != "" {
				f.Skills.Source = append(f.Skills.Source, sk.Name)
			}
		}
	}
	comps, err := a.store.Companions(ctx)
	if err != nil {
		return usage.Facts{}, err
	}
	for _, c := range comps {
		f.Companions = append(f.Companions, c.Name)
	}
	return f, nil
}

// startUsage reads the reporter's state and starts its loop.
func (a *app) startUsage(ctx context.Context, sends bool) {
	if err := a.usage.Start(ctx); err != nil {
		a.log.Error("usage reports could not start; nothing is counted or sent until the next start", "error", err)
		return
	}
	if sends {
		a.goRun(ctx, "usage-reports", func(ctx context.Context) error { a.usage.Run(ctx); return nil })
	}
}

// usageSwitch is the page's switch; nil (404) without a reporter.
func (a *app) usageSwitch() ui.UsageSwitch {
	if a.usage == nil {
		return nil
	}
	return a.usage
}

// integrationVersions takes the versions the integration names with its
// status call, for the usage report (decision 21) and the bulletins
// (docs/spec/bulletins.md, step 9).
func (a *app) integrationVersions(integration, musicAssistant, fritz string) {
	// The last call decides: one without fritz (no Mira FRITZ!Box, or an
	// older integration) leaves it without a version (BU-14).
	a.integrationVersion.Store(integration)
	a.fritzVersion.Store(fritz)
	if a.usage != nil {
		a.usage.Versions(integration, musicAssistant)
	}
}
