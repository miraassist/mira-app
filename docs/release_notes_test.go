package docs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A release without a title or notes of its version ends before anything is
// published (docs/releasing.md): the release workflow runs this script first.
func TestReleaseNotesScript(t *testing.T) {
	script, err := os.ReadFile("../scripts/release-notes.sh")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ file, version, want, fails string }{
		"title and notes":       {"# 1.2.0: Something new\n\n## New\n\n- **A.** b\n", "v1.2.0", "1.2.0: Something new\n\n## New\n\n- **A.** b\n", ""},
		"of the last release":   {"# 1.1.0: Something old\n\n- a\n", "v1.2.0", "", "no title for 1.2.0"},
		"only the version":      {"# 1.2.0\n\n- a\n", "v1.2.0", "", "no title for 1.2.0"},
		"nothing after a colon": {"# 1.2.0:  \n\n- a\n", "v1.2.0", "", "no title for 1.2.0"},
		"no notes":              {"# 1.2.0: Something new\n\n", "v1.2.0", "", "no notes"},
		"no version":            {"# 1.2.0: Something new\n\n- a\n", "main", "", "usage"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for path, text := range map[string]string{"scripts/release-notes.sh": string(script), "docs/release-notes.md": c.file} {
				path = filepath.Join(dir, path)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var out, errs strings.Builder
			cmd := exec.Command("bash", filepath.Join(dir, "scripts/release-notes.sh"), c.version)
			cmd.Stdout, cmd.Stderr = &out, &errs
			err := cmd.Run()
			if out.String() != c.want || (err != nil) != (c.fails != "") || !strings.Contains(errs.String(), c.fails) {
				t.Errorf("out %q, error %v, stderr %q; want %q, %q", out.String(), err, errs.String(), c.want, c.fails)
			}
		})
	}
}
