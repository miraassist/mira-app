package diag

import (
	"regexp"
	"slices"
	"strings"
)

// Cleaner takes personal data out of a text for the diagnostics file
// (docs/spec/diagnostics.md, decision 4): addresses, URLs, host names, e-mail
// addresses, the names of the household's persons and entity ids.
type Cleaner struct {
	names *regexp.Regexp
}

// NewCleaner cleans the given person names besides the patterns; names
// shorter than 3 letters are left, as they would match inside words.
func NewCleaner(names []string) Cleaner {
	var quoted []string
	for _, n := range names {
		if n = strings.TrimSpace(n); len([]rune(n)) >= 3 {
			quoted = append(quoted, regexp.QuoteMeta(n))
		}
	}
	if len(quoted) == 0 {
		return Cleaner{}
	}
	// The longest first, so "Anna Maria" goes before "Anna".
	slices.SortFunc(quoted, func(a, b string) int { return len(b) - len(a) })
	return Cleaner{names: regexp.MustCompile(`(?i)\b(` + strings.Join(quoted, "|") + `)\b`)}
}

var (
	reEmail  = regexp.MustCompile(`[\w.+-]+@[\w-]+(\.[\w-]+)+`)
	reURL    = regexp.MustCompile(`\b[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]*[^\s"'<>.,;:!?)]`)
	reIPv4   = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}(:\d+)?\b`)
	reIPv6   = regexp.MustCompile(`\[?\b([0-9a-fA-F]{1,4}:){3,7}[0-9a-fA-F]{1,4}\b\]?(:\d+)?|\b[0-9a-fA-F]{1,4}::[0-9a-fA-F:]*\b`)
	reEntity = regexp.MustCompile(`\b(` + strings.Join(entityDomains, "|") + `)\.[a-z0-9_]+\b`)
	// rePath is an absolute path of two parts or more, after a space, a
	// comma or a bracket: it names the user's folders.
	rePath = regexp.MustCompile(`(^|[\s,(\["'])(/[^\s,;"')\]]+/[^\s,;"')\]]+)`)
	reHost = regexp.MustCompile(`\b[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)*\.(local|lan|home|internal|box|localdomain|com|de|net|org|io|eu|at|ch)\b(:\d+)?`)
)

// entityDomains are Home Assistant's domains an entity id in a text starts
// with; another word with a dot ("main.go") is no entity.
var entityDomains = []string{"alarm_control_panel", "assist_satellite", "automation", "binary_sensor", "button",
	"calendar", "camera", "climate", "conversation", "cover", "device_tracker", "event", "fan", "humidifier",
	"image", "input_boolean", "input_button", "input_datetime", "input_number", "input_select", "input_text",
	"lawn_mower", "light", "lock", "media_player", "notify", "number", "person", "remote", "scene", "script",
	"select", "sensor", "siren", "stt", "switch", "text", "todo", "tts", "update", "vacuum", "valve",
	"water_heater", "weather", "zone"}

// Clean is the text with personal data replaced.
func (c Cleaner) Clean(s string) string {
	if s == "" {
		return s
	}
	s = reEmail.ReplaceAllString(s, "[email]")
	s = reURL.ReplaceAllString(s, "[url]")
	s = rePath.ReplaceAllString(s, "$1[path]")
	s = reIPv4.ReplaceAllString(s, "[address]")
	s = reIPv6.ReplaceAllString(s, "[address]")
	s = reEntity.ReplaceAllString(s, "$1.[entity]")
	s = reHost.ReplaceAllString(s, "[host]")
	if c.names != nil {
		s = c.names.ReplaceAllString(s, "[person]")
	}
	return s
}
