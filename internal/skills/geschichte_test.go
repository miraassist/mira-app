package skills

import (
	"strings"
	"testing"
)

// The shipped skill geschichte draws a picture to its story
// (docs/spec/pictures.md, step 4).
func TestDP11_TheBedtimeStoryComesWithAPicture(t *testing.T) {
	sk, p := loadDir("../../skills/geschichte", nil)
	if p != nil {
		t.Fatalf("geschichte did not load: %v", p)
	}
	body := sk.Body
	pick, draw, tell := strings.Index(body, "random_pick"), strings.Index(body, "draw_picture"), strings.Index(body, "**Inhalt:**")
	if pick < 0 || draw < 0 || tell < 0 || !(pick < draw && draw < tell) {
		t.Fatalf("draw_picture is not called after random_pick and before the story (at %d, %d, %d)", pick, draw, tell)
	}
	for _, want := range []string{"`description` auf Englisch", "`title`", "`line`", "erzählst du sofort", "wartest nicht", "erwähnst du es nicht"} {
		if !strings.Contains(body, want) {
			t.Errorf("the skill does not say %q", want)
		}
	}
}
