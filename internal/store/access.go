package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// An access token beside the integration's (docs/spec/access-tokens.md):
// only its hash and first characters are kept. Its roles say what it may
// (docs/spec/permissions.md, decision 16); Companion is the companion it
// belongs to (companions.token_id), read only.
type AccessToken struct {
	ID        string
	Name      string
	Roles     []string
	Hash      string
	Prefix    string
	Created   time.Time
	Companion string
}

// tokenColumns are what a token's queries read, with its companion.
const tokenColumns = `a.id, a.name, a.roles, a.hash, a.prefix, a.created_at, COALESCE(c.name, '')`

const tokenFrom = `FROM access_tokens a LEFT JOIN companions c ON c.token_id = a.id`

// kindOf is what is written into the old column kind for an older build on
// the same database (docs/spec/permissions.md, decision 16): the first role
// it knows, else the first role.
func kindOf(roles []string) string {
	for _, r := range roles {
		if r == "partner" || r == "companion" || r == "inbox" {
			return r
		}
	}
	if len(roles) > 0 {
		return roles[0]
	}
	return ""
}

// joinRoles keeps roles as one column.
func joinRoles(roles []string) string { return strings.Join(roles, ",") }

func splitRoles(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// scanToken reads one row of tokenColumns.
func scanToken(sc interface{ Scan(...any) error }) (AccessToken, error) {
	var t AccessToken
	var roles, created string
	if err := sc.Scan(&t.ID, &t.Name, &roles, &t.Hash, &t.Prefix, &created, &t.Companion); err != nil {
		return AccessToken{}, err
	}
	t.Roles, t.Created = splitRoles(roles), parseTime(created)
	return t, nil
}

// ErrNameTaken is returned when an access token of that name exists.
var ErrNameTaken = errors.New("name taken")

// AddAccessToken stores a token's hash under a new name; ErrNameTaken for a
// name in use, whatever its case.
func (s *Store) AddAccessToken(ctx context.Context, name string, roles []string, hash, prefix string) (AccessToken, error) {
	t := AccessToken{ID: strings.ToLower(ulid.Make().String()), Name: name, Roles: roles, Hash: hash, Prefix: prefix,
		Created: s.now()}
	// A name is taken regardless of upper and lower case ("Test", "test").
	have, err := s.AccessTokens(ctx)
	if err != nil {
		return AccessToken{}, err
	}
	for _, h := range have {
		if strings.EqualFold(h.Name, name) {
			return AccessToken{}, ErrNameTaken
		}
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO access_tokens(id, name, kind, roles, hash, prefix, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, kindOf(t.Roles), joinRoles(t.Roles), t.Hash, t.Prefix, formatTime(t.Created))
	return t, err
}

// AccessTokens lists the stored tokens, oldest first.
func (s *Store) AccessTokens(ctx context.Context) ([]AccessToken, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+tokenColumns+` `+tokenFrom+` ORDER BY a.created_at, a.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccessToken
	for rows.Next() {
		t, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DeleteAccessToken removes a token; ErrNotFound for an unknown id. Its
// activity stays until it ages out. A companion token's registration goes
// with it, in the same transaction (docs/spec/companions.md, decision 56).
func (s *Store) DeleteAccessToken(ctx context.Context, id string) (AccessToken, error) {
	var t AccessToken
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var err error
		t, err = scanToken(tx.QueryRowContext(ctx, `SELECT `+tokenColumns+` `+tokenFrom+` WHERE a.id = ?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM companions WHERE token_id = ?`, id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM access_tokens WHERE id = ?`, id)
		return err
	})
	if err != nil {
		return AccessToken{}, err
	}
	return t, nil
}

// AccessCall is one call of a partner token.
type AccessCall struct {
	TokenID     string    `json:"-"`
	TokenName   string    `json:"token"`
	PartnerUser string    `json:"partner_user"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	Status      int       `json:"status"`
	At          time.Time `json:"at"`
}

// RecordAccessCall keeps one call of a partner token.
func (s *Store) RecordAccessCall(ctx context.Context, c AccessCall) error {
	if c.At.IsZero() {
		c.At = s.now()
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO access_log(token_id, token_name, partner_user, method, path, status, at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.TokenID, c.TokenName, c.PartnerUser, c.Method, c.Path, c.Status, formatTime(c.At))
	return err
}

// AccessCalls lists a token's calls, newest first, a page of limit from offset.
func (s *Store) AccessCalls(ctx context.Context, tokenID string, limit, offset int) ([]AccessCall, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT token_id, token_name, partner_user, method, path, status, at FROM access_log
WHERE token_id = ? ORDER BY at DESC, id DESC LIMIT ? OFFSET ?`, tokenID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccessCall
	for rows.Next() {
		var c AccessCall
		var at string
		if err := rows.Scan(&c.TokenID, &c.TokenName, &c.PartnerUser, &c.Method, &c.Path, &c.Status, &at); err != nil {
			return nil, err
		}
		c.At = parseTime(at)
		out = append(out, c)
	}
	return out, rows.Err()
}
