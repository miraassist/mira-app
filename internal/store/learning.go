package store

import (
	"context"
	"strings"
	"time"
)

// LearningSourceTurn is a turn of a known person: their words and Mira's
// answer (docs/spec/getting-to-know.md, decision 11).
const LearningSourceTurn = "turn"

// LearningSourceThread is how a thread of the person ended: its summary
// (docs/spec/getting-to-know.md, decision 31).
const LearningSourceThread = "thread"

// LearningRow is one row of the learning log: what Mira learns from, kept
// until a learning run has read it.
type LearningRow struct {
	ID     int64
	At     time.Time
	Person string
	// Source is where the row comes from: LearningSourceTurn or
	// LearningSourceThread.
	Source        string
	Channel, Area string
	Said, Answer  string
	// Did is what Mira did in the turn (decision 30); for a thread's row
	// Said holds its summary.
	Did string
}

// AddLearningRow keeps one row in the learning log.
func (s *Store) AddLearningRow(ctx context.Context, r LearningRow) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO learning_log (at, person, source, channel, area, said, answer, did) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		formatTime(r.At), r.Person, r.Source, r.Channel, r.Area, r.Said, r.Answer, r.Did)
	return err
}

// LearningRows are the rows of the learning log, oldest first; of one person
// when person is not empty.
func (s *Store) LearningRows(ctx context.Context, person string) ([]LearningRow, error) {
	q := `SELECT id, at, person, source, channel, area, said, answer, did FROM learning_log`
	var args []any
	if person != "" {
		q += ` WHERE person = ?`
		args = append(args, person)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LearningRow
	for rows.Next() {
		var r LearningRow
		var at string
		if err := rows.Scan(&r.ID, &at, &r.Person, &r.Source, &r.Channel, &r.Area, &r.Said, &r.Answer, &r.Did); err != nil {
			return nil, err
		}
		r.At = parseTime(at)
		out = append(out, r)
	}
	return out, rows.Err()
}

// DeleteLearningRows deletes the rows a learning run has read.
func (s *Store) DeleteLearningRows(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM learning_log WHERE id IN (`+placeholders(len(ids))+`)`, args...)
	return err
}

// DeleteLearningRowsBefore deletes the rows older than a time and says how
// many went.
func (s *Store) DeleteLearningRowsBefore(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM learning_log WHERE at < ?`, formatTime(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ClearLearningLog deletes the whole learning log, of one person when person
// is not empty, and says how many rows went.
func (s *Store) ClearLearningLog(ctx context.Context, person string) (int64, error) {
	q, args := `DELETE FROM learning_log`, []any(nil)
	if strings.TrimSpace(person) != "" {
		q += ` WHERE person = ?`
		args = append(args, person)
	}
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
