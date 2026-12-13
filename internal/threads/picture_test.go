package threads

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
)

const pic = "https://img.example/rezepte/1/bilder/2/crop-960x540/p.jpg"

// pictureEnv is planEnv with the manager's log kept.
func pictureEnv(t *testing.T) (*env, *bytes.Buffer) {
	t.Helper()
	e := setup(t)
	var log bytes.Buffer
	kochen := skills.Skill{Name: "kochen", Description: "Kochen nach Rezept", Body: "Mach aus dem Rezept einen Plan.",
		Target: &skills.Target{Plan: true}}
	e.m = New(Options{Lang: i18n.DE, Store: e.st, Targets: []skills.Skill{kochen}, Clock: e.clk,
		Logger: slog.New(slog.NewTextHandler(&log, nil))})
	return e, &log
}

// TK-12: the picture is kept on the plan of the call's thread, writing the
// plan anew keeps it, and a call of another conversation at the same place
// (an agent's) finds the thread too.
func TestTK12_RezeptKeepsTheRecipesTitleAndPictureOnThePlan(t *testing.T) {
	e, _ := pictureEnv(t)
	ctx := context.Background()
	inv, _ := e.turn(t, "voice:a")
	if _, err := e.m.Start(ctx, inv, "kochen", "Pfannkuchen kochen"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Plan(ctx, inv, "write", recipe, 0); err != nil {
		t.Fatal(err)
	}
	e.m.SetRecipe(ctx, inv, "kochen", "Pfannkuchen", pic)
	th := e.theThread(t)
	if PictureOf(th) != pic || TitleOf(th) != "Pfannkuchen" {
		t.Fatalf("picture = %q, title %q", PictureOf(th), TitleOf(th))
	}
	if _, err := e.m.Plan(ctx, inv, "write", recipe+"\n- [ ] Servieren", 0); err != nil {
		t.Fatal(err)
	}
	if th := e.theThread(t); PictureOf(th) != pic || TitleOf(th) != "Pfannkuchen" || !strings.Contains(PlanTextOf(th), "Servieren") {
		t.Errorf("after writing anew: %q %q", PictureOf(th), PlanTextOf(th))
	}
	other, _ := e.turn(t, "voice:agent")
	e.m.SetRecipe(ctx, other, "kochen", "", pic+"?2")
	if th := e.theThread(t); PictureOf(th) != pic+"?2" || TitleOf(th) != "Pfannkuchen" {
		t.Errorf("a call at the same place: %q", PictureOf(th))
	}
}

// TK-13: no open thread of kochen keeps nothing and writes a line naming
// the picture.
func TestTK13_RezeptWithoutAThreadKeepsNothing(t *testing.T) {
	e, log := pictureEnv(t)
	inv, _ := e.turn(t, "voice:a")
	e.m.SetRecipe(context.Background(), inv, "kochen", "Pfannkuchen", pic)
	open, err := e.st.OpenThreads(context.Background(), "")
	if err != nil || len(open) != 0 {
		t.Errorf("threads: %v %v", open, err)
	}
	if !strings.Contains(log.String(), "no open thread for the recipe") || !strings.Contains(log.String(), pic) {
		t.Errorf("log: %s", log.String())
	}
}

// theThread is the one thread in the store.
func (e *env) theThread(t *testing.T) store.Thread {
	t.Helper()
	open, err := e.st.OpenThreads(context.Background(), "")
	if err != nil || len(open) != 1 {
		t.Fatalf("open threads: %v %v", open, err)
	}
	return open[0]
}
