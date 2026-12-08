// Command mira-techo5 is Mira's add-on for TECHO5 devices (docs/spec/techo5-cooking.md): it shows the
// running cooking plan on the device's screen, as a page of its own and a card over the clock, and
// passes taps on it back to Home Assistant as events, which Mira takes as if they were said.
//
// Mira reaches it through Home Assistant: the action esphome.<device>_addon_command with the commands
// cook (the whole state, after every change of the plan) and cook_end. Its events go onto Home
// Assistant's bus as esphome.techo5_addon with addon "mira", name "tap" and an action.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	api "github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	for {
		err := run(ctx, log)
		if ctx.Err() != nil {
			return
		}
		// The daemon went away (restarting, say): connect again after a pause; the device restarts
		// the add-on itself if it exits.
		log.Warn("connection to the device ended; connecting again in 5 s", "err", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second): // real time: a pause before reconnecting, no signal exists
		}
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	c, err := api.Dial(ctx, "")
	if err != nil {
		return err
	}
	defer c.Close()
	a := &addon{c: c, log: log, w: wordsFor(c.Welcome().Device.Language), fetch: fetchPicture}
	log.Info("connected", "device", c.Welcome().Device.Family, "version", c.Welcome().Device.Version,
		"language", c.Welcome().Device.Language)
	screen := c.WatchScreen()
	for {
		select {
		case <-ctx.Done():
			a.release(context.Background())
			return ctx.Err()
		case <-c.Done():
			return c.Err()
		case ev := <-c.Events():
			if ev.Event == api.EventCommand {
				var cmd api.CommandEvent
				if err := ev.Decode(&cmd); err != nil {
					log.Warn("a command that does not read", "data", string(ev.Data), "err", err)
					continue
				}
				a.command(ctx, cmd)
			}
		case ev := <-screen:
			a.screen(ctx, ev)
		}
	}
}

type addon struct {
	c   *api.Client
	log *slog.Logger
	w   words

	cur        Cooking
	picture    string // the address of the picture put on the device
	hasPicture bool
	awake      string // the keep-awake handle while cooking

	fetch func(ctx context.Context, url string) ([]byte, error)
}

func (a *addon) command(ctx context.Context, cmd api.CommandEvent) {
	var err error
	switch cmd.Command {
	case "cook":
		err = a.cook(ctx, cookingOf(cmd.Args))
	case "cook_end":
		err = a.end(ctx, str(cmd.Args, "text"))
	default:
		err = fmt.Errorf("no command %q", cmd.Command)
	}
	if cmd.Call == 0 {
		if err != nil {
			a.log.Warn("command failed", "command", cmd.Command, "err", err)
		}
		return
	}
	text := "ok"
	if err != nil {
		text = err.Error()
		a.log.Warn("command failed", "command", cmd.Command, "err", err)
	}
	if rerr := a.c.ReplyCommand(ctx, cmd.Call, err == nil, cut(text, 1000)); rerr != nil {
		a.log.Warn("could not answer a command", "command", cmd.Command, "err", rerr)
	}
}

func str(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return s
}

func num(args map[string]any, k string) int {
	f, _ := args[k].(float64)
	return int(f)
}

func cookingOf(args map[string]any) Cooking {
	c := Cooking{Title: str(args, "title"), Picture: str(args, "picture"), Servings: num(args, "servings"),
		Base: num(args, "base"), Step: num(args, "step"), Steps: num(args, "steps"), Text: str(args, "text")}
	if ing := strings.TrimSpace(str(args, "ingredients")); ing != "" {
		c.Ingredients = strings.Split(ing, "\n")
	}
	return c
}

// cook shows the state Mira sent: the picture first (put once per address), then the page and the
// card, then the page brought up, which a command allows for 5 seconds.
func (a *addon) cook(ctx context.Context, c Cooking) error {
	if c.Picture != a.picture {
		a.picture, a.hasPicture = c.Picture, false
		if c.Picture != "" {
			if b, err := a.fetch(ctx, c.Picture); err != nil {
				a.log.Warn("the recipe's picture does not load; the page goes without it", "url", c.Picture, "err", err)
			} else if _, err := a.c.PutImage(ctx, imageName, b); err != nil {
				a.log.Warn("the device refused the recipe's picture; the page goes without it", "url", c.Picture, "bytes", len(b), "err", err)
			} else {
				a.hasPicture = true
			}
		}
	}
	a.cur = c
	if err := a.c.SetScene(ctx, api.OnPage, Page(c, a.w, a.hasPicture)); err != nil {
		return fmt.Errorf("the page: %w", err)
	}
	if err := a.c.SetScene(ctx, api.OnCard, Card(c, a.w)); err != nil {
		return fmt.Errorf("the card: %w", err)
	}
	a.keepAwake(ctx)
	if err := a.c.OpenScreen(ctx); err != nil {
		// busy: something more pressing is up, or the owner just put the page away; the card shows it.
		a.log.Info("the page was not brought up", "err", err)
	}
	return nil
}

// end shows the last words and lets the screen go dark again. The page stays until the owner puts it
// away or it is left untouched; the card says the words until the next cooking.
func (a *addon) end(ctx context.Context, text string) error {
	if text == "" {
		text = "✓"
	}
	a.cur.End = text
	if err := a.c.SetScene(ctx, api.OnPage, Page(a.cur, a.w, a.hasPicture)); err != nil {
		return fmt.Errorf("the page: %w", err)
	}
	if err := a.c.SetScene(ctx, api.OnCard, Card(a.cur, a.w)); err != nil {
		return fmt.Errorf("the card: %w", err)
	}
	a.release(ctx)
	return nil
}

const awakeFor = 30 * time.Minute

func (a *addon) keepAwake(ctx context.Context) {
	if a.awake != "" {
		if _, err := a.c.RenewAwake(ctx, a.awake, awakeFor); err == nil {
			return
		}
		a.awake = "" // ended by itself (its time ran out); a new one
	}
	h, err := a.c.HoldAwake(ctx, awakeFor)
	if err != nil {
		a.log.Warn("could not keep the screen awake", "err", err)
		return
	}
	a.awake = h.Handle
}

func (a *addon) release(ctx context.Context) {
	if a.awake == "" {
		return
	}
	if err := a.c.ReleaseAwake(ctx, a.awake); err != nil {
		a.log.Info("letting the screen go", "err", err)
	}
	a.awake = ""
}

// screen passes a tap on Back, Next or the servings on to Home Assistant as an event.
func (a *addon) screen(ctx context.Context, ev api.ScreenEvent) {
	data := map[string]string{}
	switch {
	case ev.Event == api.EventTouch && (ev.Touch.ID == idNext || ev.Touch.ID == idBack):
		data["action"] = ev.Touch.ID
	case ev.Event == api.EventChange && ev.Change.ID == idServings:
		n, ok := ev.Change.Number()
		if !ok {
			return
		}
		data["action"] = idServings
		data["value"] = fmt.Sprint(int(n))
	default:
		return
	}
	if err := a.c.Fire(ctx, "tap", data); err != nil {
		a.log.Warn("could not pass a tap on to Home Assistant", "tap", data, "err", err)
		return
	}
	a.log.Info("tap passed on", "tap", data)
}

// maxPicture is the most the device keeps of one picture.
const maxPicture = 256 << 10

// fetchPicture loads the recipe's picture: the device fetches pictures only from the LAN, and the
// recipe's is on the internet.
func fetchPicture(ctx context.Context, url string) ([]byte, error) {
	if !strings.HasPrefix(url, "https://") {
		return nil, errors.New("not an https address")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second) // real time: a bound on a download
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxPicture+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxPicture {
		return nil, fmt.Errorf("larger than %d KB", maxPicture>>10)
	}
	return b, nil
}
