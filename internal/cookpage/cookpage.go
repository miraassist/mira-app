// Package cookpage shows a running cooking plan on TECHO5 devices through
// Mira's add-on, and runs a turn for each tap on it
// (docs/spec/techo5-cooking.md). The plan stays the one truth: the page is
// drawn from it after every change, and a tap is the words it stands for,
// said at that device.
package cookpage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// Addon is Mira's add-on's id on a TECHO5 device.
const Addon = "techo5-mira"

// Commands of the add-on.
const (
	CmdCook    = "cook"
	CmdCookEnd = "cook_end"
)

// View is the cooking page's data, read from the plan.
type View struct {
	Title       string
	Picture     string
	Servings    int // 0 when the plan names none
	Base        int // the recipe's own servings; 0 when the plan names none
	Step        int // the current step, from 1; 0 when every step is ticked
	Steps       int
	Text        string
	Ingredients []string
}

var (
	box    = regexp.MustCompile(`^\s*[-*] \[([ xX])\]\s*(.*)$`)
	bullet = regexp.MustCompile(`^\s*[-*] (.*)$`)
	number = regexp.MustCompile(`\d+`)
)

// Read reads a plan of kochen as the skill writes it, with the title and
// the picture that rezept keeps on it (docs/spec/techo5-cooking.md, What
// the page shows, decisions 14 and 15): a title kept comes before the plan's
// heading.
func Read(plan, title, picture string) View {
	var v View
	// http too: a household's Mealie mostly runs at an http address in
	// the LAN (docs/spec/mealie-cooking.md, decision 4).
	if strings.HasPrefix(picture, "https://") || strings.HasPrefix(picture, "http://") {
		v.Picture = picture
	}
	lines := strings.Split(plan, "\n")
	before := "" // the last line with words before the first ingredient
	for _, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case t == "":
			continue
		case strings.HasPrefix(t, "# ") && v.Title == "":
			v.Title = strings.TrimSpace(t[2:])
		case box.MatchString(line):
			m := box.FindStringSubmatch(line)
			v.Steps++
			if m[1] == " " && v.Step == 0 {
				v.Step = v.Steps
				v.Text = strings.TrimSpace(strings.SplitN(m[2], " → ", 2)[0])
			}
		case bullet.MatchString(line):
			if len(v.Ingredients) == 0 && v.Steps == 0 {
				nums := number.FindAllString(before, 2)
				if len(nums) > 0 {
					v.Servings, _ = strconv.Atoi(nums[0])
				}
				if len(nums) > 1 {
					v.Base, _ = strconv.Atoi(nums[1])
				}
			}
			v.Ingredients = append(v.Ingredients, strings.TrimSpace(bullet.FindStringSubmatch(line)[1]))
		default:
			if len(v.Ingredients) == 0 {
				before = t
			}
		}
	}
	if t := strings.TrimSpace(title); t != "" {
		v.Title = t
	}
	return v
}

// cut keeps s within n characters (the add-on's arguments hold at most
// 1024).
func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Args are the cook command's arguments.
func (v View) Args() map[string]any {
	a := map[string]any{"title": cut(v.Title, 120), "step": v.Step, "steps": v.Steps, "text": cut(v.Text, 1024)}
	if v.Picture != "" && len([]rune(v.Picture)) <= 1024 {
		a["picture"] = v.Picture
	}
	if v.Servings > 0 {
		a["servings"] = v.Servings
		a["base"] = v.Base
	}
	if len(v.Ingredients) > 0 {
		a["ingredients"] = cut(strings.Join(v.Ingredients, "\n"), 1024)
	}
	return a
}

// ErrNoAddon is a device whose add-on call answered that Mira's add-on is
// not running there (decision 6).
var ErrNoAddon = errors.New("Mira's add-on is not running on the device")

// IsNoAddon says whether an error of the add-on action is TECHO5's
// "unavailable": the add-on is not running or not connected (state table,
// row 4).
func IsNoAddon(err error) bool {
	return err != nil && (errors.Is(err, ErrNoAddon) || strings.Contains(err.Error(), "addon_command: unavailable"))
}

type PagesOptions struct {
	Lang i18n.Lang
	// Targets are the skills whose plans the page shows (decision 8,
	// widened by docs/spec/mealie-cooking.md, decision 14): kochen and
	// kochen-mealie, of which only one is on.
	Targets []string
	// Devices are the devices of an area that have the add-on action.
	Devices func(ctx context.Context, area string) []string
	// Command calls the add-on's command at a device.
	Command func(ctx context.Context, device, command string, args map[string]any) error
	// Open are the open threads at every place, from the store: a ready add-on
	// gets the running cooking even after Mira restarted (decision 12).
	Open func(ctx context.Context) ([]store.Thread, error)
	Log  *slog.Logger
}

// change is a thread waiting to be shown: its latest state.
type change struct {
	th    store.Thread
	ended bool
}

// Pages keeps the cooking page of every running thread of the target on
// the devices of its area (step 2).
type Pages struct {
	o PagesOptions

	mu      sync.Mutex
	waiting map[string]change // by thread, the latest state
	order   []string          // threads in the order they came
	wake    chan struct{}
	// shown are the devices that show a thread's page; skipped the devices
	// without the add-on, for the rest of the thread.
	skipped map[string]map[string]bool
	// ready are the devices whose add-on said it is ready (decision 12),
	// for the loop.
	ready []resend
}

func NewPages(o PagesOptions) *Pages {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	return &Pages{o: o, waiting: map[string]change{}, wake: make(chan struct{}, 1),
		skipped: map[string]map[string]bool{}}
}

// Changed is the threads' PlanChanged: it only passes the thread on.
func (p *Pages) Changed(th store.Thread) {
	if !slices.Contains(p.o.Targets, th.Target) || !store.ThreadOpen(th.State) {
		return
	}
	p.put(change{th: th})
}

// Ended is told when a thread ended.
func (p *Pages) Ended(th store.Thread) {
	if !slices.Contains(p.o.Targets, th.Target) {
		return
	}
	p.put(change{th: th, ended: true})
}

func (p *Pages) put(c change) {
	p.mu.Lock()
	if prev, ok := p.waiting[c.th.ID]; !ok {
		p.order = append(p.order, c.th.ID)
	} else if prev.ended {
		c.ended = true // an end is never undone by an older change coming after it
		c.th = prev.th
	}
	p.waiting[c.th.ID] = c
	p.mu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Ready is told when Mira's add-on on a device is connected and shows
// nothing (decision 12): it only passes the device on to the loop.
func (p *Pages) Ready(device string) { p.resend(device, "the add-on is ready") }

// Answered sends the running cooking of the device's area to it again: a
// tap's turn returned, and the page is drawn anew without the hourglass
// (decision 16). It does not block.
func (p *Pages) Answered(device string) { p.resend(device, "a tap's turn returned") }

// resend is a device to send the running cooking to again, and why.
type resend struct{ device, why string }

func (p *Pages) resend(device, why string) {
	p.mu.Lock()
	p.ready = append(p.ready, resend{device, why})
	p.mu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// readyNow sends every running thread whose area has a device to send to
// again (ready, a tap's turn returned) to it, unless a change of the thread
// waits (it is sent next anyway).
func (p *Pages) readyNow(ctx context.Context) {
	p.mu.Lock()
	devices := p.ready
	p.ready = nil
	p.mu.Unlock()
	if len(devices) == 0 {
		return
	}
	open, err := p.o.Open(ctx)
	if err != nil {
		p.o.Log.Warn("the running cookings cannot be read to send them again; the page comes with the next step",
			"devices", devices, "error", err)
		return
	}
	var threads []store.Thread
	p.mu.Lock()
	for _, th := range open {
		if _, waits := p.waiting[th.ID]; slices.Contains(p.o.Targets, th.Target) && !waits {
			threads = append(threads, th)
		}
	}
	p.mu.Unlock()
	for _, r := range devices {
		dev := r.device
		sent := 0
		for _, th := range threads {
			area := areaOf(th.Place)
			if area == "" || !slices.Contains(p.o.Devices(ctx, area), dev) {
				continue
			}
			p.mu.Lock()
			delete(p.skipped[th.ID], dev)
			p.mu.Unlock()
			p.showAt(ctx, change{th: th}, []string{dev})
			sent++
		}
		p.o.Log.Info("the running cooking sent again", "device", dev, "why", r.why, "cookings_sent", sent)
	}
}

func (p *Pages) next() (change, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.order) == 0 {
		return change{}, false
	}
	id := p.order[0]
	p.order = p.order[1:]
	c := p.waiting[id]
	delete(p.waiting, id)
	return c, true
}

// Run works through the changes until ctx ends: the one loop that calls
// the devices.
func (p *Pages) Run(ctx context.Context) {
	for {
		p.readyNow(ctx)
		for {
			c, ok := p.next()
			if !ok {
				break
			}
			p.show(ctx, c)
		}
		select {
		case <-ctx.Done():
			return
		case <-p.wake:
		}
	}
}

// Shows says whether a device shows the cooking page, from what Mira keeps
// (decision 17): a running cooking in the device's area, the device among
// the area's devices with the add-on action, and not left out for that
// cooking because its add-on did not run. It holds after a restart of Mira
// and before the first cook is sent. A read of the running cookings that
// fails writes a line and says no: the picture card shows.
func (p *Pages) Shows(ctx context.Context, device string) bool {
	open, err := p.o.Open(ctx)
	if err != nil {
		p.o.Log.Warn("the running cookings cannot be read for the picture card; it shows", "device", device, "error", err)
		return false
	}
	for _, th := range open {
		area := areaOf(th.Place)
		if !slices.Contains(p.o.Targets, th.Target) || area == "" || !slices.Contains(p.o.Devices(ctx, area), device) {
			continue
		}
		p.mu.Lock()
		skipped := p.skipped[th.ID][device]
		p.mu.Unlock()
		if !skipped {
			return true
		}
	}
	return false
}

func areaOf(place string) string {
	if a, ok := strings.CutPrefix(place, "area:"); ok {
		return a
	}
	return ""
}

func (p *Pages) show(ctx context.Context, c change) {
	area := areaOf(c.th.Place)
	if area == "" {
		return // not in a room: no kitchen to show it in
	}
	p.showAt(ctx, c, p.o.Devices(ctx, area))
}

// showAt sends a thread's state to the devices given.
func (p *Pages) showAt(ctx context.Context, c change, devices []string) {
	plan, title, picture := planText(c.th)
	view := Read(plan, title, picture)
	cmd, args := CmdCook, view.Args()
	if c.ended {
		cmd, args = CmdCookEnd, map[string]any{"text": p.endText(c.th, view)}
	}
	p.mu.Lock()
	skipped := maps.Clone(p.skipped[c.th.ID])
	p.mu.Unlock()
	for _, dev := range devices {
		if skipped[dev] {
			continue
		}
		err := p.o.Command(ctx, dev, cmd, args)
		p.mu.Lock()
		switch {
		case err == nil:
		case IsNoAddon(err):
			if p.skipped[c.th.ID] == nil {
				p.skipped[c.th.ID] = map[string]bool{}
			}
			p.skipped[c.th.ID][dev] = true
		}
		p.mu.Unlock()
		switch {
		case err == nil:
		case IsNoAddon(err):
			p.o.Log.Info("no Mira add-on on the device; it keeps the picture card for this thread",
				"device", dev, "thread", c.th.ID, "error", err)
		default:
			p.o.Log.Warn("the cooking page could not be shown; the next change of the plan tries again",
				"device", dev, "thread", c.th.ID, "command", cmd, "error", err)
		}
	}
	if c.ended {
		p.mu.Lock()
		delete(p.skipped, c.th.ID)
		p.mu.Unlock()
	}
}

// planText is the thread's plan, and the recipe's title and picture kept on
// it; its content is {"plan": …, "title": …, "picture": …}.
func planText(th store.Thread) (string, string, string) {
	var c struct {
		Plan    string `json:"plan"`
		Title   string `json:"title"`
		Picture string `json:"picture"`
	}
	if len(th.Content) > 0 {
		if err := json.Unmarshal(th.Content, &c); err != nil {
			slog.Warn("a thread's plan cannot be read for the cooking page; it shows none", "thread", th.ID, "error", err)
		}
	}
	return c.Plan, c.Title, c.Picture
}

func (p *Pages) endText(th store.Thread, v View) string {
	if th.State == store.ThreadDone && v.Steps > 0 && v.Step == 0 {
		return texts(p.o.Lang).enjoy
	}
	return texts(p.o.Lang).ended
}

type words struct {
	enjoy, ended, next, back, end, servings string
}

func texts(l i18n.Lang) words { return i18n.Pick(catalog, l) }

var catalog = map[i18n.Lang]words{
	i18n.DE: {enjoy: "Guten Appetit!", ended: "Kochen beendet", next: "weiter", back: "zurück", end: "wir hören auf", servings: "für %d Portionen"},
	i18n.EN: {enjoy: "Enjoy your meal!", ended: "Cooking ended", next: "next", back: "back", end: "stop cooking", servings: "for %d servings"},
	i18n.IT: {enjoy: "Buon appetito!", ended: "Cucina finita", next: "avanti", back: "indietro", end: "smettiamo di cucinare", servings: "per %d porzioni"},
}

// Text is what a tap stands for, in Mira's language; false for an action
// that is none of the page's.
func Text(l i18n.Lang, action, value string) (string, bool) {
	w := texts(l)
	switch action {
	case "next":
		return w.next, true
	case "back":
		return w.back, true
	case "end":
		return w.end, true
	case "servings":
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 20 {
			return "", false
		}
		return fmt.Sprintf(w.servings, n), true
	}
	return "", false
}
