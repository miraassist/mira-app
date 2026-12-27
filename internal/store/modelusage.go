package store

import "context"

// ModelUsage is what a model entry's calls used (docs/spec/model-usage.md):
// the calls, those whose answer named no usage, and the tokens.
type ModelUsage struct {
	Calls, Prompt, Cached, Completion, NoUsage int64
}

// ModelUsageDays are the days the sums of ModelUsageSums begin with, as
// "2006-01-02".
type ModelUsageDays struct {
	Today, Yesterday, From7, From30 string
}

// ModelUsageSum is one entry's and model's usage in the page's ranges.
type ModelUsageSum struct {
	Entry, Model                    string
	Today, Yesterday, Last7, Last30 ModelUsage
}

// AddModelUsage adds to a day's sum of an entry and model.
func (s *Store) AddModelUsage(ctx context.Context, day, entry, model string, u ModelUsage) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO model_usage(day, entry, model, calls, prompt, cached, completion, no_usage) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(day, entry, model) DO UPDATE SET calls = calls + excluded.calls, prompt = prompt + excluded.prompt,
    cached = cached + excluded.cached, completion = completion + excluded.completion, no_usage = no_usage + excluded.no_usage`,
		day, entry, model, u.Calls, u.Prompt, u.Cached, u.Completion, u.NoUsage)
	return err
}

// DeleteModelUsageBefore drops the days before day.
func (s *Store) DeleteModelUsageBefore(ctx context.Context, day string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM model_usage WHERE day < ?`, day)
	return err
}

// ModelUsageSums are the sums per entry and model of the last 30 days, in
// the page's four ranges; an entry without a call in them is not there.
func (s *Store) ModelUsageSums(ctx context.Context, d ModelUsageDays) ([]ModelUsageSum, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT entry, model,
    SUM(calls * (day = ?1)), SUM(prompt * (day = ?1)), SUM(cached * (day = ?1)), SUM(completion * (day = ?1)), SUM(no_usage * (day = ?1)),
    SUM(calls * (day = ?2)), SUM(prompt * (day = ?2)), SUM(cached * (day = ?2)), SUM(completion * (day = ?2)), SUM(no_usage * (day = ?2)),
    SUM(calls * (day >= ?3)), SUM(prompt * (day >= ?3)), SUM(cached * (day >= ?3)), SUM(completion * (day >= ?3)), SUM(no_usage * (day >= ?3)),
    SUM(calls), SUM(prompt), SUM(cached), SUM(completion), SUM(no_usage)
FROM model_usage WHERE day >= ?4 AND day <= ?1 GROUP BY entry, model ORDER BY entry, model`,
		d.Today, d.Yesterday, d.From7, d.From30)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ModelUsageSum
	for rows.Next() {
		var u ModelUsageSum
		dest := []any{&u.Entry, &u.Model}
		for _, r := range []*ModelUsage{&u.Today, &u.Yesterday, &u.Last7, &u.Last30} {
			dest = append(dest, &r.Calls, &r.Prompt, &r.Cached, &r.Completion, &r.NoUsage)
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
