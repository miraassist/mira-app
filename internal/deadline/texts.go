package deadline

import (
	"fmt"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	lang i18n.Lang
	// Refusals of Compute.
	noWhat, whatTooLong, bothGiven, noneGiven, badDay, noticeWithLastDay, badEnd, badPeriod, noticeTooLong string
	passed, passedEndAhead, tooFar, leadTooLong, withoutYear                                               string
	// frist_anlegen.
	setUpDesc, pWhat, pEnd, pNotice, pMonthEnd, pLastDay, pLead, pList                         string
	badArgs, noOwner, unreadable, noThread, noReminder, replaced, lastDayToday, setUp, request string
	// The plan, the description and the reminder.
	planHead, planLastDay, planEnd, planMonthEnd, planNoEnd, planReminders, planTodo, planBox string
	descr, descrNoEnd, noNotice                                                               string
	remind, daysLeft, oneDayLeft, lastDayLeft, nextOne, lastOne                               string
	and, at                                                                                   string
	// fristen.
	listDesc, listLine, nextReminder, noMoreReminder, noneOpen string
	// The end.
	couldNotTick, couldNotRemove string
	// Units: singular and plural.
	units [4][2]string
}

func textsFor(l i18n.Lang) texts { return i18n.Pick(catalog, l) }

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		lang:              i18n.DE,
		noWhat:            "Was zu tun ist (what), fehlt.",
		whatTooLong:       "what ist länger als %d Zeichen: %q",
		bothGiven:         "Gib entweder end (%q) mit notice an oder last_day (%q), nicht beides.",
		noneGiven:         "Es fehlt das Ende (end, mit der Kündigungsfrist notice) oder der letzte Tag (last_day). Frag danach.",
		badDay:            "%s %q passt nicht; erwartet ist ein Tag wie 2027-03-15, oder ohne Jahr 03-15.",
		noticeWithLastDay: "Mit last_day bleiben notice und month_end leer: der letzte Tag ist die Frist selbst.",
		badEnd:            "end %q passt nicht; erwartet ist ein Tag wie 2027-06-15 oder ein Monat wie 2027-06, ohne Jahr 06-15 oder 06.",
		badPeriod:         "%s %q passt nicht; erwartet ist eine Dauer nach ISO 8601 mit einer Einheit: P3M (3 Monate), P2W (2 Wochen), P30D (30 Tage) oder P1Y (1 Jahr).",
		noticeTooLong:     "Die Kündigungsfrist %q ist länger als fünf Jahre; frag nach, ob das stimmt.",
		passed:            "Nichts eingerichtet: der letzte Tag war %s, vor %d Tagen.",
		passedEndAhead:    "Nichts eingerichtet: die Frist ist abgelaufen, der letzte Tag zum Kündigen war %s, vor %d Tagen. Das Ende liegt noch vor uns: %s.",
		tooFar:            "Der letzte Tag %s ist mehr als fünf Jahre entfernt; frag nach, ob das stimmt.",
		leadTooLong:       "Der Vorlauf %q ist länger als ein Jahr.",
		withoutYear:       "Hat die Person kein Jahr gesagt, ruf frist_anlegen noch einmal ohne Jahr auf (MM-DD oder MM); Mira nimmt das nächste.",

		setUpDesc: "Eine Frist einrichten (Skill fristen): Mira rechnet den letzten Tag aus Ende und Kündigungsfrist aus, setzt ein To-do mit diesem Tag auf die Liste der Person und erinnert sie vorher, bis sie es erledigt hat. Daten nur eintragen, nie selbst rechnen.",
		pWhat:     "Was zu tun ist, kurz, z. B. Handyvertrag kündigen (höchstens 80 Zeichen)",
		pEnd:      "Das Ende (Vertragsende). Ohne Jahr, außer es wurde gesagt: MM-DD (15. Juni: 06-15) oder MM, wenn nur der Monat genannt ist (Ende Juni: 06); Mira nimmt das nächste. Mit gesagtem Jahr YYYY-MM-DD oder YYYY-MM. Leer, wenn last_day genannt ist",
		pNotice:   "Die Kündigungsfrist als Dauer nach ISO 8601 mit einer Einheit: P3M (3 Monate), P2W (2 Wochen), P30D (30 Tage), P1Y (1 Jahr); leer ohne Frist",
		pMonthEnd: "true, wenn die Kündigungsfrist zum Monatsende gilt",
		pLastDay:  "Nur wenn der letzte Tag selbst genannt ist (bis 15. März kündigen): ohne Jahr, außer es wurde gesagt, als MM-DD (03-15), mit Jahr YYYY-MM-DD; dann end und notice leer",
		pLead:     "Wie lange vorher erinnert werden soll, als Dauer wie notice (P2W für 2 Wochen, P3D für 3 Tage); leer, wenn nichts gesagt ist",
		pList:     "Die To-do-Liste (Name); steht im Gedächtnis eine Standard-Liste der Person, nimm sie; sonst leer",

		badArgs:      "Die Angaben für %s passen nicht: %v",
		noOwner:      "Ich weiß nicht, für wen die Frist ist: hier gibt es weder eine Person noch einen Raum.",
		unreadable:   "Ich kann die Fristen gerade nicht lesen: %v",
		noThread:     "„%s“ steht auf der Liste %s, aber ich kann mir die Erinnerung nicht merken: %v",
		noReminder:   "Ich kann mir die Erinnerung nicht merken; nichts eingerichtet: %v",
		replaced:     "Die Frist von vorher ist ersetzt.",
		lastDayToday: "Heute ist der letzte Tag für „%s“; es steht auf der Liste %s. Eine Erinnerung gibt es nicht mehr.",
		setUp:        "Eingerichtet: „%s“, spätestens %s; auf der Liste %s. Ich erinnere am %s, jeweils um 9 Uhr, und frage, ob es erledigt ist.",
		request:      "Frist: %s, spätestens %s",

		planHead:      "Frist: %s",
		planLastDay:   "Letzter Tag: %s",
		planEnd:       "Ende: %s; Kündigungsfrist: %s",
		planMonthEnd:  " zum Monatsende",
		planNoEnd:     "Der letzte Tag wurde so genannt.",
		planReminders: "Erinnerungen um 9 Uhr: %s",
		planTodo:      "To-do „%s“ auf der Liste %s",
		planBox:       "- [ ] erledigt",
		descr:         "Frist von Mira: Ende %s, Kündigungsfrist %s.",
		descrNoEnd:    "Frist von Mira.",
		noNotice:      "keine",

		remind:      "Frist: „%s“, spätestens %s – %s. %s Ist es erledigt?",
		daysLeft:    "noch %d Tage",
		oneDayLeft:  "noch 1 Tag",
		lastDayLeft: "heute ist der letzte Tag",
		nextOne:     "Nächste Erinnerung: %s.",
		lastOne:     "Das ist die letzte Erinnerung.",
		and:         " und ",
		at:          "%s um %s Uhr",

		listDesc:       "Die offenen Fristen der Person (oder des Raums) mit id, letztem Tag und nächster Erinnerung, auch die, die noch ruhen. Für „Welche Fristen habe ich?“ und um eine zu finden (thread_take mit ihrer id).",
		listLine:       "- [%s] %s · spätestens %s · %s\n",
		nextReminder:   "nächste Erinnerung %s",
		noMoreReminder: "keine Erinnerung mehr",
		noneOpen:       "Es gibt keine offenen Fristen.",

		couldNotTick:   "Ich konnte „%s“ auf der Liste %s nicht abhaken; bitte hak es selbst ab.",
		couldNotRemove: "Ich konnte „%s“ auf der Liste %s nicht löschen; bitte lösch es selbst.",

		units: [4][2]string{{"Tag", "Tage"}, {"Woche", "Wochen"}, {"Monat", "Monate"}, {"Jahr", "Jahre"}},
	},
	i18n.EN: {
		lang:              i18n.EN,
		noWhat:            "What is to be done (what) is missing.",
		whatTooLong:       "what is longer than %d characters: %q",
		bothGiven:         "Give either end (%q) with notice or last_day (%q), not both.",
		noneGiven:         "The end (end, with the notice period notice) or the last day (last_day) is missing. Ask for it.",
		badDay:            "%s %q does not fit; a day like 2027-03-15 is expected, or without a year 03-15.",
		noticeWithLastDay: "With last_day, notice and month_end stay empty: the last day is the deadline itself.",
		badEnd:            "end %q does not fit; a day like 2027-06-15 or a month like 2027-06 is expected, without a year 06-15 or 06.",
		badPeriod:         "%s %q does not fit; an ISO 8601 duration of one unit is expected: P3M (3 months), P2W (2 weeks), P30D (30 days) or P1Y (1 year).",
		noticeTooLong:     "The notice period %q is longer than five years; ask whether that is right.",
		passed:            "Nothing set up: the last day was %s, %d days ago.",
		passedEndAhead:    "Nothing set up: the deadline has passed, the last day to cancel was %s, %d days ago. The end is still to come: %s.",
		tooFar:            "The last day %s is more than five years away; ask whether that is right.",
		leadTooLong:       "The lead time %q is longer than a year.",
		withoutYear:       "If the person said no year, call frist_anlegen again without one (MM-DD or MM); Mira takes the next.",

		setUpDesc: "Set up a deadline (skill fristen): Mira works out the last day from the end and the notice period, puts a to-do with that day on the person's list and reminds them before it until it is done. Only fill in dates, never work them out.",
		pWhat:     "What is to be done, short, e.g. cancel the phone contract (at most 80 characters)",
		pEnd:      "The end. Without a year unless one was said: MM-DD (15 June: 06-15) or MM when only the month is said (end of June: 06); Mira takes the next. With a year said YYYY-MM-DD or YYYY-MM. Empty when last_day is said",
		pNotice:   "The notice period as an ISO 8601 duration of one unit: P3M (3 months), P2W (2 weeks), P30D (30 days), P1Y (1 year); empty without one",
		pMonthEnd: "true when the notice period is to the end of a month",
		pLastDay:  "Only when the last day itself is said (cancel by 15 March): without a year unless one was said, as MM-DD (03-15), with a year YYYY-MM-DD; then end and notice stay empty",
		pLead:     "How long before to remind, as a duration like notice (P2W for 2 weeks, P3D for 3 days); empty when nothing is said",
		pList:     "The to-do list (name); if the memory has a default list of the person, take it; else empty",

		badArgs:      "The arguments of %s do not fit: %v",
		noOwner:      "I do not know whose deadline this is: there is neither a person nor a room here.",
		unreadable:   "I cannot read the deadlines right now: %v",
		noThread:     "\"%s\" is on the list %s, but I cannot keep the reminder: %v",
		noReminder:   "I cannot keep the reminder; nothing set up: %v",
		replaced:     "The deadline from before is replaced.",
		lastDayToday: "Today is the last day for \"%s\"; it is on the list %s. There is no reminder left.",
		setUp:        "Set up: \"%s\", by %s at the latest; on the list %s. I remind on %s, at 9 each time, and ask whether it is done.",
		request:      "Deadline: %s, by %s",

		planHead:      "Deadline: %s",
		planLastDay:   "Last day: %s",
		planEnd:       "End: %s; notice period: %s",
		planMonthEnd:  " to the end of a month",
		planNoEnd:     "The last day was said as it is.",
		planReminders: "Reminders at 9: %s",
		planTodo:      "To-do \"%s\" on the list %s",
		planBox:       "- [ ] done",
		descr:         "Deadline by Mira: end %s, notice period %s.",
		descrNoEnd:    "Deadline by Mira.",
		noNotice:      "none",

		remind:      "Deadline: \"%s\", by %s – %s. %s Is it done?",
		daysLeft:    "%d days left",
		oneDayLeft:  "1 day left",
		lastDayLeft: "today is the last day",
		nextOne:     "Next reminder: %s.",
		lastOne:     "This is the last reminder.",
		and:         " and ",
		at:          "%s at %s",

		listDesc:       "The open deadlines of the person (or the room) with id, last day and next reminder, also those still resting. For \"Which deadlines do I have?\" and to find one (thread_take with its id).",
		listLine:       "- [%s] %s · by %s · %s\n",
		nextReminder:   "next reminder %s",
		noMoreReminder: "no reminder left",
		noneOpen:       "There are no open deadlines.",

		couldNotTick:   "I could not tick \"%s\" on the list %s; please tick it yourself.",
		couldNotRemove: "I could not delete \"%s\" from the list %s; please delete it yourself.",

		units: [4][2]string{{"day", "days"}, {"week", "weeks"}, {"month", "months"}, {"year", "years"}},
	},
	i18n.IT: {
		lang:              i18n.IT,
		noWhat:            "Manca che cosa va fatto (what).",
		whatTooLong:       "what è più lungo di %d caratteri: %q",
		bothGiven:         "Indica end (%q) con notice oppure last_day (%q), non entrambi.",
		noneGiven:         "Manca la fine (end, con il preavviso notice) o l'ultimo giorno (last_day). Chiedilo.",
		badDay:            "%s %q non va bene; è atteso un giorno come 2027-03-15, oppure senza anno 03-15.",
		noticeWithLastDay: "Con last_day, notice e month_end restano vuoti: l'ultimo giorno è la scadenza stessa.",
		badEnd:            "end %q non va bene; è atteso un giorno come 2027-06-15 o un mese come 2027-06, senza anno 06-15 o 06.",
		badPeriod:         "%s %q non va bene; è attesa una durata ISO 8601 con una sola unità: P3M (3 mesi), P2W (2 settimane), P30D (30 giorni) o P1Y (1 anno).",
		noticeTooLong:     "Il preavviso %q è più lungo di cinque anni; chiedi se è giusto.",
		passed:            "Niente impostato: l'ultimo giorno era %s, %d giorni fa.",
		passedEndAhead:    "Niente impostato: la scadenza è passata, l'ultimo giorno per disdire era %s, %d giorni fa. La fine deve ancora arrivare: %s.",
		tooFar:            "L'ultimo giorno %s è a più di cinque anni da oggi; chiedi se è giusto.",
		leadTooLong:       "L'anticipo %q è più lungo di un anno.",
		withoutYear:       "Se la persona non ha detto l'anno, chiama di nuovo frist_anlegen senza anno (MM-DD o MM); Mira prende il prossimo.",

		setUpDesc: "Imposta una scadenza (skill fristen): Mira calcola l'ultimo giorno dalla fine e dal preavviso, mette un to-do con quel giorno nella lista della persona e glielo ricorda prima, finché non è fatto. Inserisci solo le date, non calcolarle mai.",
		pWhat:     "Che cosa va fatto, in breve, ad es. disdire il contratto del telefono (al massimo 80 caratteri)",
		pEnd:      "La fine (del contratto). Senza anno, a meno che non sia stato detto: MM-DD (15 giugno: 06-15) o MM se è detto solo il mese (fine giugno: 06); Mira prende il prossimo. Con l'anno detto YYYY-MM-DD o YYYY-MM. Vuoto se è detto last_day",
		pNotice:   "Il preavviso come durata ISO 8601 con una sola unità: P3M (3 mesi), P2W (2 settimane), P30D (30 giorni), P1Y (1 anno); vuoto se non c'è",
		pMonthEnd: "true se il preavviso vale per la fine del mese",
		pLastDay:  "Solo se è detto l'ultimo giorno stesso (disdire entro il 15 marzo): senza anno, a meno che non sia stato detto, come MM-DD (03-15), con l'anno YYYY-MM-DD; allora end e notice restano vuoti",
		pLead:     "Quanto prima ricordare, come durata come notice (P2W per 2 settimane, P3D per 3 giorni); vuoto se non è detto niente",
		pList:     "La lista di to-do (nome); se nella memoria c'è una lista predefinita della persona, prendi quella; altrimenti vuoto",

		badArgs:      "I dati per %s non vanno bene: %v",
		noOwner:      "Non so per chi è la scadenza: qui non c'è né una persona né una stanza.",
		unreadable:   "Al momento non riesco a leggere le scadenze: %v",
		noThread:     "\"%s\" è nella lista %s, ma non riesco a tenere il promemoria: %v",
		noReminder:   "Non riesco a tenere il promemoria; niente impostato: %v",
		replaced:     "La scadenza di prima è sostituita.",
		lastDayToday: "Oggi è l'ultimo giorno per \"%s\"; è nella lista %s. Non ci sono più promemoria.",
		setUp:        "Impostato: \"%s\", entro %s; nella lista %s. Lo ricordo nei giorni %s, ogni volta alle 9, e chiedo se è fatto.",
		request:      "Scadenza: %s, entro %s",

		planHead:      "Scadenza: %s",
		planLastDay:   "Ultimo giorno: %s",
		planEnd:       "Fine: %s; preavviso: %s",
		planMonthEnd:  " per la fine del mese",
		planNoEnd:     "L'ultimo giorno è stato detto così.",
		planReminders: "Promemoria alle 9: %s",
		planTodo:      "To-do \"%s\" nella lista %s",
		planBox:       "- [ ] fatto",
		descr:         "Scadenza di Mira: fine %s, preavviso %s.",
		descrNoEnd:    "Scadenza di Mira.",
		noNotice:      "nessuno",

		remind:      "Scadenza: \"%s\", entro %s – %s. %s È fatto?",
		daysLeft:    "mancano %d giorni",
		oneDayLeft:  "manca 1 giorno",
		lastDayLeft: "oggi è l'ultimo giorno",
		nextOne:     "Prossimo promemoria: %s.",
		lastOne:     "Questo è l'ultimo promemoria.",
		and:         " e ",
		at:          "%s alle %s",

		listDesc:       "Le scadenze aperte della persona (o della stanza) con id, ultimo giorno e prossimo promemoria, anche quelle ancora in attesa. Per \"Che scadenze ho?\" e per trovarne una (thread_take con il suo id).",
		listLine:       "- [%s] %s · entro %s · %s\n",
		nextReminder:   "prossimo promemoria %s",
		noMoreReminder: "nessun altro promemoria",
		noneOpen:       "Non ci sono scadenze aperte.",

		couldNotTick:   "Non sono riuscita a spuntare \"%s\" nella lista %s; per favore spuntalo tu.",
		couldNotRemove: "Non sono riuscita a cancellare \"%s\" dalla lista %s; per favore cancellalo tu.",

		units: [4][2]string{{"giorno", "giorni"}, {"settimana", "settimane"}, {"mese", "mesi"}, {"anno", "anni"}},
	},
}

// formatDay: "Montag, 15. März 2027".
func formatDay(tx texts, d time.Time) string { return i18n.FormatDate(tx.lang, d) }

// formatAt: "Montag, 1. März 2027 um 09:00 Uhr".
func formatAt(tx texts, t time.Time, loc *time.Location) string {
	t = t.In(loc)
	return fmt.Sprintf(tx.at, formatDay(tx, t), t.Format("15:04"))
}

// joinTimes names the reminder days: "a, b und c".
func joinTimes(tx texts, ts []time.Time, loc *time.Location) string {
	var days []string
	for _, t := range ts {
		days = append(days, formatDay(tx, t.In(loc)))
	}
	if len(days) <= 1 {
		return strings.Join(days, "")
	}
	return strings.Join(days[:len(days)-1], ", ") + tx.and + days[len(days)-1]
}

func (p Period) words(tx texts) string {
	if p.N == 1 {
		return "1 " + tx.units[p.Unit][0]
	}
	return fmt.Sprintf("%d %s", p.N, tx.units[p.Unit][1])
}

// noticeWords: "3 Monate zum Monatsende", or "keine".
func noticeWords(tx texts, dl Deadline) string {
	if dl.Notice.zero() {
		return tx.noNotice
	}
	s := dl.Notice.words(tx)
	if dl.MonthEnd {
		s += tx.planMonthEnd
	}
	return s
}

// description is the to-do's description and the reminder's details.
func description(tx texts, _ i18n.Lang, dl Deadline) string {
	if dl.End.IsZero() {
		return tx.descrNoEnd
	}
	return fmt.Sprintf(tx.descr, formatDay(tx, dl.End), noticeWords(tx, dl))
}

// plan is the deadline thread's plan: facts written by the code, one box.
func plan(tx texts, dl Deadline, listName string, loc *time.Location) string {
	lines := []string{fmt.Sprintf(tx.planHead, dl.What), fmt.Sprintf(tx.planLastDay, formatDay(tx, dl.LastDay))}
	if dl.End.IsZero() {
		lines = append(lines, tx.planNoEnd)
	} else {
		lines = append(lines, fmt.Sprintf(tx.planEnd, formatDay(tx, dl.End), noticeWords(tx, dl)))
	}
	lines = append(lines, fmt.Sprintf(tx.planReminders, joinTimes(tx, dl.Reminders, loc)),
		fmt.Sprintf(tx.planTodo, dl.What, listName), "", tx.planBox)
	return strings.Join(lines, "\n")
}

// reminderText is the i-th reminder's text: what, by when, the days left
// on its day, the next one or that it is the last, and the question.
func reminderText(tx texts, dl Deadline, i int, _ time.Time, loc *time.Location) string {
	at := dl.Reminders[i].In(loc)
	day := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, loc)
	left := int(dl.LastDay.Sub(day).Hours()/24 + 0.5)
	var leftWords string
	switch left {
	case 0:
		leftWords = tx.lastDayLeft
	case 1:
		leftWords = tx.oneDayLeft
	default:
		leftWords = fmt.Sprintf(tx.daysLeft, left)
	}
	next := tx.lastOne
	if i+1 < len(dl.Reminders) {
		next = fmt.Sprintf(tx.nextOne, formatDay(tx, dl.Reminders[i+1].In(loc)))
	}
	return fmt.Sprintf(tx.remind, dl.What, formatDay(tx, dl.LastDay), leftWords, next)
}
