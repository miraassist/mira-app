package watch

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	// catalog introduces the blueprints to the planner and says how to
	// answer with one.
	catalog string
	// about says per blueprint what it watches; labels name the inputs as
	// the proposal says them; messages are the entries' texts, Home
	// Assistant templates over the blueprint's variables.
	about, labels, messages                               map[string]string
	entityIn, numberIn, textIn, defaultIs                 string
	areaIn, floorIn, groupIn, booleanIn, timeIn, optional string
	notATime, notABoolean                                 string
	unknownBlueprint, notReady, unknownInput, notANumber  string
	outOfRange, notAnEntity, wrongEntity, badWindows, gap string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		catalog: "\n\nBlueprints: fertige, geprüfte Wächter in Home Assistant. Passt einer zum Wunsch, nimm ihn statt einer eigenen Automation: antworte dann nur {\"answer\": {\"blueprint\": der Name}}; seine Eingaben füllst du danach. Will der Nutzer etwas, das keine Eingabe abdeckt, bau nichts drumherum: antworte {\"answer\": {\"error\": was davon nicht geht}}.",
		about: map[string]string{
			"water_runs_on":            "Wasser läuft ohne Pause: der Wasserzähler ändert sich duration Minuten lang immer wieder (Pausen kürzer als gap Minuten zählen als Laufen), dann eine Meldung, einmal je Durchlauf",
			"water_never_rests":        "Wasser ruht nie: der Wasserzähler steht in window Stunden nie rest Stunden still (tropfender Hahn, Spülung läuft nach), dann eine Meldung, solange es so bleibt alle window Stunden",
			"daily_routine":            "Tagesablauf eines Geräts: seine Leistung liegt jeden Tag zu festen Zeiten über on_above Watt (windows, z. B. 07:40-11:40, 14:20-21:00); weicht es länger als tolerance Minuten davon ab, eine Meldung",
			"duty_cycle":               "Takt eines Geräts, das den ganzen Tag an- und ausgeht (Kühlschrank, Gefriertruhe): läuft es länger als max_on Minuten ohne Pause über on_above Watt (Tür offen?) oder ist es länger als max_off Minuten aus (Strom weg, defekt?), eine Meldung; max_on und max_off länger als sein längster normaler Lauf und seine längste normale Pause aus device_profile",
			"left_on":                  "Licht bleibt an (Wächtergruppe aus Lichtern): ein Licht ist hours Stunden an, dann eine Meldung mit allen, die so lange an sind; only_away true: nur, während niemand zu Hause ist",
			"open_while_away":          "offen, während niemand zu Hause ist (Wächtergruppe aus Fenstern und Türen): niemand ist zu Hause und eins ist delay Minuten lang offen; sie geht dann an jede Person einzeln aufs Handy",
			"open_at_night":            "nachts offen (Fenster und Türen): zwischen night_start und night_end (Uhrzeiten HH:MM, die Nacht so, wie der Nutzer sie sagt) ist eins delay Minuten lang offen",
			"open_too_long":            "zu lange offen (Fenster und Türen): eins ist minutes Minuten offen",
			"motion_while_away":        "Bewegung, während niemand zu Hause ist (Wächtergruppe aus Bewegungs- und Präsenzmeldern)",
			"motion_at_night":          "Bewegung nachts (Bewegungs- und Präsenzmelder): zwischen night_start und night_end (Uhrzeiten HH:MM)",
			"temperature_out_of_range": "zu kalt oder zu warm (Wächtergruppe aus Temperatursensoren): eine Temperatur liegt minutes Minuten unter below oder über above °C (mindestens eins von beiden)",
			"battery_low":              "Batterien (Wächtergruppe aus allen Batterien des Hauses: Sensoren in Prozent und Melder für schwache Batterie): einmal am Tag um at (Uhrzeit HH:MM) eine Meldung mit allen, die unter below Prozent liegen oder schwach melden, je Gerät; solange eine schwach bleibt, jeden Tag wieder",
			"unreachable":              "Geräte, die nicht erreichbar sind (Wächtergruppe aus den Entitäten der Geräte des Hauses): einmal am Tag um at (Uhrzeit HH:MM) eine Meldung mit allen Geräten, die seit hours Stunden nicht verfügbar sind; solange eins weg bleibt, jeden Tag wieder",
			"device_run":               "Gerätelauf eines Geräts, das ab und zu ein Programm fährt (Spülmaschine, Waschmaschine): ein Lauf beginnt über on_above Watt und endet nach off_for Minuten darunter (länger als die Pausen im Programm); läuft er länger als max_minutes, eine Meldung; endet er ohne Spitze über heat_above Watt (0: nicht prüfen), eine Meldung, dass es nicht aufgeheizt hat; die Zahlen aus device_profile",
		},
		labels: map[string]string{
			"meter": "Zähler", "gap": "Pause bis", "duration": "Dauer", "rest": "Ruhe", "window": "Zeitraum",
			"power": "Leistung", "on_above": "an ab", "windows": "Zeiten", "tolerance": "Toleranz",
			"max_on": "längster Lauf", "max_off": "längste Pause", "off_for": "Ende nach", "max_minutes": "längster Lauf",
			"heat_above": "Heizen ab",
			"areas":      "Bereiche", "floors": "Etagen", "group": "Gruppen-Helfer", "hours": "Stunden", "only_away": "nur wenn niemand da ist",
			"delay": "Verzögerung", "night_start": "Nacht ab", "night_end": "Nacht bis", "minutes": "Minuten", "below": "unter", "above": "über", "at": "um",
		},
		messages: map[string]string{
			"water_runs_on":            "Um {{ now().strftime('%H:%M') }} Uhr lief seit {{ duration }} Minuten Wasser ohne Pause. Zählerstand: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"water_never_rests":        "Um {{ now().strftime('%H:%M') }} Uhr: Der Wasserzähler stand in den letzten {{ window }} Stunden keine {{ rest }} Stunden still. Vielleicht tropft ein Hahn oder die Spülung läuft nach. Zählerstand: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"daily_routine":            "Um {{ now().strftime('%H:%M') }} Uhr wich {{ state_attr(power, 'friendly_name') }} von seinem Tagesablauf ab: {{ states(power) }} W, erwartet {{ 'an' if expected_on else 'aus' }}.",
			"duty_cycle":               "{% if trigger.id == 'on' %}Um {{ now().strftime('%H:%M') }} Uhr lief {{ state_attr(power, 'friendly_name') }} seit {{ max_on }} Minuten ohne Pause ({{ states(power) }} W). Ist eine Tür offen?{% else %}Um {{ now().strftime('%H:%M') }} Uhr lief {{ state_attr(power, 'friendly_name') }} seit {{ max_off }} Minuten nicht mehr. Ist der Strom weg oder ist es defekt?{% endif %}",
			"left_on":                  "{{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'sind' if breaking | count > 1 else 'ist' }} seit {{ hours }} Stunden an.",
			"open_while_away":          "Niemand ist zu Hause, aber {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'sind' if breaking | count > 1 else 'ist' }} offen.",
			"open_at_night":            "Es ist {{ now().strftime('%H:%M') }} Uhr und {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'sind' if breaking | count > 1 else 'ist' }} noch offen.",
			"open_too_long":            "{{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'sind' if breaking | count > 1 else 'ist' }} seit {{ minutes }} Minuten offen.",
			"motion_while_away":        "Bewegung bei {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}, obwohl niemand zu Hause ist.",
			"motion_at_night":          "Bewegung bei {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} um {{ now().strftime('%H:%M') }} Uhr.",
			"temperature_out_of_range": "{% for b in breaking %}{{ b.name }}: {{ b.value }} °C, {{ 'unter' if b.low else 'über' }} {{ below if b.low else above }} °C.{{ ' ' if not loop.last }}{% endfor %}",
			"battery_low":              "Batterie fast leer: {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"unreachable":              "Nicht erreichbar: {{ breaking[:-1] | join(', ') ~ ' und ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"device_run":               "{% if what == 'long' %}Um {{ now().strftime('%H:%M') }} Uhr lief {{ state_attr(power, 'friendly_name') }} schon {{ max_minutes }} Minuten, länger als sonst.{% else %}Um {{ now().strftime('%H:%M') }} Uhr war {{ state_attr(power, 'friendly_name') }} nach {{ minutes }} Minuten fertig, hat aber nicht aufgeheizt (nie über {{ heat_above }} W).{% endif %}",
		},
		entityIn:  "Entität %s mit device_class %s",
		numberIn:  "Zahl %s–%s %s",
		textIn:    "Text",
		defaultIs: ", Standard %v",
		areaIn:    "Liste von Bereichs-ids", floorIn: "Liste von Etagen-ids", groupIn: "id eines Gruppen-Helfers",
		booleanIn: "true oder false", timeIn: "Uhrzeit HH:MM", optional: ", optional",
		notATime: "die Eingabe %s braucht eine Uhrzeit wie 23:00, nicht %v", notABoolean: "die Eingabe %s braucht true oder false, nicht %v",
		unknownBlueprint: "den Blueprint %q gibt es nicht; nimm einen aus der Liste oder schreib eine eigene Automation",
		notReady:         "der Blueprint %q ist in Home Assistant nicht bereit (%v); schreib eine eigene Automation",
		unknownInput:     "der Blueprint %s hat keine Eingabe %q; seine Eingaben: %s",
		notANumber:       "die Eingabe %s braucht eine Zahl, nicht %v",
		outOfRange:       "die Eingabe %s liegt mit %v außerhalb von %s–%s",
		notAnEntity:      "die Eingabe %s braucht die id einer Entität, nicht %v",
		wrongEntity:      "die Eingabe %s braucht eine Entität %s mit device_class %s aus der Liste; %s ist das nicht",
		badWindows:       "die Eingabe %s braucht Zeiten wie 07:40-11:40, 14:20-21:00, nicht %q",
		gap:              "die Pause (gap %v min) muss kürzer sein als die Dauer (duration %v min)",
	},
	i18n.EN: {
		catalog: "\n\nBlueprints: ready, checked watches in Home Assistant. If one fits the wish, take it instead of an automation of your own: then answer only {\"answer\": {\"blueprint\": the name}}; you fill its inputs afterwards. If the user wants something no input covers, build nothing around it: answer {\"answer\": {\"error\": what of it cannot be done}}.",
		about: map[string]string{
			"water_runs_on":            "water runs without a pause: the water meter keeps changing for duration minutes (pauses shorter than gap minutes count as running), then a message, once per streak",
			"water_never_rests":        "water never rests: the water meter never stands still for rest hours within window hours (a dripping tap, a toilet that runs on), then a message, every window hours while it stays so",
			"daily_routine":            "a device's daily routine: its power is above on_above watts at fixed times every day (windows, e.g. 07:40-11:40, 14:20-21:00); when it differs from that for longer than tolerance minutes, a message",
			"duty_cycle":               "the cycle of a device that switches on and off all day (a fridge, a freezer): when it runs above on_above watts for longer than max_on minutes without a pause (a door open?) or is off for longer than max_off minutes (power gone, broken?), a message; max_on and max_off longer than its longest normal run and pause from device_profile",
			"left_on":                  "lights left on (a watch group of lights): a light has been on for hours hours, then a message naming all on that long; only_away true: only while nobody is home",
			"open_while_away":          "open while nobody is home (a watch group of windows and doors): nobody is home and one is open for delay minutes; the message then goes to every person's phone",
			"open_at_night":            "open at night (windows and doors): between night_start and night_end (times HH:MM, the night as the user says it) one is open for delay minutes",
			"open_too_long":            "open too long (windows and doors): one has been open for minutes minutes",
			"motion_while_away":        "motion while nobody is home (a watch group of motion and presence sensors)",
			"motion_at_night":          "motion at night (motion and presence sensors): between night_start and night_end (times HH:MM)",
			"temperature_out_of_range": "too cold or too warm (a watch group of temperature sensors): a temperature is below below or above above °C for minutes minutes (at least one of the two)",
			"battery_low":              "batteries (a watch group of every battery in the house: sensors in percent and low-battery sensors): once a day at at (time HH:MM) a message naming every one below below percent or reporting low, by device; while one stays low, again every day",
			"unreachable":              "devices that cannot be reached (a watch group of the entities of the house's devices): once a day at at (time HH:MM) a message naming every device unavailable for hours hours; while one stays lost, again every day",
			"device_run":               "the device run of a device that runs a programme now and then (a dishwasher, a washing machine): a run starts above on_above watts and ends after off_for minutes below (longer than the programme's pauses); when it runs longer than max_minutes, a message; when it ends without a peak above heat_above watts (0: no check), a message that it did not heat; the numbers from device_profile",
		},
		labels: map[string]string{
			"meter": "meter", "gap": "pause up to", "duration": "duration", "rest": "rest", "window": "window",
			"power": "power", "on_above": "on above", "windows": "times", "tolerance": "tolerance",
			"max_on": "longest run", "max_off": "longest pause", "off_for": "end after", "max_minutes": "longest run",
			"heat_above": "heating above",
			"areas":      "areas", "floors": "floors", "group": "group helper", "hours": "hours", "only_away": "only while nobody is home",
			"delay": "delay", "night_start": "night from", "night_end": "night until", "minutes": "minutes", "below": "below", "above": "above", "at": "at",
		},
		messages: map[string]string{
			"water_runs_on":            "At {{ now().strftime('%H:%M') }} water had run for {{ duration }} minutes without a pause. Meter: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"water_never_rests":        "At {{ now().strftime('%H:%M') }} the water meter had not stood still for {{ rest }} hours within the last {{ window }} hours. A tap may be dripping or the toilet running on. Meter: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"daily_routine":            "At {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} left its daily routine: {{ states(power) }} W, expected {{ 'on' if expected_on else 'off' }}.",
			"duty_cycle":               "{% if trigger.id == 'on' %}At {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} had run for {{ max_on }} minutes without a pause ({{ states(power) }} W). Is a door open?{% else %}At {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} had not run for {{ max_off }} minutes. Is the power gone, or is it broken?{% endif %}",
			"left_on":                  "{{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'are' if breaking | count > 1 else 'is' }} on for {{ hours }} hours.",
			"open_while_away":          "Nobody is home, but {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'are' if breaking | count > 1 else 'is' }} open.",
			"open_at_night":            "It is {{ now().strftime('%H:%M') }} and {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'are' if breaking | count > 1 else 'is' }} still open.",
			"open_too_long":            "{{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} {{ 'are' if breaking | count > 1 else 'is' }} open for {{ minutes }} minutes.",
			"motion_while_away":        "Motion at {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}, though nobody is home.",
			"motion_at_night":          "Motion at {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} at {{ now().strftime('%H:%M') }}.",
			"temperature_out_of_range": "{% for b in breaking %}{{ b.name }}: {{ b.value }} °C, {{ 'below' if b.low else 'above' }} {{ below if b.low else above }} °C.{{ ' ' if not loop.last }}{% endfor %}",
			"battery_low":              "Battery low: {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"unreachable":              "Not reachable: {{ breaking[:-1] | join(', ') ~ ' and ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"device_run":               "{% if what == 'long' %}At {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} had been running for {{ max_minutes }} minutes, longer than usual.{% else %}At {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} finished a run of {{ minutes }} minutes, but did not heat (never above {{ heat_above }} W).{% endif %}",
		},
		entityIn:  "entity %s with device_class %s",
		numberIn:  "number %s–%s %s",
		textIn:    "text",
		defaultIs: ", default %v",
		areaIn:    "list of area ids", floorIn: "list of floor ids", groupIn: "id of a group helper",
		booleanIn: "true or false", timeIn: "time HH:MM", optional: ", optional",
		notATime: "the input %s needs a time like 23:00, not %v", notABoolean: "the input %s needs true or false, not %v",
		unknownBlueprint: "there is no blueprint %q; take one from the list or write an automation of your own",
		notReady:         "the blueprint %q is not ready in Home Assistant (%v); write an automation of your own",
		unknownInput:     "the blueprint %s has no input %q; its inputs: %s",
		notANumber:       "the input %s needs a number, not %v",
		outOfRange:       "the input %s is %v, outside %s–%s",
		notAnEntity:      "the input %s needs an entity's id, not %v",
		wrongEntity:      "the input %s needs a %s entity with device_class %s from the list; %s is not one",
		badWindows:       "the input %s needs times like 07:40-11:40, 14:20-21:00, not %q",
		gap:              "the pause (gap %v min) must be shorter than the duration (duration %v min)",
	},
	i18n.IT: {
		catalog: "\n\nBlueprint: sorveglianze pronte e collaudate in Home Assistant. Se uno corrisponde al desiderio, usalo invece di un'automazione tua: rispondi allora solo {\"answer\": {\"blueprint\": il nome}}; i suoi input li compili dopo. Se l'utente vuole qualcosa che nessun input copre, non costruirci nulla intorno: rispondi {\"answer\": {\"error\": cosa non si può fare}}.",
		about: map[string]string{
			"water_runs_on":            "l'acqua scorre senza pausa: il contatore dell'acqua continua a cambiare per duration minuti (pause più brevi di gap minuti contano come scorrimento), poi un messaggio, uno per ogni episodio",
			"water_never_rests":        "l'acqua non si ferma mai: il contatore dell'acqua non resta mai fermo per rest ore entro window ore (un rubinetto che gocciola, uno sciacquone che continua a scorrere), poi un messaggio, ogni window ore finché resta così",
			"daily_routine":            "la routine quotidiana di un dispositivo: la sua potenza è sopra on_above watt a orari fissi ogni giorno (windows, p. es. 07:40-11:40, 14:20-21:00); quando se ne discosta per più di tolerance minuti, un messaggio",
			"duty_cycle":               "il ciclo di un dispositivo che si accende e si spegne tutto il giorno (un frigorifero, un congelatore): quando funziona sopra on_above watt per più di max_on minuti senza pausa (una porta aperta?) o è spento per più di max_off minuti (corrente assente, guasto?), un messaggio; max_on e max_off più lunghi del suo ciclo normale più lungo e della sua pausa normale più lunga secondo device_profile",
			"left_on":                  "luci rimaste accese (un gruppo di sorveglianza di luci): una luce è accesa da hours ore, poi un messaggio che nomina tutte quelle accese da così tanto; only_away true: solo mentre non c'è nessuno in casa",
			"open_while_away":          "aperto mentre non c'è nessuno in casa (un gruppo di sorveglianza di finestre e porte): non c'è nessuno in casa e una è aperta da delay minuti; il messaggio va allora sul telefono di ogni persona",
			"open_at_night":            "aperto di notte (finestre e porte): tra night_start e night_end (orari HH:MM, la notte come la dice l'utente) una è aperta da delay minuti",
			"open_too_long":            "aperto troppo a lungo (finestre e porte): una è aperta da minutes minuti",
			"motion_while_away":        "movimento mentre non c'è nessuno in casa (un gruppo di sorveglianza di sensori di movimento e di presenza)",
			"motion_at_night":          "movimento di notte (sensori di movimento e di presenza): tra night_start e night_end (orari HH:MM)",
			"temperature_out_of_range": "troppo freddo o troppo caldo (un gruppo di sorveglianza di sensori di temperatura): una temperatura è sotto below o sopra above °C da minutes minuti (almeno uno dei due)",
			"battery_low":              "batterie (un gruppo di sorveglianza di tutte le batterie della casa: sensori in percentuale e sensori di batteria scarica): una volta al giorno alle at (orario HH:MM) un messaggio che nomina tutte quelle sotto below per cento o che segnalano batteria scarica, per dispositivo; finché una resta scarica, di nuovo ogni giorno",
			"unreachable":              "dispositivi non raggiungibili (un gruppo di sorveglianza delle entità dei dispositivi della casa): una volta al giorno alle at (orario HH:MM) un messaggio che nomina tutti i dispositivi non disponibili da hours ore; finché uno resta irraggiungibile, di nuovo ogni giorno",
			"device_run":               "il ciclo di funzionamento di un dispositivo che ogni tanto esegue un programma (una lavastoviglie, una lavatrice): un ciclo inizia sopra on_above watt e finisce dopo off_for minuti sotto (più lunghi delle pause del programma); quando dura più di max_minutes, un messaggio; quando finisce senza un picco sopra heat_above watt (0: nessun controllo), un messaggio che non ha scaldato; i numeri da device_profile",
		},
		labels: map[string]string{
			"meter": "contatore", "gap": "pausa fino a", "duration": "durata", "rest": "fermo", "window": "intervallo",
			"power": "potenza", "on_above": "acceso sopra", "windows": "orari", "tolerance": "tolleranza",
			"max_on": "ciclo più lungo", "max_off": "pausa più lunga", "off_for": "fine dopo", "max_minutes": "ciclo più lungo",
			"heat_above": "riscaldamento sopra",
			"areas":      "aree", "floors": "piani", "group": "helper gruppo", "hours": "ore", "only_away": "solo quando non c'è nessuno",
			"delay": "ritardo", "night_start": "notte da", "night_end": "notte fino a", "minutes": "minuti", "below": "sotto", "above": "sopra", "at": "alle",
		},
		messages: map[string]string{
			"water_runs_on":            "Alle {{ now().strftime('%H:%M') }} l'acqua scorreva da {{ duration }} minuti senza pausa. Contatore: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"water_never_rests":        "Alle {{ now().strftime('%H:%M') }}: nelle ultime {{ window }} ore il contatore dell'acqua non è mai rimasto fermo per {{ rest }} ore. Forse gocciola un rubinetto o lo sciacquone continua a scorrere. Contatore: {{ states(meter) }} {{ state_attr(meter, 'unit_of_measurement') }}.",
			"daily_routine":            "Alle {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} non ha seguito la sua routine quotidiana: {{ states(power) }} W, previsto {{ 'acceso' if expected_on else 'spento' }}.",
			"duty_cycle":               "{% if trigger.id == 'on' %}Alle {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} era in funzione da {{ max_on }} minuti senza pausa ({{ states(power) }} W). C'è una porta aperta?{% else %}Alle {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} non era più in funzione da {{ max_off }} minuti. Manca la corrente o c'è un guasto?{% endif %}",
			"left_on":                  "Da {{ hours }} ore c'è ancora qualcosa di acceso: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"open_while_away":          "Non c'è nessuno in casa, ma c'è qualcosa di aperto: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"open_at_night":            "Sono le {{ now().strftime('%H:%M') }} e c'è ancora qualcosa di aperto: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"open_too_long":            "Da {{ minutes }} minuti c'è qualcosa di aperto: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"motion_while_away":        "Movimento rilevato da {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}, anche se non c'è nessuno in casa.",
			"motion_at_night":          "Movimento rilevato da {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }} alle {{ now().strftime('%H:%M') }}.",
			"temperature_out_of_range": "{% for b in breaking %}{{ b.name }}: {{ b.value }} °C, {{ 'sotto' if b.low else 'sopra' }} {{ below if b.low else above }} °C.{{ ' ' if not loop.last }}{% endfor %}",
			"battery_low":              "Batteria quasi scarica: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"unreachable":              "{{ 'Non raggiungibili' if breaking | count > 1 else 'Non raggiungibile' }}: {{ breaking[:-1] | join(', ') ~ ' e ' ~ breaking[-1] if breaking | count > 1 else breaking | first }}.",
			"device_run":               "{% if what == 'long' %}Alle {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} era in funzione già da {{ max_minutes }} minuti, più a lungo del solito.{% else %}Alle {{ now().strftime('%H:%M') }} {{ state_attr(power, 'friendly_name') }} ha finito un ciclo di {{ minutes }} minuti, ma non ha scaldato (mai sopra {{ heat_above }} W).{% endif %}",
		},
		entityIn:  "entità %s con device_class %s",
		numberIn:  "numero %s–%s %s",
		textIn:    "testo",
		defaultIs: ", predefinito %v",
		areaIn:    "lista di id di aree", floorIn: "lista di id di piani", groupIn: "id di un helper gruppo",
		booleanIn: "true o false", timeIn: "orario HH:MM", optional: ", facoltativo",
		notATime: "l'input %s richiede un orario come 23:00, non %v", notABoolean: "l'input %s richiede true o false, non %v",
		unknownBlueprint: "il blueprint %q non esiste; prendine uno dalla lista o scrivi un'automazione tua",
		notReady:         "il blueprint %q non è pronto in Home Assistant (%v); scrivi un'automazione tua",
		unknownInput:     "il blueprint %s non ha un input %q; i suoi input: %s",
		notANumber:       "l'input %s richiede un numero, non %v",
		outOfRange:       "l'input %s vale %v, fuori da %s–%s",
		notAnEntity:      "l'input %s richiede l'id di un'entità, non %v",
		wrongEntity:      "l'input %s richiede un'entità %s con device_class %s dalla lista; %s non lo è",
		badWindows:       "l'input %s richiede orari come 07:40-11:40, 14:20-21:00, non %q",
		gap:              "la pausa (gap %v min) deve essere più breve della durata (duration %v min)",
	},
}

func (w *Blueprints) texts() texts { return i18n.Pick(catalog, w.opts.Lang) }

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// Catalog is what the planner learns of the blueprints that are ready: name,
// what it watches, its inputs with their bounds and defaults, and how to
// answer with one. Empty when none is ready. With house (a wish for a watch
// group, or a change of a group watch) it holds the house's floors, areas,
// group helpers and the watch groups' members too (GroupCatalog).
func (w *Blueprints) Catalog(ctx context.Context, house bool) string {
	t := w.texts()
	list := w.Available(ctx)
	if len(list) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(t.catalog)
	if house {
		b.WriteString(w.GroupCatalog(ctx, list))
	}
	for _, bp := range list {
		fmt.Fprintf(&b, "\n- %s: %s. Inputs:", bp.Name, t.about[bp.Name])
		for _, in := range bp.Inputs {
			if in.Name == MessageInput {
				continue
			}
			var kind string
			switch in.Kind {
			case "entity":
				kind = fmt.Sprintf(t.entityIn, in.Domain, in.DeviceClass)
			case "number":
				kind = strings.TrimSpace(fmt.Sprintf(t.numberIn, num(in.Min), num(in.Max), in.Unit))
			case "area":
				kind = t.areaIn
			case "floor":
				kind = t.floorIn
			case "group":
				kind = t.groupIn
			case "boolean":
				kind = t.booleanIn
			case "time":
				kind = t.timeIn
			default:
				kind = t.textIn
			}
			fmt.Fprintf(&b, " %s (%s", in.Name, kind)
			switch {
			case Empty(in.Default) && in.HasDefault:
				b.WriteString(t.optional)
			case in.HasDefault:
				fmt.Fprintf(&b, t.defaultIs, in.Default)
			}
			b.WriteString(");")
		}
	}
	return b.String()
}

// Entity is what the check needs to know of an entity the planner named.
type Entity struct {
	Domain, DeviceClass string
}

var timePattern = regexp.MustCompile(`^([01]?\d|2[0-3]):([0-5]\d)(:[0-5]\d)?$`)

// Empty says whether an input's value is empty: nil, "" or an empty list.
func Empty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	case []string:
		return len(x) == 0
	}
	return false
}

var windowsPattern = regexp.MustCompile(`^\s*([01]?\d|2[0-3]):[0-5]\d\s*-\s*([01]?\d|2[0-3]):[0-5]\d\s*(,\s*([01]?\d|2[0-3]):[0-5]\d\s*-\s*([01]?\d|2[0-3]):[0-5]\d\s*)*$`)

// Check is step A3: the code refuses a blueprint that does not exist or is
// not ready, an input it does not have, a number outside the selector's
// bounds, an entity that is not of the selector's domain and device class
// among the entities Mira may see (entity), and times that do not read. Home
// Assistant checks none of this but missing inputs (blueprint/substitute).
// It returns the blueprint and the inputs to save: the planner's, numbers as
// numbers, and the entry's text in the house's language, which is the
// service's and replaces whatever the planner gave for it.
func (w *Blueprints) Check(name string, inputs map[string]any, entity func(id string) (Entity, bool)) (Blueprint, map[string]any, error) {
	t := w.texts()
	b, ok := ByName(name)
	if !ok {
		return Blueprint{}, nil, fmt.Errorf(t.unknownBlueprint, name)
	}
	if ready, why := w.isReady(name); !ready {
		return Blueprint{}, nil, fmt.Errorf(t.notReady, name, why)
	}
	out := map[string]any{}
	for key, v := range inputs {
		if key == MessageInput {
			continue
		}
		in, ok := b.Input(key)
		if !ok {
			var names []string
			for _, in := range b.Inputs {
				if in.Name != MessageInput {
					names = append(names, in.Name)
				}
			}
			return Blueprint{}, nil, fmt.Errorf(t.unknownInput, name, key, strings.Join(names, ", "))
		}
		if Empty(v) && in.HasDefault && Empty(in.Default) {
			continue // an optional input left empty
		}
		switch in.Kind {
		case "area", "floor":
			out[key] = stringList(v)
		case "group":
			id, _ := v.(string)
			if id = strings.TrimSpace(id); id != "" && !strings.Contains(id, ".") {
				return Blueprint{}, nil, fmt.Errorf(t.notAnEntity, key, v)
			}
			out[key] = id
		case "boolean":
			switch x := v.(type) {
			case bool:
				out[key] = x
			case string:
				if x != "true" && x != "false" {
					return Blueprint{}, nil, fmt.Errorf(t.notABoolean, key, v)
				}
				out[key] = x == "true"
			default:
				return Blueprint{}, nil, fmt.Errorf(t.notABoolean, key, v)
			}
		case "time":
			s, _ := v.(string)
			m := timePattern.FindStringSubmatch(strings.TrimSpace(s))
			if m == nil {
				return Blueprint{}, nil, fmt.Errorf(t.notATime, key, v)
			}
			out[key] = fmt.Sprintf("%02s:%s:00", m[1], m[2])
		case "number":
			f, ok := number(v)
			if !ok {
				return Blueprint{}, nil, fmt.Errorf(t.notANumber, key, v)
			}
			if f < in.Min || f > in.Max {
				return Blueprint{}, nil, fmt.Errorf(t.outOfRange, key, v, num(in.Min), num(in.Max))
			}
			out[key] = f
		case "entity":
			id, ok := v.(string)
			if !ok || !strings.Contains(id, ".") {
				return Blueprint{}, nil, fmt.Errorf(t.notAnEntity, key, v)
			}
			e, ok := entity(id)
			if !ok || e.Domain != in.Domain || in.DeviceClass != "" && e.DeviceClass != in.DeviceClass {
				return Blueprint{}, nil, fmt.Errorf(t.wrongEntity, key, in.Domain, in.DeviceClass, id)
			}
			out[key] = id
		default:
			s, _ := v.(string)
			if key == "windows" && !windowsPattern.MatchString(s) {
				return Blueprint{}, nil, fmt.Errorf(t.badWindows, key, fmt.Sprint(v))
			}
			out[key] = s
		}
	}
	if b.Name == "water_runs_on" {
		gap, duration := valueOr(b, out, "gap"), valueOr(b, out, "duration")
		if gap >= duration {
			return Blueprint{}, nil, fmt.Errorf(t.gap, gap, duration)
		}
	}
	out[MessageInput] = t.messages[b.Name]
	return b, out, nil
}

// valueOr is a number input as given, else its default.
func valueOr(b Blueprint, inputs map[string]any, name string) float64 {
	if f, ok := number(inputs[name]); ok {
		return f
	}
	in, _ := b.Input(name)
	f, _ := number(in.Default)
	return f
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil
	}
	return 0, false
}

// Label is how the proposal names an input in the house's language.
func (w *Blueprints) Label(input string) string {
	if l, ok := w.texts().labels[input]; ok {
		return l
	}
	return input
}

// About says what a blueprint watches, in the house's language, as the
// planner's catalog says it.
func (w *Blueprints) About(name string) string { return w.texts().about[name] }

// AboutIn is About in the language ctx carries, else in the start's.
func (w *Blueprints) AboutIn(ctx context.Context, name string) string {
	return i18n.PickIn(ctx, catalog, w.opts.Lang).about[name]
}
