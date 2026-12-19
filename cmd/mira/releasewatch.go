package main

import (
	"context"
	"os"

	"github.com/miraassist/mira-app/internal/releasewatch"
)

// runsAsApp says whether the service is the HA app: SUPERVISOR_TOKEN is set
// there only (docs/spec/service-update.md, decision 5).
func runsAsApp() bool { return os.Getenv("SUPERVISOR_TOKEN") != "" }

// startReleaseWatch reads the newest release from GitHub now and every 24
// hours, unless the service is the HA app or a build that is no release
// (docs/spec/service-update.md, decisions 5 and 6); the log says why once.
func (a *app) startReleaseWatch(ctx context.Context) {
	switch {
	case runsAsApp():
		a.log.Info("the newest Mira release is not read: the HA app's update comes from the Supervisor")
		return
	case !releasewatch.Releasable(version):
		a.log.Info("the newest Mira release is not read: this build is no release", "version", version)
		return
	}
	w := releasewatch.New(releasewatch.Options{Version: version, Clock: a.clock, Log: a.log.With("component", "releasewatch")})
	a.releases = w
	a.goRun(ctx, "release-watch", func(ctx context.Context) error {
		w.Run(ctx)
		return nil
	})
}

// latestRelease is the newest release read so far, for the status.
func (a *app) latestRelease() (releasewatch.Release, bool) {
	if a.releases == nil {
		return releasewatch.Release{}, false
	}
	return a.releases.Latest()
}
