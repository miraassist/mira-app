# Weather: the forecast from Home Assistant

Status 2026-12-05: built (Steps 1 to 4).

## Goal

"Wie wird das Wetter morgen?" – "Brauche ich heute Nachmittag einen Schirm?" – "Wie wird das Wochenende?" Until now
Mira knew only the weather now: Home Assistant's `HassGetWeather` reads a weather entity's state and has no forecast.
The forecast is in Home Assistant too, behind the action `weather.get_forecasts`, and was planned as the tool
`weather_forecast` ([Plan](skills-plan.md), 2; [Context](context.md), 2.4). Now it is built, with a skill `wetter` that
says when to use it.

## Decisions (2026-12-05, the maintainer: "1A, 2B")

1. **The forecast comes from Home Assistant's weather entity**, not from a weather service Mira asks itself. Whatever
   the household set up in Home Assistant counts: Met.no (set up for the home with Home Assistant itself), the National
   Weather Service in the USA, Open-Meteo, OpenWeatherMap and others. Mira rebuilds nothing Home Assistant offers.
   (Checked 2026-12-05: Open-Meteo, Bright Sky, the NWS and Met.no answer without a key; OpenWeatherMap, WeatherAPI,
   Tomorrow.io, Pirate Weather and Visual Crossing want one. Not used, as said.)
2. **Official warnings stay with the skill `warnungen`** (Germany, NINA). Warnings of the NWS for the USA come later,
   if at all.
3. **Who does what.** Code: choosing the weather entity, asking Home Assistant, turning the days into dates with their
   weekday (the lesson of Issue 7, [Calendar](calendar.md)), the units, rounding, translating the condition, leaving
   out wind that does not matter and grouping hours. The model: which days and whether hourly, from what was said, and
   the answer in a sentence or two.
4. **The tool belongs to the skill `wetter`.** It comes with the skill (`skill_open wetter`), as `rezept` with
   `kochen`; a house without the skill keeps `HassGetWeather` for the weather now.
5. **Three forms of Home Assistant's forecast are read**: `daily`, `twice_daily` (a day and a night per date; the NWS
   offers only this and `hourly`) and `hourly`. For days the tool takes `daily` where the entity offers it, else
   `twice_daily`; for hours `hourly`. Which one the entity offers is in its `supported_features` (1 daily, 2 hourly, 4
   twice daily).

## The building blocks it hangs on

- `weather.get_forecasts` with `return_response`, over the websocket (`CallServiceResponse`). Its answer is keyed by
  the entity: `{"weather.x": {"forecast": [ {datetime, condition, temperature, templow, precipitation,
  precipitation_probability, wind_speed, wind_gust_speed, is_daytime, …} ]}}`, the values already in the units the
  entity names in its attributes (`temperature_unit`, `precipitation_unit`, `wind_speed_unit`).
- The weather entities exposed to Assist, read as the calendars are: one subscription filtered to the domain `weather`
  (`GetStates`), the exposed ones from the house structure.
- Days as the model writes them, through `internal/when` (`morgen`, `Samstag`, `2026-12-24`), in the house's time zone.

## The tool `weather_forecast`

Input:
- `from`: the first day (a day as `when` reads it); without it today.
- `to`: the last day; without it the same as `from`.
- `hourly`: hour by hour instead of per day, for at most two days ("Wann hört der Regen auf?", "heute Nachmittag").
- `weather`: which weather, by name or entity; only needed when several are exposed.

What it does, step by step:
1. Reads the exposed weather entities (one filtered subscription, answered at once and closed).
2. Picks one: the only one; with several, the one `weather` names.
3. Calls `weather.get_forecasts` once, with the type of decision 5.
4. Writes the days from `from` to `to`.

Cost: two calls to Home Assistant per use; Home Assistant answers from what its integration last fetched, or asks its
weather service once. Nothing grows with the user's data; an hourly answer has at most 48 hours, grouped.

Answer (in the turn's language), for the model:

```
Wetter: Forecast Home
Jetzt: bewölkt, 0 °C
Samstag, 5. Dezember 2026 (heute): bewölkt, -1 bis 1 °C, Niederschlagswahrscheinlichkeit 5 %
Sonntag, 6. Dezember 2026 (morgen): Regen, 2 bis 5 °C, Niederschlag 4,2 mm, Niederschlagswahrscheinlichkeit 80 %, Böen bis 62 km/h
```

- "Jetzt" only when today is among the days; from the entity's state and its `temperature`.
- A value only when the forecast has it; precipitation only when it is more than 0. Temperatures whole, precipitation
  with one decimal (two in inches), probability in percent. A condition Mira does not know is written as it comes.
- Wind only when it is notable: the gusts, else the wind, from 50 km/h on (converted from the entity's unit; km/h,
  m/s, mph, kn and ft/s are known).
- `twice_daily`: "Sonntag, 6. Dezember 2026 (morgen): tagsüber Regen, 65 °F, Niederschlagswahrscheinlichkeit 46 %;
  nachts bewölkt, 47 °F".
- `hourly`: per day the hours still to come, those with the same condition grouped: "14–17 Uhr: Regen, 5 bis 6 °C,
  Niederschlag 2,1 mm, Niederschlagswahrscheinlichkeit bis 70 %" (the precipitation summed, the rest the span).
- Days the forecast does not reach: one line for all of them, "Für Dienstag, 8. Dezember 2026 bis Donnerstag, 10.
  Dezember 2026 gibt es keine Vorhersage; sie reicht von Samstag, 5. Dezember 2026 bis Montag, 7. Dezember 2026." The
  model says so instead of guessing.
- Times are in the house's time zone (the service's, as for the calendars); a daily entry counts for the date its
  `datetime` has there.

The model is told in the tool's description what the lines mean (decision 3, "what the code models, the model is
told"), and that it names the day as the tool writes it.

### When it fails

| Case | What happens | Who learns of it |
|---|---|---|
| `from`, `to` or `hourly` not readable, `to` before `from`, hourly for more than two days | the tool's error names the input and what is allowed | the model calls again |
| no weather entity exposed | the error says so | the model tells the user to add a weather integration in Home Assistant and expose it to Assist |
| several exposed and `weather` names none of them | the error names the exposed ones | the model calls again with one, or asks |
| the entity is `unavailable` or `unknown`, or offers no forecast of the needed form | the error names the entity and the form | the model says the forecast cannot be read now |
| Home Assistant refuses the action or does not answer | the error names the entity, the form and Home Assistant's answer | as above; no retry: a voice turn waits, the user asks again |
| one entry of the forecast has no readable `datetime` (RFC 3339) or a value of another type | it is left out, a log line names the entity and the start of the entry | the log; the rest still tells the truth |
| the entity's wind unit is none of those known | the wind is left out, a log line names the entity and the unit | the log |
| the answer is no JSON of the expected shape, or no entry is left | the error names the entity and the start of the answer | the model says the forecast cannot be read now |

No log line beyond these two: the tool's error goes to its caller, the turn, which keeps it in its
trace.

## The skill `wetter`

Short instructions in German: for the weather of a day or several days `weather_forecast`; hourly for a part of a day;
name the day as the tool writes it; answer what was asked (a umbrella: the rain; a weekend: both days in a sentence);
never invent a value; for the weather this moment `HassGetWeather` or the line "Jetzt". No settings.

## Example dialogues

1. **One day.** "Wie wird das Wetter morgen?" → `skill_open wetter` → `weather_forecast` `from: morgen` → "Morgen,
   Sonntag, wird es regnerisch bei zwei bis fünf Grad, mit Böen bis sechzig."
2. **Part of a day.** "Brauche ich heute Nachmittag einen Schirm?" → `weather_forecast` `from: heute`, `hourly: true`
   → "Ja, zwischen zwei und fünf regnet es wahrscheinlich."
3. **Several days.** "Wie wird das Wochenende?" → `weather_forecast` `from: Samstag`, `to: Sonntag` → one sentence per
   day.
4. **Beyond the forecast.** "Wie wird das Wetter an Weihnachten?" (three weeks ahead) → the tool's line that there is
   no forecast yet and how far it reaches → "So weit reicht die Vorhersage noch nicht, nur bis Freitag."
5. **No weather in Home Assistant.** → the error → "In Home Assistant ist kein Wetter freigegeben. Richte unter
   Einstellungen, Geräte und Dienste eine Wetter-Integration ein und gib sie für Assist frei."

## Steps

1. **The tool** (built 2026-12-05): `weather_forecast` in `internal/weather`, its texts in German and English. WT-01
   to WT-09.
2. **The skill** (built 2026-12-05): `skills/wetter`, the guide's rows in both languages.
3. **Home Assistant's answer** (built 2026-12-05): `testha compat` HC-10 reads `weather.get_forecasts` of the test HA's
   exposed weather and of a demo weather with Mira's own reading. The NWS's `twice_daily` is not in the test HA; its
   shape is taken from Home Assistant's code (`nws/weather.py`) into WT-03.
4. **The evals** (written 2026-12-05): `83-wetter-morgen`, `84-wetter-schirm`, `85-wetter-wochenende`.

## Later

- The briefing could say the day's forecast with `uses: [wetter]`; today it says the weather now.
- Official warnings for the USA from the NWS (decision 2).
