package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Where a talking point comes from (docs/spec/getting-to-know.md, decision 7).
const (
	TalkingPointTold      = "told"
	TalkingPointCuriosity = "curiosity"
)

// TalkingPoint is something Mira wants to bring up once with a person
// (docs/spec/getting-to-know.md, decision 5).
type TalkingPoint struct {
	ID     string
	Person string
	Line   string
	// Source is TalkingPointTold or TalkingPointCuriosity.
	Source string
	// About is the day it is about (YYYY-MM-DD), for a told one.
	About     string
	From      time.Time
	Until     time.Time
	RaisedAt  time.Time
	CreatedAt time.Time
}

// Learned is what one learning run writes for one person, in one
// transaction (docs/spec/getting-to-know.md, step 5 of What it does): new
// facts, Mira's presumptions dropped or confirmed (confirmed ones become
// certain and the person's), talking points, and the log rows it read.
type Learned struct {
	Person        string
	Facts         []Fact
	Drop          []string
	Confirm       []string
	TalkingPoints []TalkingPoint
	ReadRows      []int64
}

// ApplyLearned writes a learning run's result; all or nothing. A drop or a
// confirmation touches only a presumption of Mira's in the person's memory.
func (s *Store) ApplyLearned(ctx context.Context, l Learned) error {
	now := formatTime(s.now())
	return s.withTx(ctx, func(tx *sql.Tx) error {
		for _, f := range l.Facts {
			if f.ID == "" || strings.TrimSpace(f.Text) == "" {
				return fmt.Errorf("fact needs an id and text")
			}
			if _, err := tx.ExecContext(ctx, `
INSERT INTO memory_facts(id, text, tags, owner, author, source, certainty, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, f.ID, f.Text, joinTags(f.Tags), l.Person, f.Author, f.Source, certainty(f.Certainty), now, now); err != nil {
				return fmt.Errorf("add fact: %w", err)
			}
		}
		for _, id := range l.Drop {
			if _, err := tx.ExecContext(ctx, `DELETE FROM memory_facts WHERE id = ? AND owner = ? AND author = ? AND certainty = ?`,
				id, l.Person, AuthorMira, CertaintyPresumed); err != nil {
				return fmt.Errorf("drop presumption: %w", err)
			}
		}
		for _, id := range l.Confirm {
			if _, err := tx.ExecContext(ctx, `UPDATE memory_facts SET certainty = ?, author = ?, updated_at = ?
WHERE id = ? AND owner = ? AND author = ? AND certainty = ?`,
				CertaintyCertain, l.Person, now, id, l.Person, AuthorMira, CertaintyPresumed); err != nil {
				return fmt.Errorf("confirm presumption: %w", err)
			}
		}
		for _, tp := range l.TalkingPoints {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO talking_points(id, person, line, source, about, due_from, due_until, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(person, line) DO UPDATE SET source = excluded.source, about = excluded.about,
    due_from = excluded.due_from, due_until = excluded.due_until, raised_at = ''`,
				tp.ID, l.Person, tp.Line, tp.Source, tp.About, formatTime(tp.From), formatTime(tp.Until), now); err != nil {
				return fmt.Errorf("keep talking point: %w", err)
			}
		}
		if len(l.ReadRows) > 0 {
			args := make([]any, len(l.ReadRows))
			for i, id := range l.ReadRows {
				args[i] = id
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM learning_log WHERE id IN (`+placeholders(len(args))+`)`, args...); err != nil {
				return fmt.Errorf("delete read rows: %w", err)
			}
		}
		return nil
	})
}

// PresumedSince counts the presumptions Mira kept for a person since a time
// (the bound of 5 a day, decision 14).
func (s *Store) PresumedSince(ctx context.Context, person string, since time.Time) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memory_facts WHERE owner = ? AND author = ? AND certainty = ? AND created_at >= ?`,
		person, AuthorMira, CertaintyPresumed, formatTime(since)).Scan(&n)
	return n, err
}

// CuriositySince counts the curiosity questions kept for a person since a
// time (at most one a day, decision 7).
func (s *Store) CuriositySince(ctx context.Context, person string, since time.Time) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM talking_points WHERE person = ? AND source = ? AND created_at >= ?`,
		person, TalkingPointCuriosity, formatTime(since)).Scan(&n)
	return n, err
}

const talkingPointColumns = `id, person, line, source, about, due_from, due_until, raised_at, created_at`

// TalkingPoints are a person's talking points not brought up yet, of every
// person when person is empty, the soonest due first.
func (s *Store) TalkingPoints(ctx context.Context, person string) ([]TalkingPoint, error) {
	q, args := `SELECT `+talkingPointColumns+` FROM talking_points WHERE raised_at = ''`, []any(nil)
	if person != "" {
		q += ` AND person = ?`
		args = append(args, person)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY due_from, created_at`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TalkingPoint
	for rows.Next() {
		var tp TalkingPoint
		var from, until, raised, created string
		if err := rows.Scan(&tp.ID, &tp.Person, &tp.Line, &tp.Source, &tp.About, &from, &until, &raised, &created); err != nil {
			return nil, err
		}
		tp.From, tp.Until, tp.CreatedAt = parseTime(from), parseTime(until), parseTime(created)
		if raised != "" {
			tp.RaisedAt = parseTime(raised)
		}
		out = append(out, tp)
	}
	return out, rows.Err()
}

// ClearTalkingPoints deletes the open talking points, of one person when
// person is not empty, and says how many went.
func (s *Store) ClearTalkingPoints(ctx context.Context, person string) (int64, error) {
	q, args := `DELETE FROM talking_points WHERE raised_at = ''`, []any(nil)
	if person != "" {
		q += ` AND person = ?`
		args = append(args, person)
	}
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// FirstRunDone says whether the first learning run after switching on was
// made for a person (decision 13).
func (s *Store) FirstRunDone(ctx context.Context, person string) (bool, error) {
	var at string
	err := s.db.QueryRowContext(ctx, `SELECT first_run_at FROM getting_to_know WHERE person = ?`, person).Scan(&at)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return at != "", err
}

// SetFirstRunDone notes the first run for a person.
func (s *Store) SetFirstRunDone(ctx context.Context, person string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO getting_to_know(person, first_run_at) VALUES (?, ?)
ON CONFLICT(person) DO UPDATE SET first_run_at = excluded.first_run_at`, person, formatTime(s.now()))
	return err
}

// ClearFirstRuns forgets the first runs: switched on again, each person gets
// one again.
func (s *Store) ClearFirstRuns(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE getting_to_know SET first_run_at = ''`)
	return err
}

// DueTalkingPoint is the talking point to stand in a person's voice turn now
// (docs/spec/getting-to-know.md, decisions 5, 6): due now and not brought up,
// unless one of the person's was brought up since startOfDay (one a day);
// the soonest due first. ok is false when there is none.
func (s *Store) DueTalkingPoint(ctx context.Context, person string, now, startOfDay time.Time) (TalkingPoint, bool, error) {
	var raisedToday int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM talking_points WHERE person = ? AND raised_at != '' AND raised_at >= ?`,
		person, formatTime(startOfDay)).Scan(&raisedToday); err != nil {
		return TalkingPoint{}, false, err
	}
	if raisedToday > 0 {
		return TalkingPoint{}, false, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+talkingPointColumns+` FROM talking_points
WHERE person = ? AND raised_at = '' AND due_from <= ? AND due_until >= ? ORDER BY due_from, created_at LIMIT 1`,
		person, formatTime(now), formatTime(now))
	if err != nil {
		return TalkingPoint{}, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return TalkingPoint{}, false, rows.Err()
	}
	var tp TalkingPoint
	var from, until, raised, created string
	if err := rows.Scan(&tp.ID, &tp.Person, &tp.Line, &tp.Source, &tp.About, &from, &until, &raised, &created); err != nil {
		return TalkingPoint{}, false, err
	}
	tp.From, tp.Until, tp.CreatedAt = parseTime(from), parseTime(until), parseTime(created)
	return tp, true, nil
}

// RaiseTalkingPoint marks a talking point brought up (decision 28).
func (s *Store) RaiseTalkingPoint(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE talking_points SET raised_at = ? WHERE id = ? AND raised_at = ''`, formatTime(s.now()), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// PersonQuiet says whether a person switched their talking points quiet
// (decision 23).
func (s *Store) PersonQuiet(ctx context.Context, person string) (bool, error) {
	var since string
	err := s.db.QueryRowContext(ctx, `SELECT quiet_since FROM getting_to_know WHERE person = ?`, person).Scan(&since)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return since != "", err
}

// SetQuiet switches a person's talking points quiet or back on
// (docs/spec/getting-to-know.md, decision 23); quiet deletes their open ones,
// in one transaction.
func (s *Store) SetQuiet(ctx context.Context, person string, on bool) error {
	since := ""
	if on {
		since = formatTime(s.now())
	}
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO getting_to_know(person, quiet_since) VALUES (?, ?)
ON CONFLICT(person) DO UPDATE SET quiet_since = excluded.quiet_since`, person, since); err != nil {
			return err
		}
		if on {
			if _, err := tx.ExecContext(ctx, `DELETE FROM talking_points WHERE person = ? AND raised_at = ''`, person); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetLearningOff switches a person's learning off or back on (decision 23);
// off deletes their rows of the learning log and Mira's presumptions of them,
// in one transaction. What the person asked Mira to remember stays.
func (s *Store) SetLearningOff(ctx context.Context, person string, off bool) error {
	since := ""
	if off {
		since = formatTime(s.now())
	}
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO getting_to_know(person, learning_off) VALUES (?, ?)
ON CONFLICT(person) DO UPDATE SET learning_off = excluded.learning_off`, person, since); err != nil {
			return err
		}
		if off {
			if _, err := tx.ExecContext(ctx, `DELETE FROM learning_log WHERE person = ?`, person); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM memory_facts WHERE owner = ? AND author = ? AND certainty = ?`,
				person, AuthorMira, CertaintyPresumed); err != nil {
				return err
			}
		}
		return nil
	})
}

// LearningOff says whether a person switched their learning off.
func (s *Store) LearningOff(ctx context.Context, person string) (bool, error) {
	var since string
	err := s.db.QueryRowContext(ctx, `SELECT learning_off FROM getting_to_know WHERE person = ?`, person).Scan(&since)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return since != "", err
}

// GetTalkingPoint returns one talking point, open or brought up.
func (s *Store) GetTalkingPoint(ctx context.Context, id string) (TalkingPoint, error) {
	var tp TalkingPoint
	var from, until, raised, created string
	err := s.db.QueryRowContext(ctx, `SELECT `+talkingPointColumns+` FROM talking_points WHERE id = ?`, id).
		Scan(&tp.ID, &tp.Person, &tp.Line, &tp.Source, &tp.About, &from, &until, &raised, &created)
	if err == sql.ErrNoRows {
		return TalkingPoint{}, ErrNotFound
	}
	if err != nil {
		return TalkingPoint{}, err
	}
	tp.From, tp.Until, tp.CreatedAt = parseTime(from), parseTime(until), parseTime(created)
	if raised != "" {
		tp.RaisedAt = parseTime(raised)
	}
	return tp, nil
}

// DeleteTalkingPoint deletes one talking point (the page, decision 20).
func (s *Store) DeleteTalkingPoint(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM talking_points WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
