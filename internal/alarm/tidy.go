package alarm

import (
	"context"
	"errors"
	"math"
	"slices"

	"github.com/miraassist/mira-app/internal/ha/automation"
)

// Tidying up: a once-alarm goes once it rang and its run is over, if Mira
// created it. The signal is its state, from a subscription filtered to the
// alarms' entities: the run sets last_triggered, its end sets the running
// count back to 0. At the start (and after every reconnect: Poke) the alarms
// are looked at once. Cost: one subscription to at most ten alarms per person
// and room; on each change one list of the alarms and a delete for each
// once-alarm that rang.

// Poke has the alarms looked at again. It never blocks.
func (s *Alarms) Poke() { s.c.Poke() }

func (c *controller) Poke() {
	select {
	case c.pokes <- struct{}{}:
	default:
	}
}

// VolumeChanged has the alarm volume written into the alarms already set
// (docs/spec/alarm.md, decision 21). It never blocks.
func (s *Alarms) VolumeChanged() {
	select {
	case s.c.volumes <- struct{}{}:
	default:
	}
}

// Run tidies up until ctx ends, and writes a changed alarm volume into the
// alarms: at the start and after VolumeChanged.
func (s *Alarms) Run(ctx context.Context) error {
	c := s.c
	var watched []string
	stop := func() {}
	defer func() { stop() }()
	for {
		ids, ok := c.tidy(ctx)
		if ok && !slices.Equal(ids, watched) && c.o.Watch != nil {
			stop()
			stop = func() {}
			watched = nil
			if len(ids) > 0 {
				if s, err := c.o.Watch(ctx, ids, c.Poke); err != nil {
					c.log.Warn("could not watch the alarms; a once-alarm that rang is deleted at the next start", "error", err)
				} else {
					stop, watched = s, ids
				}
			}
		}
		if ok && c.revolume {
			c.revolume = !c.writeVolume(ctx)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-c.pokes:
		case <-c.volumes:
			c.revolume = true
		}
	}
}

// tidy deletes the once-alarms that rang and are over, and returns the
// entities of the others, sorted; false when the alarms cannot be read.
func (c *controller) tidy(ctx context.Context) ([]string, bool) {
	alarms, err := c.all(ctx)
	if err != nil {
		// An integration older than the alarms has no mira/alarm/list:
		// said once, then quiet until it answers.
		if !c.noIntegration {
			c.log.Warn("could not read the alarms to tidy them up; trying again at the next change or reconnect", "error", err)
			c.noIntegration = true
		}
		return nil, false
	}
	c.noIntegration = false
	var keep []string
	for _, al := range alarms {
		if c.rang(al) {
			err := automation.Delete(ctx, c.o.HA, c.o.Own, c.log, al.ID)
			switch {
			case err == nil:
				c.log.Info("once-alarm that rang removed", "alarm", al.Title, "automation", al.ID)
			case errors.Is(err, automation.ErrNotOwn):
				c.log.Info("an alarm labelled 'Mira: Wecker' was not created by mira, left alone", "automation", al.ID)
			}
			continue
		}
		if al.EntityID != "" {
			keep = append(keep, al.EntityID)
		}
	}
	slices.Sort(keep)
	return keep, true
}

// volume is the alarm volume, 0 to 1 (decision 19).
func (c *controller) volume() float64 { return float64(c.o.Volume()) / 100 }

// writeVolume saves again every alarm whose automation sets another volume
// than the alarm volume, with only that number changed (decision 21); true
// when every alarm has it now. An alarm whose run is running is left for
// now, as saving it would end the run before it set the volume back: its
// end pokes the loop, which tries again. Cost: one list of the alarms, a
// save and a reload of each alarm that differs.
func (c *controller) writeVolume(ctx context.Context) bool {
	alarms, err := c.all(ctx)
	if err != nil {
		c.log.Warn("could not read the alarms to write the alarm volume into them; trying again at the next change", "error", err)
		return false
	}
	vol, done := c.volume(), true
	for _, al := range alarms {
		if al.config == nil || !setVolume(al.config["actions"], vol, false) {
			continue
		}
		if al.Running > 0 {
			c.log.Info("an alarm rings now; the alarm volume is written into it once its run is over", "automation", al.ID, "volume", vol)
			done = false
			continue
		}
		setVolume(al.config["actions"], vol, true)
		if err := automation.Save(ctx, c.o.HA, c.o.Own, c.log, al.ID, al.config, automation.Keep); err != nil {
			// Save logged what failed.
			done = false
			continue
		}
		c.log.Info("alarm volume written into an alarm", "automation", al.ID, "alarm", al.Title, "volume", vol)
	}
	return done
}

// setVolume finds in an automation's actions every media_player.volume_set
// with a number (not the volume read at the start, a template) that differs
// from vol, and sets it to vol when set is true; it says whether one
// differed.
func setVolume(v any, vol float64, set bool) bool {
	differs := false
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			differs = setVolume(x, vol, set) || differs
		}
	case map[string]any:
		if t["action"] == "media_player.volume_set" {
			if data, ok := t["data"].(map[string]any); ok {
				if n, ok := data["volume_level"].(float64); ok && math.Abs(n-vol) > 0.001 {
					differs = true
					if set {
						data["volume_level"] = vol
					}
				}
			}
		}
		for _, x := range t {
			differs = setVolume(x, vol, set) || differs
		}
	}
	return differs
}
