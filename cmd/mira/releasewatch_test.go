package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

// NV-03 Not in the HA app, not in a build that is no release
func TestNV03_NotInTheHAAppNotInABuildThatIsNoRelease(t *testing.T) {
	var logs bytes.Buffer
	a := &app{log: slog.New(slog.NewTextHandler(&logs, nil))}
	t.Setenv("SUPERVISOR_TOKEN", "supervisor")
	a.startReleaseWatch(context.Background())
	if a.releases != nil || !runsAsApp() || !strings.Contains(logs.String(), "the HA app's update comes from the Supervisor") {
		t.Errorf("app: %v\n%s", a.releases, logs.String())
	}
	t.Setenv("SUPERVISOR_TOKEN", "")
	was := version
	version = "main-2b4e5bf"
	t.Cleanup(func() { version = was })
	logs.Reset()
	a.startReleaseWatch(context.Background())
	if a.releases != nil || runsAsApp() || !strings.Contains(logs.String(), "this build is no release") {
		t.Errorf("build: %v\n%s", a.releases, logs.String())
	}
	if _, ok := a.latestRelease(); ok {
		t.Error("a release without a watch")
	}
}
