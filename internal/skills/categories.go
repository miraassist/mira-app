package skills

import "github.com/miraassist/mira-app/internal/i18n"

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
