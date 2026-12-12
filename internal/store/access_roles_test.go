package store_test

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// PM-04 A token's kind becomes its roles and its companion
func TestPM04_ATokensKindBecomesItsRolesAndItsCompanion(t *testing.T) {
	// Given a partner token and the companion token of the companion pro, made before this step
	ctx := context.Background()
	path := storetest.Path(t)
	st, err := store.Open(ctx, store.Options{Path: path, Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	db := st.DB()
	for _, stmt := range []string{
		`DELETE FROM schema_migrations WHERE name = '0046_access_token_roles'`,
		`DROP TABLE access_tokens`,
		`CREATE TABLE access_tokens (id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE, kind TEXT NOT NULL,
		 hash TEXT NOT NULL UNIQUE, prefix TEXT NOT NULL, created_at TEXT NOT NULL)`,
		`INSERT INTO access_tokens VALUES ('p1', 'Elektro Meier', 'partner', 'h1', 'mira_p_abc', '2026-11-16T10:00:00Z')`,
		`INSERT INTO access_tokens VALUES ('c1', 'companion:pro', 'companion', 'h2', 'mira_c_abc', '2026-11-20T10:00:00Z')`,
		`INSERT INTO access_tokens VALUES ('c2', 'companion:gone', 'companion', 'h3', 'mira_c_def', '2026-11-21T10:00:00Z')`,
		`INSERT INTO access_tokens VALUES ('x1', 'Seltsam', 'robot', 'h4', 'mira_p_xyz', '2026-11-22T10:00:00Z')`,
		`INSERT INTO companions(name, title, url, token, token_id, updated_at) VALUES ('pro', 'Pro', 'http://pro', 't', 'c1', '2026-11-20T10:00:00Z')`,
	} {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	st.Close()
	// When the table of tokens is migrated
	st, err = store.Open(ctx, store.Options{Path: path, Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tokens, err := st.AccessTokens(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Then the first has the role partner, the second the role companion and the link to pro, and no row has a kind
	got := map[string]store.AccessToken{}
	for _, tk := range tokens {
		got[tk.ID] = tk
	}
	if r := got["p1"]; len(r.Roles) != 1 || r.Roles[0] != "partner" || r.Companion != "" {
		t.Errorf("partner %+v", r)
	}
	if r := got["c1"]; len(r.Roles) != 1 || r.Roles[0] != "companion" || r.Companion != "pro" {
		t.Errorf("companion %+v", r)
	}
	// PM-06: the odd rows keep what the spec says (their log lines: internal/access)
	if r := got["c2"]; len(r.Roles) != 1 || r.Roles[0] != "companion" || r.Companion != "" {
		t.Errorf("companion without registration %+v", r)
	}
	if r := got["x1"]; len(r.Roles) != 0 {
		t.Errorf("unknown kind %+v", r)
	}
	var kinds int
	if err := st.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('access_tokens') WHERE name = 'kind'`).Scan(&kinds); err != nil || kinds != 0 {
		t.Errorf("the column kind is still there (%d, %v)", kinds, err)
	}
}
