package store

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// Companion is a registered companion service (docs/spec/companions.md).
type Companion struct {
	Name    string
	Title   string
	URL     string
	Token   string // Mira passes its page's calls on with it
	TokenID string // the access token that registered it
	// SkillsPage is the path of its skills page under its page; empty for
	// none (docs/spec/companions.md, decision 29).
	SkillsPage string
	// SpeakerURL and SpeakerToken are the speaker recognition it offers
	// (the speaker-id service's API); empty for none (decision 43).
	SpeakerURL, SpeakerToken string
	Updated                  time.Time
}

// PutCompanion keeps a registration of the companion token c.TokenID. The
// name is the token's (docs/spec/companions.md, decision 57): ErrNotFound
// when no registration of that name belongs to it, so nothing is taken over.
func (s *Store) PutCompanion(ctx context.Context, c Companion) error {
	res, err := s.db.ExecContext(ctx, `
UPDATE companions SET title = ?, url = ?, token = ?, skills_page = ?, speaker_url = ?, speaker_token = ?, updated_at = ?
WHERE name = ? AND token_id = ?`,
		c.Title, c.URL, c.Token, c.SkillsPage, c.SpeakerURL, c.SpeakerToken, s.now().Format(timeFormat), c.Name, c.TokenID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

// PairCompanion keeps a new companion token and the registration it belongs
// to, in one transaction (docs/spec/companions.md, decision 53). A companion
// paired before under that name loses its registration and its token; they
// are answered as replaced, so the caller can forget the token.
func (s *Store) PairCompanion(ctx context.Context, t AccessToken, c Companion) (AccessToken, []AccessToken, error) {
	t.ID = strings.ToLower(ulid.Make().String())
	t.Created = s.now()
	c.TokenID = t.ID
	var replaced []AccessToken
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var err error
		if replaced, err = pairedBefore(ctx, tx, c.Name, t.Name); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM companions WHERE name = ?`, c.Name); err != nil {
			return err
		}
		for _, old := range replaced {
			if _, err := tx.ExecContext(ctx, `DELETE FROM companions WHERE token_id = ?`, old.ID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM access_tokens WHERE id = ?`, old.ID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO access_tokens(id, name, kind, hash, prefix, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			t.ID, t.Name, t.Kind, t.Hash, t.Prefix, formatTime(t.Created)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO companions(name, title, url, token, token_id, skills_page, speaker_url, speaker_token, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.Name, c.Title, c.URL, c.Token, c.TokenID, c.SkillsPage, c.SpeakerURL, c.SpeakerToken, s.now().Format(timeFormat))
		return err
	})
	if err != nil {
		return AccessToken{}, nil, err
	}
	return t, replaced, nil
}

// pairedBefore are the tokens a new pairing replaces: the one of the
// registration under that name, and one with the token's name.
func pairedBefore(ctx context.Context, tx *sql.Tx, companion, token string) ([]AccessToken, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT a.id, a.name, a.kind, a.hash, a.prefix, a.created_at FROM access_tokens a
WHERE a.id IN (SELECT token_id FROM companions WHERE name = ?) OR lower(a.name) = lower(?)`, companion, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccessToken
	for rows.Next() {
		var old AccessToken
		var created string
		if err := rows.Scan(&old.ID, &old.Name, &old.Kind, &old.Hash, &old.Prefix, &created); err != nil {
			return nil, err
		}
		old.Created = parseTime(created)
		out = append(out, old)
	}
	return out, rows.Err()
}

// CompanionOfToken is the registration a companion token belongs to;
// ErrNotFound for none.
func (s *Store) CompanionOfToken(ctx context.Context, tokenID string) (Companion, error) {
	all, err := s.Companions(ctx)
	if err != nil {
		return Companion{}, err
	}
	for _, c := range all {
		if c.TokenID == tokenID {
			return c, nil
		}
	}
	return Companion{}, ErrNotFound
}

// Companions are the registered companions, by name.
func (s *Store) Companions(ctx context.Context) ([]Companion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name, title, url, token, token_id, skills_page, speaker_url, speaker_token, updated_at
FROM companions ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Companion
	for rows.Next() {
		var c Companion
		var at string
		if err := rows.Scan(&c.Name, &c.Title, &c.URL, &c.Token, &c.TokenID, &c.SkillsPage, &c.SpeakerURL, &c.SpeakerToken, &at); err != nil {
			return nil, err
		}
		c.Updated, _ = time.Parse(timeFormat, at)
		out = append(out, c)
	}
	return out, rows.Err()
}
