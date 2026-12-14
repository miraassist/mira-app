package tools

import (
	"context"

	"github.com/miraassist/mira-app/internal/i18n"
)

// PerLang builds tools once per language Mira speaks and gives back the
// start language's, each describing itself and running in the turn's
// language (docs/spec/i18n.md, step 5): for tools whose texts are picked
// once when they are built. build must have no side effects; the tools of
// every language must be the same tools in the same order. Without a
// language in the context a tool runs as the start language's.
func PerLang(start i18n.Lang, build func(l i18n.Lang) []InternalTool) []InternalTool {
	by := map[i18n.Lang][]InternalTool{}
	for _, l := range i18n.All {
		by[l] = build(l)
	}
	base, ok := by[start]
	if !ok {
		base = build(start)
		by[start] = base
	}
	out := make([]InternalTool, len(base))
	for i, t := range base {
		i := i
		at := func(l i18n.Lang) InternalTool {
			if list, ok := by[l]; ok && i < len(list) && list[i].Name == t.Name {
				return list[i]
			}
			return base[i]
		}
		t.DescribeIn = func(l i18n.Lang) string {
			if x := at(l); x.DescribeIn != nil {
				return x.DescribeIn(l)
			}
			return at(l).Description
		}
		t.SchemaIn = func(l i18n.Lang) string {
			if x := at(l); x.SchemaIn != nil {
				return x.SchemaIn(l)
			}
			return at(l).Schema
		}
		run := t.Run
		t.Run = func(ctx context.Context, inv Invocation) (string, error) {
			if l, ok := i18n.FromContext(ctx); ok {
				if x := at(l); x.Run != nil {
					return x.Run(ctx, inv)
				}
			}
			return run(ctx, inv)
		}
		out[i] = t
	}
	return out
}
