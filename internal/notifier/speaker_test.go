package notifier

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/store"
)

// speakerEnv is docs/spec/whats-new-speaker.feature's Background: Anna and
// Ben at home; in the Küche a message for Ben, one for Anna and one for the
// house wait. The composer records its instruction.
func speakerEnv(t *testing.T) (*env, *[]string) {
	e := newEnv(t, func(c *config.Config) {
		c.Persons = map[string]config.Person{
			"ben":  {Name: "Ben", Entity: "person.ben", Channels: []string{"notify.ben"}},
			"anna": {Name: "Anna", Entity: "person.anna", Channels: []string{"notify.anna"}},
		}
		c.Notifier.Indicators = map[string]config.Entities{"kueche": {"light.ring"}}
	})
	e.ha.set("person.anna", "home", nil)
	e.clk.Set(at("08:00"))
	var asked []string
	e.n.composer = func(ctx context.Context, instruction string, schema json.RawMessage) (string, error) {
		asked = append(asked, instruction)
		return echoComposer(ctx, instruction, schema)
	}
	e.message("fuer-ben", 1, func(m *store.Message) { m.Receiver, m.Spoken = "ben", "Ben, dein Paket ist da" })
	e.message("fuer-anna", 1, func(m *store.Message) { m.Receiver, m.Spoken = "anna", "Anna, die Praxis hat angerufen" })
	e.message("fuers-haus", 1, func(m *store.Message) { m.Spoken = "Der Schornsteinfeger kommt um 10" })
	return e, &asked
}

func TestWN01_TheSpeakersOwnFirstThenTheHouses(t *testing.T) {
	e, _ := speakerEnv(t)
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben")
	if err != nil {
		t.Fatal(err)
	}
	ben, house := strings.Index(r.Text, "Paket"), strings.Index(r.Text, "Schornsteinfeger")
	if ben < 0 || house < 0 || ben > house || strings.Contains(r.Text, "Praxis") {
		t.Fatalf("reading %q", r.Text)
	}
}

func TestWN02_TheOthersAreOnlyNamed(t *testing.T) {
	e, asked := speakerEnv(t)
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben")
	if err != nil || !slices.Equal(r.Others, []string{"Anna"}) {
		t.Fatalf("others %v, %v", r.Others, err)
	}
	last := (*asked)[len(*asked)-1]
	if !strings.Contains(last, "Schließ mit einem Satz, dass für Anna auch noch etwas liegt") ||
		!strings.Contains(last, "erst die für die Person, die fragt, dann die des Hauses") || strings.Contains(last, "Praxis") {
		t.Errorf("instruction:\n%s", last)
	}
}

func TestWN03_OnlyWhatWasReadOutIsHeard(t *testing.T) {
	e, _ := speakerEnv(t)
	if _, err := e.n.ReadOut(context.Background(), "kueche", "", "ben"); err != nil {
		t.Fatal(err)
	}
	if e.state("fuer-ben") != store.MessageDelivered || e.state("fuers-haus") != store.MessageDelivered ||
		e.state("fuer-anna") != store.MessagePending {
		t.Fatalf("states %s %s %s", e.state("fuer-ben"), e.state("fuers-haus"), e.state("fuer-anna"))
	}
	if c := lastLight(t, e); c.Service != "turn_on" {
		t.Errorf("the ring is off while Anna's message waits: %+v", c)
	}
}

func TestWN04_NothingForTheSpeakerOnlyTheHint(t *testing.T) {
	e, asked := speakerEnv(t)
	for _, id := range []string{"fuer-ben", "fuers-haus"} {
		if err := e.st.SetMessageState(context.Background(), id, store.MessageAcked); err != nil {
			t.Fatal(err)
		}
	}
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben")
	if err != nil || r.Text != "" || len(r.Leads) != 0 || !slices.Equal(r.Others, []string{"Anna"}) || len(*asked) != 0 {
		t.Fatalf("reading %+v, %v, asked %d", r, err, len(*asked))
	}
	if e.state("fuer-anna") != store.MessagePending {
		t.Error("Anna's message counts as heard")
	}
}

func TestWN05_WithoutARecognisedSpeakerItStaysAsToday(t *testing.T) {
	e, _ := speakerEnv(t)
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "")
	if err != nil || len(r.Others) != 0 {
		t.Fatalf("%+v, %v", r, err)
	}
	for _, want := range []string{"Paket", "Praxis", "Schornsteinfeger"} {
		if !strings.Contains(r.Text, want) {
			t.Errorf("reading lacks %q: %q", want, r.Text)
		}
	}
}

// "Alone at home" makes the turn's person as the voice does
// (docs/spec/speaker-id.md); the notifier gets the same person either way.
func TestWN06_AloneAtHomeCountsAsRecognised(t *testing.T) {
	e, _ := speakerEnv(t)
	e.ha.set("person.anna", "not_home", nil)
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben")
	if err != nil || len(r.Others) != 0 {
		t.Fatalf("%+v, %v", r, err)
	}
	if strings.Index(r.Text, "Paket") > strings.Index(r.Text, "Schornsteinfeger") {
		t.Errorf("order: %q", r.Text)
	}
}

func TestWN07_MessagesListShowsTheSameChoice(t *testing.T) {
	e, _ := speakerEnv(t)
	list, others, err := e.n.Open(context.Background(), "kueche", "ben")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range list {
		ids = append(ids, m.ID)
	}
	if strings.Join(ids, ",") != "fuer-ben,fuers-haus" || !slices.Equal(others, []string{"Anna"}) {
		t.Fatalf("list %v, others %v", ids, others)
	}
}

// A person whose state cannot be read might be there: their message waits
// in the room as today (the ring shows it), so it is named, not read out
// (corrected while building: the spec had it neither named nor read).
func TestWN08_APersonWhoseStateCannotBeReadIsNamedNotReadOut(t *testing.T) {
	e, _ := speakerEnv(t)
	e.ha.mu.Lock()
	delete(e.ha.states, "person.anna")
	e.ha.mu.Unlock()
	r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben")
	if err != nil || !slices.Equal(r.Others, []string{"Anna"}) || strings.Contains(r.Text, "Praxis") {
		t.Fatalf("%+v, %v", r, err)
	}
	// Away (a known state), her message waits elsewhere and is not named.
	e.ha.set("person.anna", "not_home", nil)
	if err := e.st.SetMessageState(context.Background(), "fuer-ben", store.MessagePending); err != nil {
		t.Fatal(err)
	}
	if r, err := e.n.ReadOut(context.Background(), "kueche", "", "ben"); err != nil || len(r.Others) != 0 {
		t.Fatalf("away: %+v, %v", r, err)
	}
}

func TestWN09_TheAfterwordSplitsTheSameWay(t *testing.T) {
	e, asked := speakerEnv(t)
	got := e.n.Afterword(context.Background(), "kueche", "", "ben")
	if !strings.Contains(got, "Paket") || !strings.Contains(got, "Schornsteinfeger") || strings.Contains(got, "Praxis") {
		t.Fatalf("afterword %q", got)
	}
	if last := (*asked)[len(*asked)-1]; !strings.Contains(last, "für Anna auch noch etwas liegt") {
		t.Errorf("instruction:\n%s", last)
	}
	if e.state("fuer-anna") != store.MessagePending {
		t.Error("Anna's message counts as heard")
	}
	// Nothing for Ben or the house: no afterword only to name Anna.
	if got := e.n.Afterword(context.Background(), "kueche", "", "ben"); got != "" {
		t.Errorf("afterword %q", got)
	}
}
