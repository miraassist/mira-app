package conversation

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// actionDomains are the domains whose switchings count for the routines
// (docs/spec/routines.md, decisions 5 and 21: media players left out).
var actionDomains = map[string]bool{"light": true, "switch": true, "cover": true, "climate": true, "fan": true,
	"lock": true, "alarm_control_panel": true, "scene": true, "script": true}

// noteUserActions notes what a successful call of Home Assistant's tools
// switched, with who asked (docs/spec/routines.md, decision 15): Home
// Assistant sees the owner's user, so only Mira knows the person. The
// switched entities come from the intent's answer; a script tool is its
// script. An answer that does not parse leaves a warning and notes nothing.
// It returns the line of a routine the switching repeats, for the model
// (decision 12), "" for none.
func (e *Engine) noteUserActions(ctx context.Context, ts *tools.TurnState, name string, args json.RawMessage, result string, at time.Time) string {
	if e.store == nil || e.haServer == "" {
		return ""
	}
	server, tool := prompt.SplitQualifiedName(name)
	if server != e.haServer {
		return ""
	}
	var action string
	var entities []string
	switch {
	case strings.HasPrefix(tool, "script__"):
		action, entities = "run", []string{"script." + strings.TrimPrefix(tool, "script__")}
	case strings.HasSuffix(tool, "HassTurnOn"):
		action = "on"
	case strings.HasSuffix(tool, "HassTurnOff"):
		action = "off"
	case strings.HasSuffix(tool, "HassSetPosition"):
		var a struct {
			Position *float64 `json:"position"`
		}
		if err := json.Unmarshal(args, &a); err != nil || a.Position == nil {
			e.log.Warn("user action not noted: the position is missing", "tool", name, "args", excerpt.Bytes(args))
			return ""
		}
		action = fmt.Sprintf("position %d", int(math.Round(*a.Position/10))*10)
	default:
		return ""
	}
	if entities == nil {
		var answer struct {
			Data struct {
				Success []struct {
					Type string `json:"type"`
					ID   string `json:"id"`
				} `json:"success"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(result), &answer); err != nil {
			e.log.Warn("user action not noted: Home Assistant's answer does not parse", "tool", name,
				"answer", excerpt.Of(result), "error", err)
			return ""
		}
		for _, s := range answer.Data.Success {
			if s.Type == "entity" && s.ID != "" {
				entities = append(entities, s.ID)
			}
		}
	}
	hint := ""
	for _, id := range entities {
		domain, _, _ := strings.Cut(id, ".")
		if !actionDomains[domain] {
			continue
		}
		a := store.UserAction{At: at, EntityID: id, Action: action, Person: ts.Person, Area: ts.Area, Channel: string(ts.Channel)}
		if err := e.store.AddUserAction(ctx, a); err != nil {
			e.log.Warn("user action not noted", "entity", id, "action", action, "error", err)
		}
		if hint == "" && e.routineHint != nil && ts.Channel != config.ChannelBackground {
			hint = e.routineHint(ctx, ts, id, action, at)
		}
	}
	return hint
}
