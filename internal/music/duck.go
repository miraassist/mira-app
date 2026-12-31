package music

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

// Ducking: while a satellite listens, Mira lowers the Music Assistant players
// that play in its area, and sets them back when it is idle again
// (docs/spec/music-players.md, part 7). A volume the user asks for in the
// turn goes through the tool volume, which the ducker's goroutine answers
// (decisions 51 to 55).

// DuckOptions are what ducking needs from the app.
type DuckOptions struct {
	// Players are the exposed Music Assistant players now, with their area
	// and device.
	Players func() []Player
	// Satellite is an assist_satellite's area (its entity's, else its
	// device's; "" for none).
	Satellite func(entity string) (area string)
	// Named is the exposed entities a name reaches (in the area, when one
	// is given), as the house structure resolves names and aliases; Label
	// the name an entity goes by.
	Named func(name, area string) []string
	Label func(entity string) string
	// Media are every exposed media player, of Music Assistant or not: the
	// tool volume sets those that play when Mira lowered none (decision
	// 51); nil is Players.
	Media func() []Player
	// Speaker is the media player of a satellite's device, exposed or not;
	// "" for none. The tool volume sets it while no music plays (decision
	// 79); nil is none.
	Speaker func(ctx context.Context, device string) string
	// Area is the area id of an area's id, name or alias; "" for none.
	Area func(name string) string
	// Watch subscribes to the states of the satellites (filtered to the
	// domain assist_satellite). changed runs on the connection's read loop
	// and does not block; states are the satellites' states now; stop ends
	// the subscription.
	Watch func(ctx context.Context, changed func()) (states func() map[string]string, stop func(), err error)
	// Volumes reads the state and volume of these players (one filtered
	// read).
	Volumes func(ctx context.Context, entities []string) (map[string]Volume, error)
	// SetVolume is media_player.volume_set on a player.
	SetVolume func(ctx context.Context, entity string, level float64) error
	Logger    *slog.Logger
}

// Volume is a player's state and its volume_level; Known is false when the
// player has no volume_level.
type Volume struct {
	State string
	Level float64
	Known bool
}

// lowered is a player Mira lowered: from its volume to hers.
type lowered struct{ from, to float64 }

// ducked is an area while one of its satellites is in a turn: the satellites
// in it and the players Mira lowered.
type ducked struct {
	satellites map[string]bool
	players    map[string]lowered
}

// Ducker lowers and restores. Its state lives in its own goroutine (Run);
// Update and SetVolume are exported for the tests. The tool volume asks
// through Volume.
type Ducker struct {
	o      DuckOptions
	log    *slog.Logger
	signal chan struct{}

	seen  map[string]string  // the satellites' last states
	in    map[string]string  // an active satellite's area
	areas map[string]*ducked // the areas while a satellite is in a turn

	// volumes are music_volume's requests, answered in the goroutine
	// (decision 51); stopped is closed when Run returns.
	volumes chan volumeReq
	stopped chan struct{}
}

// NewDucker makes a Ducker.
func NewDucker(o DuckOptions) *Ducker {
	log := o.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Ducker{o: o, log: log, signal: make(chan struct{}, 1),
		seen: map[string]string{}, in: map[string]string{}, areas: map[string]*ducked{},
		volumes: make(chan volumeReq), stopped: make(chan struct{})}
}

// wake signals the goroutine; signals that come while it works fold into one.
func (d *Ducker) wake() {
	select {
	case d.signal <- struct{}{}:
	default:
	}
}

// Run watches the satellites until ctx ends. The subscription's handler only
// signals; the states are read and the players called here.
func (d *Ducker) Run(ctx context.Context) error {
	defer close(d.stopped)
	states, stop, err := d.o.Watch(ctx, d.wake)
	if err != nil {
		return fmt.Errorf("ducking: cannot watch the satellites: %w", err)
	}
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-d.signal:
			d.Update(ctx, states())
		case r := <-d.volumes:
			// What is due first: a lowering of this turn is done before
			// the request (step 2 of music_volume).
			d.Update(ctx, states())
			res, err := d.SetVolume(ctx, r.req)
			r.reply <- volumeReply{res, err}
		}
	}
}

// active is a satellite's state during a turn: from listening to the end of
// its answer and the follow-up question (row D1).
func active(state string) bool {
	return state == "listening" || state == "processing" || state == "responding"
}

// Update takes the satellites' states now. A satellite seen for the first
// time is only recorded.
func (d *Ducker) Update(ctx context.Context, states map[string]string) {
	for _, sat := range slices.Sorted(maps.Keys(states)) {
		prev, known := d.seen[sat]
		now := states[sat]
		d.seen[sat] = now
		switch {
		case !known:
		case !active(prev) && active(now):
			d.listen(ctx, sat)
		case active(prev) && !active(now):
			d.idle(ctx, sat)
		}
	}
	for sat, prev := range d.seen {
		if _, ok := states[sat]; !ok {
			delete(d.seen, sat)
			if active(prev) {
				d.idle(ctx, sat)
			}
		}
	}
}

// lowerTo is how far a player goes down: to a third, in whole percent, at
// least 1 %.
func lowerTo(level float64) float64 {
	return math.Max(0.01, math.Round(level*100/3)/100)
}

// lowersItself says whether a player is a device that lowers its own
// playback while it listens: its device's manufacturer is TECHO5 or
// EchoLocal (docs/spec/music-players.md, part 7, decision 39). Mira never
// lowers one, in any area: lowering it made her answer on it too quiet and
// hid its "listening" animation on the LED ring.
func lowersItself(p Player) bool {
	return p.Manufacturer == "TECHO5" || p.Manufacturer == "EchoLocal"
}

// listen lowers the players that play in the satellite's area, unless
// another satellite there is in a turn already.
func (d *Ducker) listen(ctx context.Context, sat string) {
	area := d.o.Satellite(sat)
	if area == "" {
		return
	}
	d.in[sat] = area
	if dk := d.areas[area]; dk != nil {
		dk.satellites[sat] = true
		return
	}
	dk := &ducked{satellites: map[string]bool{sat: true}, players: map[string]lowered{}}
	d.areas[area] = dk
	var ids []string
	for _, p := range d.o.Players() {
		if p.Area == area && !lowersItself(p) {
			ids = append(ids, p.Entity)
		}
	}
	if len(ids) == 0 {
		return
	}
	sort.Strings(ids)
	vols, err := d.o.Volumes(ctx, ids)
	if err != nil {
		d.log.Warn("ducking: cannot read the players' states; nothing is lowered for this turn",
			"satellite", sat, "area", area, "players", strings.Join(ids, ","), "error", err)
		return
	}
	var done []string
	for _, id := range ids {
		v := vols[id]
		if v.State != "playing" || !v.Known {
			continue
		}
		to := lowerTo(v.Level)
		if to >= v.Level {
			continue
		}
		if err := d.o.SetVolume(ctx, id, to); err != nil {
			d.log.Warn("ducking: home assistant refused to lower a player; it stays as it is",
				"player", id, "volume", v.Level, "to", to, "error", err)
			continue
		}
		dk.players[id] = lowered{from: v.Level, to: to}
		done = append(done, fmt.Sprintf("%s %.2f->%.2f", id, v.Level, to))
	}
	if len(done) > 0 {
		d.log.Info("music lowered while a satellite listens", "satellite", sat, "area", area, "players", strings.Join(done, ", "))
	}
}

// idle sets the lowered players back once no satellite of the area is in a
// turn, without reading them: to their volume before, or to the one the tool
// volume set in the turn (decisions 35, 52).
func (d *Ducker) idle(ctx context.Context, sat string) {
	area, ok := d.in[sat]
	if !ok {
		return
	}
	delete(d.in, sat)
	dk := d.areas[area]
	if dk == nil {
		return
	}
	delete(dk.satellites, sat)
	if len(dk.satellites) > 0 {
		return
	}
	delete(d.areas, area)
	var back []string
	for _, id := range slices.Sorted(maps.Keys(dk.players)) {
		l := dk.players[id]
		if err := d.o.SetVolume(ctx, id, l.from); err != nil {
			d.log.Warn("ducking: home assistant refused to set a player back; it stays lowered",
				"player", id, "volume", l.from, "error", err)
			continue
		}
		back = append(back, fmt.Sprintf("%s %.2f", id, l.from))
	}
	if len(back) > 0 {
		d.log.Info("music set back after the turn", "area", area, "players", strings.Join(back, ", "))
	}
}
