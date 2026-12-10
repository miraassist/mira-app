package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/testsupport/fakeha"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
)

// docs/spec/diagnostics.md, decision 10: the service starts without the file
// and its warning names the file and the error.
func TestDG11_ALogFileThatCannotBeOpenedLeavesAWarning(t *testing.T) {
	model := fakellm.New()
	t.Cleanup(model.Close)
	ha := fakeha.New()
	t.Cleanup(ha.Close)
	haMCP := fakemcp.HA("")
	haMCP.Token = ha.Token
	t.Cleanup(haMCP.Close)

	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-folder")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server = config.Server{Listen: freeAddr(t), Token: "api-token"}
	setMain(&cfg, func(m *config.LLM) { m.BaseURL = model.BaseURL() })
	cfg.Store.Path = filepath.Join(dir, "mira.db")
	cfg.HA = config.HA{URL: ha.URL, Token: ha.Token, StructureDebounce: config.Duration(time.Second)}
	cfg.MCPServers = []config.MCPServer{{Name: "ha", Transport: config.TransportHTTP, URL: haMCP.Endpoint(), Token: ha.Token}}
	cfg.Telemetry.LogFile = filepath.Join(blocker, "mira.log")

	logs := startAgent(t, cfg) // Mira is up: the service runs without the file
	if logs.Line("level=WARN", "log file cannot be opened", "file="+cfg.Telemetry.LogFile, "error=") == "" {
		t.Fatalf("no warning naming the file:\n%s", logs.String())
	}
}
