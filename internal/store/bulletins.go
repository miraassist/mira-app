package store

import "context"

// The bulletins an admin dismissed on Mira's page, per Home Assistant user
// (docs/spec/bulletins.md, decision 12). "" is the page on its own, with the
// service's token.

// DismissBulletin remembers that the user dismissed the bulletin; again keeps
// one row.
func (s *Store) DismissBulletin(ctx context.Context, user, id string) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO bulletin_dismissals(ha_user, bulletin, dismissed_at) VALUES (?, ?, ?)
ON CONFLICT(ha_user, bulletin) DO NOTHING`, user, id, formatTime(s.now()))
	return err
}

// DismissedBulletins are the ids of the bulletins the user dismissed.
func (s *Store) DismissedBulletins(ctx context.Context, user string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT bulletin FROM bulletin_dismissals WHERE ha_user = ?`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
