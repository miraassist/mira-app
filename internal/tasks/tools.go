package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

const (
	ToolTaskList   = "task_list"
	ToolTaskDelete = "task_delete"
	ToolTaskEnable = "task_enable"
	ToolTaskTry    = "task_try"
)

// Tools manage Mira's tasks. Creating one is a thread with the target
// "aufgabe" (package threads), which uses DraftAutomation and
// SaveAutomation.
// Their texts follow the turn's language (docs/spec/i18n.md, step 5).
func (m *Manager) Tools() []tools.InternalTool {
	l := m.opts.Lang
	idSchema := func(l i18n.Lang) string {
		return fmt.Sprintf(`{"type":"object","properties":{"id":{"type":"string","description":%q}},"required":["id"]}`, i18n.Pick(catalog, l).idDesc)
	}
	enableSchema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"id":{"type":"string","description":%q},"on":{"type":"boolean","description":%q}},"required":["id","on"]}`, t.idDesc, t.enableOn)
	}
	describe := func(desc func(texts) string) func(i18n.Lang) string {
		return func(l i18n.Lang) string { return desc(i18n.Pick(catalog, l)) }
	}
	listDesc := describe(func(t texts) string { return t.listDesc })
	deleteDesc := describe(func(t texts) string { return t.deleteDesc })
	enableDesc := describe(func(t texts) string { return t.enableDesc })
	tryDesc := describe(func(t texts) string { return t.tryDesc })
	var idArg struct {
		ID string `json:"id"`
	}
	readID := func(raw json.RawMessage) (string, error) {
		idArg.ID = ""
		if err := json.Unmarshal(raw, &idArg); err != nil {
			return "", fmt.Errorf("%q not understood: %w", excerpt.Bytes(raw), err)
		}
		return strings.TrimSpace(idArg.ID), nil
	}
	notFound := func(t texts, err error) error {
		if errors.Is(err, store.ErrNotFound) {
			return errors.New(t.notFound)
		}
		return err
	}
	return append([]tools.InternalTool{
		{
			Name: ToolTaskList, Description: listDesc(l), DescribeIn: listDesc, Schema: `{"type":"object","properties":{}}`, ReadOnly: true,
			Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
				t := m.textsIn(ctx)
				items, err := m.List(ctx)
				if err != nil && len(items) == 0 {
					return "", err
				}
				if len(items) == 0 {
					return t.none, nil
				}
				var b strings.Builder
				for _, it := range items {
					fmt.Fprintf(&b, "- id %s: %s (%s) – %s\n", it.ID, it.Title, it.State, it.Goal)
				}
				return strings.TrimSpace(b.String()), nil
			},
		},
		{
			Name: ToolTaskDelete, AskAfterWeb: true, Description: deleteDesc(l), DescribeIn: deleteDesc, Schema: idSchema(l), SchemaIn: idSchema,
			Question: func(ctx context.Context, inv tools.Invocation) tools.Question {
				return m.asks(ctx, inv, func(t texts, _ bool) string { return t.askDelete })
			},
			Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
				t := m.textsIn(ctx)
				id, err := readID(inv.Args)
				if err != nil {
					return "", err
				}
				if err := m.Delete(ctx, id); err != nil {
					return "", notFound(t, err)
				}
				return t.deleted, nil
			},
		},
		{
			Name: ToolTaskEnable, AskAfterWeb: true, Description: enableDesc(l), DescribeIn: enableDesc,
			Question: func(ctx context.Context, inv tools.Invocation) tools.Question {
				return m.asks(ctx, inv, func(t texts, on bool) string {
					if on {
						return t.askOn
					}
					return t.askOff
				})
			},
			Schema: enableSchema(l), SchemaIn: enableSchema,
			Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
				t := m.textsIn(ctx)
				var a struct {
					ID string `json:"id"`
					On bool   `json:"on"`
				}
				if err := tools.ParseArgs(inv, &a); err != nil {
					return "", err
				}
				if err := m.SetEnabled(ctx, strings.TrimSpace(a.ID), a.On); err != nil {
					return "", notFound(t, err)
				}
				if a.On {
					return t.enabledOn, nil
				}
				return t.enabledOff, nil
			},
		},
		{
			Name: ToolTaskTry, Description: tryDesc(l), DescribeIn: tryDesc, Schema: idSchema(l), SchemaIn: idSchema, ReadOnly: true,
			Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
				t := m.textsIn(ctx)
				id, err := readID(inv.Args)
				if err != nil {
					return "", err
				}
				res, err := m.Try(ctx, id)
				if err != nil {
					return "", notFound(t, err)
				}
				return describeTry(t, res), nil
			},
		},
	}, append(append(m.watchTools(), m.exceptionTool()...), m.checkTool()...)...)
}

// asks words the question for a call on a task by its title
// (docs/spec/third-party-mark.md, decision 10). A task that is not there is
// not asked about.
func (m *Manager) asks(ctx context.Context, inv tools.Invocation, wording func(t texts, on bool) string) tools.Question {
	t := m.textsIn(ctx)
	var a struct {
		ID string `json:"id"`
		On bool   `json:"on"`
	}
	if err := tools.ParseArgs(inv, &a); err != nil {
		return tools.Question{Err: err}
	}
	id := strings.TrimSpace(a.ID)
	items, err := m.List(ctx)
	for _, it := range items {
		if it.ID == id {
			return tools.Question{What: fmt.Sprintf(wording(t, a.On), it.Title)}
		}
	}
	if err != nil {
		m.log.Warn("could not read the tasks to name one in a question; the question names its id", "task", id, "error", err)
		return tools.Question{}
	}
	return tools.Question{Err: errors.New(t.notFound)}
}

// DescribeTry says what a dry run found.
func (m *Manager) DescribeTry(res TryResult) string { return describeTry(m.texts(), res) }

// describeTry is DescribeTry in t.
func describeTry(t texts, res TryResult) string {
	var parts []string
	for _, v := range res.Verdicts {
		said := v.Spoken
		if said == "" {
			said = v.Details // a quiet verdict says why
		}
		parts = append(parts, fmt.Sprintf(t.triedVerdict, v.Importance, said))
	}
	for _, d := range res.Decisions {
		parts = append(parts, fmt.Sprintf(t.triedDecided, d.Answer, d.Reason))
	}
	if len(parts) == 0 {
		return t.triedNothing
	}
	return strings.Join(parts, "\n")
}
