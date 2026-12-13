package cookpage

import (
	"context"
	"log/slog"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Tap is one tap on the cooking page, as the add-on fired it.
type Tap struct {
	Device, Action, Value string
}

type TapsOptions struct {
	Lang i18n.Lang
	// Turn runs a turn of the voice channel at a device with text: its
	// answer, and whether it keeps the satellite listening.
	Turn func(ctx context.Context, device, text string) (answer string, listen bool, err error)
	// Say speaks an answer at the device's satellite, listening afterwards
	// when listen is true.
	Say func(ctx context.Context, device, text string, listen bool) error
	// Ready is told when the add-on on a device says it is ready
	// (decision 12); it must not block.
	Ready func(device string)
	// Answered is told when a tap's turn returned, before its answer is
	// spoken, so the device gets the running cooking again and takes taps
	// again (decision 16); it must not block.
	Answered func(device string)
	Log      *slog.Logger
}

// Taps runs a tap turn for every tap (step 3), one after another.
type Taps struct {
	o     TapsOptions
	queue chan Tap
}

// tapQueue bounds the taps waiting for their turn.
const tapQueue = 8

func NewTaps(o TapsOptions) *Taps {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	return &Taps{o: o, queue: make(chan Tap, tapQueue)}
}

// Event is the handler of esphome.techo5_addon: it only reads the event
// and passes a tap on; it runs on the connection's read loop.
func (t *Taps) Event(data map[string]any) {
	s := func(k string) string { v, _ := data[k].(string); return v }
	if s("addon") != Addon {
		return
	}
	if s("name") == "ready" {
		if s("device_id") == "" {
			t.o.Log.Warn("a ready of Mira's add-on without a device; dropped", "event", data)
			return
		}
		if t.o.Ready != nil {
			t.o.Ready(s("device_id"))
		}
		return
	}
	if s("name") != "tap" {
		return
	}
	tap := Tap{Device: s("device_id"), Action: s("action"), Value: s("value")}
	if _, ok := Text(t.o.Lang, tap.Action, tap.Value); !ok || tap.Device == "" {
		t.o.Log.Warn("a tap of Mira's add-on that does not read; dropped", "event", data)
		return
	}
	select {
	case t.queue <- tap:
	default:
		t.o.Log.Warn("too many taps waiting for their turn; this one is dropped", "tap", tap)
	}
}

// Run runs the tap turns until ctx ends.
func (t *Taps) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case tap := <-t.queue:
			t.run(ctx, tap)
		}
	}
}

func (t *Taps) run(ctx context.Context, tap Tap) {
	text, _ := Text(t.o.Lang, tap.Action, tap.Value)
	answer, listen, err := t.o.Turn(ctx, tap.Device, text)
	if t.o.Answered != nil {
		t.o.Answered(tap.Device)
	}
	if err != nil {
		t.o.Log.Warn("the turn for a tap on the cooking page failed; nothing is said", "tap", tap, "text", text, "error", err)
		return
	}
	if answer == "" {
		t.o.Log.Info("the turn for a tap answered nothing", "tap", tap, "text", text)
		return
	}
	if err := t.o.Say(ctx, tap.Device, answer, listen); err != nil {
		t.o.Log.Warn("the answer to a tap could not be said", "tap", tap, "error", err)
		return
	}
	t.o.Log.Info("tap turn", "device", tap.Device, "text", text, "listen", listen)
}
