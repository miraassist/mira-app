# The day's overview in one read – spec

Status 2026-12-12: decided (the maintainer); nothing built. Candidate 2 of
[Tools cut by the user's intent](intent-tools.md).

## Goal

"Was steht heute an?", "Gib mir mein Briefing", "Was ist morgen los?": today the model of the skill `briefing` collects
the day itself, tool by tool: the weather, `calendar_events` for the house's calendars and once more for the
speaker's own, the waste, the parcels, `todo_due` for the speaker's list, and only then says it. Every source is a
model round, and every one the model forgets is missing from the answer.

Seen:

- **Live, 2026-12-05 to 2026-12-12**: two sessions of the overview with 4 to 6 tool calls each (`skill_open`,
  `calendar_events` two or three times, `todo.get_items`, `messages_read`). `calendar_events` failed twice in the week
  on a calendar name the model guessed ("Pakete" where the calendar is "Pakete stefan").
- **Evals, 2026-12-12**: Qwen4 35B-A3B left the due todos out of "Was steht heute an?" (`briefing-todo`, 2 of 3): it
  read the calendar only.

The goal: one tool reads the sources of the day, in code; the model gets the facts in one answer and says them.

## Mechanical and judgement ([Intent tools](intent-tools.md), the rule of 2026-12-12)

- **Mechanical, so code**: which sources are read for an overview. The skill's prose states them as rules already:
  the weather; the day's events of the calendars of the setting `kalender` (empty: all shared ones) and of the
  calendar named like the speaker; never the calendars of other persons; the parcels and the waste when they are
  there; the due todos of the list named like the speaker; with nobody known only the house's. The model executes
  this checklist; its failures are the ones code does not make (a source forgotten, a name guessed).
- **Judgement, so the model's**:
  - whether a request is an overview at all ("Hab ich heute Termine?" is none: the model reads the calendar only);
  - what is worth saying, in which order and words, and "nothing on" in one sentence;
  - the news (which headline fits a topic, for `persoenlich` also the person's interests);
  - the fact of the day in the morning briefing.
- **The tool gives facts, not sentences**: grouped by source, empty sources left out, a failed source named. Only
  the model words them.

## Decided (2026-12-12, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where the tool is built | A Starlark tool of the skill `briefing`, `briefing__tag` (A); Starlark tools learn who speaks: `turn.person` and `turn.login` ("" when nobody is known), and `mira.tool` calls Mira's tools with the turn's person, area and device instead of an empty invocation. Not chosen: a tool of Mira's own in Go (B) |
| 2 | The other persons' calendars | Left out by `calendar_events` itself, for every call where the speaker is known (A): a calendar named like another person ("Elke"), or "Pakete <login>" of another person, is not read. So the rule holds also when the model reads the calendar directly. Not chosen: a filter in the briefing's tool only (B). Consequence, named: "Was hat Elke morgen?" asked by a known Stefan no longer reads Elke's calendar |
| 3 | The jobs | The jobs run with a person as the speaker where they have one (`persoenlich`, `per_person`), and call the same tool (A); `morgen` and `abend` run without a person (the house's sources only) |
| 4 | Which sources | The weather of the day, the day's events of every calendar the speaker may see (decision 2) that the setting `kalender` names or, when it is empty, all; plus the speaker's own and own parcels' calendars; the due and overdue todos of the speaker's list. Waste and parcels need no source of their own: they are calendars ("Abfuhrtermine", "Pakete stefan"), read in the same call with their names |
| 5 | The news | Not in the tool: third-party text, read with `web_page` or `web_search`, which `mira.tool` may not call ([API tools](api-tools.md), decision 19). The model reads them as today |
| 6 | Which day | `tag`: "heute" (default), "morgen", or a date (`YYYY-MM-DD`); the model passes what the user asked for |

## What changes

### 1. Starlark tools learn who speaks ([API tools](api-tools.md))

- A Starlark tool's function sees `turn`: `turn.person` (the person's name as Mira knows it) and `turn.login` (the
  person's login, for names like "Pakete <login>"); both "" when nobody is known (an anonymous satellite, a job
  without a person).
- `mira.tool(name, args)` calls Mira's tool with the turn's person, area and device (`tools.Invocation` `Person`,
  `Area`, `DeviceID`), so the called tool applies its rules for the speaker (decision 2). Without a turn (a job
  without a person) they stay empty, as today.

### 2. `calendar_events` leaves out the other persons' calendars (decision 2)

- With a known speaker, a calendar whose name is another known person's name, or "Pakete <login>" of another
  person, is not read; with an unknown speaker nothing changes (the setting decides, as the briefing's prose says).
- "Known persons": the persons Mira knows (their names and logins). Names compared without case.
- The tool's description says it reads the house's calendars and the speaker's own, not other persons'. What the
  code models, the model is told.
- A calendar the model names that is another person's: the tool says it reads only the speaker's own and the
  house's (a sentence, no error), names nothing of it, and logs one line with the calendar and the speaker.

### 3. `briefing__tag(tag?)` in `skills/briefing/tools.star`

Described to the model as reading what is on for a day, in the house and for the speaker, in one call: for the
overview ("Was steht heute an?", "Gib mir mein Briefing", "Was ist morgen los?"), not for a single question about
the calendar or the list.

1. **The day**: "heute" or empty is today, "morgen" tomorrow, `YYYY-MM-DD` that date; anything else is `fail()`
   naming the value.
2. **The reads**, with `mira.tool`:
   - `calendar_events` with `from` and `to` the day, without `calendar`: every calendar the speaker may see, each
     event with its calendar's name (decision 2 leaves the others' out);
   - `weather_forecast` for the day;
   - `todo_due` with `list` the speaker's name and `until` the day, only when `turn.person` is not "".
3. **The filter** of the events: those of the calendars of the setting `kalender` (all when it is empty), of the
   calendar named like `turn.person`, and of "Pakete" and "Pakete <turn.login>".
4. **The answer**: facts per source, as the tools gave them:
   - "Wetter:" with the day's forecast;
   - "Termine:" per calendar with times;
   - "To-dos:" with the due and overdue ones.

   A source without entries is left out. A source that failed is named ("Kalender: nicht lesbar: <the tool's
   message>"). A list that does not exist (`todo_due`'s answer) is left out like an empty one.

### 4. The skill's prose and jobs

- "Auf Nachfrage": call `briefing__tag` with the day asked for, then say it in the briefing's words (the rules on
  what to leave out stay); the news as today, only for the morning briefing with `themen`.
- The jobs `morgen`, `persoenlich` and `abend` call `briefing__tag` (with "heute" or "morgen") in place of their
  list of sources; their rules on wording, importance, the news and the fact of the day stay. `persoenlich` runs
  with its person as the speaker (decision 3), so the tool reads that person's calendar and list.

## Example dialogues

- **Morning, a known speaker** (Anna at the kitchen's Show, 07:10): "Was steht heute an?" → `briefing__tag()`; the
  facts: the weather, Anna's dentist at 10:00 (calendar "Anna"), the paper waste (calendar "Abfuhrtermine"), a
  parcel 12 to 14 o'clock ("Pakete anna"), the overdue bill of the Stadtwerke → "Heute wird es trocken bei acht
  Grad. Um zehn hast du Zahnarzt, das Altpapier wird abgeholt, und zwischen zwölf und zwei kommt ein Paket. Die
  Rechnung der Stadtwerke ist seit Donnerstag überfällig."
- **Nobody known** (the living room's Dot, 18:00): "Was ist morgen los?" → `briefing__tag(tag: "morgen")`; the
  house's calendars and the weather only → the family's appointments of tomorrow and the weather.
- **Nothing on** → only the weather → "Heute steht nichts an; es bleibt trocken."
- **A source fails** (the calendars cannot be read) → the facts say so; the model says the weather and the todos
  and that the calendar could not be read.
- **A single question** ("Hab ich heute Termine?") → no overview: `calendar_events` as today.
- **Another person's calendar** (Stefan, known: "Was hat Elke morgen?") → `calendar_events` with "Elke" → the tool
  says it reads only Stefan's own and the house's calendars; the model says so.

## Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| A `tag` that is no day | the tool's error naming the value | one line (Starlark's `fail`, as every tool) |
| One read fails (`calendar_events`, `weather_forecast`, `todo_due`) | the facts with that source named as not readable, with the tool's message; the other sources | one line per failed read: the tool, its arguments, the error |
| Every read fails | the tool's error: nothing could be read, with the first message | one line per read |
| A calendar of the setting `kalender` does not exist | the facts name it as not found | one line with the name: a problem of the skill's setting |
| The model asks `calendar_events` for another person's calendar | a sentence: only the speaker's own and the house's calendars | one line: the calendar and the speaker |

## Its costs

Per call of `briefing__tag`:
- one `calendar_events` for all calendars (one `calendar.get_events` per calendar in Home Assistant; grows with
  their number);
- one `weather_forecast`;
- one `todo_due` when the speaker is known.

They run one after the other, within the Starlark tool's limit of 60 s. On live `calendar_events` took 19 to
157 ms (five calls, 2026-12-05 to 2026-12-12) and a todo list's read 81 ms; together well under a second, in place
of a model round (0.5 to 1 s) per source.

## Steps

1. **Starlark learns the turn** (`internal/startools`, `cmd/mira`; [API tools](api-tools.md) gets the decision):
   `turn.person`, `turn.login`, and `mira.tool` with the turn's invocation. Scenarios DO-01, DO-02.
2. **`calendar_events` leaves out other persons' calendars** (`internal/calendar`, decision 2). Scenarios DO-03 to
   DO-05.
3. **`briefing__tag`** (`skills/briefing/tools.star`) and the skill's prose. Scenarios DO-06 to DO-10.
4. **The jobs** run with their person and call the tool (decision 3). Scenario DO-11.
5. **The evals**: `briefing-todo` and new ones for nobody known, nothing on, a failed source and another person's
   calendar, on Gemini Flash Lite (the live model) and Qwen4 35B-A3B.
