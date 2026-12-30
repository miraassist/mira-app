package inbox

import (
	"strings"
	"testing"
)

// SH-21 The reading's schema names the kind before its fields
func TestSH21_TheReadingsSchemaNamesTheKindBeforeItsFields(t *testing.T) {
	// Given a kind with the target fields title, proposals, description
	schema := string(readingSchema(map[string][]KindField{"termin": {{Name: "title"},
		{Name: "proposals", List: true, ReadingRequired: true}, {Name: "description"}}}))
	// Then summary stands before items, and an item has kind, line, expires, fields, the fields in the target's order
	at := -1
	for _, k := range []string{`"summary":{`, `"items":{`, `"kind":{`, `"line":{`, `"expires":{`, `"fields":{`,
		`"title":{`, `"proposals":{`, `"description":{`} {
		i := strings.Index(schema, k)
		if i <= at {
			t.Errorf("%s is missing or not in its place: %s", k, schema)
		}
		at = i
	}
}
