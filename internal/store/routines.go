package store

import (
	"context"
	"time"
)

// FoundRoutine is a routine the nightly job's model found
// (docs/spec/routines.md, step 3); Draft is its draft as JSON.
type FoundRoutine struct {
	Key, Entity, Action, Person string
	Voice                       bool
	Draft                       string
	FoundAt                     time.Time
}

// PutRoutine keeps a routine; found again, its draft and time are replaced.
func (s *Store) PutRoutine(ctx context.Context, r FoundRoutine) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO routines (key, entity, action, person, voice, draft, found_at) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET person = excluded.person, voice = excluded.voice, draft = excluded.draft,
    found_at = excluded.found_at`,
		r.Key, r.Entity, r.Action, r.Person, r.Voice, r.Draft, formatTime(r.FoundAt))
	return err
}

// Routines are the routines found, oldest first.
func (s *Store) Routines(ctx context.Context) ([]FoundRoutine, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT key, entity, action, person, voice, draft, found_at FROM routines ORDER BY found_at, key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FoundRoutine
	for rows.Next() {
		var r FoundRoutine
		var at string
		if err := rows.Scan(&r.Key, &r.Entity, &r.Action, &r.Person, &r.Voice, &r.Draft, &at); err != nil {
			return nil, err
		}
		r.FoundAt = parseTime(at)
		out = append(out, r)
	}
	return out, rows.Err()
}
