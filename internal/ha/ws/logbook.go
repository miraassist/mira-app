package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/miraassist/mira-app/internal/excerpt"
)

// LogEntry is one entry of Home Assistant's logbook: an entity's new state
// and what caused it (docs/spec/routines.md, the state table): a user's
// call (context_user_id, "call_service"), an automation or a script
// ("automation_triggered", "script_started"), or nothing for a change the
// device made itself.
type LogEntry struct {
	EntityID  string
	State     string
	At        time.Time
	UserID    string
	EventType string
}

// Logbook reads the logbook of the given entities between start and end,
// filtered by Home Assistant (`logbook/get_events` with `entity_ids`;
// checked on the test HA, 2026-12-12). An entry without an entity or a
// time is left out; the rest still tells the truth.
func (c *Client) Logbook(ctx context.Context, ids []string, start, end time.Time) ([]LogEntry, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	raw, err := c.Call(ctx, map[string]any{
		"type": "logbook/get_events", "start_time": start.UTC().Format(time.RFC3339),
		"end_time": end.UTC().Format(time.RFC3339), "entity_ids": ids,
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		EntityID  string  `json:"entity_id"`
		State     string  `json:"state"`
		When      float64 `json:"when"` // seconds since the epoch
		UserID    string  `json:"context_user_id"`
		EventType string  `json:"context_event_type"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("decode logbook %q: %w", excerpt.Bytes(raw), err)
	}
	out := make([]LogEntry, 0, len(rows))
	for _, r := range rows {
		if r.EntityID == "" || r.When == 0 {
			continue
		}
		out = append(out, LogEntry{EntityID: r.EntityID, State: r.State, At: time.UnixMilli(int64(r.When * 1000)),
			UserID: r.UserID, EventType: r.EventType})
	}
	return out, nil
}

// Histories reads the state changes of several entities between start and
// end in one call, as History does for one.
func (c *Client) Histories(ctx context.Context, ids []string, start, end time.Time) (map[string][]Change, error) {
	out := map[string][]Change{}
	if len(ids) == 0 {
		return out, nil
	}
	raw, err := c.Call(ctx, map[string]any{
		"type": "history/history_during_period", "start_time": start.UTC().Format(time.RFC3339),
		"end_time": end.UTC().Format(time.RFC3339), "entity_ids": ids,
		"minimal_response": true, "no_attributes": true, "significant_changes_only": false,
	})
	if err != nil {
		return nil, err
	}
	var payload map[string][]struct {
		S  string  `json:"s"`
		LU float64 `json:"lu"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode history %q: %w", excerpt.Bytes(raw), err)
	}
	for id, rows := range payload {
		for _, r := range rows {
			out[id] = append(out[id], Change{State: r.S, At: time.UnixMilli(int64(r.LU * 1000))})
		}
	}
	return out, nil
}

// ActionCall is one action call Home Assistant recorded, with who called:
// a user alone for a person, an event type for an automation, a script or
// another integration's schedule (docs/spec/routines.md, state table row 12).
type ActionCall struct {
	Service           string
	At                time.Time
	Data              json.RawMessage // the call's data with its targets
	UserID, EventType string
}

// ActionCalls reads the recorded action calls of a domain between start and
// end (`logbook/get_action_calls`, Home Assistant 2026.11; admins only).
// Home Assistant gives every domain's calls and cannot filter them: the
// others are dropped here at once. Their data can hold secrets (an alarm
// code), so no error of this quotes the answer.
func (c *Client) ActionCalls(ctx context.Context, domain string, start, end time.Time) ([]ActionCall, error) {
	raw, err := c.Call(ctx, map[string]any{"type": "logbook/get_action_calls",
		"start_time": start.UTC().Format(time.RFC3339), "end_time": end.UTC().Format(time.RFC3339)})
	if err != nil {
		return nil, err
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("decode the action calls (%d bytes, not shown: they can hold secrets): no list", len(raw))
	}
	var out []ActionCall
	unread := 0
	for _, row := range rows {
		var r struct {
			Domain    string          `json:"domain"`
			Service   string          `json:"service"`
			Data      json.RawMessage `json:"service_data"`
			When      float64         `json:"when"`
			UserID    string          `json:"context_user_id"`
			EventType string          `json:"context_event_type"`
		}
		if err := json.Unmarshal(row, &r); err != nil {
			unread++
			continue
		}
		if r.Domain != domain || r.When == 0 {
			continue
		}
		out = append(out, ActionCall{Service: r.Service, At: time.UnixMilli(int64(r.When * 1000)), Data: r.Data,
			UserID: r.UserID, EventType: r.EventType})
	}
	if unread > 0 {
		c.log.Warn("recorded action calls left out, they do not parse; not shown, they can hold secrets",
			"calls", unread, "of", len(rows), "from", start, "to", end)
	}
	return out, nil
}
