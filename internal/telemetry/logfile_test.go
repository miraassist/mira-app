package telemetry

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

// docs/spec/diagnostics.md, decision 10.

func TestDG10_WithALogFileEveryLineGoesToItToo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "mira.log") // the folder does not exist yet
	var stderr bytes.Buffer
	for i, msg := range []string{"first start", "after the restart"} {
		p, err := Setup(context.Background(), Options{LogTo: &stderr, LogFile: path, LogLevel: "info"})
		if err != nil {
			t.Fatalf("Setup %d: %v", i, err)
		}
		if p.LogFileErr != nil {
			t.Fatalf("Setup %d: log file: %v", i, p.LogFileErr)
		}
		p.Logger.Info(msg, "n", i)
		p.Logger.Warn("a warning", "n", i)
		if err := p.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown %d: %v", i, err)
		}
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(file, stderr.Bytes()) {
		t.Fatalf("the file differs from standard error\nfile:\n%s\nstderr:\n%s", file, stderr.Bytes())
	}
	first, restart := bytes.Index(file, []byte(`msg="first start"`)), bytes.Index(file, []byte(`msg="after the restart"`))
	if first < 0 || restart < first {
		t.Fatalf("the lines after the restart do not follow the old ones:\n%s", file)
	}
}

func TestDG11_ALogFileThatCannotBeOpenedLeavesTheLogOnStandardError(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-folder")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	p, err := Setup(context.Background(), Options{LogTo: &stderr, LogFile: filepath.Join(blocker, "mira.log"), LogLevel: "info"})
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	defer p.Shutdown(context.Background())
	if p.LogFileErr == nil {
		t.Fatal("no error for a log file that cannot be made")
	}
	p.Logger.Info("still logging")
	if !bytes.Contains(stderr.Bytes(), []byte(`msg="still logging"`)) {
		t.Fatalf("standard error lacks the line:\n%s", stderr.Bytes())
	}
}
