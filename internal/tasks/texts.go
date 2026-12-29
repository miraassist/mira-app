package tasks

import (
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	askDelete, askOn, askOff string // what a question asks for, %s = the task's title
	// Views.
	viewFailed, viewUnknown, viewState, viewNoData string
	viewMean, viewChange, viewHour, viewNoBaseline string
	viewBaseline, viewToday, viewWeekdays          string
	// Judgements.
	judgeSystem, assessRules, decideRules         string
	secGoal, secQuestion, secObservation, secData string
	secSituation, secMemory, secEarlier           string
	yes, no, nobody                               string
	earlierDecide, earlierQuiet, earlierSaid      string
	// Drafting.
	draftSystem, draftIntro, draftRules, redraft string
	fillBlueprint                                string
	draftFields, draftArea, draftPerson          string
	draftForbidden, alsoSwitches                 string
	// placeRooms, placeFloors, placeLabels head the parts of the house a
	// task's message can go to; placesNone stands for none
	// (docs/spec/room-receiver.md, step 2).
	placeRooms, placeFloors, placeLabels, placesNone                       string
	conditionsAre, judgesItself, noCondition                               string
	blueprintValues, valuesChange                                          string
	groupMembers, groupExcluded, andMore, noMembers, labelFailed           string
	alreadyLow, alreadyLost                                                string
	condBetween, condAfter, condBefore, condAbove, condBelow, condTemplate string
	proposal, planFailed                                                   string
	confirmed, tryObservation, cannot                                      string
	noEntityNamed, unknownEntities                                         string
	// Changing a task.
	findNone, findSeveral, findNoTasks, needsUpdate, notEditable string
	editIntro, editRules, editProposal, editNothing, edited      string
	conditionsChange, newlySwitches, noLongerSwitches, noneShort string
	// Tools.
	listDesc                                             string
	deleteDesc, enableDesc, enableOn, tryDesc, idDesc    string
	none, notFound, deleted, enabledOn                   string
	enabledOff, triedNothing, triedVerdict, triedDecided string
	notMira, needAccess, notLabelled                     string
}

// maxCatalog bounds the entity list in the drafting prompt.
const maxCatalog = 250

func (m *Manager) draftInstruction(goal string, cat []Entity, memory string) string {
	t := m.texts()
	var b strings.Builder
	fmt.Fprintf(&b, t.draftIntro, goal)
	for i, e := range cat {
		if i == maxCatalog {
			break
		}
		fmt.Fprintf(&b, "\n- %s | %s | %s | %s | %s | %s | %s", e.ID, e.Name, e.Area, e.DeviceClass, e.StateClass, e.Unit, e.State)
	}
	domains, entities := m.blocked()
	forbidden := strings.Join(append(append([]string{}, domains...), entities...), ", ")
	if forbidden == "" {
		forbidden = t.draftForbidden
	}
	if memory != "" {
		fmt.Fprintf(&b, "\n\n"+t.secMemory, memory)
	}
	rules := strings.Replace(t.draftRules, "<forbidden>", forbidden, 1)
	listed := t.placesNone
	if m.opts.Places != nil {
		if l := m.opts.Places().Listed(t.placeRooms, t.placeFloors, t.placeLabels); l != "" {
			listed = l
		}
	}
	rules = strings.Replace(rules, "<places>", listed, 1)
	b.WriteString(rules)
	return b.String()
}

// The drafting rules are plain strings, not format strings: they contain
// Home Assistant templates with % signs.
const draftRulesDE = `

Schreib eine Home-Assistant-Automation, die diese Aufgabe erfüllt. Home Assistant entscheidet mit triggers und conditions, WANN etwas geschieht; Mira entscheidet mit ihren Aktionen, WAS gesagt wird.

Miras Aktionen:
- mira.assess: Mira beurteilt mit dem Modell, gemessen am Ziel, ob etwas meldenswert ist, und meldet es dann. data:
  goal: das Ziel in den Worten des Nutzers
  observation: optional, was passiert ist, gern mit Templates, z. B. "{{ trigger.to_state.name }} ist seit {{ now().strftime('%H:%M') }} {{ trigger.to_state.state }}"
  data: optional, Liste von {entity_id, view}; Mira schlägt nach und verdichtet:
    view state: aktueller Zustand
    view same_hour: letzte volle Stunde gegen dieselbe Stunde der letzten 14 Tage (Verbrauch bei Zählern mit state_class total/total_increasing, Mittel bei Messwerten)
    view day: heute bis jetzt gegen dieselben Wochentage der Vorwochen
    view upcoming: nur für Kalender (calendar.*): die Termine von jetzt bis Ende morgen
  cooldown: optional, z. B. "6h": innerhalb dieser Zeit meldet die Aufgabe nur, wenn es wichtiger wird
  area, floor oder label: optional, höchstens eines, nur wenn der Nutzer einen Raum, eine Etage oder einen Teil des Hauses nennt, der die Meldung hören soll („sag oben Bescheid“): die ID aus der Liste unten. Ohne sie hört das ganze Haus die Meldung.
- mira.send_message: feste Nachricht ohne Urteil, wenn klar ist, dass es immer gesagt werden soll (z. B. Wassermelder). data: text, importance (1 nebenbei, 2 wichtig, 3 dringend), optional area, floor oder label wie bei mira.assess. Der Text wird oft erst später vorgelesen: nenne die Uhrzeit per Vorlage und sprich in der Vergangenheit, z. B. "Um {{ now().strftime('%H:%M') }} ging das Licht im Schlafzimmer an."
- mira.decide: Ja/Nein-Urteil mit response_variable, danach condition: template auf {{ d.answer }}, wenn erst Mira entscheiden soll, ob geschaltet wird.

Teile des Hauses für area, floor und label:
<places>

Andere Aktionen (Licht, Radio, Push-Nachricht mit notify.*) nur, wenn der Nutzer ausdrücklich darum bittet, und nur mit ausdrücklich genannten Entitäten. Ein Skript nur, wenn es für Assist freigegeben ist (aus dem Katalog). Niemals: Aktionen ohne Entität als Ziel (mqtt.publish, rest_command.*, scene.apply), Shell-Befehle, Neustarts und was Mira nur mit ausdrücklichem Ja im Gespräch schaltet: <forbidden>.
Faustregeln:
- Steht das Urteil fest (Melder löst aus, Tür geht auf), nimm mira.send_message. Braucht es Abwägung (ungewöhnlich? relevant?), nimm mira.assess.
- "Ungewöhnlich viel/wenig" eines Zählers oder Messwerts: einmal pro Stunde, also trigger time_pattern mit minutes: 15 (die Zahl 15, nicht "/15": das wäre alle 15 Minuten und vier Bewertungen pro Stunde), und mira.assess mit view same_hour, cooldown "6h".
- Zeitfenster wie "nachts" sind conditions (condition: time, after/before), keine eigene Logik.
- Nimm nur Entitäten aus der Liste, und nur so viele, wie die Aufgabe braucht.
- Home-Assistant-Syntax: die Schlüssel im Plural, triggers:, conditions:, actions:; jeder Eintrag darin beginnt mit trigger:, condition: bzw. action:.

Gibt es in der Liste keine Entität, mit der sich die Aufgabe erfüllen lässt, erfinde nichts und baue keine Ersatz-Automation: antworte dann nur {"answer": {"error": ein Satz an den Nutzer, was fehlt}}.

Ist die Aufgabe unklar, weil ein Maßstab fehlt („ungewöhnlich“, „zu viel“, „spät“, „lange“) und steht er auch nicht in dem, was Mira über den Haushalt weiß, dann rate nicht und baue nichts: antworte nur {"answer": {"question": eine kurze Rückfrage an den Nutzer mit einem Vorschlag, z. B. "Was ist für dich eine ungewöhnliche Zeit, etwa zwischen Mitternacht und 6 Uhr?"}}. Steht der Maßstab dort oder in der Aufgabe, setze ihn als feste Bedingung oder festen Wert um (condition: time, numeric_state above/below …), nicht als Urteil von mira.assess.

Sonst antworte nur mit einem JSON-Objekt:
{"answer": {"title": ein bis drei Wörter,
 "summary": ein Satz an den Nutzer in der Du-Form: was du beobachtest und dass du Bescheid sagst, z. B. "Wenn die Nachttischlampe angeht, sage ich dir Bescheid." Nenne darin keine Bedingung, Uhrzeit oder Grenzwerte: die sagt Mira selbst dazu.,
 "automation": die Automation als Text in Home-Assistant-YAML, so wie im Automations-Editor: alias, description (das Ziel), triggers, conditions, actions, mode: single. Setz Zustände wie "on" und "off" in Anführungszeichen.}}`

const draftRulesEN = `

Write a Home Assistant automation that fulfils this task. Home Assistant decides WHEN with triggers and conditions; Mira decides WHAT to say with her actions.

Mira's actions:
- mira.assess: Mira judges with the model, against the goal, whether something is worth a message, and then reports it. data:
  goal: the goal in the user's words
  observation: optional, what happened, with templates if useful, e.g. "{{ trigger.to_state.name }} has been {{ trigger.to_state.state }} since {{ now().strftime('%H:%M') }}"
  data: optional, a list of {entity_id, view}; Mira looks it up and condenses it:
    view state: the current state
    view same_hour: the last full hour against the same hour on the previous 14 days (usage for counters with state_class total/total_increasing, mean for measurements)
    view day: today so far against the same weekdays of earlier weeks
    view upcoming: calendars only (calendar.*): the events from now to the end of tomorrow
  cooldown: optional, e.g. "6h": within it the task only reports again when it gets more important
  area, floor or label: optional, at most one, only when the user names a room, a floor or a part of the house that should hear it ("tell upstairs"): the id from the list below. Without one the whole house hears it.
- mira.send_message: a fixed message without judgement, when it should always be said (e.g. a leak sensor). data: text, importance (1 in passing, 2 important, 3 urgent), optional area, floor or label as for mira.assess. The text is often read out later: give the time with a template and use the past tense, e.g. "At {{ now().strftime('%H:%M') }} the bedroom light went on."
- mira.decide: a yes/no judgement with response_variable, then condition: template on {{ d.answer }}, when Mira should first decide whether to switch.

Parts of the house for area, floor and label:
<places>

Other actions (lights, radio, a push with notify.*) only when the user asks for them explicitly, and only with entities named explicitly. A script only if it is exposed to Assist (from the catalog). Never: actions without an entity as their target (mqtt.publish, rest_command.*, scene.apply), shell commands, restarts and what Mira only switches after an explicit yes in conversation: <forbidden>.
Rules of thumb:
- If the verdict is fixed (a sensor fires, a door opens), use mira.send_message. If it needs weighing (unusual? relevant?), use mira.assess.
- "Unusually much/little" of a counter or measurement: once an hour, i.e. trigger time_pattern with minutes: 15 (the number 15, not "/15": that would be every 15 minutes and four judgements an hour), and mira.assess with view same_hour, cooldown "6h".
- Time windows like "at night" are conditions (condition: time, after/before), not logic of your own.
- Use only entities from the list, and only as many as the task needs.
- Home Assistant syntax: the keys in the plural, triggers:, conditions:, actions:; each entry in them starts with trigger:, condition: or action:.

If no entity in the list can fulfil the task, invent nothing and build no substitute automation: then answer only {"answer": {"error": one sentence to the user saying what is missing}}.

If the task is unclear because a measure is missing ("unusual", "too much", "late", "long") and it is not in what Mira knows about the household either, do not guess and build nothing: answer only {"answer": {"question": a short question back to the user with a suggestion, e.g. "What is an unusual time for you, say between midnight and 6 am?"}}. If the measure is given there or in the task, implement it as a fixed condition or value (condition: time, numeric_state above/below …), not as a judgement of mira.assess.

Otherwise answer only with a JSON object:
{"answer": {"title": one to three words,
 "summary": one sentence to the user: what you watch and that you tell them, e.g. "When the bedside lamp goes on, I'll tell you." Name no condition, time or limit in it: Mira adds that herself.,
 "automation": the automation as text in Home Assistant YAML, as in the automation editor: alias, description (the goal), triggers, conditions, actions, mode: single. Put states such as "on" and "off" in quotes.}}`

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		askDelete: "die Aufgabe „%s“ löschen", askOn: "die Aufgabe „%s“ einschalten", askOff: "die Aufgabe „%s“ ausschalten",
		viewFailed:     "nicht verfügbar (%v)",
		viewUnknown:    "unbekannte Entität",
		viewState:      "%s, seit %s",
		viewNoData:     "keine Statistik für diesen Zeitraum",
		viewMean:       "Mittel",
		viewChange:     "Verbrauch",
		viewHour:       "%s–%s Uhr %s %s %s.",
		viewNoBaseline: "Keine Vergleichswerte.",
		viewBaseline:   "Dieselbe Stunde an %d früheren Tagen: Median %s, Bereich %s–%s %s.",
		viewToday:      "Heute bis %s Uhr %s %s %s.",
		viewWeekdays:   "Dieselben Wochentage bis zu dieser Uhrzeit (%d): Median %s, Bereich %s–%s %s.",

		judgeSystem: "Du beurteilst Beobachtungen aus dem Smart Home eines Haushalts für eine Aufgabe des Nutzers. Behaupte nur, was in Beobachtung, Daten und Kontext steht. Antworte nur mit JSON.",
		assessRules: `
## Antwort
JSON-Objekt:
- importance: 0 = nicht melden (normal, erklärbar oder schon gesagt), 1 = nebenbei, 2 = wichtig, sollte heute jemand ansehen, 3 = dringend, Schaden droht
- spoken: ein bis zwei kurze Sätze zum Vorlesen, Du-Form, Werte als Ziffern, mit Uhrzeit und in der Vergangenheit (die Nachricht wird vielleicht später vorgelesen); leer bei 0
- details: die Langfassung mit den Vergleichswerten
Was du kürzlich schon gesagt hast, meldest du nur wieder, wenn es schlimmer geworden ist.`,
		decideRules: `
## Antwort
JSON-Objekt:
- answer: true oder false, die Antwort auf die Frage
- reason: ein Satz Begründung mit den entscheidenden Werten`,
		secGoal:        "## Aufgabe\n%s\n\n",
		secQuestion:    "## Frage\n%s\n\n",
		secObservation: "## Beobachtung\n%s\n\n",
		secData:        "## Daten\n%s\n\n",
		secSituation:   "## Lage\nJetzt: %s, %s Uhr. Ruhezeit: %s. Zu Hause: %s. Unterwegs: %s.\n\n",
		secMemory:      "## Was Mira über den Haushalt weiß\n%s\n\n",
		secEarlier:     "## Frühere Urteile dieser Aufgabe (neueste zuerst)\n%s\n\n",
		yes:            "ja",
		no:             "nein",
		nobody:         "niemand",
		earlierDecide:  "- %s: Antwort %s – %s\n",
		earlierQuiet:   "- %s: nichts gemeldet\n",
		earlierSaid:    "- %s: Wichtigkeit %d – %s\n",

		draftSystem:    "Du schreibst Home-Assistant-Automationen für Mira, die Assistentin eines Haushalts. Antworte nur mit JSON.",
		draftIntro:     "Aufgabe des Nutzers: %q\n\nEntitäten (id | Name | Bereich | device_class | state_class | Einheit | Zustand jetzt):",
		draftRules:     draftRulesDE,
		redraft:        "\n\nDein letzter Entwurf wurde abgelehnt: %s. Mach einen neuen, der das behebt.",
		fillBlueprint:  "\n\nDu hast den Blueprint %s gewählt. Fülle jetzt seine Eingaben: antworte mit title (ein bis drei Wörter), summary (ein Satz an den Nutzer in der Du-Form, was du beobachtest und dass du Bescheid sagst, mit den Werten in Worten) und inputs. Lass eine Eingabe mit Standard weg, wenn der Wunsch nichts dazu sagt.",
		draftFields:    "\n\nWas im Gespräch dazu geklärt ist (hat Vorrang vor deinen Annahmen):",
		draftArea:      "\n\nDer Auftrag kam am Satelliten im Bereich %s (%s, Satellit %s). „Hier“ heißt dieser Bereich.",
		draftPerson:    "\n\nGesprochen hat %s. „Ich“, „mich“ und „mir“ meinen diese Person; was Mira über sie weiß, steht oben mit.",
		draftForbidden: "nichts weiter",
		placeRooms:     "Räume", placeFloors: "Etagen", placeLabels: "Labels", placesNone: "keine",
		alsoSwitches:     "Dabei schaltet sie außerdem: %s.",
		conditionsAre:    "Bedingung: %s.",
		blueprintValues:  "Werte: %s.",
		groupMembers:     "Heute sind das %d: %s.",
		alreadyLow:       "Schon jetzt schwach: %s.",
		alreadyLost:      "Schon jetzt nicht erreichbar: %s.",
		groupExcluded:    "Ausgenommen: %s; bekommt das Label „Mira: nicht überwachen“ und ist dann in keinem Wächter mehr.",
		andMore:          "und %d weitere",
		noMembers:        "die Auswahl ergibt heute keinen einzigen Sensor (%s); es gibt dort nichts davon",
		labelFailed:      "Die Ausnahme %s (%s) konnte ich nicht setzen, der Wächter ist nicht gespeichert: %v",
		valuesChange:     "Werte bisher: %s; neu: %s.",
		judgesItself:     "Ob es sich lohnt, entscheide ich jedes Mal selbst; eine feste Bedingung gibt es nicht.",
		noCondition:      "Ohne weitere Bedingung.",
		condBetween:      "nur zwischen %s und %s Uhr",
		condAfter:        "nur ab %s Uhr",
		condBefore:       "nur bis %s Uhr",
		condAbove:        "über %s",
		condBelow:        "unter %s",
		condTemplate:     "eine Vorlage muss zutreffen",
		proposal:         "Mein Vorschlag für die Aufgabe %s: %s Soll ich so vorgehen?",
		planFailed:       "Für die Aufgabe „%s“ habe ich keine brauchbare Automation gefunden.",
		cannot:           "Die Aufgabe „%s“ kann ich so nicht übernehmen: %s",
		noEntityNamed:    "keine Entität des Hauses erkannt: nenne sie mit ihrer id (z. B. light.schlafzimmer) oder so, wie sie im Haus heißt; schau sie bei Bedarf nach",
		unknownEntities:  "diese Entitäten gibt es nicht oder sind nicht freigegeben: %s",
		confirmed:        "Gut, die Aufgabe %s läuft.",
		findNone:         "keine Aufgabe passt dazu. Die Aufgaben im Haus: %s. Nimm den Namen einer davon",
		findSeveral:      "mehrere Aufgaben passen: %s. Frag den Nutzer, welche gemeint ist",
		findNoTasks:      "im Haus gibt es keine Aufgaben",
		needsUpdate:      "Aufgaben ändern kann ich noch nicht: die Mira-Integration in Home Assistant braucht dafür ein Update.",
		notEditable:      "Die Aufgabe „%s“ kann ich nicht ändern: sie stammt nicht aus dem Automationseditor von Home Assistant, sondern aus einer YAML-Datei, und wird dort geändert.",
		editIntro:        "Ändere die bestehende Aufgabe „%s“: %s",
		editRules:        "\n\nDie Aufgabe, wie sie jetzt ist (JSON):\n%s\n\nÄndere nur, was die Änderung verlangt; alles andere bleibt genau so (dieselben Schritte, Werte und Reihenfolge, auch alias und description). Antworte mit der ganzen geänderten Automation. Abweichend von oben: title ist der Name der Aufgabe (ihr alias), und summary ist ein Satz an den Nutzer, was sich ändert, bisher und neu, z. B. „bisher bei Sonnenuntergang, neu 30 Minuten danach“.",
		editProposal:     "Die Aufgabe %s: %s Soll ich das so ändern?",
		editNothing:      "An der Aufgabe %s ändert sich damit nichts.",
		edited:           "Geändert: die Aufgabe %s gilt ab jetzt so.",
		conditionsChange: "Bedingung bisher: %s; neu: %s.",
		newlySwitches:    "Neu schaltet sie außerdem: %s.",
		noLongerSwitches: "Sie schaltet nicht mehr: %s.",
		noneShort:        "keine",
		tryObservation:   "Probelauf: kein Auslöser, beurteile die Daten, wie sie jetzt sind.",

		listDesc:     "Listet die Aufgaben: offene Vorschläge und Miras Automationen in Home Assistant, mit an/aus.",
		deleteDesc:   "Löscht eine Aufgabe oder einen Vorschlag anhand der id aus task_list, auch einen Wächter („Pass nicht mehr aufs Wasser auf“).",
		enableDesc:   "Schaltet eine bestehende Aufgabe an oder aus (pausieren, fortsetzen), auch einen Wächter („Pass erstmal nicht aufs Wasser auf“, „Pass wieder aufs Wasser auf“), anhand der id aus task_list.",
		enableOn:     "true schaltet an, false aus.",
		tryDesc:      "Probelauf einer Aufgabe: Mira beurteilt die Daten jetzt, ohne zu melden, und sagt, was sie sagen würde. id aus task_list.",
		idDesc:       "Die id aus task_list.",
		none:         "Keine Aufgaben.",
		notFound:     "keine Aufgabe mit dieser id",
		deleted:      "Aufgabe gelöscht.",
		enabledOn:    "Aufgabe läuft wieder.",
		enabledOff:   "Aufgabe pausiert.",
		triedNothing: "Die Aufgabe enthält kein mira.assess oder mira.decide; sie meldet fest, ohne Urteil.",
		triedVerdict: "Probelauf: Wichtigkeit %d. %s",
		triedDecided: "Probelauf: Antwort %v. %s",
		notMira:      "Das ist keine Aufgabe von Mira.",
		needAccess:   "Mira braucht erst wieder einen Zugang: Einstellungen → Reparaturen.",
		notLabelled:  "Die Aufgabe ist gespeichert, aber nicht als Miras markiert; sie steht deshalb nicht in Miras Aufgaben.",
	},
	i18n.EN: {
		askDelete: "delete the task “%s”", askOn: "switch the task “%s” on", askOff: "switch the task “%s” off",
		viewFailed:     "not available (%v)",
		viewUnknown:    "unknown entity",
		viewState:      "%s, since %s",
		viewNoData:     "no statistics for this period",
		viewMean:       "mean",
		viewChange:     "usage",
		viewHour:       "%s–%s %s %s %s.",
		viewNoBaseline: "No values to compare.",
		viewBaseline:   "The same hour on %d earlier days: median %s, range %s–%s %s.",
		viewToday:      "Today until %s %s %s %s.",
		viewWeekdays:   "The same weekdays up to this time (%d): median %s, range %s–%s %s.",

		judgeSystem: "You judge observations from the smart home of a household for a task of the user. Only claim what observation, data and context say. Answer only with JSON.",
		assessRules: `
## Answer
JSON object:
- importance: 0 = do not report (normal, explainable or already said), 1 = in passing, 2 = important, someone should look today, 3 = urgent, damage is imminent
- spoken: one or two short sentences to be read aloud, values as digits, with the time and in the past tense (the message may be read out later); empty for 0
- details: the long form with the comparison values
What you said recently you only report again if it got worse.`,
		decideRules: `
## Answer
JSON object:
- answer: true or false, the answer to the question
- reason: one sentence with the deciding values`,
		secGoal:        "## Task\n%s\n\n",
		secQuestion:    "## Question\n%s\n\n",
		secObservation: "## Observation\n%s\n\n",
		secData:        "## Data\n%s\n\n",
		secSituation:   "## Situation\nNow: %s, %s. Quiet hours: %s. At home: %s. Away: %s.\n\n",
		secMemory:      "## What Mira knows about the household\n%s\n\n",
		secEarlier:     "## Earlier judgements of this task (newest first)\n%s\n\n",
		yes:            "yes",
		no:             "no",
		nobody:         "nobody",
		earlierDecide:  "- %s: answer %s – %s\n",
		earlierQuiet:   "- %s: nothing reported\n",
		earlierSaid:    "- %s: importance %d – %s\n",

		draftSystem:    "You write Home Assistant automations for Mira, the assistant of a household. Answer only with JSON.",
		draftIntro:     "The user's task: %q\n\nEntities (id | name | area | device_class | state_class | unit | state now):",
		draftRules:     draftRulesEN,
		redraft:        "\n\nYour last draft was refused: %s. Make a new one that fixes it.",
		fillBlueprint:  "\n\nYou chose the blueprint %s. Now fill its inputs: answer with title (one to three words), summary (one sentence to the user saying what you watch and that you tell them, with the values in words) and inputs. Leave out an input with a default when the wish says nothing about it.",
		draftFields:    "\n\nWhat the conversation settled (takes precedence over your assumptions):",
		draftArea:      "\n\nThe task came at the satellite in the area %s (%s, satellite %s). \"Here\" means this area.",
		draftPerson:    "\n\n%s was speaking. \"I\", \"me\" and \"my\" mean this person; what Mira knows about them is included above.",
		draftForbidden: "nothing else",
		placeRooms:     "Rooms", placeFloors: "Floors", placeLabels: "Labels", placesNone: "none",
		alsoSwitches:     "It also switches: %s.",
		conditionsAre:    "Condition: %s.",
		blueprintValues:  "Values: %s.",
		groupMembers:     "Today these are %d: %s.",
		alreadyLow:       "Already low: %s.",
		alreadyLost:      "Already not reachable: %s.",
		groupExcluded:    "Left out: %s; it gets the label \"Mira: don't watch\" and is then in no watch.",
		andMore:          "and %d more",
		noMembers:        "the selection gives not a single sensor today (%s); there is none of them there",
		labelFailed:      "I could not set the exception %s (%s); the watch is not saved: %v",
		valuesChange:     "Values so far: %s; now: %s.",
		judgesItself:     "Whether it is worth it, I decide each time myself; there is no fixed condition.",
		noCondition:      "No further condition.",
		condBetween:      "only between %s and %s",
		condAfter:        "only from %s",
		condBefore:       "only until %s",
		condAbove:        "above %s",
		condBelow:        "below %s",
		condTemplate:     "a template must hold",
		proposal:         "My proposal for the task %s: %s Shall I go ahead?",
		planFailed:       "I found no usable automation for the task \"%s\".",
		cannot:           "I cannot take on the task \"%s\" like this: %s",
		noEntityNamed:    "no entity of the house recognised: name it by its id (e.g. light.bedroom) or as it is called in the house; look it up if needed",
		unknownEntities:  "these entities do not exist or are not exposed: %s",
		confirmed:        "Good, the task %s is running.",
		findNone:         "no task fits. The tasks of the house: %s. Take the name of one of them",
		findSeveral:      "several tasks fit: %s. Ask the user which one is meant",
		findNoTasks:      "the house has no tasks",
		needsUpdate:      "I cannot change tasks yet: the Mira integration in Home Assistant needs an update for it.",
		notEditable:      "I cannot change the task \"%s\": it does not come from Home Assistant's automation editor but from a YAML file, and is changed there.",
		editIntro:        "Change the existing task \"%s\": %s",
		editRules:        "\n\nThe task as it is now (JSON):\n%s\n\nChange only what the change asks for; everything else stays exactly as it is (the same steps, values and order, also alias and description). Answer with the whole changed automation. Unlike above: title is the task's name (its alias), and summary is one sentence to the user saying what changes, before and after, e.g. \"so far at sunset, now 30 minutes later\".",
		editProposal:     "The task %s: %s Shall I change it like this?",
		editNothing:      "That changes nothing about the task %s.",
		edited:           "Changed: the task %s works like this from now on.",
		conditionsChange: "Condition so far: %s; now: %s.",
		newlySwitches:    "It now also switches: %s.",
		noLongerSwitches: "It no longer switches: %s.",
		noneShort:        "none",
		tryObservation:   "Dry run: no trigger, judge the data as they are now.",

		listDesc:     "Lists the tasks: open proposals and Mira's automations in Home Assistant, with on/off.",
		deleteDesc:   "Deletes a task or a proposal by its id from task_list, a watch too (\"stop watching the water\").",
		enableDesc:   "Switches an existing task on or off (pause, resume), a watch too (\"stop watching the water for now\", \"watch the water again\"), by its id from task_list.",
		enableOn:     "true switches on, false off.",
		tryDesc:      "Dry run of a task: Mira judges the data now, without reporting, and says what she would say. id from task_list.",
		idDesc:       "The id from task_list.",
		none:         "No tasks.",
		notFound:     "no task with this id",
		deleted:      "Task deleted.",
		enabledOn:    "Task running again.",
		enabledOff:   "Task paused.",
		triedNothing: "The task has no mira.assess or mira.decide; it reports fixed, without judgement.",
		triedVerdict: "Dry run: importance %d. %s",
		triedDecided: "Dry run: answer %v. %s",
		notMira:      "That is not one of Mira's tasks.",
		needAccess:   "Mira needs an access again first: Settings → Repairs.",
		notLabelled:  "The task is saved but not marked as Mira's, so it does not show among Mira's tasks.",
	},
	i18n.IT: {
		askDelete: "eliminare l'attività «%s»", askOn: "attivare l'attività «%s»", askOff: "disattivare l'attività «%s»",
		viewFailed:     "non disponibile (%v)",
		viewUnknown:    "entità sconosciuta",
		viewState:      "%s, da %s",
		viewNoData:     "nessuna statistica per questo periodo",
		viewMean:       "media",
		viewChange:     "consumo",
		viewHour:       "%s–%s %s %s %s.",
		viewNoBaseline: "Nessun valore di confronto.",
		viewBaseline:   "La stessa ora in %d giorni precedenti: mediana %s, intervallo %s–%s %s.",
		viewToday:      "Oggi fino alle %s %s %s %s.",
		viewWeekdays:   "Gli stessi giorni della settimana fino a quest'ora (%d): mediana %s, intervallo %s–%s %s.",

		judgeSystem: "Valuti osservazioni dalla casa intelligente di una famiglia per un compito dell'utente. Afferma solo ciò che dicono osservazione, dati e contesto. Rispondi solo con JSON.",
		assessRules: `
## Risposta
Oggetto JSON:
- importance: 0 = non segnalare (normale, spiegabile o già detto), 1 = di passaggio, 2 = importante, qualcuno dovrebbe guardarci oggi, 3 = urgente, si rischia un danno
- spoken: una o due frasi brevi da leggere ad alta voce, dando del tu, valori in cifre, con l'ora e al passato (il messaggio potrebbe essere letto più tardi); vuoto per 0
- details: la versione lunga con i valori di confronto
Ciò che hai detto di recente lo segnali di nuovo solo se è peggiorato.`,
		decideRules: `
## Risposta
Oggetto JSON:
- answer: true o false, la risposta alla domanda
- reason: una frase di motivazione con i valori decisivi`,
		secGoal:        "## Attività\n%s\n\n",
		secQuestion:    "## Domanda\n%s\n\n",
		secObservation: "## Osservazione\n%s\n\n",
		secData:        "## Dati\n%s\n\n",
		secSituation:   "## Situazione\nAdesso: %s, %s. Ore di silenzio: %s. A casa: %s. Fuori: %s.\n\n",
		secMemory:      "## Cosa sa Mira della famiglia\n%s\n\n",
		secEarlier:     "## Valutazioni precedenti di questo compito (dalla più recente)\n%s\n\n",
		yes:            "sì",
		no:             "no",
		nobody:         "nessuno",
		earlierDecide:  "- %s: risposta %s – %s\n",
		earlierQuiet:   "- %s: nulla segnalato\n",
		earlierSaid:    "- %s: importanza %d – %s\n",

		draftSystem:    "Scrivi automazioni di Home Assistant per Mira, l'assistente di una famiglia. Rispondi solo con JSON.",
		draftIntro:     "Il compito dell'utente: %q\n\nEntità (id | nome | area | device_class | state_class | unità | stato attuale):",
		draftRules:     draftRulesIT,
		redraft:        "\n\nLa tua ultima bozza è stata rifiutata: %s. Fanne una nuova che lo risolva.",
		fillBlueprint:  "\n\nHai scelto il blueprint %s. Ora compila i suoi input: rispondi con title (da una a tre parole), summary (una frase all'utente, dandogli del tu, che dice cosa sorvegli e che glielo dirai, con i valori a parole) e inputs. Tralascia un input con un valore predefinito quando il desiderio non dice nulla al riguardo.",
		draftFields:    "\n\nCiò che la conversazione ha chiarito (ha la precedenza sulle tue ipotesi):",
		draftArea:      "\n\nIl compito è arrivato dal satellite nell'area %s (%s, satellite %s). \"Qui\" significa quest'area.",
		draftPerson:    "\n\nHa parlato %s. \"Io\", \"me\", \"mi\" e \"mio\" indicano questa persona; ciò che Mira sa di lei è incluso sopra.",
		draftForbidden: "nient'altro",
		placeRooms:     "Stanze", placeFloors: "Piani", placeLabels: "Etichette", placesNone: "nessuno",
		alsoSwitches:     "Inoltre comanda: %s.",
		conditionsAre:    "Condizione: %s.",
		blueprintValues:  "Valori: %s.",
		groupMembers:     "Oggi sono %d: %s.",
		alreadyLow:       "Già scarichi: %s.",
		alreadyLost:      "Già non raggiungibili: %s.",
		groupExcluded:    "Escluso: %s; riceve l'etichetta \"Mira: non sorvegliare\" e non è più in nessuna sorveglianza.",
		andMore:          "e altri %d",
		noMembers:        "la selezione oggi non dà nemmeno un sensore (%s); lì non ce n'è nessuno",
		labelFailed:      "Non sono riuscita a impostare l'eccezione %s (%s); la sorveglianza non è salvata: %v",
		valuesChange:     "Valori finora: %s; ora: %s.",
		judgesItself:     "Se ne vale la pena lo decido io ogni volta; non c'è una condizione fissa.",
		noCondition:      "Nessun'altra condizione.",
		condBetween:      "solo tra le %s e le %s",
		condAfter:        "solo dalle %s",
		condBefore:       "solo fino alle %s",
		condAbove:        "sopra %s",
		condBelow:        "sotto %s",
		condTemplate:     "un template deve essere vero",
		proposal:         "La mia proposta per il compito %s: %s Procedo così?",
		planFailed:       "Non ho trovato un'automazione utilizzabile per il compito \"%s\".",
		cannot:           "Non posso occuparmi così del compito \"%s\": %s",
		noEntityNamed:    "nessuna entità della casa riconosciuta: indicala con il suo id (p. es. light.camera_da_letto) o come si chiama in casa; se serve, cercala",
		unknownEntities:  "queste entità non esistono o non sono esposte: %s",
		confirmed:        "Bene, il compito %s è attivo.",
		findNone:         "nessun compito corrisponde. I compiti della casa: %s. Prendi il nome di una di queste",
		findSeveral:      "corrispondono più compiti: %s. Chiedi all'utente quale intende",
		findNoTasks:      "in casa non ci sono compiti",
		needsUpdate:      "Non posso ancora modificare i compiti: l'integrazione Mira in Home Assistant ha bisogno di un aggiornamento.",
		notEditable:      "Non posso modificare il compito \"%s\": non viene dall'editor delle automazioni di Home Assistant ma da un file YAML, e si modifica lì.",
		editIntro:        "Modifica il compito esistente \"%s\": %s",
		editRules:        "\n\nIl compito com'è adesso (JSON):\n%s\n\nCambia solo ciò che la modifica richiede; tutto il resto resta esattamente com'è (gli stessi passi, valori e ordine, anche alias e description). Rispondi con l'intera automazione modificata. Diversamente da sopra: title è il nome del compito (il suo alias), e summary è una frase all'utente che dice cosa cambia, prima e dopo, p. es. \"finora al tramonto, ora 30 minuti dopo\".",
		editProposal:     "Il compito %s: %s La modifico così?",
		editNothing:      "Così il compito %s non cambia.",
		edited:           "Modificato: il compito %s d'ora in poi funziona così.",
		conditionsChange: "Condizione finora: %s; ora: %s.",
		newlySwitches:    "Ora comanda inoltre: %s.",
		noLongerSwitches: "Non comanda più: %s.",
		noneShort:        "nessuna",
		tryObservation:   "Prova: nessun trigger, valuta i dati come sono adesso.",

		listDesc:     "Elenca i compiti: proposte aperte e automazioni di Mira in Home Assistant, con attiva/disattivata.",
		deleteDesc:   "Cancella un compito o una proposta con il suo id da task_list, anche una sorveglianza (\"smetti di sorvegliare l'acqua\").",
		enableDesc:   "Attiva o disattiva un compito esistente (mettere in pausa, riprendere), anche una sorveglianza (\"per ora smetti di sorvegliare l'acqua\", \"sorveglia di nuovo l'acqua\"), con il suo id da task_list.",
		enableOn:     "true attiva, false disattiva.",
		tryDesc:      "Prova di un compito: Mira valuta i dati adesso, senza segnalare, e dice cosa direbbe. id da task_list.",
		idDesc:       "L'id da task_list.",
		none:         "Nessun compito.",
		notFound:     "nessun compito con questo id",
		deleted:      "Attività cancellata.",
		enabledOn:    "Attività di nuovo attiva.",
		enabledOff:   "Attività in pausa.",
		triedNothing: "Il compito non contiene mira.assess né mira.decide; segnala in modo fisso, senza valutazione.",
		triedVerdict: "Prova: importanza %d. %s",
		triedDecided: "Prova: risposta %v. %s",
		notMira:      "Questo non è un compito di Mira.",
		needAccess:   "Prima Mira ha di nuovo bisogno di un accesso: Impostazioni → Riparazioni.",
		notLabelled:  "Il compito è salvato ma non è contrassegnato come di Mira, quindi non compare tra i compiti di Mira.",
	},
}

const draftRulesIT = `

Scrivi un'automazione di Home Assistant che svolga questo compito. Home Assistant decide QUANDO con triggers e conditions; Mira decide COSA dire con le sue azioni.

Le azioni di Mira:
- mira.assess: Mira valuta con il modello, rispetto all'obiettivo, se qualcosa merita un messaggio, e poi lo segnala. data:
  goal: l'obiettivo con le parole dell'utente
  observation: facoltativo, cosa è successo, con template se utile, p. es. "{{ trigger.to_state.name }} è {{ trigger.to_state.state }} dalle {{ now().strftime('%H:%M') }}"
  data: facoltativo, una lista di {entity_id, view}; Mira la consulta e la riassume:
    view state: lo stato attuale
    view same_hour: l'ultima ora piena confrontata con la stessa ora dei 14 giorni precedenti (consumo per i contatori con state_class total/total_increasing, media per le misure)
    view day: oggi fino ad ora confrontato con gli stessi giorni della settimana delle settimane precedenti
    view upcoming: solo per i calendari (calendar.*): gli eventi da adesso alla fine di domani
  cooldown: facoltativo, p. es. "6h": entro questo tempo il compito segnala di nuovo solo se diventa più importante
  area, floor o label: facoltativo, al massimo uno, solo quando l'utente nomina una stanza, un piano o una parte della casa che deve sentirlo ("avvisa di sopra"): l'id dall'elenco qui sotto. Senza, lo sente tutta la casa.
- mira.send_message: un messaggio fisso senza valutazione, quando va detto sempre (p. es. un sensore di perdite d'acqua). data: text, importance (1 di passaggio, 2 importante, 3 urgente), facoltativo area, floor o label come per mira.assess. Il testo spesso viene letto più tardi: indica l'ora con un template e usa il passato, p. es. "Alle {{ now().strftime('%H:%M') }} si è accesa la luce della camera da letto."
- mira.decide: una valutazione sì/no con response_variable, poi condition: template su {{ d.answer }}, quando Mira deve prima decidere se comandare qualcosa.

Parti della casa per area, floor e label:
<places>

Altre azioni (luci, radio, una notifica push con notify.*) solo quando l'utente le chiede esplicitamente, e solo con entità nominate esplicitamente. Uno script solo se è esposto ad Assist (dal catalogo). Mai: azioni senza un'entità come destinazione (mqtt.publish, rest_command.*, scene.apply), comandi di shell, riavvii e ciò che Mira comanda solo dopo un sì esplicito nella conversazione: <forbidden>.
Regole pratiche:
- Se il verdetto è certo (un sensore scatta, una porta si apre), usa mira.send_message. Se serve una valutazione (insolito? rilevante?), usa mira.assess.
- "Insolitamente tanto/poco" di un contatore o di una misura: una volta all'ora, cioè trigger time_pattern con minutes: 15 (il numero 15, non "/15": sarebbe ogni 15 minuti e quattro valutazioni all'ora), e mira.assess con view same_hour, cooldown "6h".
- Fasce orarie come "di notte" sono conditions (condition: time, after/before), non logica tua.
- Usa solo entità della lista, e solo quante ne servono al compito.
- Sintassi di Home Assistant: le chiavi al plurale, triggers:, conditions:, actions:; ogni voce al loro interno inizia con trigger:, condition: o action:.

Se nessuna entità della lista può svolgere il compito, non inventare nulla e non costruire un'automazione sostitutiva: rispondi allora solo {"answer": {"error": una frase all'utente che dice cosa manca}}.

Se il compito non è chiaro perché manca un criterio ("insolito", "troppo", "tardi", "a lungo") e non c'è nemmeno in ciò che Mira sa della famiglia, non tirare a indovinare e non costruire nulla: rispondi solo {"answer": {"question": una breve domanda all'utente con una proposta, p. es. "Per te qual è un orario insolito, diciamo tra mezzanotte e le 6?"}}. Se il criterio è indicato lì o nel compito, realizzalo come condizione fissa o valore fisso (condition: time, numeric_state above/below …), non come valutazione di mira.assess.

Altrimenti rispondi solo con un oggetto JSON:
{"answer": {"title": da una a tre parole,
 "summary": una frase all'utente, dandogli del tu: cosa sorvegli e che glielo dirai, p. es. "Quando si accende la lampada sul comodino, te lo dico." Non indicarvi nessuna condizione, orario o soglia: li aggiunge Mira stessa.,
 "automation": l'automazione come testo in YAML di Home Assistant, come nell'editor delle automazioni: alias, description (l'obiettivo), triggers, conditions, actions, mode: single. Metti stati come "on" e "off" tra virgolette.}}`
