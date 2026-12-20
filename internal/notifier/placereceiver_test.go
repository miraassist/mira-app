package notifier

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
)

// placesEnv is the house of docs/spec/room-receiver.feature: the Küche and
// the Wohnzimmer on the Erdgeschoss, the Bad on the Obergeschoss with the
// label Wohnung oben (the Gästezimmer carries it too, without a satellite).
// Each room has a ring; every room announces on entering.
func placesEnv(t *testing.T) *env {
	e := newEnv(t, func(c *config.Config) {
		c.Satellites["wohnzimmer"] = config.Entities{"assist_satellite.wohnzimmer"}
		c.Notifier.MorningTrigger.Areas = []string{"bad", "kueche", "wohnzimmer"}
		c.Notifier.MorningTrigger.Presence["wohnzimmer"] = config.Entities{"binary_sensor.wohnzimmer_motion"}
		c.Notifier.Indicators = map[string]config.Entities{"bad": {"light.bad_ring"}, "kueche": {"light.kueche_ring"},
			"wohnzimmer": {"light.wohnzimmer_ring"}}
	})
	e.ha.set("assist_satellite.wohnzimmer", "idle", map[string]any{"supported_features": float64(1)})
	e.clk.Set(at("08:00"))
	e.withHouse()
	return e
}

// withHouse gives the notifier the registries of the house.
func (e *env) withHouse() {
	entities, _ := e.ha.Entities(context.Background())
	snap := structure.Build(structure.Registry{Entities: entities,
		Areas: []haws.Area{
			{AreaID: "kueche", Name: "Küche", FloorID: "erdgeschoss"},
			{AreaID: "wohnzimmer", Name: "Wohnzimmer", FloorID: "erdgeschoss"},
			{AreaID: "bad", Name: "Bad", FloorID: "obergeschoss", Labels: []string{"wohnung_oben"}},
			{AreaID: "gaestezimmer", Name: "Gästezimmer", FloorID: "obergeschoss", Labels: []string{"wohnung_oben"}},
		},
		Floors: []haws.Floor{{FloorID: "erdgeschoss", Name: "Erdgeschoss"}, {FloorID: "obergeschoss", Name: "Obergeschoss"}},
		Labels: []haws.Label{{LabelID: "wohnung_oben", Name: "Wohnung oben"}},
	})
	e.n.structure = func() structure.Snapshot { return snap }
}

func to(r store.Receiver) func(*store.Message) {
	return func(m *store.Message) { m.Receiver = r }
}

// ringsOn are the rings switched on in the last round, sorted.
func (e *env) ringsOn() []string {
	var on []string
	for _, c := range e.lightCalls() {
		if c.Service == "turn_on" && c.Target != nil {
			on = append(on, c.Target.EntityID...)
		}
	}
	slices.Sort(on)
	return slices.Compact(on)
}

func TestRE01_ARoomHearsItsMessageOnly(t *testing.T) {
	e := placesEnv(t)
	e.message("wm", 1, to(store.AreaReceiver("kueche")))
	if out := e.presence("bad"); len(out.Announced) != 0 {
		t.Fatalf("announced in the Bad: %+v", out)
	}
	if out := e.presence("kueche"); len(out.Announced) != 1 || out.Announced[0] != "wm" {
		t.Fatalf("not announced in the Küche: %+v", out)
	}
}

func TestRE02_AFloorMeansTheRoomsOnIt(t *testing.T) {
	e := placesEnv(t)
	e.message("og", 1, to(store.FloorReceiver("obergeschoss")))
	for _, room := range []string{"kueche", "wohnzimmer"} {
		if out := e.presence(room); len(out.Announced) != 0 {
			t.Fatalf("announced in %s: %+v", room, out)
		}
	}
	if out := e.presence("bad"); len(out.Announced) != 1 {
		t.Fatalf("not announced in the Bad: %+v", out)
	}
}

func TestRE03_ALabelMeansTheRoomsOfItsAreasOneMessage(t *testing.T) {
	e := placesEnv(t)
	e.message("oben", 1, to(store.LabelReceiver("wohnung_oben")))
	e.message("eg", 1, to(store.FloorReceiver("erdgeschoss")))
	e.n.SyncIndicators(context.Background())
	if got := e.ringsOn(); strings.Join(got, ",") != "light.bad_ring,light.kueche_ring,light.wohnzimmer_ring" {
		t.Fatalf("rings: %v", got)
	}
	// Heard in the Wohnzimmer, the floor's message is heard for the Küche too.
	if out := e.presence("wohnzimmer"); len(out.Announced) != 1 || out.Announced[0] != "eg" {
		t.Fatalf("Wohnzimmer: %+v", out)
	}
	e.ha.mu.Lock()
	e.ha.calls = nil
	e.ha.mu.Unlock()
	e.n.SyncIndicators(context.Background())
	for _, c := range e.lightCalls() {
		if c.Target != nil && slices.Contains(c.Target.EntityID, "light.kueche_ring") && c.Service != "turn_off" {
			t.Errorf("the Küche's ring still shows the heard message: %+v", c)
		}
	}
	if out := e.presence("kueche"); len(out.Announced) != 0 {
		t.Fatalf("announced again in the Küche: %+v", out)
	}
	if out := e.presence("bad"); len(out.Announced) != 1 || out.Announced[0] != "oben" {
		t.Fatalf("the label's message in the Bad: %+v", out)
	}
}

func TestRE05_OnlyInItsRooms(t *testing.T) {
	e := placesEnv(t)
	e.message("wm", 1, to(store.AreaReceiver("kueche")))
	ctx := context.Background()

	e.n.SyncIndicators(ctx)
	if got := e.ringsOn(); strings.Join(got, ",") != "light.kueche_ring" {
		t.Errorf("rings: %v", got)
	}
	if got := e.open("bad", ""); len(got) != 0 {
		t.Errorf("messages_list in the Bad: %v", got)
	}
	if got := e.open("kueche", ""); strings.Join(got, ",") != "wm" {
		t.Errorf("messages_list in the Küche: %v", got)
	}
	if got := e.open("", "ben"); len(got) != 0 {
		t.Errorf("listed in Ben's own chat: %v", got)
	}
	if got := e.open("", ""); len(got) != 0 {
		t.Errorf("listed without a room: %v", got)
	}
	if got, err := e.n.ReadOut(ctx, "", "", "ben"); err != nil || !got.Empty() {
		t.Errorf("read out in Ben's chat: %+v, %v", got, err)
	}
	if got, err := e.n.ReadOut(ctx, "bad", "", ""); err != nil || !got.Empty() {
		t.Errorf("read out in the Bad: %+v, %v", got, err)
	}
	if got := e.n.Afterword(ctx, "bad", "", ""); got != "" {
		t.Errorf("afterword in the Bad: %q", got)
	}
	if got := e.n.Afterword(ctx, "kueche", "", ""); !strings.Contains(got, "Hinweis wm") {
		t.Errorf("afterword in the Küche: %q", got)
	}
}

func TestRE06_NoPrivateRoute(t *testing.T) {
	e := placesEnv(t)
	e.message("wichtig", 2, to(store.AreaReceiver("kueche")))
	e.clk.Set(at("09:30")) // past notifier.escalate_to_telegram (09:00) and its grace
	if sent := e.tick(); len(sent) != 0 || len(e.tg.sent) != 0 {
		t.Fatalf("escalated: %v, private %v", sent, e.tg.sent)
	}
	if st := e.state("wichtig"); st != store.MessagePending {
		t.Fatalf("state %s, want it waiting", st)
	}

	// An urgent one: at once in its rooms, also in quiet hours; nothing
	// private, no call.
	u := placesEnv(t)
	var called []string
	u.n.urgent = func(m store.Message) { called = append(called, m.ID) }
	u.clk.Set(at("23:30")) // quiet hours
	u.message("leck", 3, to(store.AreaReceiver("kueche")))
	if sent := u.tick(); len(sent) != 1 || sent[0] != "leck" {
		t.Fatalf("urgent sent %v", sent)
	}
	if got := u.spokenAt(); strings.Join(got, ",") != "assist_satellite.kueche" {
		t.Errorf("spoken at %v, want only the Küche", got)
	}
	if len(u.tg.sent) != 0 || len(called) != 0 {
		t.Errorf("private %v, call %v", u.tg.sent, called)
	}
}

func TestRE09_FloorsAndLabelsFromTheRegistries(t *testing.T) {
	e := placesEnv(t)
	// The house structure could not be read.
	e.n.structure = func() structure.Snapshot { return structure.Snapshot{ReadFailed: true} }
	e.message("raum", 1, to(store.AreaReceiver("kueche")))
	e.message("og", 1, to(store.FloorReceiver("obergeschoss")))
	e.n.placesWithoutRoom(context.Background())
	if log := e.logged(); !strings.Contains(log, "could not read the floors and labels of the rooms; their messages wait") {
		t.Errorf("no warning:\n%s", log)
	}
	if out := e.presence("bad"); len(out.Announced) != 0 {
		t.Fatalf("the floor's message without the registries: %+v", out)
	}
	if out := e.presence("kueche"); len(out.Announced) != 1 || out.Announced[0] != "raum" {
		t.Fatalf("the room's message: %+v", out)
	}
	// Readable again: the floor's message is announced in the Bad.
	e.withHouse()
	if out := e.presence("bad"); len(out.Announced) != 1 || out.Announced[0] != "og" {
		t.Fatalf("the floor's message with the registries: %+v", out)
	}

	// A message whose place has no room any more is named at the start.
	e.message("weg", 1, to(store.LabelReceiver("abgerissen")))
	e.n.placesWithoutRoom(context.Background())
	if log := e.logged(); !strings.Contains(log, "a message waits for a part of the house that has no room") ||
		!strings.Contains(log, "receiver=label:abgerissen") {
		t.Errorf("no warning for the place without a room:\n%s", log)
	}

	// A receiver text the store does not know is left out, with a warning.
	e.message("fremd", 1, to("street:hauptstrasse"))
	if got := e.open("kueche", ""); slices.Contains(got, "fremd") {
		t.Errorf("listed: %v", got)
	}
	if log := e.logged(); !strings.Contains(log, "a message has a receiver Mira does not know; it is left out") ||
		!strings.Contains(log, "message=fremd") {
		t.Errorf("no warning for the unknown receiver:\n%s", log)
	}
}

// A message to a part of the house with a delivery time: spoken in its
// rooms when due, never privately.
func TestADueMessageToAPlaceIsSpokenInItsRooms(t *testing.T) {
	e := placesEnv(t)
	e.reminder("r", at("09:00"), "", store.FloorReceiver("erdgeschoss"))
	e.clk.Set(at("09:00"))
	e.n.DueMessages(context.Background())
	if got := e.spokenAt(); strings.Join(got, ",") != "assist_satellite.kueche,assist_satellite.wohnzimmer" {
		t.Errorf("spoken at %v", got)
	}
	if len(e.tg.sent) != 0 {
		t.Errorf("sent privately: %v", e.tg.sent)
	}
}

// docs/spec/room-quiet.md, step 4: a message to a room in quiet mode waits
// there until the quiet mode ends, also when it is due.
func TestRQ06_AMessageToTheQuietRoomWaits(t *testing.T) {
	e := placesEnv(t)
	e.roomQuiet("bad", true)
	e.message("og", 1, to(store.AreaReceiver("bad")))
	if out := e.presence("bad"); len(out.Announced) != 0 {
		t.Fatalf("announced in the quiet room: %+v", out)
	}
	e.reminder("r", at("09:00"), "", store.AreaReceiver("bad"))
	e.clk.Set(at("09:00"))
	e.n.DueMessages(context.Background())
	if got := e.spokenAt(); len(got) != 0 || len(e.tg.sent) != 0 {
		t.Fatalf("spoken at %v, private %v", got, e.tg.sent)
	}
	e.roomQuiet("bad", false)
	if out := e.presence("bad"); len(out.Announced) != 2 {
		t.Fatalf("after the quiet mode: %+v", out)
	}
}
