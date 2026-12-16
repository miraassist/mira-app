package cookpage

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

const plan = `# Der perfekte Pfannkuchen

Zutaten für 2 Portionen (Rezept für 4)
- 125 g Mehl
- 2 Eier
- 1 Prise Salz

- [x] Mehl und Milch glatt rühren → gut
- [x] Eier unterrühren
- [ ] Den Teig 10 Minuten quellen lassen → zu dick
- [ ] Butter erhitzen
- [ ] Teig in die Pfanne
- [ ] Wenden
- [ ] Fertig backen
- [ ] Servieren
`

// picture is the plan's picture as rezept keeps it (decision 14).
const picture = "https://img.chefkoch-cdn.de/rezepte/123/bilder/9/crop-960x540/x.jpg"

func TestTK01_ThePlanIsReadForThePage(t *testing.T) {
	v := Read(plan, "", picture)
	want := View{Title: "Der perfekte Pfannkuchen", Picture: "https://img.chefkoch-cdn.de/rezepte/123/bilder/9/crop-960x540/x.jpg",
		Servings: 2, Base: 4, Step: 3, Steps: 8, Text: "Den Teig 10 Minuten quellen lassen",
		Ingredients: []string{"125 g Mehl", "2 Eier", "1 Prise Salz"}}
	if !reflect.DeepEqual(v, want) {
		t.Errorf("Read =\n%+v\nwant\n%+v", v, want)
	}
	a := v.Args()
	if a["ingredients"] != "125 g Mehl\n2 Eier\n1 Prise Salz" || a["step"] != 3 || a["servings"] != 2 || a["picture"] != want.Picture {
		t.Errorf("Args = %v", a)
	}
	// A plan without the servings line or a picture shows what it has.
	bare := Read("# Kakao\n\n- [ ] Milch erhitzen\n- [ ] Kakao einrühren\n", "", "")
	if bare.Servings != 0 || bare.Picture != "" || bare.Step != 1 || bare.Steps != 2 {
		t.Errorf("bare = %+v", bare)
	}
	if _, ok := bare.Args()["servings"]; ok {
		t.Errorf("servings sent without a line: %v", bare.Args())
	}
}

// TK-14: a title kept on the plan is the page's title, before the plan's
// heading; a plan without a heading still has one.
func TestTK14_ThePageGetsTheKeptTitle(t *testing.T) {
	if v := Read(plan, "Pfannkuchen vom Rezept", ""); v.Title != "Pfannkuchen vom Rezept" {
		t.Errorf("title = %q", v.Title)
	}
	headless := "Zutaten für 2 Portionen (Rezept für 4)\n- 200 g Mehl\n\n- [ ] Rühren\n"
	if v := Read(headless, "Der perfekte Pfannkuchen", ""); v.Title != "Der perfekte Pfannkuchen" || v.Steps != 1 || v.Servings != 2 {
		t.Errorf("headless = %+v", v)
	}
	if v := Read(plan, "", ""); v.Title != "Der perfekte Pfannkuchen" {
		t.Errorf("without a kept title = %q", v.Title)
	}
}

// TK-12: the page gets the picture the plan keeps, not one of the request.
func TestTK12_ThePageGetsThePlansPicture(t *testing.T) {
	th := thread(store.ThreadCollecting, plan)
	th.Request = "Pfannkuchen, Bild: https://img.example/other.jpg"
	p, title, pic := planText(th)
	if v := Read(p, title, pic); v.Picture != picture || v.Args()["picture"] != picture {
		t.Errorf("picture = %q", v.Picture)
	}
	// http too, for a Mealie in the LAN (docs/spec/mealie-cooking.md,
	// decision 4); no other scheme.
	if v := Read(plan, "", "http://mealie.lan/x.webp"); v.Picture != "http://mealie.lan/x.webp" {
		t.Errorf("a picture over http: %q", v.Picture)
	}
	if v := Read(plan, "", "file:///etc/passwd"); v.Picture != "" {
		t.Errorf("a picture not over http or https: %q", v.Picture)
	}
}

type call struct {
	device, command string
	args            map[string]any
}

type env struct {
	open    []store.Thread // what the store has open
	openErr error          // what reading it fails with
	mu      sync.Mutex
	calls   []call
	called  chan call
	fail    map[string]error
	block   chan struct{} // when set, the first call waits for it
	devices map[string][]string
}

func newEnv() *env {
	return &env{called: make(chan call, 16), fail: map[string]error{},
		devices: map[string][]string{"kitchen": {"show1", "show2"}, "bedroom": {"show3"}}}
}

func (e *env) pages() *Pages {
	return NewPages(PagesOptions{Lang: i18n.DE, Targets: []string{"kochen", "kochen-mealie"},
		Devices: func(_ context.Context, area string) []string { return e.devices[area] },
		Open: func(context.Context) ([]store.Thread, error) {
			e.mu.Lock()
			defer e.mu.Unlock()
			return e.open, e.openErr
		},
		Command: func(_ context.Context, device, command string, args map[string]any) error {
			e.mu.Lock()
			block := e.block
			e.block = nil
			e.calls = append(e.calls, call{device, command, args})
			err := e.fail[device]
			e.mu.Unlock()
			e.called <- call{device, command, args}
			if block != nil {
				<-block
			}
			return err
		}})
}

func thread(state, p string) store.Thread {
	c, _ := json.Marshal(map[string]string{"plan": p, "picture": picture})
	return store.Thread{ID: "t1", Target: "kochen", Place: "area:kitchen", State: state, Request: "Pfannkuchen kochen", Content: c}
}

func run(t *testing.T, p *Pages) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	return func() { cancel(); <-done }
}

func TestTK02_AChangeIsShownOnTheAreasDevices(t *testing.T) {
	e := newEnv()
	p := e.pages()
	stop := run(t, p)
	p.Changed(thread(store.ThreadCollecting, plan))
	got := []string{(<-e.called).device, (<-e.called).device}
	stop()
	if !reflect.DeepEqual(got, []string{"show1", "show2"}) || len(e.calls) != 2 || e.calls[0].command != CmdCook {
		t.Errorf("calls %v", e.calls)
	}
	ctx := context.Background()
	e.open = []store.Thread{thread(store.ThreadCollecting, plan)}
	if !p.Shows(ctx, "show1") || p.Shows(ctx, "show3") {
		t.Errorf("shows show1 %v, show3 %v", p.Shows(ctx, "show1"), p.Shows(ctx, "show3"))
	}
	// Another skill's plan is not shown.
	other := thread(store.ThreadCollecting, plan)
	other.Target = "vokabeln"
	p.Changed(other)
	if len(p.order) != 0 {
		t.Errorf("another skill's plan waits: %v", p.order)
	}
}

// ML-06 The cooking page shows a thread of kochen-mealie
func TestML06_TheCookingPageShowsAThreadOfKochenMealie(t *testing.T) {
	e := newEnv()
	p := e.pages()
	stop := run(t, p)
	// Given a running thread of kochen-mealie in an area with a device that has Mira's add-on
	th := thread(store.ThreadCollecting, plan)
	th.Target = "kochen-mealie"
	c, _ := json.Marshal(map[string]string{"plan": plan, "picture": "http://mealie.lan/api/media/recipes/1/images/min-original.webp", "title": "Omas Pfannkuchen"})
	th.Content = c
	// When its plan changes
	p.Changed(th)
	got := <-e.called
	<-e.called
	stop()
	// Then the device gets the cooking page with the title and the picture kept on the plan
	if got.command != CmdCook || got.args["title"] != "Omas Pfannkuchen" ||
		got.args["picture"] != "http://mealie.lan/api/media/recipes/1/images/min-original.webp" {
		t.Errorf("call %+v", got)
	}
}

func TestTK03_ADeviceWithoutTheAddonIsLeftOut(t *testing.T) {
	e := newEnv()
	e.fail["show2"] = errors.New("esphome.show2_addon_command cook: addon_command: unavailable: the add-on mira is not running, or not connected to the device")
	p := e.pages()
	stop := run(t, p)
	p.Changed(thread(store.ThreadCollecting, plan))
	<-e.called
	<-e.called
	p.Changed(thread(store.ThreadCollecting, plan))
	if c := <-e.called; c.device != "show1" {
		t.Errorf("called %s again", c.device)
	}
	stop()
	ctx := context.Background()
	e.open = []store.Thread{thread(store.ThreadCollecting, plan)}
	if len(e.calls) != 3 || p.Shows(ctx, "show2") || !p.Shows(ctx, "show1") {
		t.Errorf("calls %v, shows show2 %v", e.calls, p.Shows(ctx, "show2"))
	}
}

func TestTK04_TheEndIsShown(t *testing.T) {
	done := "# Kakao\n\n- [x] Milch erhitzen\n- [x] Kakao einrühren\n"
	for state, want := range map[string]string{store.ThreadDone: "Guten Appetit!", store.ThreadCancelled: "Kochen beendet"} {
		e := newEnv()
		e.devices["kitchen"] = []string{"show1"}
		p := e.pages()
		stop := run(t, p)
		p.Changed(thread(store.ThreadCollecting, done))
		<-e.called
		p.Ended(thread(state, done))
		c := <-e.called
		stop()
		// The ended thread is no longer open.
		if c.command != CmdCookEnd || c.args["text"] != want || p.Shows(context.Background(), "show1") {
			t.Errorf("%s: %v, shows %v", state, c, p.Shows(context.Background(), "show1"))
		}
	}
}

func TestTK06_ChangesWaitingAreMerged(t *testing.T) {
	e := newEnv()
	e.devices["kitchen"] = []string{"show1"}
	release := make(chan struct{})
	e.block = release
	p := e.pages()
	stop := run(t, p)
	p.Changed(thread(store.ThreadCollecting, "# A\n- [ ] eins\n"))
	<-e.called // the first call waits
	p.Changed(thread(store.ThreadCollecting, "# B\n- [ ] zwei\n"))
	p.Changed(thread(store.ThreadCollecting, "# C\n- [ ] drei\n"))
	close(release)
	c := <-e.called
	stop()
	if len(e.calls) != 2 || c.args["title"] != "C" {
		t.Errorf("calls %v", e.calls)
	}
}

type tapEnv struct {
	turns  chan string
	said   chan string
	listen bool
}

func (te *tapEnv) taps() *Taps {
	return NewTaps(TapsOptions{Lang: i18n.DE,
		Turn: func(_ context.Context, device, text string) (string, bool, error) {
			te.turns <- device + " " + text
			return "Jetzt die Eier unterrühren.", te.listen, nil
		},
		Say: func(_ context.Context, device, text string, listen bool) error {
			if listen {
				text += " (listens)"
			}
			te.said <- device + " " + text
			return nil
		}})
}

func runTaps(tp *Taps) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { tp.Run(ctx); close(done) }()
	return func() { cancel(); <-done }
}

func TestTK07_ATapIsATurnWhoseAnswerIsSpoken(t *testing.T) {
	for _, listen := range []bool{false, true} {
		te := &tapEnv{turns: make(chan string, 4), said: make(chan string, 4), listen: listen}
		tp := te.taps()
		stop := runTaps(tp)
		tp.Event(map[string]any{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "next"})
		turn, said := <-te.turns, <-te.said
		stop()
		want := "show1 Jetzt die Eier unterrühren."
		if listen {
			want += " (listens)"
		}
		if turn != "show1 weiter" || said != want {
			t.Errorf("listen %v: turn %q, said %q", listen, turn, said)
		}
	}
}

func TestTK08_TapsThatAreNotMiraOrUnreadableAreDropped(t *testing.T) {
	te := &tapEnv{turns: make(chan string, 4), said: make(chan string, 4)}
	tp := te.taps()
	for _, ev := range []map[string]any{
		{"device_id": "show1", "addon": "plex", "name": "tap", "action": "next"},
		{"addon": "techo5-mira", "name": "tap", "action": "next"},
		{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "jump"},
		{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "servings", "value": "viele"},
	} {
		tp.Event(ev)
	}
	if n := len(tp.queue); n != 0 {
		t.Errorf("%d taps queued", n)
	}
}

func TestTK09_TheStepperIsTheServingsSaid(t *testing.T) {
	te := &tapEnv{turns: make(chan string, 4), said: make(chan string, 4)}
	tp := te.taps()
	stop := runTaps(tp)
	tp.Event(map[string]any{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "servings", "value": "3"})
	turn := <-te.turns
	<-te.said
	stop()
	if turn != "show1 für 3 Portionen" {
		t.Errorf("turn %q", turn)
	}
}

func TestTK10_ATapOnEndIsTheWordsToStop(t *testing.T) {
	te := &tapEnv{turns: make(chan string, 4), said: make(chan string, 4)}
	tp := te.taps()
	stop := runTaps(tp)
	tp.Event(map[string]any{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "end"})
	turn := <-te.turns
	<-te.said
	stop()
	if turn != "show1 wir hören auf" {
		t.Errorf("turn %q", turn)
	}
	if got, ok := Text(i18n.EN, "end", ""); !ok || got != "stop cooking" {
		t.Errorf("English %q %v", got, ok)
	}
}

func TestTK11_AReadyAddonGetsTheRunningCookingAgain(t *testing.T) {
	e := newEnv()
	e.fail["show2"] = errors.New("esphome.show2_addon_command cook: addon_command: unavailable: the add-on is not running")
	p := e.pages()
	stop := run(t, p)
	p.Changed(thread(store.ThreadCollecting, plan))
	<-e.called
	<-e.called // show2 refused: left out
	e.mu.Lock()
	delete(e.fail, "show2")
	// The store has the thread and another skill's open: only kochen is sent.
	other := thread(store.ThreadCollecting, plan)
	other.ID, other.Target = "t2", "vokabeln"
	e.open = []store.Thread{thread(store.ThreadCollecting, plan), other}
	e.mu.Unlock()

	// The ready comes as an event of the add-on; no turn runs for it.
	te := &tapEnv{turns: make(chan string, 4), said: make(chan string, 4)}
	tp := NewTaps(TapsOptions{Lang: i18n.DE, Ready: p.Ready,
		Turn: func(_ context.Context, device, text string) (string, bool, error) {
			te.turns <- device + " " + text
			return "", false, nil
		}})
	tp.Event(map[string]any{"device_id": "show1", "addon": "techo5-mira", "name": "ready"})
	if c := <-e.called; c.device != "show1" || c.command != CmdCook || c.args["step"] != 3 {
		t.Errorf("after show1's ready: %+v", c)
	}
	tp.Event(map[string]any{"device_id": "show2", "addon": "techo5-mira", "name": "ready"})
	if c := <-e.called; c.device != "show2" || c.command != CmdCook {
		t.Errorf("after show2's ready: %+v", c)
	}
	// A ready from a device of another area sends nothing; the plan's next
	// change reaches show2 again.
	p.Ready("show3")
	p.Changed(thread(store.ThreadCollecting, plan))
	got := []string{(<-e.called).device, (<-e.called).device}
	stop()
	if !reflect.DeepEqual(got, []string{"show1", "show2"}) {
		t.Errorf("after the next change: %v", got)
	}
	if len(e.calls) != 6 || len(te.turns) != 0 {
		t.Errorf("calls %d, turns %d", len(e.calls), len(te.turns))
	}
}

// TK-15: once a tap's turn returns, with an answer, with nothing or with an
// error, and the plan did not change, the tapped device gets the running
// cooking again; with an answer, before it is said.
func TestTK15_AfterATapsTurnTheDeviceGetsTheRunningCookingAgain(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer string
		err    error
	}{{"answer", "Jetzt die Eier unterrühren.", nil}, {"nothing", "", nil}, {"error", "", errors.New("model: 503")}} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv()
			e.open = []store.Thread{thread(store.ThreadCollecting, plan)}
			p := e.pages()
			stop := run(t, p)
			defer stop()
			saying := make(chan string, 1)
			release := make(chan struct{})
			tp := NewTaps(TapsOptions{Lang: i18n.DE, Answered: p.Answered,
				Turn: func(context.Context, string, string) (string, bool, error) { return tc.answer, false, tc.err },
				Say: func(_ context.Context, device, text string, _ bool) error {
					saying <- text
					<-release // the answer is not said until the cook came
					return nil
				}})
			stopTaps := runTaps(tp)
			defer stopTaps()
			tp.Event(map[string]any{"device_id": "show1", "addon": "techo5-mira", "name": "tap", "action": "next"})
			if c := <-e.called; c.device != "show1" || c.command != CmdCook || c.args["step"] != 3 {
				t.Errorf("after the tap's turn: %+v", c)
			}
			close(release)
			if tc.answer != "" {
				if said := <-saying; said != tc.answer {
					t.Errorf("said %q", said)
				}
			}
		})
	}
}

// TK-16: whether a device shows the page comes from what Mira keeps: right
// after a restart and before any cook was sent, a device with the add-on
// action in the area of a running cooking shows it; one in another area,
// one left out for the cooking, and any after the cooking ended do not; a
// read that fails says no, with a line.
func TestTK16_ThePageIsKnownWithoutACookSent(t *testing.T) {
	e := newEnv()
	e.open = []store.Thread{thread(store.ThreadCollecting, plan)}
	p := e.pages() // a fresh service: nothing sent yet
	ctx := context.Background()
	if !p.Shows(ctx, "show1") || !p.Shows(ctx, "show2") || p.Shows(ctx, "show3") {
		t.Errorf("before a cook: show1 %v, show2 %v, show3 %v", p.Shows(ctx, "show1"), p.Shows(ctx, "show2"), p.Shows(ctx, "show3"))
	}
	e.fail["show2"] = errors.New("esphome.show2_addon_command cook: addon_command: unavailable: the add-on is not running")
	stop := run(t, p)
	p.Changed(thread(store.ThreadCollecting, plan))
	<-e.called
	<-e.called
	stop()
	if p.Shows(ctx, "show2") || !p.Shows(ctx, "show1") {
		t.Errorf("after show2 was left out: show2 %v, show1 %v", p.Shows(ctx, "show2"), p.Shows(ctx, "show1"))
	}
	other := thread(store.ThreadCollecting, plan)
	other.Target = "vokabeln"
	e.open = []store.Thread{other}
	if p.Shows(ctx, "show1") {
		t.Error("shows without a running cooking")
	}
	e.open, e.openErr = []store.Thread{thread(store.ThreadCollecting, plan)}, errors.New("database is locked")
	var log strings.Builder
	p.o.Log = slog.New(slog.NewTextHandler(&log, nil))
	if p.Shows(ctx, "show1") || !strings.Contains(log.String(), "database is locked") {
		t.Errorf("a failed read: log %s", log.String())
	}
}
