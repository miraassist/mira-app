package store

import (
	"context"
	"database/sql"
	"errors"
)

// The usage report's state (docs/spec/usage-reports.md): the day's counts in
// usage_counts, the usage id, when the last report went out, and an id still
// to be forgotten at Mira Cloud.
const (
	keyUsageID     = "usage.id"
	keyUsageKey    = "usage.key"
	keyUsageLast   = "usage.last"
	keyUsageForget = "usage.forget"
)

// AddUsage adds one to each name's count of day, in one transaction.
func (s *Store) AddUsage(ctx context.Context, day string, names ...string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		for _, n := range names {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO usage_counts(day, name, count) VALUES (?, ?, 1)
ON CONFLICT(day, name) DO UPDATE SET count = count + 1`, day, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// UsageDays are the kept counts by day and name.
func (s *Store) UsageDays(ctx context.Context) (map[string]map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT day, name, count FROM usage_counts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]int{}
	for rows.Next() {
		var day, name string
		var n int
		if err := rows.Scan(&day, &name, &n); err != nil {
			return nil, err
		}
		if out[day] == nil {
			out[day] = map[string]int{}
		}
		out[day][name] = n
	}
	return out, rows.Err()
}

// DeleteUsageDay drops a day's counts: sent, refused or too old.
func (s *Store) DeleteUsageDay(ctx context.Context, day string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM usage_counts WHERE day = ?`, day)
	return err
}

// UsageID is the usage id, "" when there is none.
func (s *Store) UsageID(ctx context.Context) (string, error) {
	return s.kvOrEmpty(ctx, keyUsageID)
}

// UsageKey is the house's usage key (a seed), "" when there is none.
func (s *Store) UsageKey(ctx context.Context) (string, error) {
	return s.kvOrEmpty(ctx, keyUsageKey)
}

// SetUsage keeps a new usage key and the id derived from it, in one
// transaction: the owner agreed.
func (s *Store) SetUsage(ctx context.Context, id, key string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		for k, v := range map[string]string{keyUsageID: id, keyUsageKey: key} {
			if _, err := tx.ExecContext(ctx, `
INSERT INTO kv(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, formatTime(s.now())); err != nil {
				return err
			}
		}
		return nil
	})
}

// StopUsage deletes the counts, the usage id and key in one transaction
// and, when forget is not empty, keeps it as the id (with its key) to forget
// at Mira Cloud: the owner withdrew.
func (s *Store) StopUsage(ctx context.Context, forget string) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM usage_counts`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM kv WHERE key IN (?, ?, ?)`, keyUsageID, keyUsageKey, keyUsageLast); err != nil {
			return err
		}
		if forget == "" {
			return nil
		}
		_, err := tx.ExecContext(ctx, `
INSERT INTO kv(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			keyUsageForget, forget, formatTime(s.now()))
		return err
	})
}

// UsageLast is when the last report went out, as written; "" for none.
func (s *Store) UsageLast(ctx context.Context) (string, error) {
	return s.kvOrEmpty(ctx, keyUsageLast)
}

// SetUsageLast keeps when the last report went out.
func (s *Store) SetUsageLast(ctx context.Context, at string) error {
	return s.SetKV(ctx, keyUsageLast, at)
}

// UsageForget is the id still to be forgotten at Mira Cloud, with when it
// was withdrawn and its key, as written; "" for none.
func (s *Store) UsageForget(ctx context.Context) (string, error) {
	return s.kvOrEmpty(ctx, keyUsageForget)
}

// UsageForgotten drops the id to forget: Mira Cloud forgot it, or Mira gave
// up.
func (s *Store) UsageForgotten(ctx context.Context) error {
	return s.DeleteKV(ctx, keyUsageForget)
}

func (s *Store) kvOrEmpty(ctx context.Context, key string) (string, error) {
	v, err := s.GetKV(ctx, key)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	return v, err
}
