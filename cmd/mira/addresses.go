package main

import (
	"context"
	"net"
	"slices"

	"github.com/miraassist/mira-app/internal/tools"
)

// What the guard knows of servers (docs/spec/third-party-mark.md, Addresses).

// addressOptions connect the guard to the skills, Home Assistant's addresses
// and the names' lookup.
func (a *app) addressOptions() []tools.GuardOption {
	return []tools.GuardOption{
		tools.WithSkillServers(a.skillServers),
		tools.WithHomeAssistant(func(ctx context.Context) []string {
			return append(tools.HostsIn(a.haAddress(ctx)), tools.HostsIn(a.cfg.HA.URL)...)
		}),
		tools.WithLookup(net.DefaultResolver.LookupIPAddr),
	}
}

// skillServers are the servers of the skills open to a turn, or of an agent's
// run, and those the descriptions of all switched-on skills name.
func (a *app) skillServers(ctx context.Context, ts *tools.TurnState) []string {
	open := ts.Skills
	if !ts.ByRights {
		var err error
		if open, err = a.store.SessionSkills(ctx, ts.SessionKey); err != nil {
			a.log.Warn("could not read the skills the conversation opened; their servers do not count for an address",
				"session", ts.SessionKey, "error", err)
		}
	}
	var out []string
	for _, sk := range a.allSkills() {
		out = append(out, sk.DescribedServers()...)
		if slices.Contains(open, sk.Name) {
			out = append(out, sk.Servers()...)
		}
	}
	return out
}
