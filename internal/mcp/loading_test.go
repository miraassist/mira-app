package mcp

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// PG-14 A skill's server waits for its program's download
// (docs/spec/skill-programs.md, The program).
func TestPG14_ASkillsServerWaitsForItsProgramsDownload(t *testing.T) {
	srv := fakemcp.HA("rewe")
	t.Cleanup(srv.Close)
	var loading atomic.Bool
	loading.Store(true)
	var dialled atomic.Int32
	logger, lines := logcap.Logger()
	h := New(Options{Logger: logger, Servers: []config.MCPServer{
		{Name: "rewe", Skill: "rewe", Transport: config.TransportHTTP, URL: "http://korb/mcp"},
	}, Loading: func(skill string) bool { return skill == "rewe" && loading.Load() },
		Connector: func(ctx context.Context, client *sdk.Client, cfg config.MCPServer) (*sdk.ClientSession, error) {
			dialled.Add(1)
			cfg.URL = srv.Endpoint()
			return DialTransport(ctx, client, cfg)
		}})
	t.Cleanup(h.Close)
	// Given the program of rewe is still being downloaded, Mira's start does
	// not start its server: no attempt, no warning, and it does not count as
	// unreachable.
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if dialled.Load() != 0 || h.byName["rewe"].connected() || !errors.Is(h.byName["rewe"].lastErr, ErrProgramLoading) {
		t.Fatalf("dialled %d while loading", dialled.Load())
	}
	if strings.Contains(lines.String(), "level=WARN") || !strings.Contains(lines.Line(`msg="mcp server waits for its program"`), "skill=rewe") {
		t.Errorf("log:\n%s", lines)
	}
	// When the download is done, the program's signal connects it.
	loading.Store(false)
	h.Reconnect(context.Background(), "rewe")
	if dialled.Load() != 1 || !h.byName["rewe"].connected() {
		t.Fatalf("not connected after the download: dialled %d", dialled.Load())
	}
}
