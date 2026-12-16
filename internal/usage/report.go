// Package usage counts how Mira is used and sends it once a day to Mira
// Cloud as a usage report, only while the owner agrees
// (docs/spec/usage-reports.md).
package usage

import (
	"slices"
	"strings"
)

// Schema is the report's version: a new field is optional for both sides; a
// field that changes its meaning raises it.
const Schema = 1

// The names of the counts in usage_counts.
const (
	countSatellite = "turns.satellite"
	countApp       = "turns.app"
	countBrowser   = "turns.browser"
	countTelegram  = "turns.telegram"
	countFailed    = "failed"
	countLT1000    = "ms.lt1000"
	countLT2000    = "ms.lt2000"
	countLT4000    = "ms.lt4000"
	countLT8000    = "ms.lt8000"
	countMore      = "ms.more"
)

// Source is where a turn came from (decision 10).
type Source string

const (
	Satellite Source = "satellite"
	App       Source = "app"
	Browser   Source = "browser"
	Telegram  Source = "telegram"
)

// Facts are the report's parts that are not counted: versions and the
// configuration in outline, as the diagnostics file reads them. No names,
// addresses or ids of the house.
type Facts struct {
	Mira string
	// Integration and MusicAssistant are the versions the integration last
	// named (decision 21); "" when it named none, sent as null.
	Integration    string
	MusicAssistant string
	// HA is Home Assistant's version as read at the start; "" when it could
	// not be read (that start's log says why), sent as null.
	HA         string
	Install    string
	OS         string
	Language   string
	Country    string
	Models     []Model
	Skills     Skills
	Satellites int
	Persons    int
	Characters int
	Companions []string
}

// Model is one configured model without its address, key or context size.
type Model struct {
	Name    string `json:"name"`
	Privacy string `json:"privacy"`
	Model   string `json:"model"`
}

// Skills are the skills that are on: shipped and from a skill source by
// name, the user's own counted (decisions 3, 11).
type Skills struct {
	Shipped []string `json:"shipped"`
	Source  []string `json:"source"`
	Own     int      `json:"own"`
}

// Turns are the day's turns by where they came from.
type Turns struct {
	Satellite int `json:"satellite"`
	App       int `json:"app"`
	Browser   int `json:"browser"`
	Telegram  int `json:"telegram"`
}

// Durations are the day's turns by how long they took.
type Durations struct {
	LT1000 int `json:"lt1000"`
	LT2000 int `json:"lt2000"`
	LT4000 int `json:"lt4000"`
	LT8000 int `json:"lt8000"`
	More   int `json:"more"`
}

// Report is one day's usage report, the interface to Mira Cloud.
type Report struct {
	Schema         int       `json:"schema"`
	ID             string    `json:"id"`
	Day            string    `json:"day"`
	Mira           string    `json:"mira"`
	Integration    *string   `json:"integration"`
	HA             *string   `json:"ha"`
	MusicAssistant *string   `json:"music_assistant"`
	Install        string    `json:"install"`
	OS             string    `json:"os"`
	Language       string    `json:"language"`
	Country        string    `json:"country"`
	Turns          Turns     `json:"turns"`
	Failed         int       `json:"failed"`
	MS             Durations `json:"ms"`
	Models         []Model   `json:"models"`
	Skills         Skills    `json:"skills"`
	Satellites     int       `json:"satellites"`
	Persons        int       `json:"persons"`
	Characters     int       `json:"characters"`
	Companions     []string  `json:"companions"`
}

// Build makes the report of a day from its counts and the facts.
func Build(id, day string, counts map[string]int, f Facts) Report {
	r := Report{Schema: Schema, ID: id, Day: day, Mira: f.Mira, Install: f.Install, OS: f.OS, Language: f.Language,
		Country: f.Country, Satellites: f.Satellites, Persons: f.Persons, Characters: f.Characters,
		Models: slices.Clone(f.Models), Companions: slices.Clone(f.Companions),
		Skills: Skills{Shipped: slices.Clone(f.Skills.Shipped), Source: slices.Clone(f.Skills.Source), Own: f.Skills.Own}}
	r.HA, r.Integration, r.MusicAssistant = orNull(f.HA), orNull(f.Integration), orNull(f.MusicAssistant)
	r.Turns = Turns{Satellite: counts[countSatellite], App: counts[countApp], Browser: counts[countBrowser], Telegram: counts[countTelegram]}
	r.Failed = counts[countFailed]
	r.MS = Durations{LT1000: counts[countLT1000], LT2000: counts[countLT2000], LT4000: counts[countLT4000],
		LT8000: counts[countLT8000], More: counts[countMore]}
	// Lists are never null and always sorted: the same configuration gives
	// the same report.
	if r.Models == nil {
		r.Models = []Model{}
	}
	slices.SortFunc(r.Models, func(a, b Model) int { return strings.Compare(a.Name, b.Name) })
	for _, l := range []*[]string{&r.Companions, &r.Skills.Shipped, &r.Skills.Source} {
		if *l == nil {
			*l = []string{}
		}
		slices.Sort(*l)
	}
	return r
}

// orNull is v, nil when it is empty.
func orNull(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
