package store

import (
	"context"
	"time"
)

// What is kept of finished things (decided 2026-10-30, review D18): the
// messages' history the page shows, the judgements of tasks; announcements
// matter for a follow-up of minutes; a finished thread for a look back.
const (
	keepMessages      = 90 * 24 * time.Hour
	keepAssessments   = 90 * 24 * time.Hour
	keepAnnouncements = 7 * 24 * time.Hour
	keepThreads       = 30 * 24 * time.Hour
	// A partner token's calls (docs/spec/access-tokens.md, decision 12).
	keepAccessCalls = 90 * 24 * time.Hour
	// Mira's switchings for the routines (docs/spec/routines.md, decision
	// 10), and a routine without an answer the night has not found again
	// (decision 16).
	keepUserActions = 42 * 24 * time.Hour
	// The learning log's rows no learning run read (docs/spec/getting-to-know.md,
	// decision 11).
	keepLearningLog = 24 * time.Hour
)

// Pruned is how many rows of each kind were removed.
type Pruned struct {
	Messages, Assessments, Announcements, Threads, AccessCalls, UserActions, Routines int64
	// LearningLog are rows of the learning log no learning run read within
	// 24 hours.
	LearningLog int64
	// TalkingPoints were brought up more than a day ago, or their time ran
	// out (docs/spec/getting-to-know.md, decision 11).
	TalkingPoints int64
}

// PruneFinished removes what has long been finished: messages no longer
// pending or scheduled, judgements, announcements and ended threads, each
// older than it is kept, a partner token's calls after 90 days, Mira's
// switchings after 6 weeks, and a routine without an answer and without a
// task waiting for one that was not found again for 6 weeks, and the learning
// log's rows after 24 hours. Nothing open is ever removed.
func (s *Store) PruneFinished(ctx context.Context) (Pruned, error) {
	now := s.now()
	var p Pruned
	steps := []struct {
		n    *int64
		stmt string
		args []any
	}{
		{&p.Messages, `DELETE FROM messages WHERE state NOT IN (?, ?) AND updated_at < ?`,
			[]any{MessagePending, MessageScheduled, formatTime(now.Add(-keepMessages))}},
		{&p.Assessments, `DELETE FROM assessments WHERE created_at < ?`,
			[]any{formatTime(now.Add(-keepAssessments))}},
		{&p.Announcements, `DELETE FROM announcements WHERE created_at < ?`,
			[]any{formatTime(now.Add(-keepAnnouncements))}},
		{&p.Threads, `DELETE FROM threads WHERE state IN (?, ?, ?) AND updated_at < ?`,
			[]any{ThreadDone, ThreadCancelled, ThreadExpired, formatTime(now.Add(-keepThreads))}},
		{&p.AccessCalls, `DELETE FROM access_log WHERE at < ?`, []any{formatTime(now.Add(-keepAccessCalls))}},
		{&p.UserActions, `DELETE FROM user_actions WHERE at < ?`, []any{formatTime(now.Add(-keepUserActions))}},
		{&p.Routines, `DELETE FROM routines WHERE answer = '' AND automation = '' AND found_at < ?`,
			[]any{formatTime(now.Add(-keepUserActions))}},
		{&p.LearningLog, `DELETE FROM learning_log WHERE at < ?`, []any{formatTime(now.Add(-keepLearningLog))}},
		{&p.TalkingPoints, `DELETE FROM talking_points WHERE (raised_at != '' AND raised_at < ?) OR due_until < ?`,
			[]any{formatTime(now.Add(-24 * time.Hour)), formatTime(now)}},
	}
	for _, st := range steps {
		res, err := s.db.ExecContext(ctx, st.stmt, st.args...)
		if err != nil {
			return p, err
		}
		*st.n, _ = res.RowsAffected()
	}
	return p, nil
}
