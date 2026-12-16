package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/cookpage"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/store"
)

// cookSkills are the skills whose plans the cooking page shows
// (docs/spec/techo5-cooking.md, decision 8; docs/spec/mealie-cooking.md,
// decision 14).
var cookSkills = []string{"kochen", "kochen-mealie"}

// addonEvent is the event TECHO5 puts a fire of an add-on under.
const addonEvent = "esphome.techo5_addon"

// newCookPages makes the cooking page's keeper; its loop starts with the
// proactive tasks (startCookPage).
func (a *app) newCookPages() *cookpage.Pages {
	return cookpage.NewPages(cookpage.PagesOptions{
		Lang: a.lang, Targets: cookSkills, Devices: a.addonDevices, Command: a.addonCommand,
		Open: func(ctx context.Context) ([]store.Thread, error) { return a.store.OpenThreads(ctx, "") },
		Log:  a.log.With("component", "cookpage"),
	})
}

// addonDevices are the devices of an area with the add-on action
// (TECHO5), in a fixed order; read from the structure Mira keeps and the
// cached action list.
func (a *app) addonDevices(ctx context.Context, area string) []string {
	var out []string
	for dev, ar := range a.structure.Snapshot().DeviceArea {
		if ar != area {
			continue
		}
		if node := a.deviceNode(dev); node != "" && a.hasAction(ctx, "esphome", node+"_addon_command") {
			out = append(out, dev)
		}
	}
	sort.Strings(out)
	return out
}

// addonCommand calls one of Mira's add-on's commands at a device
// (state table, row 1).
func (a *app) addonCommand(ctx context.Context, device, command string, args map[string]any) error {
	node := a.deviceNode(device)
	if node == "" {
		return fmt.Errorf("device %s has no ESPHome node", device)
	}
	b, err := json.Marshal(args)
	if err != nil {
		return err
	}
	_, err = a.ha.CallServiceResponse(ctx, "esphome", node+"_addon_command",
		map[string]any{"addon": cookpage.Addon, "command": command, "args": string(b)})
	if err != nil {
		return fmt.Errorf("esphome.%s_addon_command %s: %w", node, command, err)
	}
	return nil
}

// startCookPage runs the page's loop and the tap turns for the proactive
// tasks' life (docs/spec/techo5-cooking.md, steps 2 and 3).
func (a *app) startCookPage(ctx context.Context) {
	if a.ha == nil || a.cookPages == nil {
		return
	}
	a.goProactive(ctx, "cookpage", func(ctx context.Context) error {
		a.cookPages.Run(ctx)
		return nil
	})
	taps := cookpage.NewTaps(cookpage.TapsOptions{Lang: a.lang, Turn: a.tapTurn, Say: a.sayAt, Ready: a.cookPages.Ready, Answered: a.cookPages.Answered,
		Log: a.log.With("component", "cookpage")})
	a.goProactive(ctx, "cookpage-taps", func(ctx context.Context) error {
		if _, err := a.ha.Subscribe(ctx, addonEvent, func(ev haws.Event) {
			var data map[string]any
			if err := json.Unmarshal(ev.Data, &data); err != nil {
				a.log.Warn("an add-on event that does not read; dropped", "data", string(ev.Data), "error", err)
				return
			}
			taps.Event(data)
		}); err != nil {
			return fmt.Errorf("subscribing to %s: %w", addonEvent, err)
		}
		taps.Run(ctx)
		return nil
	})
}

// tapTurn runs the turn for a tap: the voice channel at the tap's device,
// as if the words had been said there (step 3).
func (a *app) tapTurn(ctx context.Context, device, text string) (string, bool, error) {
	if a.engine == nil {
		return "", false, errors.New("no conversation yet")
	}
	resp, err := a.engine.Handle(ctx, conversation.Request{Channel: config.ChannelVoice,
		ConversationID: "screen-" + device, DeviceID: device, Text: text, Language: string(a.lang)})
	if err != nil {
		return "", false, err
	}
	return resp.Text, resp.ContinueConversation, nil
}

// sayAt speaks a tap turn's answer at the device's satellite once it is out
// of a conversation: listening afterwards as a conversation when the turn
// keeps listening, else as an announcement.
func (a *app) sayAt(ctx context.Context, device, text string, listen bool) error {
	sat := a.deviceEntity(device, "assist_satellite")
	if sat == "" {
		return fmt.Errorf("device %s has no satellite", device)
	}
	if !a.ha.WaitState(ctx, sat, time.Minute, func(s string) bool { return !inConversation(s) }) {
		return fmt.Errorf("%s stayed in a conversation for a minute", sat)
	}
	service, data := "announce", map[string]any{"message": text, "preannounce": false}
	if listen {
		service, data = "start_conversation", map[string]any{"start_message": text, "preannounce": false}
	}
	return a.ha.CallService(ctx, "assist_satellite", service, data, &haws.Target{EntityID: []string{sat}})
}
