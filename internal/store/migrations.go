package store

import (
	"context"
	"database/sql"
	"fmt"
)

// migration is one forward-only schema step. Never edit a shipped statement;
// append a new migration instead. fn, if set, runs after stmt in the same
// transaction: for rows that need Go to be carried over.
type migration struct {
	name string
	stmt string
	fn   func(ctx context.Context, tx *sql.Tx) error
}

var migrations = []migration{
	{
		name: "0001_sessions",
		stmt: `
CREATE TABLE sessions (
    key             TEXT PRIMARY KEY,
    channel         TEXT NOT NULL,
    conversation_id TEXT NOT NULL DEFAULT '',
    device_id       TEXT NOT NULL DEFAULT '',
    area_id         TEXT NOT NULL DEFAULT '',
    language        TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    expires_at      TEXT NOT NULL
);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);

CREATE TABLE messages (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    session_key TEXT NOT NULL REFERENCES sessions(key) ON DELETE CASCADE,
    seq         INTEGER NOT NULL,
    role        TEXT NOT NULL,
    content     TEXT NOT NULL DEFAULT '',
    tool_calls  TEXT NOT NULL DEFAULT '',
    tool_call_id TEXT NOT NULL DEFAULT '',
    name        TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    UNIQUE(session_key, seq)
);
CREATE INDEX idx_messages_session ON messages(session_key, seq);
`,
	},
	{
		name: "0002_memory",
		stmt: `
CREATE TABLE memory_facts (
    id         TEXT PRIMARY KEY,
    text       TEXT NOT NULL,
    tags       TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE VIRTUAL TABLE memory_facts_fts USING fts5(
    text, tags, content='memory_facts', content_rowid='rowid'
);
CREATE TRIGGER memory_facts_ai AFTER INSERT ON memory_facts BEGIN
    INSERT INTO memory_facts_fts(rowid, text, tags) VALUES (new.rowid, new.text, new.tags);
END;
CREATE TRIGGER memory_facts_ad AFTER DELETE ON memory_facts BEGIN
    INSERT INTO memory_facts_fts(memory_facts_fts, rowid, text, tags)
        VALUES ('delete', old.rowid, old.text, old.tags);
END;
CREATE TRIGGER memory_facts_au AFTER UPDATE ON memory_facts BEGIN
    INSERT INTO memory_facts_fts(memory_facts_fts, rowid, text, tags)
        VALUES ('delete', old.rowid, old.text, old.tags);
    INSERT INTO memory_facts_fts(rowid, text, tags) VALUES (new.rowid, new.text, new.tags);
END;

CREATE TABLE memory_profile (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    text       TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);
`,
	},
	{
		name: "0003_notices",
		stmt: `
CREATE TABLE notices (
    id            TEXT PRIMARY KEY,
    source        TEXT NOT NULL,
    dedupe_key    TEXT NOT NULL DEFAULT '',
    importance    INTEGER NOT NULL DEFAULT 0,
    audience      TEXT NOT NULL DEFAULT 'household',
    spoken        TEXT NOT NULL,
    details       TEXT NOT NULL DEFAULT '',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    expires_at    TEXT NOT NULL,
    state         TEXT NOT NULL DEFAULT 'pending',
    delivered_via TEXT NOT NULL DEFAULT '',
    delivered_at  TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_notices_state ON notices(state, importance DESC, created_at);
CREATE UNIQUE INDEX idx_notices_open_dedupe
    ON notices(dedupe_key) WHERE dedupe_key <> '' AND state IN ('pending', 'delivered');

CREATE TABLE announcements (
    id         TEXT PRIMARY KEY,
    device_id  TEXT NOT NULL DEFAULT '',
    area_id    TEXT NOT NULL DEFAULT '',
    channel    TEXT NOT NULL,
    notice_ids TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE INDEX idx_announcements_device ON announcements(device_id, created_at DESC);
`,
	},
	{
		name: "0004_kv",
		stmt: `
CREATE TABLE kv (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
`,
	},
	{
		name: "0005_confirmations",
		stmt: `
CREATE TABLE confirmations (
    id          TEXT PRIMARY KEY,
    session_key TEXT NOT NULL,
    tool_name   TEXT NOT NULL,
    arguments   TEXT NOT NULL,
    summary     TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    expires_at  TEXT NOT NULL
);
CREATE INDEX idx_confirmations_session ON confirmations(session_key, created_at DESC);
`,
	},
	{
		name: "0006_notice_confidentiality",
		stmt: `
ALTER TABLE notices ADD COLUMN confidentiality TEXT NOT NULL DEFAULT 'normal';
`,
	},
	{
		name: "0007_reminders",
		stmt: `
CREATE TABLE reminders (
	id          TEXT PRIMARY KEY,
	due_at      TEXT NOT NULL,
	text        TEXT NOT NULL,
	audience    TEXT NOT NULL DEFAULT 'household',
	area_id     TEXT NOT NULL DEFAULT '',
	session_key TEXT NOT NULL DEFAULT '',
	state       TEXT NOT NULL DEFAULT 'pending',
	attempts    INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
CREATE INDEX reminders_due ON reminders(state, due_at);
`,
	},
	{
		name: "0008_tasks",
		stmt: `
CREATE TABLE tasks (
	id          TEXT PRIMARY KEY,
	goal        TEXT NOT NULL,
	title       TEXT NOT NULL,
	summary     TEXT NOT NULL DEFAULT '',
	plan        TEXT NOT NULL,
	state       TEXT NOT NULL DEFAULT 'proposed',
	session_key TEXT NOT NULL DEFAULT '',
	last_alert  TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);
`,
	},
	{
		name: "0009_task_origin",
		stmt: `ALTER TABLE tasks ADD COLUMN origin TEXT NOT NULL DEFAULT '';`,
	},
	{
		// Tasks are Home Assistant automations now: the old plans go (test
		// data only), and every judgement Mira makes for them is logged.
		name: "0010_assessments",
		stmt: `
DELETE FROM tasks;
CREATE TABLE assessments (
	id          TEXT PRIMARY KEY,
	task        TEXT NOT NULL,
	kind        TEXT NOT NULL,
	goal        TEXT NOT NULL,
	input       TEXT NOT NULL DEFAULT '',
	importance  INTEGER NOT NULL DEFAULT 0,
	answer      INTEGER NOT NULL DEFAULT 0,
	spoken      TEXT NOT NULL DEFAULT '',
	notice_id   TEXT NOT NULL DEFAULT '',
	dry_run     INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL
);
CREATE INDEX assessments_task ON assessments(task, created_at);
`,
	},
	{
		// Threads ("Vorgänge") hold a concern across several turns (task
		// planning with questions and a yes); turns and notices point to
		// theirs. Task proposals now live in their thread.
		name: "0011_threads",
		stmt: `
CREATE TABLE threads (
	id          TEXT PRIMARY KEY,
	target      TEXT NOT NULL,
	place       TEXT NOT NULL,
	state       TEXT NOT NULL,
	request     TEXT NOT NULL DEFAULT '',
	fields      TEXT NOT NULL DEFAULT '{}',
	log         TEXT NOT NULL DEFAULT '[]',
	content     TEXT NOT NULL DEFAULT '{}',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	expires_at  TEXT NOT NULL
);
CREATE INDEX threads_place ON threads(place, state);
ALTER TABLE sessions ADD COLUMN thread_id TEXT NOT NULL DEFAULT '';
ALTER TABLE notices ADD COLUMN thread_id TEXT NOT NULL DEFAULT '';
DROP TABLE tasks;
`,
	},
	{
		// Memory has an owner: the house or a person. Who wrote a fact is
		// its author. There is one profile per owner; threads know whose
		// they are.
		name: "0012_memory_owner",
		stmt: `
ALTER TABLE memory_facts ADD COLUMN owner TEXT NOT NULL DEFAULT 'house';
ALTER TABLE memory_facts ADD COLUMN author TEXT NOT NULL DEFAULT '';
CREATE INDEX memory_facts_owner ON memory_facts(owner);
CREATE TABLE memory_profiles (
    owner      TEXT PRIMARY KEY,
    text       TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL
);
INSERT INTO memory_profiles(owner, text, updated_at) SELECT 'house', text, updated_at FROM memory_profile;
DROP TABLE memory_profile;
ALTER TABLE threads ADD COLUMN person TEXT NOT NULL DEFAULT '';
`,
	},
	{
		// Notices become messages (docs/spec/messages.md): a sender and a
		// receiver ("house" or a person). The session transcripts, which
		// had the name, are chat messages now.
		name: "0013_messages",
		stmt: `
ALTER TABLE messages RENAME TO chat_messages;
ALTER TABLE notices RENAME TO messages;
ALTER TABLE messages RENAME COLUMN audience TO receiver;
ALTER TABLE messages ADD COLUMN sender TEXT NOT NULL DEFAULT '';
UPDATE messages SET receiver = 'house' WHERE receiver = 'household';
ALTER TABLE announcements RENAME COLUMN notice_ids TO message_ids;
ALTER TABLE assessments RENAME COLUMN notice_id TO message_id;
ALTER TABLE reminders RENAME COLUMN audience TO receiver;
UPDATE reminders SET receiver = 'house' WHERE receiver = 'household';
`,
	},
	{
		// Reminders are messages with a delivery time (scheduled until
		// then); their own table goes.
		name: "0014_scheduled_messages",
		stmt: `
ALTER TABLE messages ADD COLUMN deliver_at TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN area_id TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN session_key TEXT NOT NULL DEFAULT '';
ALTER TABLE messages ADD COLUMN attempts INTEGER NOT NULL DEFAULT 0;
INSERT INTO messages(id, source, dedupe_key, importance, receiver, spoken, details, created_at, updated_at,
                     expires_at, state, delivered_via, delivered_at, confidentiality, thread_id, sender,
                     deliver_at, area_id, session_key, attempts)
SELECT id, 'reminder', '', 2, receiver, text, '', created_at, updated_at, '', 'scheduled', '', '', 'normal', '', '',
       due_at, area_id, session_key, attempts
FROM reminders WHERE state = 'pending';
DROP TABLE reminders;
CREATE INDEX idx_messages_scheduled ON messages(state, deliver_at);
`,
	},
	{
		// The room a message was left in, so it does not wait there for
		// whoever left it (notifier.own_message_hold).
		name: "0015_message_origin_area",
		stmt: `
ALTER TABLE messages ADD COLUMN origin_area TEXT NOT NULL DEFAULT '';
`,
	},
	{
		// A thread is changed only if nobody changed it since it was read
		// (docs/spec/agents.md, Shared state). Agents' asynchronous runs
		// are stored, with what each round added, so they survive a restart.
		name: "0016_agent_runs",
		stmt: `
ALTER TABLE threads ADD COLUMN version INTEGER NOT NULL DEFAULT 0;
CREATE TABLE agent_runs (
	call_id     TEXT PRIMARY KEY,
	parent_id   TEXT NOT NULL DEFAULT '',
	agent       TEXT NOT NULL,
	status      TEXT NOT NULL,
	call        TEXT NOT NULL DEFAULT '{}',
	input       TEXT NOT NULL DEFAULT '',
	output      TEXT NOT NULL DEFAULT '',
	error       TEXT NOT NULL DEFAULT '',
	started_at  TEXT NOT NULL,
	deadline    TEXT NOT NULL,
	ended_at    TEXT NOT NULL DEFAULT ''
);
CREATE INDEX agent_runs_status ON agent_runs(status, ended_at);
CREATE TABLE agent_run_steps (
	call_id  TEXT NOT NULL,
	seq      INTEGER NOT NULL,
	kind     TEXT NOT NULL,
	body     TEXT NOT NULL,
	PRIMARY KEY (call_id, seq)
);
`,
	},
	{
		// Agents fill a thread's fields (docs/spec/agents.md, Continuation):
		// the thread keeps their call ids by field; a run record keeps
		// whether the run read third-party text, for a foreign plan.
		name: "0017_thread_calls",
		stmt: `
ALTER TABLE threads ADD COLUMN calls TEXT NOT NULL DEFAULT '{}';
ALTER TABLE agent_runs ADD COLUMN foreign_text INTEGER NOT NULL DEFAULT 0;
`,
	},
	{
		// What a run cost, for the run view on Mira's page.
		name: "0018_agent_run_usage",
		stmt: `
ALTER TABLE agent_runs ADD COLUMN model TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_runs ADD COLUMN model_calls INTEGER NOT NULL DEFAULT 0;
ALTER TABLE agent_runs ADD COLUMN prompt_tokens INTEGER NOT NULL DEFAULT 0;
ALTER TABLE agent_runs ADD COLUMN completion_tokens INTEGER NOT NULL DEFAULT 0;
`,
	},
	{
		// The skills a conversation opened that bring an MCP server: their
		// tools stay with the conversation (docs/spec/skill-mcp.md).
		name: "0019_session_skills",
		stmt: `
ALTER TABLE sessions ADD COLUMN skills TEXT NOT NULL DEFAULT '[]';
`,
	},
	{
		// The satellite's area a thread began at: its messages are spoken
		// there, where the user is, even when it belongs to a person
		// (docs/spec/threads.md).
		name: "0020_thread_area",
		stmt: `
ALTER TABLE threads ADD COLUMN area TEXT NOT NULL DEFAULT '';
`,
	},
	{
		// Memory search by parts of words (docs/todo C6): the trigram
		// tokenizer finds "Kalender" in "Standardkalender" and, with the
		// endings taken off the query (ftsQuery), "Kalenders" in "Kalender".
		// The triggers name the table and keep working; the index is
		// rebuilt from the facts.
		name: "0021_memory_trigram",
		stmt: `
DROP TABLE memory_facts_fts;
CREATE VIRTUAL TABLE memory_facts_fts USING fts5(
    text, tags, content='memory_facts', content_rowid='rowid', tokenize='trigram remove_diacritics 1'
);
INSERT INTO memory_facts_fts(memory_facts_fts) VALUES ('rebuild');
`,
	},
	{
		// An announcement may name its thread directly (the answering
		// machine's "Nächste …"), without a message of the thread.
		name: "0022_announcement_thread",
		stmt: `ALTER TABLE announcements ADD COLUMN thread_id TEXT NOT NULL DEFAULT '';`,
	},
	{
		// The last delivery to an area is asked on every motion
		// (LastDeliveryToArea); it was a scan of the whole table.
		name: "0023_announcements_area",
		stmt: `CREATE INDEX idx_announcements_area ON announcements(area_id, created_at DESC);`,
	},
	{
		// The satellite's device a message or thread was asked at: in a room
		// with several satellites, what comes later is spoken there
		// (docs/spec/satellites-rooms.md).
		name: "0024_origin_device",
		stmt: `
ALTER TABLE messages ADD COLUMN origin_device TEXT NOT NULL DEFAULT '';
ALTER TABLE threads ADD COLUMN device TEXT NOT NULL DEFAULT '';
`,
	},
	{
		// A skill's connection: its tokens as one JSON value, sealed like the
		// secrets file (docs/spec/oauth.md, decision 2).
		name: "0025_oauth_tokens",
		stmt: `
CREATE TABLE oauth_tokens (
    skill      TEXT PRIMARY KEY,
    token      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
`,
	},
	{
		// When a failed private delivery is tried next (docs/spec/retry.md,
		// row 1); '' for none.
		name: "0026_messages_retry_at",
		stmt: `ALTER TABLE messages ADD COLUMN retry_at TEXT NOT NULL DEFAULT '';`,
	},
	{
		// Kinds of messages (docs/spec/messages.md, Kinds of messages): a
		// message is a container of entries; its row keeps what is read
		// most (text, importance, expiry), worked out from its entries.
		// Threads of the house, and a thread's own expiry set by who started
		// it (deadline; '' for its type's timeout).
		name: "0027_message_kinds",
		stmt: `
ALTER TABLE messages ADD COLUMN kind TEXT NOT NULL DEFAULT '';
CREATE TABLE message_entries (
    id              TEXT PRIMARY KEY,
    message_id      TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    text            TEXT NOT NULL,
    details         TEXT NOT NULL DEFAULT '',
    sender          TEXT NOT NULL DEFAULT '',
    source          TEXT NOT NULL DEFAULT '',
    importance      INTEGER NOT NULL DEFAULT 0,
    expires_at      TEXT NOT NULL DEFAULT '',
    dedupe_key      TEXT NOT NULL DEFAULT '',
    thread_id       TEXT NOT NULL DEFAULT '',
    origin_area     TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL
);
CREATE INDEX idx_message_entries_message ON message_entries(message_id);
CREATE INDEX idx_message_entries_thread ON message_entries(thread_id);
CREATE INDEX idx_message_entries_key ON message_entries(dedupe_key);
CREATE INDEX idx_messages_kind ON messages(kind, receiver, state);
ALTER TABLE threads ADD COLUMN deadline TEXT NOT NULL DEFAULT '';
`,
	},
	{
		// The automations Mira created herself, tasks and timers: she deletes
		// only these (docs/spec/hacs-default.md, decision 7).
		name: "0028_own_automations",
		stmt: `
CREATE TABLE own_automations (
    id         TEXT PRIMARY KEY,
    kind       TEXT NOT NULL,
    created_at TEXT NOT NULL
);`,
	},
	{
		// Keys no code reads any more (docs/spec/kv-cleanup.md, step 1).
		name: "0029_kv_dead_keys",
		stmt: `
DELETE FROM kv WHERE key GLOB 'ui_config:*' OR key = 'ui_managed_by_ha' OR key = 'telegram.offset'
    OR key GLOB 'feed_seen:*';`,
	},
	{
		// The lists that were kept as keys of kv get tables; their rows are
		// carried over (docs/spec/kv-cleanup.md, step 2).
		name: "0030_kv_tables",
		stmt: `
CREATE TABLE schedule_runs (
    skill      TEXT NOT NULL,
    schedule   TEXT NOT NULL,
    person     TEXT NOT NULL DEFAULT '',
    started_at TEXT NOT NULL,
    ended_at   TEXT NOT NULL,
    status     TEXT NOT NULL,
    text       TEXT NOT NULL DEFAULT '',
    error      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (skill, schedule, person)
);
CREATE TABLE languages (
    scope      TEXT NOT NULL,
    id         TEXT NOT NULL DEFAULT '',
    language   TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    PRIMARY KEY (scope, id)
);
CREATE TABLE found_said (
    key     TEXT PRIMARY KEY,
    name    TEXT NOT NULL,
    said_at TEXT NOT NULL
);
CREATE TABLE inbox_read (
    entry   TEXT NOT NULL,
    hash    TEXT NOT NULL,
    read_at TEXT NOT NULL,
    PRIMARY KEY (entry, hash)
);
CREATE TABLE inbox_owners (
    owner TEXT PRIMARY KEY,
    user  TEXT NOT NULL
);`,
		fn: carryOverKV,
	},
	{
		// The devices whose watch the user declined, per blueprint
		// (docs/spec/device-watch.md, decision 21).
		name: "0031_watch_declined",
		stmt: `
CREATE TABLE watch_declined (
    entity_id   TEXT NOT NULL,
    blueprint   TEXT NOT NULL,
    declined_at TEXT NOT NULL,
    PRIMARY KEY (entity_id, blueprint)
);`,
	},
	{
		// A remote agent's call (docs/spec/remote-agents.md): its task, the
		// push token, the state taken, so a restart asks the task once.
		name: "0032_agent_run_remote",
		stmt: `ALTER TABLE agent_runs ADD COLUMN remote TEXT NOT NULL DEFAULT '';`,
	},
	{
		// Where a thread started by code comes from (docs/spec/threads.md,
		// Started by code): the inbox's document or mail.
		name: "0033_thread_source",
		stmt: `ALTER TABLE threads ADD COLUMN source TEXT NOT NULL DEFAULT '';`,
	},
	{
		// Named access tokens beside the integration's, stored as a hash, and
		// what a partner token did (docs/spec/access-tokens.md).
		name: "0034_access_tokens",
		stmt: `
CREATE TABLE access_tokens (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    kind       TEXT NOT NULL,
    hash       TEXT NOT NULL UNIQUE,
    prefix     TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE access_log (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    token_id     TEXT NOT NULL,
    token_name   TEXT NOT NULL,
    partner_user TEXT NOT NULL DEFAULT '',
    method       TEXT NOT NULL,
    path         TEXT NOT NULL,
    status       INTEGER NOT NULL,
    at           TEXT NOT NULL
);
CREATE INDEX idx_access_log_token ON access_log(token_id, at);`,
	},
	{
		// The thread's history (docs/spec/thread-history.md): who took part
		// in a thread (their own history's key), and which conversation of
		// Home Assistant (or chat) runs in it.
		name: "0035_thread_history",
		stmt: `
ALTER TABLE threads ADD COLUMN participants TEXT NOT NULL DEFAULT '[]';
CREATE TABLE thread_conversations (
    channel         TEXT NOT NULL,
    conversation_id TEXT NOT NULL,
    thread_id       TEXT NOT NULL,
    linked_at       TEXT NOT NULL,
    PRIMARY KEY (channel, conversation_id)
);
CREATE INDEX idx_thread_conversations_thread ON thread_conversations(thread_id);`,
	},
	{
		// Companion services (docs/spec/companions.md): who registered
		// itself, where it is, and the token Mira passes its page's calls on
		// with.
		name: "0036_companions",
		stmt: `
CREATE TABLE companions (
    name       TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    url        TEXT NOT NULL,
    token      TEXT NOT NULL,
    token_id   TEXT NOT NULL,
    updated_at TEXT NOT NULL
);`,
	},
	{
		// A companion's skills page (docs/spec/companions.md, decision 29):
		// a path under its page; empty for none.
		name: "0037_companion_skills_page",
		stmt: `ALTER TABLE companions ADD COLUMN skills_page TEXT NOT NULL DEFAULT '';`,
	},
	{
		// The speaker recognition a companion offers (docs/spec/companions.md,
		// decision 43): its address and token; empty for none.
		name: "0038_companion_speaker_id",
		stmt: `
ALTER TABLE companions ADD COLUMN speaker_url TEXT NOT NULL DEFAULT '';
ALTER TABLE companions ADD COLUMN speaker_token TEXT NOT NULL DEFAULT '';`,
	}, {
		// A resting thread (docs/spec/threads.md, Resting threads;
		// docs/spec/deadlines.md): not shown waiting until this time; ''
		// for a thread that does not rest.
		name: "0039_thread_rests_until",
		stmt: `ALTER TABLE threads ADD COLUMN rests_until TEXT NOT NULL DEFAULT '';`,
	}, {
		// Mira's own switchings (docs/spec/routines.md, decision 10): what
		// Home Assistant does not know, who asked Mira to switch.
		name: "0040_user_actions",
		stmt: `
CREATE TABLE user_actions (
    id        INTEGER PRIMARY KEY,
    at        TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    action    TEXT NOT NULL,
    person    TEXT NOT NULL DEFAULT '',
    area      TEXT NOT NULL DEFAULT '',
    channel   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_user_actions_entity_at ON user_actions(entity_id, at);
CREATE INDEX idx_user_actions_at ON user_actions(at);`,
	}, {
		// The routines the nightly job's model found (docs/spec/routines.md,
		// decision 15): one row per routine key, its draft as the model wrote
		// it, its offer with its thread and switched-off task, the answer.
		name: "0041_routines",
		stmt: `
CREATE TABLE routines (
    key        TEXT PRIMARY KEY,
    entity     TEXT NOT NULL,
    action     TEXT NOT NULL,
    person     TEXT NOT NULL DEFAULT '',
    draft      TEXT NOT NULL,
    found_at   TEXT NOT NULL,
    offered_at TEXT NOT NULL DEFAULT '',
    thread     TEXT NOT NULL DEFAULT '',
    automation TEXT NOT NULL DEFAULT '',
    answer     TEXT NOT NULL DEFAULT ''
);`,
	}, {
		// The learning log (docs/spec/getting-to-know.md, decision 11): what
		// Mira learns from, kept only until a learning run has read it, 24
		// hours at most. source is "turn" for now.
		name: "0042_learning_log",
		stmt: `
CREATE TABLE learning_log (
    id      INTEGER PRIMARY KEY,
    at      TEXT NOT NULL,
    person  TEXT NOT NULL,
    source  TEXT NOT NULL,
    channel TEXT NOT NULL DEFAULT '',
    area    TEXT NOT NULL DEFAULT '',
    said    TEXT NOT NULL DEFAULT '',
    answer  TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_learning_log_person ON learning_log(person, id);`,
	}, {
		// A fact's certainty (docs/spec/getting-to-know.md, decision 16):
		// every fact so far is certain; Mira's presumptions are presumed.
		name: "0043_fact_certainty",
		stmt: `ALTER TABLE memory_facts ADD COLUMN certainty TEXT NOT NULL DEFAULT 'certain';`,
	}, {
		// Talking points (docs/spec/getting-to-know.md, decisions 5 to 7):
		// what Mira wants to bring up once with a person, from when until
		// when, kept by the learning run; the same line for the same person
		// replaces the one before. And one row per person for getting to
		// know: when the first run after switching on was made, and the two
		// switches of decision 23.
		name: "0044_talking_points",
		stmt: `
CREATE TABLE talking_points (
    id         TEXT PRIMARY KEY,
    person     TEXT NOT NULL,
    line       TEXT NOT NULL,
    source     TEXT NOT NULL,
    about      TEXT NOT NULL DEFAULT '',
    due_from   TEXT NOT NULL,
    due_until  TEXT NOT NULL,
    raised_at  TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE (person, line)
);
CREATE INDEX idx_talking_points_person ON talking_points(person, due_from);
CREATE TABLE getting_to_know (
    person       TEXT PRIMARY KEY,
    first_run_at TEXT NOT NULL DEFAULT '',
    quiet_since  TEXT NOT NULL DEFAULT '',
    learning_off TEXT NOT NULL DEFAULT ''
);`,
	}, {
		// What Mira did in a turn, for the learning (docs/spec/getting-to-know.md,
		// decision 30): its successful calls that are not read-only.
		name: "0045_learning_log_did",
		stmt: `ALTER TABLE learning_log ADD COLUMN did TEXT NOT NULL DEFAULT '';`,
	}, {
		// A token's kind becomes its roles (docs/spec/permissions.md,
		// decision 16): partner and companion become the roles of the same
		// name; an unknown kind becomes no role. The companion a token
		// belongs to stays where it is (companions.token_id). kind stays,
		// written and no longer read, so an older build on this database
		// keeps working; it goes after the release that no longer reads it.
		name: "0046_access_token_roles",
		stmt: `
ALTER TABLE access_tokens ADD COLUMN roles TEXT NOT NULL DEFAULT '';
UPDATE access_tokens SET roles = kind WHERE kind IN ('partner', 'companion');`,
	},
	{
		// The day's counts of the usage report (docs/spec/usage-reports.md):
		// written only while the owner agreed, deleted once a day is sent.
		name: "0047_usage_counts",
		stmt: `
CREATE TABLE usage_counts (
    day   TEXT NOT NULL,
    name  TEXT NOT NULL,
    count INTEGER NOT NULL,
    PRIMARY KEY (day, name)
);`,
	},
	{
		// A model's subscription sign-in: its tokens as one JSON value,
		// sealed like the secrets file (docs/spec/subscription-sign-in.md).
		name: "0048_model_sign_ins",
		stmt: `
CREATE TABLE model_sign_ins (
    model      TEXT PRIMARY KEY,
    token      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);`,
	},
	{
		// The bulletins an admin dismissed on Mira's page, per HA user
		// (docs/spec/bulletins.md, decision 12).
		name: "0049_bulletin_dismissals",
		stmt: `
CREATE TABLE bulletin_dismissals (
    ha_user      TEXT NOT NULL,
    bulletin     TEXT NOT NULL,
    dismissed_at TEXT NOT NULL,
    PRIMARY KEY (ha_user, bulletin)
);`,
	},
	{
		// Whom a message of a history belongs to and who spoke a user
		// message (docs/spec/context-history.md, decisions 7, 18).
		name: "0050_chat_owner",
		stmt: `
ALTER TABLE chat_messages ADD COLUMN owner TEXT NOT NULL DEFAULT '';
ALTER TABLE chat_messages ADD COLUMN speaker TEXT NOT NULL DEFAULT '';`,
	},
	{
		// The model usage: what the calls of each model entry used, per
		// local day (docs/spec/model-usage.md).
		name: "0051_model_usage",
		stmt: `
CREATE TABLE model_usage (
    day        TEXT NOT NULL,
    entry      TEXT NOT NULL,
    model      TEXT NOT NULL,
    calls      INTEGER NOT NULL DEFAULT 0,
    prompt     INTEGER NOT NULL DEFAULT 0,
    cached     INTEGER NOT NULL DEFAULT 0,
    completion INTEGER NOT NULL DEFAULT 0,
    no_usage   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (day, entry, model)
);`,
	},
	{
		// The third-party mark (docs/spec/third-party-mark.md): on the
		// messages of a turn into which third-party text came, on a thread
		// and on a message with its entries; and the question Mira's code
		// asked for a pending confirmation.
		name: "0052_third_party_mark",
		stmt: `
ALTER TABLE chat_messages ADD COLUMN foreign_text INTEGER NOT NULL DEFAULT 0;
ALTER TABLE threads ADD COLUMN foreign_text INTEGER NOT NULL DEFAULT 0;
ALTER TABLE messages ADD COLUMN foreign_text INTEGER NOT NULL DEFAULT 0;
ALTER TABLE message_entries ADD COLUMN foreign_text INTEGER NOT NULL DEFAULT 0;
ALTER TABLE confirmations ADD COLUMN question TEXT NOT NULL DEFAULT '';`,
	},
	{
		// The known addresses of a thread's text
		// (docs/spec/third-party-mark.md, Addresses).
		name: "0053_thread_addresses",
		stmt: `ALTER TABLE threads ADD COLUMN addresses TEXT NOT NULL DEFAULT '[]';`,
	},
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS schema_migrations (
    name       TEXT PRIMARY KEY,
    applied_at TEXT NOT NULL
)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	applied := map[string]bool{}
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close() // closed again after the loop: one connection, more queries follow
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		applied[name] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.name] {
			continue
		}
		err := s.withTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, m.stmt); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.name, err)
			}
			if m.fn != nil {
				if err := m.fn(ctx, tx); err != nil {
					return fmt.Errorf("apply migration %s: %w", m.name, err)
				}
			}
			_, err := tx.ExecContext(ctx,
				`INSERT INTO schema_migrations(name, applied_at) VALUES (?, ?)`,
				m.name, s.now().Format(timeFormat))
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// AppliedMigrations lists the migrations recorded in the database, in order.
func (s *Store) AppliedMigrations(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM schema_migrations ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
