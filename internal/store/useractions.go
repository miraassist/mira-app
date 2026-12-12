package store

import (
	"context"
	"time"
)

// UserAction is a switching Mira did for a person or an area
// (docs/spec/routines.md, decision 15): Home Assistant sees the owner's
// user, Mira knows who asked.
type UserAction struct {
	At       time.Time
	EntityID string
	// Action is "on", "off", "run" (a script) or "position <n>" (n in
	// steps of 10).
	Action                string
	Person, Area, Channel string
}

// AddUserAction notes a switching of Mira's.
func (s *Store) AddUserAction(ctx context.Context, a UserAction) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO user_actions (at, entity_id, action, person, area, channel) VALUES (?, ?, ?, ?, ?, ?)`,
		formatTime(a.At), a.EntityID, a.Action, a.Person, a.Area, a.Channel)
	return err
}

// UserActions are Mira's switchings since a time, oldest first.
func (s *Store) UserActions(ctx context.Context, since time.Time) ([]UserAction, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT at, entity_id, action, person, area, channel FROM user_actions WHERE at >= ? ORDER BY at, id`,
		formatTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UserAction
	for rows.Next() {
		var a UserAction
		var at string
		if err := rows.Scan(&at, &a.EntityID, &a.Action, &a.Person, &a.Area, &a.Channel); err != nil {
			return nil, err
		}
		a.At = parseTime(at)
		out = append(out, a)
	}
	return out, rows.Err()
}
