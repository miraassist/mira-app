package calc

import (
	"fmt"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	desc, pKind, pExpr, pFrom, pTo, pAdd                                        string
	badKind, noExpr, badExpr, toAndAdd, timeAndAdd, timeNoTo                    string
	until, before, added, weekday, passed, now                                  string
	today, tomorrow, and                                                        string
	dayOne, dayMany, weekOne, weekMany, hourOne, hourMany, minOne, minMany      string
	eTooLong, eNotAllowed, eNotNumber, eMissing, eUnclosed, eDivZero, eTooLarge string
	weekdays                                                                    []string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		desc: "Der Rechner: für jede Frage, deren Antwort eine Rechnung oder ein Datum ist („Was sind 17 Prozent von 230?“, „Wie viele Tage noch bis Weihnachten?“, " +
			"„Welcher Wochentag ist der 3. März?“, „Wie lange noch bis 18 Uhr?“). Nie im Kopf rechnen und nie selbst ein Datum ausrechnen. " +
			"kind expression: eine Rechnung. kind days: Tage zwischen from und to, der Tag add Tage nach from, der Wochentag von from allein, " +
			"oder mit Uhrzeiten die Stunden und Minuten bis to.",
		pKind: "expression für eine Rechnung, days für Tage und Uhrzeiten",
		pExpr: "Die Rechnung aus Zahlen (Komma oder Punkt), + - * / % (Rest) ** (hoch) und Klammern; keine Namen und keine Funktionen. " +
			"Prozent als 230 * 17 / 100, eine Wurzel als 2 ** 0,5",
		pFrom: "Erster Tag: +0 (heute), +1 (morgen), +N (Tage ab heute), ein Wochentag als mon … sun (der nächste ab morgen), 12-24 (der nächste 24.12.) oder 2026-12-24; nie als Wort; leer ist heute. " +
			"Oder eine Zeit: 18:00 (das nächste Mal), +1 07:30, +20m; leer ist dann jetzt",
		pTo:  "Letzter Tag oder Zeit, in denselben Formen wie from: für „wie lange bis“",
		pAdd: "Tage nach from (auch negativ): für „welcher Tag ist in 100 Tagen“; nicht zusammen mit to",

		badKind:    "kind %q gibt es nicht; erlaubt sind expression und days.",
		noExpr:     "expression ist leer: nenne die Rechnung.",
		badExpr:    "Die Rechnung %q geht nicht: %v. Erlaubt sind Zahlen, + - * / %% ** und Klammern.",
		toAndAdd:   "Nenne entweder to oder add, nicht beides.",
		timeAndAdd: "add geht nur mit Tagen, nicht mit Uhrzeiten.",
		timeNoTo:   "Mit einer Uhrzeit fehlt to: bis wann?",

		until:   "%s bis %s: %s",
		before:  "%s liegt %s vor %s",
		added:   "%s plus %d Tage: %s",
		weekday: "%s ist ein %s.",
		passed:  "%s ist seit %s vorbei.",
		now:     "jetzt (%s)",

		today: "heute", tomorrow: "morgen", and: "und",
		dayOne: "Tag", dayMany: "Tage", weekOne: "Woche", weekMany: "Wochen",
		hourOne: "Stunde", hourMany: "Stunden", minOne: "Minute", minMany: "Minuten",
		eTooLong: "länger als %d Zeichen", eNotAllowed: "%q an Stelle %d ist nicht erlaubt", eNotNumber: "%q an Stelle %d ist keine Zahl",
		eMissing: "am Ende fehlt eine Zahl", eUnclosed: "eine Klammer ist nicht geschlossen", eDivZero: "Division durch null",
		eTooLarge: "das Ergebnis ist zu groß oder keine Zahl",
		weekdays:  []string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
	},
	i18n.EN: {
		desc: "The calculator: for every question whose answer is a calculation or a date (\"What is 17 percent of 230?\", \"How many days until Christmas?\", " +
			"\"Which weekday is 3 March?\", \"How long until 6 pm?\"). Never calculate in your head and never work out a date yourself. " +
			"kind expression: a calculation. kind days: the days between from and to, the day add days after from, the weekday of from alone, " +
			"or with times the hours and minutes until to.",
		pKind: "expression for a calculation, days for days and times",
		pExpr: "The calculation of numbers (point or comma), + - * / % (remainder) ** (power) and parentheses; no names and no functions. " +
			"A percentage as 230 * 17 / 100, a square root as 2 ** 0.5",
		pFrom: "First day: +0 (today), +1 (tomorrow), +N (days from today), a weekday as mon … sun (the next one from tomorrow on), 12-24 (the next 24 December) or 2026-12-24; never as a word; empty is today. " +
			"Or a time: 18:00 (the next time), +1 07:30, +20m; empty is then now",
		pTo:  "Last day or time, in the same forms as from: for \"how long until\"",
		pAdd: "Days after from (may be negative): for \"which day is in 100 days\"; not together with to",

		badKind:    "kind %q does not exist; allowed are expression and days.",
		noExpr:     "expression is empty: give the calculation.",
		badExpr:    "The calculation %q does not work: %v. Allowed are numbers, + - * / %% ** and parentheses.",
		toAndAdd:   "Give either to or add, not both.",
		timeAndAdd: "add works with days only, not with times.",
		timeNoTo:   "With a time, to is missing: until when?",

		until:   "%s to %s: %s",
		before:  "%s is %s before %s",
		added:   "%s plus %d days: %s",
		weekday: "%s is a %s.",
		passed:  "%s passed %s ago.",
		now:     "now (%s)",

		today: "today", tomorrow: "tomorrow", and: "and",
		dayOne: "day", dayMany: "days", weekOne: "week", weekMany: "weeks",
		hourOne: "hour", hourMany: "hours", minOne: "minute", minMany: "minutes",
		eTooLong: "longer than %d characters", eNotAllowed: "%q at position %d is not allowed", eNotNumber: "%q at position %d is not a number",
		eMissing: "a number is missing at the end", eUnclosed: "a parenthesis is not closed", eDivZero: "division by zero",
		eTooLarge: "the result is too large or not a number",
		weekdays:  []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	},
	i18n.IT: {
		desc: "La calcolatrice: per ogni domanda la cui risposta è un calcolo o una data (\"Quanto fa il 17 percento di 230?\", \"Quanti giorni mancano a Natale?\", " +
			"\"Che giorno della settimana è il 3 marzo?\", \"Quanto manca alle 18?\"). Non calcolare mai a mente e non ricavare mai una data da solo. " +
			"kind expression: un calcolo. kind days: i giorni tra from e to, il giorno add giorni dopo from, il giorno della settimana di from da solo, " +
			"oppure con gli orari le ore e i minuti fino a to.",
		pKind: "expression per un calcolo, days per giorni e orari",
		pExpr: "Il calcolo con numeri (virgola o punto), + - * / % (resto) ** (potenza) e parentesi; niente nomi e niente funzioni. " +
			"Una percentuale come 230 * 17 / 100, una radice quadrata come 2 ** 0,5",
		pFrom: "Primo giorno: +0 (oggi), +1 (domani), +N (giorni da oggi), un giorno della settimana come mon … sun (il prossimo a partire da domani), 12-24 (il prossimo 24 dicembre) o 2026-12-24; mai come parola; vuoto è oggi. " +
			"Oppure un orario: 18:00 (la prossima volta), +1 07:30, +20m; vuoto è allora adesso",
		pTo:  "Ultimo giorno o orario, nelle stesse forme di from: per \"quanto manca a\"",
		pAdd: "Giorni dopo from (anche negativi): per \"che giorno è fra 100 giorni\"; non insieme a to",

		badKind:    "kind %q non esiste; sono ammessi expression e days.",
		noExpr:     "expression è vuoto: indica il calcolo.",
		badExpr:    "Il calcolo %q non funziona: %v. Sono ammessi numeri, + - * / %% ** e parentesi.",
		toAndAdd:   "Indica to oppure add, non entrambi.",
		timeAndAdd: "add funziona solo con i giorni, non con gli orari.",
		timeNoTo:   "Con un orario manca to: fino a quando?",

		until:   "%s fino a %s: %s",
		before:  "%s è %s prima di %s",
		added:   "%s più %d giorni: %s",
		weekday: "%s è %s.",
		passed:  "%s è passato da %s.",
		now:     "adesso (%s)",

		today: "oggi", tomorrow: "domani", and: "e",
		dayOne: "giorno", dayMany: "giorni", weekOne: "settimana", weekMany: "settimane",
		hourOne: "ora", hourMany: "ore", minOne: "minuto", minMany: "minuti",
		eTooLong: "più lungo di %d caratteri", eNotAllowed: "%q alla posizione %d non è ammesso", eNotNumber: "%q alla posizione %d non è un numero",
		eMissing: "alla fine manca un numero", eUnclosed: "una parentesi non è chiusa", eDivZero: "divisione per zero",
		eTooLarge: "il risultato è troppo grande o non è un numero",
		weekdays:  []string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
	},
}

// day is "2026-12-24 (Donnerstag)".
func (t texts) day(d time.Time) string {
	return fmt.Sprintf("%s (%s)", d.Format(time.DateOnly), t.weekdays[d.Weekday()])
}

// moment is "heute 18:00", "morgen 07:30" or "2026-12-04 (Freitag) 18:00".
func (t texts) moment(m, now time.Time) string {
	switch daysBetween(now, m) {
	case 0:
		return t.today + " " + m.Format("15:04")
	case 1:
		return t.tomorrow + " " + m.Format("15:04")
	}
	return t.day(m) + " " + m.Format("15:04")
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// list joins "a", "a und b", "a, b und c".
func (t texts) list(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts[:len(parts)-1], ", ") + " " + t.and + " " + parts[len(parts)-1]
}

// span is "23 Tage, 3 Wochen und 2 Tage" (the weeks from 7 days on).
func (t texts) span(n int) string {
	s := count(n, t.dayOne, t.dayMany)
	if n < 7 {
		return s
	}
	weeks := []string{count(n/7, t.weekOne, t.weekMany)}
	if n%7 > 0 {
		weeks = append(weeks, count(n%7, t.dayOne, t.dayMany))
	}
	return s + ", " + t.list(weeks)
}

// duration is "2 Stunden und 35 Minuten", rounded to the minute.
func (t texts) duration(d time.Duration) string {
	m := int((d + 30*time.Second) / time.Minute)
	var parts []string
	if m/60 > 0 {
		parts = append(parts, count(m/60, t.hourOne, t.hourMany))
	}
	if m%60 > 0 || len(parts) == 0 {
		parts = append(parts, count(m%60, t.minOne, t.minMany))
	}
	return t.list(parts)
}
