package tools

import "context"

type personKey struct{}

// WithPerson returns ctx carrying whose thread or turn it is, for a check
// that decides by the person (the calendar's one rule,
// docs/spec/calendar.md, Adding).
func WithPerson(ctx context.Context, person string) context.Context {
	return context.WithValue(ctx, personKey{}, person)
}

// PersonFrom is the person ctx carries; "" for none.
func PersonFrom(ctx context.Context) string {
	p, _ := ctx.Value(personKey{}).(string)
	return p
}

type everyoneKey struct{}

// WithEveryone marks ctx as a background run whose owner is every person
// (owner "alle", docs/spec/scheduled-jobs.md, decision 16): a personal tool
// reads every person's own calendars and lists
// (docs/spec/personal-calendars.md, decision 12).
func WithEveryone(ctx context.Context) context.Context {
	return context.WithValue(ctx, everyoneKey{}, true)
}

// EveryoneFrom reports whether ctx is a run on behalf of every person.
func EveryoneFrom(ctx context.Context) bool {
	all, _ := ctx.Value(everyoneKey{}).(bool)
	return all
}
