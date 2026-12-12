package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// FoundRoutine is a routine the nightly job's model found
// (docs/spec/routines.md, decision 15); Draft is its draft as JSON.
type FoundRoutine struct {
	Key, Entity, Action, Person string
	Draft                       string
	FoundAt                     time.Time
	// OfferedAt is when it was last offered (zero: never), Thread the
	// offer's thread, Automation its task, saved switched off until a yes
	// ("" when there is none).
	OfferedAt          time.Time
	Thread, Automation string
	// Answer is RoutineYes, RoutineNo, RoutineCannot, or "" while open or
	// unanswered.
	Answer string
}

// The answers a routine keeps (docs/spec/routines.md, decision 8).
const (
	RoutineYes    = "yes"
	RoutineNo     = "no"
	RoutineCannot = "cannot"
)

const routineCols = `key, entity, action, person, draft, found_at, offered_at, thread, automation, answer`

// PutRoutine keeps a routine; found again, its person, draft and time are
// replaced, its offer and answer stay.
func (s *Store) PutRoutine(ctx context.Context, r FoundRoutine) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO routines (key, entity, action, person, draft, found_at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET person = excluded.person, draft = excluded.draft, found_at = excluded.found_at`,
		r.Key, r.Entity, r.Action, r.Person, r.Draft, formatTime(r.FoundAt))
	return err
}

// Routines are the routines found, oldest first.
func (s *Store) Routines(ctx context.Context) ([]FoundRoutine, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+routineCols+` FROM routines ORDER BY found_at, key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FoundRoutine
	for rows.Next() {
		r, err := scanRoutine(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Routine is the routine of a key; ErrNotFound for none.
func (s *Store) Routine(ctx context.Context, key string) (FoundRoutine, error) {
	r, err := scanRoutine(s.db.QueryRowContext(ctx, `SELECT `+routineCols+` FROM routines WHERE key = ?`, key))
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// RoutineOffered notes a routine's offer: when, its thread and its task.
func (s *Store) RoutineOffered(ctx context.Context, key, thread, automation string, at time.Time) error {
	return s.updateRoutine(ctx, key, `offered_at = ?, thread = ?, automation = ?`, formatTime(at), thread, automation)
}

// RoutineAnswered keeps the answer to a routine; a no and cannot drop its
// task's id (the task is deleted or was never made).
func (s *Store) RoutineAnswered(ctx context.Context, key, answer string) error {
	if answer == RoutineYes {
		return s.updateRoutine(ctx, key, `answer = ?`, answer)
	}
	return s.updateRoutine(ctx, key, `answer = ?, automation = ''`, answer)
}

// RoutineTaskGone notes that an unanswered offer's task was deleted.
func (s *Store) RoutineTaskGone(ctx context.Context, key string) error {
	return s.updateRoutine(ctx, key, `automation = ''`)
}

// DeleteRoutine deletes a routine (its entity is gone).
func (s *Store) DeleteRoutine(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM routines WHERE key = ?`, key)
	return err
}

func (s *Store) updateRoutine(ctx context.Context, key, set string, args ...any) error {
	res, err := s.db.ExecContext(ctx, `UPDATE routines SET `+set+` WHERE key = ?`, append(args, key)...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// LastRoutineOffer is when the last routine was offered; zero for never.
func (s *Store) LastRoutineOffer(ctx context.Context) (time.Time, error) {
	var at sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(offered_at) FROM routines WHERE offered_at != ''`).Scan(&at); err != nil {
		return time.Time{}, err
	}
	if !at.Valid {
		return time.Time{}, nil
	}
	return parseTime(at.String), nil
}

type rowScanner interface{ Scan(dest ...any) error }

func scanRoutine(row rowScanner) (FoundRoutine, error) {
	var r FoundRoutine
	var found, offered string
	if err := row.Scan(&r.Key, &r.Entity, &r.Action, &r.Person, &r.Draft, &found, &offered, &r.Thread, &r.Automation,
		&r.Answer); err != nil {
		return r, err
	}
	r.FoundAt = parseTime(found)
	if offered != "" {
		r.OfferedAt = parseTime(offered)
	}
	return r, nil
}
