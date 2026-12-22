# The day's overview in one read – spec

Status 2026-12-22: decided (the maintainer); steps 1 to 5 built, not on live; decision 2 superseded 2026-12-22 by [Own calendars](personal-calendars.md), step 4.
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
- **The tool gives facts, not sentences**: per source as the tools gave them, a failed source named. Only the model
  words them, and leaves out what is not there.

## Decided (2026-12-12, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where the tool is built | A Starlark tool of the skill `briefing`, `briefing__tag` (A); Starlark tools learn who speaks with `mira.turn()` (below), and `mira.tool` calls Mira's tools with the turn's person, area and device instead of an empty invocation. Not chosen: a tool of Mira's own in Go (B) |
| 2 | The other persons' calendars | Left out by `calendar_events` itself when it reads without a calendar named and the speaker is known: a calendar of another person (named like that person's login or name, as the jobs find a person's own calendar) and "Pakete <login or name>" of another person are not read. A calendar the user names ("Was hat Elke morgen?") is read as before (the maintainer, B, 2026-12-12: first A, the filter for every call; changed when its consequence was named). **Superseded 2026-12-22** ([Own calendars](personal-calendars.md), decision 10): a person's own calendar is read only for its owners, also when named |
| 3 | The jobs | The jobs run with a person as the speaker where they have one (`persoenlich`, `per_person`), and call the same tool (A); `morgen` and `abend` run without a person (the house's sources only). The person also counts for the job's other tools: `memory_search` finds that person's facts too, as `persoenlich` asks for ("laut dem, was du über sie weißt") |
| 4 | Which sources | The weather of the day; the calendars the setting `kalender` names, each read by its name (a calendar named is read, decision 2, also another person's or the waste's); the speaker's own calendar and own parcels' calendar; the due and overdue todos of the speaker's list. With the setting empty, one read of every calendar the speaker may see. The waste is no source of its own: its calendar goes into the setting (B, the maintainer: "dann ist klar definiert, welchen anderen Kalender es lesen soll"). Not chosen: reading another skill's setting from Starlark (A, "zu riskant"); a tool of the skill abfall (C) |
| 5 | The news | Not in the tool: third-party text, read with `web_page` or `web_search`, which `mira.tool` may not call ([API tools](api-tools.md), decision 19). The model reads them as today |
| 6 | Which day | `tag`: `+0` (default), `+1`, `+N`, or a date (`YYYY-MM-DD`); the model passes what the user asked for. Identifiers, no words, since 2026-12-14 ([Languages and countries](i18n.md), decision 18) |

## What changes

### 1. Starlark tools learn who speaks ([API tools](api-tools.md))

- `mira.turn()` gives the turn's speaker as a struct: `person` (the name Mira knows), `login` (the Home Assistant
  user's login), `calendars` and `lists` (the names of the person's own calendars and to-do lists, found as the jobs
  find them: [Own calendars](personal-calendars.md)), `calendar` and `list` (the first of each, for skills written
  before), `parcels` (the calendar "Pakete <login>",
  else "Pakete <name>"); all "" when nobody is known (an anonymous
  satellite, a job without a person) or when the person has no own calendar or list. A function, not a global: a
  file's globals are fixed when it loads, the speaker changes per call.
- `mira.tool(name, args)` calls Mira's tool with the turn's person, area and device (`tools.Invocation` `Person`,
  `Area`, `DeviceID`), so the called tool applies its rules for the speaker (decision 2). Without a turn (a job
  without a person) they stay empty, as today.

### 2. `calendar_events` leaves out the other persons' calendars (decision 2)

Changed 2026-12-22: the filter holds for every call, a calendar named too, and for an unknown speaker (then only the
house's are read); [Own calendars](personal-calendars.md), Who reads which calendars and lists, step 2.

- Without `calendar` and with a known speaker: a calendar of another person Mira knows (named like that person's
  login or name, case and spaces aside), and "Pakete <login or name>" of another person, is not read. With
  `calendar` named, or with an unknown speaker, nothing changes.
- The description of `calendar` says that without it the tool reads the house's calendars and the speaker's own,
  and that another person's calendar is read when the user names it. What the code models, the model is told.

### 3. `briefing__tag(tag?)` in `skills/briefing/tools.star`

Described to the model as reading what is on for a day, in the house and for the speaker, in one call: for the
overview ("Was steht heute an?", "Gib mir mein Briefing", "Was ist morgen los?"), not for a single question about
the calendar or the list.

1. **The day**: "heute" or empty is today, "morgen" tomorrow, `YYYY-MM-DD` that date; anything else is `fail()`
   naming the value.
2. **The reads**, with `mira.tool`:
   - `calendar_events` with `from` and `to` the day: once per calendar of the setting `kalender`, by its name,
     then for the speaker's own calendar and own parcels' calendar when they are not among them; with the setting
     empty, once without `calendar` (every calendar the speaker may see; decision 2 leaves the others' out);
   - `weather_forecast` for the day;
   - `todo_due` with `list` the speaker's own list and `until` the day, only when `mira.turn().list` is not "".
3. **The answer**: "Tag <date>", then one part per read, with the tool's answer as it is:
   - "Wetter:" with the day's forecast;
   - "Termine <calendar>:" (or "Termine:" for the one read of all) with the events;
   - "To-dos <list>:" with the due and overdue ones.

   A read without entries keeps the tool's own words ("Keine Einträge."): the tool does not read the texts of other
   tools; the skill's prose has the model leave out what is not there. A read that failed is named ("Wetter: nicht
   lesbar: <the tool's message>"). When every read fails, the tool fails with the first.

### 4. The skill's prose and jobs

- "Auf Nachfrage": call `briefing__tag` with the day asked for, then say it in the briefing's words (the rules on
  what to leave out stay); the news as today, only for the morning briefing with `themen`.
- The jobs `morgen`, `persoenlich` and `abend` call `briefing__tag` (with `+0` or `+1`) in place of their
  list of sources; their rules on wording, importance, the news and the fact of the day stay. `persoenlich` runs
  with its person as the speaker (decision 3), so the tool reads that person's calendar and list.

## Example dialogues

- **Morning, a known speaker** (Anna at the kitchen's Show, 07:10): "Was steht heute an?" → `briefing__tag()`; the
  facts: the weather, Anna's dentist at 10:00 (calendar "Anna"), the paper waste (calendar "Abfuhrtermine"), a
  parcel 12 to 14 o'clock ("Pakete anna"), the overdue bill of the Stadtwerke → "Heute wird es trocken bei acht
  Grad. Um zehn hast du Zahnarzt, das Altpapier wird abgeholt, und zwischen zwölf und zwei kommt ein Paket. Die
  Rechnung der Stadtwerke ist seit Donnerstag überfällig."
- **Nobody known** (the living room's Dot, 18:00): "Was ist morgen los?" → `briefing__tag(tag: "+1")`; the
  house's calendars and the weather only → the family's appointments of tomorrow and the weather.
- **Nothing on** → only the weather → "Heute steht nichts an; es bleibt trocken."
- **A source fails** (the calendars cannot be read) → the facts say so; the model says the weather and the todos
  and that the calendar could not be read.
- **A single question** ("Hab ich heute Termine?") → no overview: `calendar_events` as today.
- **Another person's calendar** (Stefan, known: "Was hat Elke morgen?") → `calendar_events` with "Elke" → Elke's
  appointments, as before. "Was steht morgen an?" (all calendars) → not Elke's.

## Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| A `tag` that is no day | the tool's error naming the value | one line (Starlark's `fail`, as every tool) |
| One read fails (`calendar_events`, `weather_forecast`, `todo_due`) | the facts with that source named as not readable, with the tool's message; the other sources | one line per failed read: the tool, its arguments, the error |
| Every read fails | the tool's error: nothing could be read, with the first message | one line per read |
| A calendar of the setting `kalender` does not exist | its part says it is not readable, with `calendar_events`' message (it names the calendars there are) | the Starlark tool's line for a failed read |

## Its costs

Per call of `briefing__tag`:
- one `calendar_events` per calendar of the setting plus the speaker's own and own parcels' (one with the setting
  empty, which reads every calendar; each a `calendar.get_events` per calendar in Home Assistant; grows with their
  number);
- one `weather_forecast`;
- one `todo_due` when the speaker is known.

They run one after the other, within the Starlark tool's limit of 60 s. On live `calendar_events` took 19 to
157 ms (five calls, 2026-12-05 to 2026-12-12) and a todo list's read 81 ms; together well under a second, in place
of a model round (0.5 to 1 s) per source.

## Steps

1. **Starlark learns the turn** (`internal/startools`, `cmd/mira`; [API tools](api-tools.md) gets the decision):
   `mira.turn()`, and `mira.tool` with the turn's invocation. Scenarios DO-01, DO-02. Built 2026-12-12.
2. **`calendar_events` leaves out other persons' calendars** (`internal/calendar`, decision 2). Scenarios DO-03 to
   DO-05. Built 2026-12-12.
3. **`briefing__tag`** (`skills/briefing/tools.star`) and the skill's prose. Scenarios DO-06 to DO-10. Built
   2026-12-12. On live the setting `kalender` gets the waste calendar ("Abfuhrtermine") for the briefing to name it.
4. **The jobs** run with their person and call the tool (decision 3). Scenario DO-11. Built 2026-12-12.
5. **The evals**: `briefing-todo` (calls `briefing__tag`), `briefing-niemand` (an explicit request for the briefing
   without a known person) and `briefing-einzelfrage` (a single question reads the calendar only), on Gemini Flash
   Lite (the live model) and Qwen4 35B-A3B, 3 of 3 each (2026-12-12). "Was ist morgen los?" was left to the model
   (the maintainer, A): both models read the calendar only in 2 of 3 runs, with the right answer; whether it is an
   overview is judgement. Nothing on, a failed source and another person's calendar are the unit tests' (DO-04,
   DO-05, DO-09).
