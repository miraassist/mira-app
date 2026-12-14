package mealplan

import (
	"fmt"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	// The tools' descriptions and parameters.
	stepsOther, stepsFailed, resting, stepsLine, pSteps                                   string
	readDesc, pFrom, pTo, pKnown                                                          string
	enterDesc, pDate, pDish, pRecipe, pPortions                                           string
	recipeLabel, portionsLabel                                                            string
	badArgs, badDate, toBeforeFrom, tooManyDays                                           string
	noCalendars, howToMake, twoCalendars, unreadable                                      string
	planHead, planEmpty, portions, withRecipe                                             string
	withoutRecipe, knownHead, knownNone, knownLine                                        string
	knownMore, knownRecent                                                                string
	noDays, tooManyEntries, badField, past                                                string
	twice, dishTooLong, noAddress, badPortions                                            string
	enteredHead, clearedLine, failedHead, failedLine                                      string
	shopDesc, notInTime, shopNoPlan, listUnreadable, listsUnreadable, noList, defaultList string
	addedNone, addedHead, stapleHead, alreadyHead, unreadHead, withoutHead, refusedHead   string
	weekdays                                                                              [7]string
}

func textsFor(l i18n.Lang) texts { return i18n.Pick(catalog, l) }

func formatDay(tx texts, d time.Time) string {
	return fmt.Sprintf("%s %s", tx.weekdays[d.Weekday()], d.Format("2006-01-02"))
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		readDesc: "Den Essensplan lesen (Skill essensplan): je Tag mit Eintrag das Gericht, die Portionen und das Rezept (Adresse) oder „ohne Rezept“. " +
			"Ein Tag ohne Eintrag fehlt. Mit known auch die bekannten Gerichte der letzten 12 Wochen davor: wie oft, wann zuletzt, mit welchem Rezept; die häufigsten zuerst.",
		pFrom:       "Erster Tag: +0 (heute), +1 (morgen), +2 (übermorgen), +N (Tage ab heute), ein Wochentag als mon, tue, wed, thu, fri, sat oder sun (der nächste ab morgen), 12-24 oder 2026-12-24; nie als Wort; leer ist heute. Nie selbst in ein Datum umrechnen",
		pTo:         "Letzter Tag, in denselben Formen wie from; leer sind sechs Tage nach dem ersten (höchstens 14 Tage)",
		pKnown:      "true: auch die bekannten Gerichte, zum Planen",
		pSteps:      "true: bei Rezepten von chefkoch.de auch die Ruhezeit und die Schritte, um zu sehen, was vorher zu tun ist",
		stepsOther:  "  Schritte: das Rezept ist nicht auf chefkoch.de; lies es mit web_page.",
		stepsFailed: "  Schritte: nicht zu lesen (%v)",
		resting:     "  Ruhezeit: %d Minuten\n",
		stepsLine:   "  Schritte: %s",
		enterDesc: "Den Essensplan eintragen oder ändern (Skill essensplan): je Tag ein Gericht. Ein genannter Tag wird ersetzt: was an ihm stand, geht weg. " +
			"Ein Tag ohne gericht wird geleert. Nur die Tage nennen, die sich ändern. Höchstens 14 Tage.",
		pDate:         "Der Tag: +0 (heute), +1 (morgen), +2 (übermorgen), +N (Tage ab heute), ein Wochentag als mon, tue, wed, thu, fri, sat oder sun (der nächste ab morgen), 12-24 oder 2026-12-24; nie als Wort; nicht in der Vergangenheit. Nie selbst in ein Datum umrechnen",
		pDish:         "Das Gericht, kurz (höchstens 80 Zeichen); leer, um den Tag zu leeren",
		pRecipe:       "Die Adresse des Rezepts (http/https), wie essensplan oder rezepte_suchen sie nennt; leer ohne Rezept",
		pPortions:     "Für wie viele Personen (1 bis 20); nötig mit einem Gericht",
		recipeLabel:   "Rezept",
		portionsLabel: "Portionen",

		badArgs:      "Die Angaben für %s passen nicht: %v",
		badDate:      "%s: %v",
		toBeforeFrom: "to %q liegt vor dem ersten Tag %s.",
		tooManyDays:  "Von %s bis %s sind mehr als %d Tage.",
		noCalendars:  "Ich kann die Kalender gerade nicht lesen: %v",
		howToMake: "Es gibt keinen Essensplan-Kalender. Sag der Person, wie sie ihn anlegt: in Home Assistant unter Einstellungen → Geräte & Dienste → Integration hinzufügen → " +
			"„Local Calendar“, Name „Essensplan“; danach unter Einstellungen → Sprachassistenten → Entitäten freigeben den Kalender für Assist freigeben.",
		twoCalendars: "Es gibt mehrere Kalender namens Essensplan: %s. Sag der Person, dass einer umbenannt oder nicht mehr für Assist freigegeben werden muss.",
		unreadable:   "Ich kann den Kalender %s gerade nicht lesen: %v",

		planHead:      "Essensplan %s bis %s:",
		planEmpty:     "\nNoch nichts eingetragen.",
		portions:      "%d Portionen",
		withRecipe:    "mit Rezept %s",
		withoutRecipe: "ohne Rezept",
		knownHead:     "Bekannte Gerichte (letzte %d Wochen):",
		knownNone:     "Bekannte Gerichte: keine in den letzten %d Wochen.",
		knownLine:     "%s: %d-mal, zuletzt %s",
		knownMore:     "… und %d weitere, seltenere.",
		knownRecent:   "in den letzten %d Tagen gegessen, nicht vorschlagen",

		noDays:         "tage ist leer: nenne mindestens einen Tag.",
		tooManyEntries: "%d Tage auf einmal; höchstens %d. Nichts eingetragen.",
		badField:       "Nichts eingetragen: Tag %s, %s: %s",
		past:           "der Tag liegt vor heute (%s)",
		twice:          "der Tag steht zweimal da",
		dishTooLong:    "länger als %d Zeichen",
		noAddress:      "keine http/https-Adresse",
		badPortions:    "1 bis %d",

		enteredHead: "Im Essensplan steht jetzt:",
		clearedLine: "%s: geleert",
		failedHead:  "Nicht geändert (Home Assistant hat abgelehnt):",
		failedLine:  "%s: %s",
		shopDesc: "Die Zutaten des Essensplans auf die Einkaufsliste setzen (Skill essensplan), für die Tage from bis to. Mira liest die Rezepte, zählt gleiche Zutaten zusammen und lässt Grundzutaten (Salz, Öl, Mehl, Gewürze …) und was schon offen auf der Liste steht weg. " +
			"Die Antwort sagt, was dazukam, was als Grundzutat oder weil es schon draufsteht wegblieb, welche Rezepte nicht zu lesen waren und welche Gerichte kein Rezept haben. Kann bis zu anderthalb Minuten dauern.",
		notInTime:       "nicht rechtzeitig gelesen",
		shopNoPlan:      "Von %s bis %s steht nichts im Essensplan; nichts eingekauft.",
		listUnreadable:  "Ich kann die Liste %s gerade nicht lesen; nichts hinzugefügt: %v",
		listsUnreadable: "Ich kann die Listen gerade nicht lesen; nichts hinzugefügt: %v",
		noList:          "Es gibt keine Liste „%s“, die für Assist freigegeben ist; nichts hinzugefügt. Sag der Person, sie soll sie anlegen oder freigeben, oder beim Skill rewe die Liste einstellen.",
		defaultList:     "Einkaufsliste",
		addedNone:       "Auf die Liste %s kam nichts dazu.",
		addedHead:       "Auf die Liste %s gesetzt (%d):",
		stapleHead:      "Weggelassen als Grundzutat:",
		alreadyHead:     "Steht schon auf der Liste:",
		unreadHead:      "Rezept nicht gelesen, Zutaten fehlen:",
		withoutHead:     "Ohne Rezept, nichts dafür eingekauft:",
		refusedHead:     "Nicht hinzugefügt (Home Assistant hat abgelehnt):",
		weekdays:        [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
	},
	i18n.EN: {
		readDesc: "Read the meal plan (skill essensplan): per day with an entry the dish, its portions and its recipe (address) or \"without recipe\". " +
			"A day without an entry is missing. With known also the known dishes of the 12 weeks before: how often, when last, with which recipe; the most frequent first.",
		pFrom:       "First day: +0 (today), +1 (tomorrow), +2 (the day after tomorrow), +N (days from today), a weekday as mon, tue, wed, thu, fri, sat or sun (the next one from tomorrow on), 12-24 or 2026-12-24; never as a word; empty is today. Never convert it into a date yourself",
		pTo:         "Last day, in the same forms as from; empty is six days after the first (at most 14 days)",
		pKnown:      "true: also the known dishes, for planning",
		pSteps:      "true: for recipes on chefkoch.de also the resting time and the steps, to see what is to be done ahead",
		stepsOther:  "  Steps: the recipe is not on chefkoch.de; read it with web_page.",
		stepsFailed: "  Steps: not readable (%v)",
		resting:     "  Resting time: %d minutes\n",
		stepsLine:   "  Steps: %s",
		enterDesc: "Enter or change the meal plan (skill essensplan): one dish per day. A day given is replaced: what it had goes. " +
			"A day without gericht is cleared. Give only the days that change. At most 14 days.",
		pDate:         "The day: +0 (today), +1 (tomorrow), +2 (the day after tomorrow), +N (days from today), a weekday as mon, tue, wed, thu, fri, sat or sun (the next one from tomorrow on), 12-24 or 2026-12-24; never as a word; not in the past. Never convert it into a date yourself",
		pDish:         "The dish, short (at most 80 characters); empty to clear the day",
		pRecipe:       "The recipe's address (http/https) as essensplan or rezepte_suchen give it; empty without a recipe",
		pPortions:     "For how many people (1 to 20); needed with a dish",
		recipeLabel:   "Recipe",
		portionsLabel: "Portions",

		badArgs:      "The input for %s does not fit: %v",
		badDate:      "%s: %v",
		toBeforeFrom: "to %q is before the first day %s.",
		tooManyDays:  "From %s to %s are more than %d days.",
		noCalendars:  "I cannot read the calendars right now: %v",
		howToMake: "There is no meal plan calendar. Tell the person how to make one: in Home Assistant under Settings → Devices & services → Add integration → " +
			"\"Local Calendar\", name \"Meal plan\"; then under Settings → Voice assistants → Expose entities expose the calendar to Assist.",
		twoCalendars: "There are several calendars named meal plan: %s. Tell the person that one must be renamed or no longer exposed to Assist.",
		unreadable:   "I cannot read the calendar %s right now: %v",

		planHead:      "Meal plan %s to %s:",
		planEmpty:     "\nNothing entered yet.",
		portions:      "%d portions",
		withRecipe:    "with recipe %s",
		withoutRecipe: "without recipe",
		knownHead:     "Known dishes (last %d weeks):",
		knownNone:     "Known dishes: none in the last %d weeks.",
		knownLine:     "%s: %d times, last %s",
		knownMore:     "… and %d more, less frequent.",
		knownRecent:   "had in the last %d days, do not propose",

		noDays:         "tage is empty: give at least one day.",
		tooManyEntries: "%d days at once; at most %d. Nothing entered.",
		badField:       "Nothing entered: day %s, %s: %s",
		past:           "the day is before today (%s)",
		twice:          "the day is given twice",
		dishTooLong:    "longer than %d characters",
		noAddress:      "no http/https address",
		badPortions:    "1 to %d",

		enteredHead: "The meal plan now has:",
		clearedLine: "%s: cleared",
		failedHead:  "Not changed (Home Assistant refused):",
		failedLine:  "%s: %s",
		shopDesc: "Put the meal plan's ingredients on the shopping list (skill essensplan), for the days from to to. Mira reads the recipes, adds up equal ingredients and leaves out staples (salt, oil, flour, spices …) and what is already open on the list. " +
			"The answer says what was added, what was left out as a staple or as already on the list, which recipes could not be read and which dishes have no recipe. May take up to a minute and a half.",
		notInTime:       "not read in time",
		shopNoPlan:      "From %s to %s the meal plan has nothing; nothing bought.",
		listUnreadable:  "I cannot read the list %s right now; nothing added: %v",
		listsUnreadable: "I cannot read the lists right now; nothing added: %v",
		noList:          "There is no list \"%s\" exposed to Assist; nothing added. Tell the person to make or expose it, or to set the list at the skill rewe.",
		defaultList:     "Shopping list",
		addedNone:       "Nothing was added to the list %s.",
		addedHead:       "Put on the list %s (%d):",
		stapleHead:      "Left out as staples:",
		alreadyHead:     "Already on the list:",
		unreadHead:      "Recipe not read, ingredients missing:",
		withoutHead:     "Without a recipe, nothing bought for it:",
		refusedHead:     "Not added (Home Assistant refused):",
		weekdays:        [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
	},
}
