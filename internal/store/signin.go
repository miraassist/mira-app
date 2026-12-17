package store

import (
	"context"
	"database/sql"
)

// GetSignIn is a model's stored subscription sign-in, as written;
// ErrNotFound for none (docs/spec/subscription-sign-in.md).
func (s *Store) GetSignIn(ctx context.Context, model string) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT token FROM model_sign_ins WHERE model = ?`, model).Scan(&v)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return v, err
}

// SetSignIn writes a model's sign-in.
func (s *Store) SetSignIn(ctx context.Context, model, token string) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO model_sign_ins(model, token, updated_at) VALUES (?, ?, ?)
ON CONFLICT(model) DO UPDATE SET token = excluded.token, updated_at = excluded.updated_at`,
		model, token, formatTime(s.now()))
	return err
}

// DeleteSignIn deletes a model's sign-in; none is no error.
func (s *Store) DeleteSignIn(ctx context.Context, model string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM model_sign_ins WHERE model = ?`, model)
	return err
}

// RenameSignIn moves a model's sign-in to its new name; none is no error.
func (s *Store) RenameSignIn(ctx context.Context, from, to string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE model_sign_ins SET model = ? WHERE model = ?`, to, from)
	return err
}
