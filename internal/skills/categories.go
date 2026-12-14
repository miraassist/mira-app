package skills

import (
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

// categoryNames are the display names of the categories the bundled skills
// use (docs/spec/i18n.md, decision 3): a category is a key and stays as the
// skill writes it; its name to show comes from here, not from the skill.
var categoryNames = map[string]map[i18n.Lang]string{
	"Essen und Einkaufen":     {i18n.DE: "Essen und Einkaufen", i18n.EN: "Food and shopping"},
	"Haus und Geräte":         {i18n.DE: "Haus und Geräte", i18n.EN: "Home and devices"},
	"Kalender und Alltag":     {i18n.DE: "Kalender und Alltag", i18n.EN: "Calendar and everyday life"},
	"Nachrichten und Infos":   {i18n.DE: "Nachrichten und Infos", i18n.EN: "News and information"},
	"Post und Telefon":        {i18n.DE: "Post und Telefon", i18n.EN: "Mail and phone"},
	"Unterhaltung und Lernen": {i18n.DE: "Unterhaltung und Lernen", i18n.EN: "Entertainment and learning"},
	"Wissen":                  {i18n.DE: "Wissen", i18n.EN: "Knowledge"},
}

// CategoryName is a category's display name in l; a category Mira does not
// know (a skill from outside) is shown as it is written.
func CategoryName(category string, l i18n.Lang) string {
	if name := categoryNames[category][l]; name != "" {
		return name
	}
	return category
}

// countryNames are the names of the countries the bundled skills name, by
// their code (docs/spec/i18n.md, step 8).
var countryNames = map[string]map[i18n.Lang]string{
	"DE": {i18n.DE: "Deutschland", i18n.EN: "Germany"},
	"AT": {i18n.DE: "Österreich", i18n.EN: "Austria"},
	"CH": {i18n.DE: "die Schweiz", i18n.EN: "Switzerland"},
}

// CountryName is a country's name in l, its code when Mira does not know it.
func CountryName(code string, l i18n.Lang) string {
	if name := countryNames[code][l]; name != "" {
		return name
	}
	return code
}

// OnlyFor are the names of the countries a skill is for, in l, when the
// house's country is not among them; empty when it is, when the skill names
// none, or when the house's country is not known (decision 16).
func OnlyFor(countries []string, house string, l i18n.Lang) string {
	if house == "" || len(countries) == 0 || slices.Contains(countries, house) {
		return ""
	}
	names := make([]string, len(countries))
	for i, c := range countries {
		names[i] = CountryName(c, l)
	}
	return strings.Join(names, ", ")
}
