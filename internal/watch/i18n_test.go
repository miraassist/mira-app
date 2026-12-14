package watch

import (
	"io/fs"
	"strings"
	"testing"
)

// LG-34 A watch blueprint names the label by its id.
func TestLG34_AWatchBlueprintNamesTheLabelByItsID(t *testing.T) {
	names, _ := fs.Glob(files, "blueprints/*.yaml")
	if len(names) == 0 {
		t.Fatal("no blueprints")
	}
	for _, n := range names {
		raw, _ := fs.ReadFile(files, n)
		if strings.Contains(string(raw), "nicht überwachen") || strings.Contains(string(raw), "don't watch") {
			t.Errorf("%s names the label by its name", n)
		}
	}
}
