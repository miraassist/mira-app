//go:build ruleguard

// Package rules are Mira's own rules for golangci-lint (gocritic's
// ruleguard; docs/spec/linting.md, decision 7): the house rules of the specs
// that a pattern can check.
package rules

import "github.com/quasilyte/go-ruleguard/dsl"

// testsWithoutTime: no Go test waits in real time; it waits for a signal or
// moves the test's clock (docs/spec/tests.md, rule 1). The clock's own tests
// are the one exception.
func testsWithoutTime(m dsl.Matcher) {
	m.Match(`time.Sleep($*_)`, `time.After($*_)`, `time.NewTimer($*_)`, `time.NewTicker($*_)`, `time.Tick($*_)`,
		`context.WithTimeout($*_)`, `time.Now().Before($*_)`, `time.Now().After($*_)`, `time.Since($*_)`).
		Where(m.File().Name.Matches(`_test\.go$`) && !m.File().PkgPath.Matches(`/internal/clock$`)).
		Report(`a test waits in real time: wait for a signal or move the clock (docs/spec/tests.md, rule 1)`)
}

// parseErrorNamesItsInput: an error names what it failed on; a JSON that
// does not parse is returned with its start (docs/spec/fallbacks.md,
// decision 5), not bare.
func parseErrorNamesItsInput(m dsl.Matcher) {
	m.Match(
		`if $err := json.Unmarshal($data, $_); $err != nil { return $err }`,
		`if $err := json.Unmarshal($data, $_); $err != nil { return $_, $err }`,
		`if $err := json.Unmarshal($data, $_); $err != nil { return $_, $_, $err }`,
		`$err = json.Unmarshal($data, $_); if $err != nil { return $err }`,
		`$err = json.Unmarshal($data, $_); if $err != nil { return $_, $err }`,
		`$err := json.Unmarshal($data, $_); if $err != nil { return $err }`,
		`$err := json.Unmarshal($data, $_); if $err != nil { return $_, $err }`,
	).
		Where(!m.File().Name.Matches(`_test\.go$`)).
		Report(`a JSON that does not parse is returned bare: name its start (fmt.Errorf("…: %w (%.200q)", err, $data); docs/spec/fallbacks.md, decision 5)`)
}
