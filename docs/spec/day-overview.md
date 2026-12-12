# The day's overview in one read – spec

Status 2026-12-12: proposed; decisions 1 to 5 open for the maintainer. Candidate 2 of
[Tools cut by the user's intent](intent-tools.md).

## Goal

"Was steht heute an?", "Gib mir mein Briefing", "Was ist morgen los?": today the model of the skill `briefing` collects
the day itself, tool by tool: the weather, `calendar_events` for the house's calendars and once more for the
speaker's own, the waste calendar, the parcels' calendar, `todo_due` for the speaker's list, and only then writes
the answer. Every source is a model round, and every one the model forgets is missing from the answer.

Seen:

- **Live, 2026-12-05 to 2026-12-12**: two sessions of the overview with 4 to 6 tool calls each (`skill_open`,
  `calendar_events` two or three times, `todo.get_items`, `messages_read`). `calendar_events` failed twice in the week
  on a calendar name the model guessed ("Pakete" where the calendar is "Pakete stefan").
- **Evals, 2026-12-12**: Qwen4 35B-A3B left the due todos out of "Was steht heute an?" (`briefing-todo`, 2 of 3): it
  read the calendar only.

The goal: one tool reads every source of the day, in code; the model gets the facts in one answer and only says
them, in the briefing's words.

## The concept it hangs on

- **The skill `briefing`** (`skills/briefing/SKILL.md`): its prose for the overview on request, its jobs `morgen`,
  `persoenlich` and `abend`, its settings `kalender` (the house's calendars) and `themen` (news topics).
- **A Starlark tool of the skill** that reads Mira's read-only tools with `mira.tool` ([API tools](api-tools.md),
  decision 19: "So the model carries no data from one tool to another"): `calendar_events`, `todo_due`,
  `weather_forecast`. It is the building block for exactly this.
- **Its departure**: a Starlark tool does not know who speaks. `mira.tool` runs Mira's tools with an empty
  invocation (`cmd/mira/startools.go`), so the speaker's own calendar and list cannot be found by the tool. Decision 1
  is about this.

## Open decisions (2026-12-12)

| # | Question | Proposal | Other options |
|---|---|---|---|
| 1 | Where the tool is built | **A**: a Starlark tool of the skill `briefing` (`briefing__tag`), and Starlark tools get the turn's person as `turn.person` (its name and login, "" when nobody is known), read-only | **B**: a tool of Mira's own in Go (`day_overview`), offered with the skill, as `todo_due` is; **C**: A without the person: the tool reads only the house's sources, the model calls `todo_due` and the own calendar as today |
| 2 | Which sources | The weather of the day (`weather_forecast`), the events of the day of the house's calendars (setting `kalender`, empty: all shared ones), of the speaker's own calendar (the one named like the person) and of the parcels' calendars ("Pakete" and "Pakete <login>"), the waste of the day (the calendar of the skill `abfall`'s setting `calendar`), the due and overdue todos of the speaker's list (`todo_due`) | without the parcels; without the waste |
| 3 | The news | Not in the tool: they are third-party text and need `web_page` or `web_search`, which `mira.tool` may not call. The model reads them as today, only for the morning briefing on request and only with `themen` | in the tool as well (needs a departure from decision 19 of API tools) |
| 4 | The jobs | `morgen`, `persoenlich` and `abend` call the same tool (with the day, and for `persoenlich` the person the job runs for); their prose shrinks to how to say it | the jobs stay as they are |
| 5 | Which day | `day`: "heute" (default), "morgen", or a date; the model passes what the user asked for | today only |

## What the tool does (with the proposals)

`briefing__tag(day?)`, described to the model as reading everything that is on for a day in the house and for the
speaker, in one call; the model says it in the briefing's words (the prose stays: what there is not is left out).

1. **The day**: "heute" or empty is today, "morgen" tomorrow, a date that date (`YYYY-MM-DD`); anything else is the
   tool's error naming the value. All times from Mira's clock.
2. **The reads**, each with `mira.tool`, independent of each other:
   - `weather_forecast` for the day;
   - `calendar_events` for the day, once per calendar: the setting `kalender` (empty: all shared calendars), the
     speaker's own calendar (named like `turn.person`, when there is one), the parcels' calendars "Pakete" and
     "Pakete <login>" (when they exist);
   - `calendar_events` for the day on the waste calendar (the skill `abfall`'s setting `calendar`, when the skill is
     on);
   - `todo_due` on the speaker's list (named like the person, when there is one).
3. **The answer**: one text with a part per source that has something (weather, appointments with time and calendar,
   parcels with time window and shop, waste, due todos with how long overdue); a source without entries is left out;
   a source that failed is named as not readable ("Kalender Familie: nicht lesbar"), so the model leaves it out
   without saying nothing is there.

## Example dialogues

- **Morning, a known speaker** (Anna at the kitchen's Show, 07:10): "Was steht heute an?" → one call
  `briefing__tag()`; the answer has the weather, Anna's dentist at 10:00, the paper waste, the parcel from 12 to 14
  o'clock and her overdue bill → "Heute wird es trocken bei acht Grad. Um zehn hast du Zahnarzt, das Altpapier wird
  abgeholt, und zwischen zwölf und zwei kommt ein Paket. Die Rechnung der Stadtwerke ist seit Donnerstag überfällig."
- **Nobody known** (the living room's Dot, 18:00): "Was ist morgen los?" → `briefing__tag(day: "morgen")`; only the
  house's sources (no own calendar, no list) → the weather and the family's appointments of tomorrow.
- **Nothing on** → the tool's answer has the weather only → "Heute steht nichts an; es bleibt trocken."
- **A source fails** (the family calendar cannot be read) → the answer says so for that part; the model names the
  rest and says that the family calendar could not be read.
- **The morning briefing with news topics** (`themen` set) → `briefing__tag()`, then `web_page` for two headlines,
  as today (decision 3).

## Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| A `day` that is no day | the tool's error naming the value | nothing (the caller logs the tool's error) |
| One read fails (a calendar, the weather, the list) | the answer with that part named as not readable; the other parts | one line per failed read, with the tool, its arguments and the error |
| Every read fails | the tool's error: nothing could be read, with the first error | one line per read |
| A calendar of the setting `kalender` does not exist | that part named as not found, with the calendars that exist | one line with the name; a problem of the skill's setting |

## Its costs

Per call: one `calendar_events` per calendar (the house's, the own, the parcels', the waste: grows with the number
of calendars in the setting; 3 to 6 on live), one `weather_forecast`, one `todo_due`; each a call to Home Assistant,
run one after the other within the Starlark tool's limit of 60 s. The turn waits for all of them; on live `calendar_events` took 19 to 157 ms
(five calls, 2026-12-05 to 2026-12-12) and a todo list's read 81 ms, so all reads together stay well under a
second. Against today: the same reads, without a model round between them (about 0.5 to 1 s each), and one round
for the answer.

## Steps

1. **Decisions 1 to 5** with the maintainer.
2. **The tool** as decided, with its tests per scenario (DO-01 and on, written with the decisions).
3. **The skill's prose and jobs** (decision 4): the overview on request and the jobs call the tool; the prose keeps
   how to say it. What the code models, the model is told: the tool's description and the prose.
4. **The evals** `briefing-todo` and new ones for a speaker without a list, for nothing on and for a failed source,
   run on Gemini Flash Lite (the live model) and Qwen4 35B-A3B.
