package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// Keys used by the service. Kept here so nothing drifts apart.
const (
	KeyQuietMode  = "quiet_mode"
	KeyInstanceID = "instance_id"
)

// QuietRoomKey is the key of a room's quiet mode (docs/spec/room-quiet.md,
// decision 6): "quiet_mode:<area>".
func QuietRoomKey(area string) string { return KeyQuietMode + ":" + area }

// QuietRooms are the areas whose quiet mode is on, sorted.
func (s *Store) QuietRooms(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key FROM kv WHERE key GLOB ? AND value IN ('true', '1') ORDER BY key`, KeyQuietMode+":*")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, strings.TrimPrefix(k, KeyQuietMode+":"))
	}
	return out, rows.Err()
}

// DropQuietRooms deletes the quiet mode of every room not in keep, on or
// off, and says which it dropped (docs/spec/room-quiet.md, decision 8).
func (s *Store) DropQuietRooms(ctx context.Context, keep []string) ([]string, error) {
	all, err := s.quietRoomKeys(ctx)
	if err != nil {
		return nil, err
	}
	var gone []string
	for _, area := range all {
		if slices.Contains(keep, area) {
			continue
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM kv WHERE key = ?`, QuietRoomKey(area)); err != nil {
			return gone, err
		}
		gone = append(gone, area)
	}
	return gone, nil
}

// quietRoomKeys are the areas with a quiet mode key, on or off.
func (s *Store) quietRoomKeys(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key FROM kv WHERE key GLOB ? ORDER BY key`, KeyQuietMode+":*")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, strings.TrimPrefix(k, KeyQuietMode+":"))
	}
	return out, rows.Err()
}

// InstanceID returns the service's stable id, created on first use. Home
// Assistant recognises the service by it, whatever its address.
func (s *Store) InstanceID(ctx context.Context) (string, error) {
	id, err := s.GetKV(ctx, KeyInstanceID)
	if !errors.Is(err, ErrNotFound) {
		return id, err
	}
	id = strings.ToLower(ulid.Make().String())
	if err := s.SetKV(ctx, KeyInstanceID, id); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) GetKV(ctx context.Context, key string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM kv WHERE key = ?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return v, err
}

func (s *Store) SetKV(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO kv(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, formatTime(s.now()))
	return err
}

// GetBool reads a flag, falling back to def when it was never written.
func (s *Store) GetBool(ctx context.Context, key string, def bool) (bool, error) {
	v, err := s.GetKV(ctx, key)
	if errors.Is(err, ErrNotFound) {
		return def, nil
	}
	if err != nil {
		return def, err
	}
	return v == "true" || v == "1", nil
}

func (s *Store) SetBool(ctx context.Context, key string, value bool) error {
	return s.SetKV(ctx, key, strconv.FormatBool(value))
}

func (s *Store) SetInt64(ctx context.Context, key string, value int64) error {
	return s.SetKV(ctx, key, strconv.FormatInt(value, 10))
}

// Confirmation is a critical tool call waiting for the user to approve it in
// the next turn. The approval must come from the user, never from a tool
// result, which is why this is keyed by session and read only on user input.
type Confirmation struct {
	ID         string
	SessionKey string
	ToolName   string
	Arguments  string
	Summary    string
	// Question is what Mira's code asked for it, "" when the model worded
	// the question (docs/spec/third-party-mark.md).
	Question string
	// Beside: asked about together with the session's other calls, in one
	// question; it is added to them instead of replacing them. Not stored.
	Beside    bool
	CreatedAt time.Time
	ExpiresAt time.Time
}

// PutConfirmation stores a pending confirmation, replacing any earlier one for
// the same session: only the most recent question can be answered with "yes".
// Several calls asked about in one question stand side by side (Beside).
func (s *Store) PutConfirmation(ctx context.Context, c Confirmation, ttl time.Duration) error {
	now := s.now()
	c.CreatedAt = now
	c.ExpiresAt = now.Add(ttl)
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if !c.Beside {
			if _, err := tx.ExecContext(ctx, `DELETE FROM confirmations WHERE session_key = ?`, c.SessionKey); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `
INSERT INTO confirmations(id, session_key, tool_name, arguments, summary, question, created_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			c.ID, c.SessionKey, c.ToolName, c.Arguments, c.Summary, c.Question,
			formatTime(c.CreatedAt), formatTime(c.ExpiresAt))
		return err
	})
}

// HasConfirmation says whether a session has a pending confirmation, without
// taking it.
func (s *Store) HasConfirmation(ctx context.Context, sessionKey string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM confirmations WHERE session_key = ? AND expires_at > ?`,
		sessionKey, formatTime(s.now())).Scan(&n)
	return n > 0, err
}

// TakeConfirmations returns and removes the pending confirmations of a
// session, in the order they were asked about; ErrNotFound without one.
// Taking them is destructive on purpose: one approval authorises each call once.
func (s *Store) TakeConfirmations(ctx context.Context, sessionKey string) ([]Confirmation, error) {
	var out []Confirmation
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
SELECT id, session_key, tool_name, arguments, summary, question, created_at, expires_at
FROM confirmations WHERE session_key = ? AND expires_at > ? ORDER BY rowid`, sessionKey, formatTime(s.now()))
		if err != nil {
			return err
		}
		defer rows.Close() // closed again after the loop: one connection, more queries follow
		for rows.Next() {
			var c Confirmation
			var created, expires string
			if err := rows.Scan(&c.ID, &c.SessionKey, &c.ToolName, &c.Arguments, &c.Summary, &c.Question, &created, &expires); err != nil {
				return err
			}
			c.CreatedAt, c.ExpiresAt = parseTime(created), parseTime(expires)
			out = append(out, c)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM confirmations WHERE session_key = ?`, sessionKey)
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// MoveConfirmations gives a session's pending confirmations to another session:
// the turn that asked moved there, and so does the yes that answers it
// (docs/spec/third-party-mark.md).
func (s *Store) MoveConfirmations(ctx context.Context, from, to string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM confirmations WHERE session_key = ?`, from).Scan(&n); err != nil || n == 0 {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM confirmations WHERE session_key = ?`, to); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE confirmations SET session_key = ? WHERE session_key = ?`, to, from)
		return err
	})
}

// ClearConfirmations drops a session's pending confirmation without using it.
func (s *Store) ClearConfirmations(ctx context.Context, sessionKey string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM confirmations WHERE session_key = ?`, sessionKey)
	return err
}

// DeleteKV removes a key; a missing key is not an error.
func (s *Store) DeleteKV(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM kv WHERE key = ?`, key)
	return err
}

// ResetForEval empties every table but the schema's, the key-value
// settings, the connections' tokens and the models' sign-ins: conversations, threads, memory,
// messages, judgements. Only the
// eval runner's own service calls it, between scenarios.
func (s *Store) ResetForEval(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'
		AND name NOT LIKE 'sqlite_%' AND name NOT LIKE '%fts%' AND name NOT IN ('schema_migrations', 'kv', 'oauth_tokens', 'model_sign_ins',
		'schedule_runs', 'languages', 'found_said', 'inbox_read', 'inbox_owners')`)
	if err != nil {
		return err
	}
	defer rows.Close() // closed again after the loop: one connection, more queries follow
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return err
		}
		tables = append(tables, n)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for _, t := range tables {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM "`+t+`"`); err != nil {
			return err
		}
	}
	return nil
}
