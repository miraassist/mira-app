//go:build rulesexample

// Package example breaks each of Mira's own rules once, on purpose: the
// test of the rules (rules/rules_test.go) lints it and expects each.
package example

import "encoding/json"

// Bare returns a parse error without its input.
func Bare(raw []byte) (map[string]any, error) {
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}
