package weather

import "github.com/miraassist/mira-app/internal/i18n"

type texts struct {
	desc, pFrom, pTo, pHourly, pWeather, pUV string

	head, now, today, tomorrow, daytime, night  string
	fromTo, precip, prob, probUpTo, gusts, wind string
	hours, hourLayout, span, missing            string

	uvNow, uvMax, uvNeed, uvNeedHours, uvNoNeed, uvMissing string
	uvLow, uvModerate, uvHigh, uvVeryHigh, uvExtreme       string

	badArgs, toBeforeFrom, tooManyHours                   string
	noStates, noneExposed, several, notFound, unavailable string
	noForm, refused, badAnswer, empty                     string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		desc: "Die Wettervorhersage aus Home Assistant, für einen Tag oder mehrere, oder Stunde für Stunde. Jede Zeile " +
			"ist ein Tag mit Wochentag und Datum, wie du ihn nennst; dazu das Wetter, Tiefst- bis Höchsttemperatur, " +
			"Niederschlag, seine Wahrscheinlichkeit und Wind, nur wenn er stark ist. „Jetzt“ ist das Wetter in diesem " +
			"Moment. Steht ein Tag nicht da, sagt eine Zeile, wie weit die Vorhersage reicht: dann sagst du das, statt " +
			"zu schätzen. Erfinde keinen Wert.",
		pFrom:    "der erste Tag: +0 (heute), +1 (morgen), +N, ein Wochentag als mon … sun oder JJJJ-MM-TT; ohne: heute",
		pTo:      "der letzte Tag, wie from; ohne: derselbe wie from",
		pHourly:  "true für Stunde für Stunde (\"heute Nachmittag\", \"wann hört der Regen auf\"), für höchstens zwei Tage",
		pWeather: "welches Wetter, Name oder Entität; nur nötig, wenn das Werkzeug sagt, dass es mehrere gibt",
		pUV: "true, wenn nach UV-Index, Sonnencreme oder Sonnenschutz gefragt ist: dann steht je Tag der höchste UV-Index " +
			"mit seiner Stufe da und ob Sonnenschutz nötig ist, mit hourly auch von wann bis wann (nur die Stunden, die noch " +
			"kommen). Steht da, dass die Vorhersage keinen hat, sagst du das, ohne Zahl und ohne Ja oder Nein",

		head: "Wetter: %s\n", now: "Jetzt: %s\n", today: "heute", tomorrow: "morgen",
		daytime: "tagsüber", night: "nachts",
		fromTo: "%s bis %s", precip: "Niederschlag %s", prob: "Niederschlagswahrscheinlichkeit %s %%",
		probUpTo: "Niederschlagswahrscheinlichkeit bis %s %%", gusts: "Böen bis %s %s", wind: "Wind bis %s %s",
		hours: "%s–%s Uhr: %s", hourLayout: "15", span: "%s bis %s",
		missing: "Für %s gibt es keine Vorhersage; sie reicht von %s bis %s.",

		uvNow: "UV-Index %d (%s)", uvMax: "UV-Index höchstens %d (%s)", uvNeed: "Sonnenschutz nötig",
		uvNeedHours: "Sonnenschutz nötig von %s bis %s Uhr", uvNoNeed: "kein Sonnenschutz nötig",
		uvMissing: "kein UV-Index in der Vorhersage",
		uvLow:     "niedrig", uvModerate: "mäßig", uvHigh: "hoch", uvVeryHigh: "sehr hoch", uvExtreme: "extrem",

		badArgs:      "weather_forecast: die Angaben sind kein gültiges JSON (%v): %s",
		toBeforeFrom: "weather_forecast: to %q liegt vor from %q",
		tooManyHours: "weather_forecast: stündlich von %q bis %q geht nicht; stündlich gibt es höchstens %d Tage",
		noStates:     "weather_forecast: die Wetter-Entitäten von Home Assistant lassen sich nicht lesen: %v",
		noneExposed: "weather_forecast: in Home Assistant ist kein Wetter für Assist freigegeben. Der Nutzer richtet unter " +
			"Einstellungen, Geräte & Dienste eine Wetter-Integration ein und gibt ihr Wetter unter Einstellungen, " +
			"Sprachassistenten, Entitäten freigeben für Assist frei.",
		several:     "weather_forecast: es gibt mehrere Wetter; nenne eines in weather: %s",
		notFound:    "weather_forecast: kein freigegebenes Wetter heißt %q; es gibt: %s",
		unavailable: "weather_forecast: das Wetter %s ist gerade nicht verfügbar (Zustand %q)",
		noForm:      "weather_forecast: das Wetter %s bietet keine Vorhersage der Form %s",
		refused:     "weather_forecast: Home Assistant gibt für %s keine Vorhersage (%s): %v",
		badAnswer:   "weather_forecast: die Vorhersage von %s (%s) lässt sich nicht lesen: %v",
		empty:       "weather_forecast: die Vorhersage von %s (%s) hat keinen Eintrag: %s",
	},
	i18n.EN: {
		desc: "The weather forecast from Home Assistant, for one day or several, or hour by hour. Each line is a day " +
			"with its weekday and date, as you name it; with the weather, the low to the high, precipitation, its " +
			"probability, and wind only when it is strong. \"Now\" is the weather this moment. If a day is missing, a " +
			"line says how far the forecast reaches: say so instead of guessing. Never invent a value.",
		pFrom:    "the first day: +0 (today), +1 (tomorrow), +N, a weekday as mon … sun or YYYY-MM-DD; without: today",
		pTo:      "the last day, as from; without: the same as from",
		pHourly:  "true for hour by hour (\"this afternoon\", \"when does the rain stop\"), for at most two days",
		pWeather: "which weather, name or entity; only needed when the tool says there are several",
		pUV: "true when asked about the UV index, sunscreen or sun protection: each day then has the highest UV index with " +
			"its level and whether protection is needed, with hourly also from when until when (only the hours still to " +
			"come). If it says that the forecast has none, say so, without a number and without a yes or no",

		head: "Weather: %s\n", now: "Now: %s\n", today: "today", tomorrow: "tomorrow",
		daytime: "during the day", night: "at night",
		fromTo: "%s to %s", precip: "precipitation %s", prob: "chance of precipitation %s %%",
		probUpTo: "chance of precipitation up to %s %%", gusts: "gusts up to %s %s", wind: "wind up to %s %s",
		hours: "%s–%s: %s", hourLayout: "15:04", span: "%s to %s",
		missing: "There is no forecast for %s; it reaches from %s to %s.",

		uvNow: "UV index %d (%s)", uvMax: "UV index at most %d (%s)", uvNeed: "sun protection needed",
		uvNeedHours: "sun protection needed from %s to %s", uvNoNeed: "no sun protection needed",
		uvMissing: "no UV index in the forecast",
		uvLow:     "low", uvModerate: "moderate", uvHigh: "high", uvVeryHigh: "very high", uvExtreme: "extreme",

		badArgs:      "weather_forecast: the arguments are not valid JSON (%v): %s",
		toBeforeFrom: "weather_forecast: to %q lies before from %q",
		tooManyHours: "weather_forecast: hourly from %q to %q cannot be; hourly is for at most %d days",
		noStates:     "weather_forecast: Home Assistant's weather entities cannot be read: %v",
		noneExposed: "weather_forecast: no weather is exposed to Assist in Home Assistant. The user adds a weather " +
			"integration under Settings, Devices & services and exposes its weather to Assist under Settings, Voice " +
			"assistants, Expose entities.",
		several:     "weather_forecast: there are several weathers; name one in weather: %s",
		notFound:    "weather_forecast: no exposed weather is called %q; there are: %s",
		unavailable: "weather_forecast: the weather %s is not available now (state %q)",
		noForm:      "weather_forecast: the weather %s offers no forecast of the form %s",
		refused:     "weather_forecast: Home Assistant gives no forecast for %s (%s): %v",
		badAnswer:   "weather_forecast: the forecast of %s (%s) cannot be read: %v",
		empty:       "weather_forecast: the forecast of %s (%s) has no entry: %s",
	},
	i18n.IT: {
		desc: "Le previsioni del tempo da Home Assistant, per un giorno o più, oppure ora per ora. Ogni riga è un giorno " +
			"con il giorno della settimana e la data, come lo nomini tu; con il tempo, la minima e la massima, le precipitazioni, la loro " +
			"probabilità, e il vento solo quando è forte. \"Adesso\" è il tempo in questo momento. Se un giorno manca, una " +
			"riga dice fin dove arrivano le previsioni: dillo invece di indovinare. Non inventare mai un valore.",
		pFrom:    "il primo giorno: +0 (oggi), +1 (domani), +N, un giorno della settimana come mon … sun oppure YYYY-MM-DD; senza: oggi",
		pTo:      "l'ultimo giorno, come from; senza: lo stesso di from",
		pHourly:  "true per ora per ora (\"oggi pomeriggio\", \"quando smette di piovere\"), per al massimo due giorni",
		pWeather: "quale meteo, nome o entità; necessario solo quando lo strumento dice che ce ne sono diversi",
		pUV: "true quando si chiede dell'indice UV, della crema solare o della protezione dal sole: ogni giorno ha allora " +
			"l'indice UV massimo con il suo livello e se serve protezione, con hourly anche da che ora a che ora (solo le ore " +
			"che devono ancora venire). Se dice che le previsioni non ne hanno, dillo, senza numero e senza sì o no",

		head: "Meteo: %s\n", now: "Adesso: %s\n", today: "oggi", tomorrow: "domani",
		daytime: "di giorno", night: "di notte",
		fromTo: "da %s a %s", precip: "precipitazioni %s", prob: "probabilità di precipitazioni %s %%",
		probUpTo: "probabilità di precipitazioni fino al %s %%", gusts: "raffiche fino a %s %s", wind: "vento fino a %s %s",
		hours: "%s–%s: %s", hourLayout: "15:04", span: "da %s a %s",
		missing: "Non ci sono previsioni per %s; arrivano da %s a %s.",

		uvNow: "indice UV %d (%s)", uvMax: "indice UV al massimo %d (%s)", uvNeed: "protezione solare necessaria",
		uvNeedHours: "protezione solare necessaria dalle %s alle %s", uvNoNeed: "protezione solare non necessaria",
		uvMissing: "nessun indice UV nelle previsioni",
		uvLow:     "basso", uvModerate: "moderato", uvHigh: "alto", uvVeryHigh: "molto alto", uvExtreme: "estremo",

		badArgs:      "weather_forecast: i dati non sono JSON valido (%v): %s",
		toBeforeFrom: "weather_forecast: to %q è prima di from %q",
		tooManyHours: "weather_forecast: ora per ora da %q a %q non è possibile; ora per ora vale per al massimo %d giorni",
		noStates:     "weather_forecast: non è possibile leggere le entità meteo di Home Assistant: %v",
		noneExposed: "weather_forecast: in Home Assistant nessun meteo è esposto ad Assist. L'utente aggiunge un'integrazione " +
			"meteo in Impostazioni, Dispositivi e servizi ed espone il suo meteo ad Assist in Impostazioni, Assistenti " +
			"vocali, Esponi entità.",
		several:     "weather_forecast: ci sono diversi meteo; nominane uno in weather: %s",
		notFound:    "weather_forecast: nessun meteo esposto si chiama %q; ci sono: %s",
		unavailable: "weather_forecast: il meteo %s al momento non è disponibile (stato %q)",
		noForm:      "weather_forecast: il meteo %s non offre previsioni del tipo %s",
		refused:     "weather_forecast: Home Assistant non dà previsioni per %s (%s): %v",
		badAnswer:   "weather_forecast: non è possibile leggere le previsioni di %s (%s): %v",
		empty:       "weather_forecast: le previsioni di %s (%s) non hanno nessuna voce: %s",
	},
}

// conditions are Home Assistant's weather conditions in words.
var conditions = map[i18n.Lang]map[string]string{
	i18n.DE: {
		"clear-night": "klar", "cloudy": "bewölkt", "exceptional": "außergewöhnliches Wetter", "fog": "Nebel",
		"hail": "Hagel", "lightning": "Gewitter", "lightning-rainy": "Gewitter mit Regen", "partlycloudy": "teils bewölkt",
		"pouring": "starker Regen", "rainy": "Regen", "snowy": "Schnee", "snowy-rainy": "Schneeregen", "sunny": "sonnig",
		"windy": "windig", "windy-variant": "windig und bewölkt",
	},
	i18n.EN: {
		"clear-night": "clear", "cloudy": "cloudy", "exceptional": "exceptional weather", "fog": "fog",
		"hail": "hail", "lightning": "thunderstorms", "lightning-rainy": "thunderstorms with rain", "partlycloudy": "partly cloudy",
		"pouring": "heavy rain", "rainy": "rain", "snowy": "snow", "snowy-rainy": "sleet", "sunny": "sunny",
		"windy": "windy", "windy-variant": "windy and cloudy",
	},
	i18n.IT: {
		"clear-night": "sereno", "cloudy": "nuvoloso", "exceptional": "tempo eccezionale", "fog": "nebbia",
		"hail": "grandine", "lightning": "temporali", "lightning-rainy": "temporali con pioggia", "partlycloudy": "parzialmente nuvoloso",
		"pouring": "pioggia forte", "rainy": "pioggia", "snowy": "neve", "snowy-rainy": "nevischio", "sunny": "soleggiato",
		"windy": "ventoso", "windy-variant": "ventoso e nuvoloso",
	},
}
