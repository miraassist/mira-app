package main

import (
	"os"
	"strings"
	"testing"
)

// BB-01 The overview names the blocks with who uses them: a block linked
// under two names by two specs is one row with both names and both users;
// an entry outside the section is not read; one without a link is listed
// below; the package with its first sentence, the tool with its skill, the
// tool whose name is made at run time named by its file, the finishers from
// a map and an index, the skill with its target, job and Starlark tool.
func TestBB01_TheOverviewNamesTheBlocksWithWhoUsesThem(t *testing.T) {
	out, err := Generate("testdata/repo")
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{
		"| " + link("threads") + " | A planned thread; A thread with a plan | " + link("lamp") + ", " + link("night") + " |",
		"- " + link("lamp") + ": Lamps by hand",
		"| `internal/lamp` | Package lamp switches the lamp. |",
		"| `lamp_switch` | licht | `internal/lamp/lamp.go` |",
		"not listed above: in `internal/lamp/lamp.go`.",
		"- **Finishers** (what a thread's yes does, a target's `finish`): `lamp.more`, `lamp.save`",
		"| `licht` | Haus | plan, finish lamp.save | `abends` |  | `licht__schalten` |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Not a block") || strings.Contains(got, "licht___intern") {
		t.Errorf("read what is not a block:\n%s", got)
	}
}

// BB-02 A stale overview fails the test: the repository's file is what the
// generator writes; a difference names the command.
func TestBB02_AStaleOverviewFailsTheTest(t *testing.T) {
	want, err := Generate("../..")
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("../../" + File)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != string(want) {
		t.Fatalf("%s is out of date; run go run ./cmd/blocks", File)
	}
}

// link is a link to a spec of the test's repository, written so that the
// check of the repository's own spec links does not read it.
func link(spec string) string { return "[" + spec + "](spec/" + spec + ".md)" }
