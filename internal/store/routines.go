package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// FoundRoutine is a routine the nightly job's model found
// (docs/spec/routines.md, steps 3 and 4); Draft is its draft as JSON.
type FoundRoutine struct {
	Key, Entity, Action, Person string
	Voice                       bool
	Draft                       string
	FoundAt                     time.Time
	// Moment is the median time of day of its scenes ("22:32"),
	// MomentMinutes how far from it a switching still repeats it
	// (decision 24).
	Moment        string
	MomentMinutes int
	// OfferedAt is when it was offered (zero: not yet), Thread the offer's
	// thread.
	OfferedAt time.Time
	Thread    string
	// Area is the switched entity's area, where an asking task asks when
	// the routine is nobody's.
	Area string
	// Answer is the answer to its offer: "", "yes", "no" or "later";
	// AgainAt when a "later" may be offered again.
	Answer  string
	AgainAt time.Time
}

// The answers to a routine's offer (docs/spec/routines.md, decision 9).
const (
	RoutineYes   = "yes"
	RoutineNo    = "no"
	RoutineLater = "later"
)

const routineCols = `key, entity, action, person, voice, draft, found_at, moment, moment_minutes, offered_at, thread, area,
    answer, again_at`

// PutRoutine keeps a routine; found again, its draft, moment and time are
// replaced, its offer stays.
func (s *Store) PutRoutine(ctx context.Context, r FoundRoutine) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO routines (key, entity, action, person, voice, draft, found_at, moment, moment_minutes, area)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET person = excluded.person, voice = excluded.voice, draft = excluded.draft,
    found_at = excluded.found_at, moment = excluded.moment, moment_minutes = excluded.moment_minutes,
    area = excluded.area`,
		r.Key, r.Entity, r.Action, r.Person, r.Voice, r.Draft, formatTime(r.FoundAt), r.Moment, r.MomentMinutes, r.Area)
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

// RoutineOffered notes a routine's offer and its thread; an earlier answer
// ("later") is cleared.
func (s *Store) RoutineOffered(ctx context.Context, key, thread string, at time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE routines SET offered_at = ?, thread = ?, answer = '', again_at = '' WHERE key = ?`,
		formatTime(at), thread, key)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// RoutineAnswered notes the answer to a routine's offer; again is when a
// "later" may be offered again (zero for the others).
func (s *Store) RoutineAnswered(ctx context.Context, key, answer string, again time.Time) error {
	at := ""
	if !again.IsZero() {
		at = formatTime(again)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE routines SET answer = ?, again_at = ? WHERE key = ?`, answer, at, key)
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
	var found, offered, again string
	if err := row.Scan(&r.Key, &r.Entity, &r.Action, &r.Person, &r.Voice, &r.Draft, &found, &r.Moment, &r.MomentMinutes,
		&offered, &r.Thread, &r.Area, &r.Answer, &again); err != nil {
		return r, err
	}
	if again != "" {
		r.AgainAt = parseTime(again)
	}
	r.FoundAt = parseTime(found)
	if offered != "" {
		r.OfferedAt = parseTime(offered)
	}
	return r, nil
}
