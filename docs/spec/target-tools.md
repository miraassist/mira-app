# Target tools – spec

Status 2026-12-06: decided (decision 6 of [Schemas](schemas.md); the questions below decided the same day), not built. Scenarios:
[target-tools.feature](target-tools.feature).

## Goal

A thread of a target needs exactly that target's fields. Today the model gives them through one tool for every
target, `thread_fill(fields)`, whose `fields` take any key with a text; which keys are right stands only in prose (the
skill's text and the thread's status), and a wrong key or a list where a text belongs is found only after the call
([Schemas](schemas.md), Goal). Each target gets its own tool, the **target tool**, whose parameters are exactly its
fields with their types, so the schema the model fills is the target's own.

## The building blocks it hangs on

- **Threads with targets** ([Threads](threads.md)): a target, defined in a skill (`metadata.mira.target`), has fields,
  checks and a finish; a thread collects the fields across turns, asks for what is missing and finishes. All of that
  stays: what changes is only the tool through which the model starts a thread and gives its fields.
- **A skill's tools after `skill_open`** ([Skill MCP](skill-mcp.md), decisions 2 and 3): a skill's tools are offered
  once the conversation opened the skill, for the rest of that conversation; a turn that belongs to a thread has the
  thread's skill open as if it had called `skill_open` ([Threads](threads.md), Tools and context of a turn). The
  target tool is one of its skill's tools.

Departures, each with its reason:

| Today | With target tools | Reason |
|---|---|---|
| `thread_start(target, request)` in every turn, in the cached beginning, its description listing every target (`internal/threads/tools.go:28`, `describeTargets` at `:178`) | for a field target gone, its target tool starts the thread; stays for plan targets only, listing those (decided 6B) | one tool per target (decision 6); a plan target has no fields, so no open keys (decided 6B) |
| `thread_fill(fields)`, any key with a text; a value that is no text is turned into JSON text without a word (`internal/threads/tools.go:55` to `:76`) | gone; the target tool fills | the same |
| `thread_confirm(id, fields)`: takes up a thread by its id, fills and says yes (`internal/threads/threads.go:679`) | `thread_confirm(id)`: the yes only | changes go through the target tool (decided direction 2026-12-06) |
| starting a thread costs no round before it | the skill is opened first (`skill_open`), then its target tool: one model round more | decision 6: the target tool comes with its skill; accepted (schemas.md, decision 6, and the cache measurement there) |

What stays as it is: `thread_cancel`, `thread_take`, `thread_plan`, `thread_undo` and the agent's answer tool (their
parameters name no open keys); the targets themselves (`metadata.mira.target`), the checks, the finishes, the
states, the context of a thread (layer 7), starting by code (`StartAt`, `StartFor`, the inbox's proposals), starting
from Home Assistant (`StartFromHA`), the tools Mira binds to a skill that start its thread themselves
(`voicemail_list`, [Threads](threads.md), Tools and context of a turn).

## What the code shows today (2026-12-06)

- **Every target belongs to a skill.** The manager takes its targets from the skills (`Options.Targets []skills.Skill`,
  `internal/threads/threads.go:73`, filled at `:184`); the building blocks in `internal/threads/builtin.go`
  (`memory.save`, `message.send`) are finishes, not targets. 21 skills have a target: 12 with fields (`aufgabe`,
  `aufgabe-aendern`, `kamera`, `merken`, `recherche`, `regel`, `termin`, `termin-absagen`, `todo`, `tuerklingel`,
  `urlaub`, `wecker`), 9 with a plan and no fields (`anrufbeantworter`, `fristen`, `geraet-einbinden`, `kochen`,
  `liste-durchgehen`, `musikquiz`, `quiz`, `ueberwachung-anbieten`, `vokabeln`). The eval skill `hermes` has one too.
- **`thread_start`** (`threads.go:492`, `begin` at `:503`) refuses a target only Mira's code starts (`CodeStarted`:
  the watch offer and the deadlines, `cmd/mira/app.go:987`); ends an open thread of the same target at the place
  (a plan target's open thread is linked and named instead); saves the new thread; starts the agents whose input is
  there; links the turn to it and **opens the target's skill for the conversation** (`openSkill`, `threads.go:543`,
  `:396`); at a satellite waits briefly for a quick agent's result. It returns "started", **the skill's text**
  (`sk.BodyIn`, `threads.go:559`) and the thread's status.
- **`thread_fill`** (`threads.go:652`, `fill` at `:716`) acts on the turn's thread or the newest open one at the
  place; refuses a plan thread; per value: unknown field → a problem line, `enum` → a problem line when not in it,
  `check` → the building block's check (it may change the value, e.g. a name to an entity id); a proposed or waiting
  thread goes back to collecting and its messages are withdrawn; complete → the finish (`work`), else the status.
- **`thread_confirm`** with an id (`threads.go:679`): the thread must be open and at the asker's place or the house's;
  links the turn, clears an expiry, fills the fields given, says yes (`confirm`). Without an id: fill, then yes.
- **`thread_cancel`** (`tools.go:104`): ends the dialog and cancels the turn's thread.
- **Rights:** `thread_fill` and `thread_confirm` need `act_on_house` (`internal/agent/rights.go:109`).
- **Field properties** (`internal/skills/skills.go:240`): `description`, `check`, `enum`, `optional` (the thread does not
  wait for it), `agent` with `input` (an agent fills the field, not the user), `list` and `reading_required` (the inbox reading, [Schemas](schemas.md), decisions 10 and 11). Target properties (`:158`): `plan`
  (no fields; `agent` writes the plan), `chosen` and `private` (a proposal chosen by a tap), `confirm`, `undo`,
  `bound`. Every value is a text today; a value starting with "-" means "deliberately not needed" and counts as an
  answer ([Threads](threads.md), Target definition).
- **Where the tools are named to the model:** `internal/threads/texts.go` (the descriptions, the states' lines, the
  waiting header, the errors), `internal/calendar/calendar.go:487` and `:514` (the conflict sentence), and 13 skill
  texts: `anrufbeantworter`, `aufgabe-aendern`, `aufgabe`, `kochen`, `essensplan`, `liste-durchgehen`, `recherche`,
  `fristen`, `termin-absagen`, `todo`, `regel`, `termin`, `ueberwachung-anbieten`.

## What it does

### The target tool

For every target of a switched-on skill Mira builds one tool (no code per skill):

- **Name:** the target's name itself (`termin`, `wecker`; decided 1A).
- **Description:** the skill's description in the conversation's language, and for a field target "starts the
  thread or, when one runs, fills or changes it".
- **Parameters:** one parameter per field of the target, in the target's order, each with the field's `description`; a field with `enum` gets it. A field an agent fills
  (`agent`) is not a parameter: the user does not give it. **No field is required in the schema**: a thread is started
  with what the user said and asks for the rest; completeness stays the thread's (`missing`), as today. Every
  parameter is a text, as the fields are today (decided 2A). `additionalProperties: false`.
- **A plan target** gets no target tool: it is started with `thread_start`, which stays for plan targets only
  (decided 6B).
- **The thread's request** is the user's sentence of the turn, taken by the code, not a parameter (decided 3C).
- **Offered** with its skill's tools: after `skill_open`, in a turn that belongs to a thread of the target (its skill
  is open then), to the skill's schedules and agents as the skill's tools are ([Skill MCP](skill-mcp.md), decision 6).
  Not for a target only Mira's code starts (`CodeStarted`): its threads are answered with the skill's other tools, as
  today.
- **Rights:** `act_on_house`, as `thread_fill` (its finish may act).
- **Told to the model:** the schema carries the fields; `skill_open`'s description and the skills' texts name the
  target tool instead of `thread_start` and `thread_fill`; the state lines of a thread name it ("trag Antworten mit
  `<target tool>` ein").

**A call:**

1. No open thread of this target at the turn's place: Mira starts one as `thread_start` does today (`begin`), with the
   turn's sentence as its request, then fills the fields given as `thread_fill` does (`fill`), in one call. The answer
   is what both answer today: "started", the skill's text, the status (or the finish's result when complete).
2. An open thread of this target at the place: the fields given are filled as `thread_fill` does.
3. The turn's thread is of another target: the call starts the new thread as in 1 (`begin` ends no thread of another
   target, as today).

### `thread_confirm(id)`

Only the yes: with an id, the thread by that id (open, at the asker's place or the house's), as today without the
fields; without an id, the turn's thread. A change before the yes goes through the target tool first. For a waiting
proposal (the inbox's, several side by side for "ja, alle"): the target tool takes an optional `id`, that thread
instead of the turn's, then `thread_confirm(id)`; two calls per thing, side by side (decided 4A).

### `skill_open`

Its list of skills now also carries what `thread_start`'s list carried: the names of a skill's remote agents
([Remote agents](remote-agents.md), decision 61), so "Frag Hermes" still finds the skill; the skill's author names
them in its description too (decided 5C).

## Costs

| Step | Calls | Waits | Grows with |
|---|---|---|---|
| `skill_open` before the first target tool of a conversation | one model round more (in the evals of 2026-12-06 about 2 to 4 s on Gemini); reads the skill's text | – | – |
| the tools coming in | the prompt from the tools on is computed anew on a local model (schemas.md, measured: about 1 s after a short conversation, 13.7 s after 12 turns on Qwen3-30B-A3B) | – | the conversation's length before the skill opens |
| a target tool call | as `thread_start` and `thread_fill` today: one write of the thread; per field with a `check` that check (`entities`: none to Home Assistant, it reads Mira's structure; `calendar_writable`, `calendar_event`: Home Assistant's calendars); the finish when complete | at a satellite up to the agent wait for a quick agent, as today | the fields given |
| the tool list | one tool per opened skill with a target, instead of two fixed ones | – | the skills opened in the conversation |

## Example dialogues

**termin** (fields `title`, `start`, `end`, `day`, `day_after`, `location`, `description`, `proposals`, `calendar`;
finish `calendar.create`, with `undo`):

| Kind | The user | What happens |
|---|---|---|
| starting | "Trag mir Donnerstag um drei den Zahnarzt ein." | `skill_open(termin)`; `termin` with `title: Zahnarzt`, `day: 2026-12-10`, `start: 15:00`; the thread starts; `calendar` is missing (two writable calendars): "In welchen Kalender, Familie oder Anna?" |
| the usual step | "Familie." | the turn belongs to the thread, its skill is open; the target tool with `calendar: Familie`; the check resolves it; complete: the finish enters it: "Ist eingetragen, Donnerstag 15 Uhr." |
| asking back | "Trag den Elternabend ein." | the target tool with `title: Elternabend`; no day: "An welchem Tag und um wie viel Uhr?" |
| an interruption | (while the thread asks for the calendar) "Wie spät ist es?" | answered without the target tool; the thread waits; the next "Familie" fills it |
| ending | "Nein, lass es." | `thread_cancel`; "Gut, ich trage nichts ein." |
| a correction after it | "Nein, um halb vier." | the target tool with `start: 15:30` on the open thread, or `thread_undo` and anew, as today |

**wecker** (fields `time`, `days`, `music`, `music_kind`, `light`; finish `alarm.set`, with `undo`):

| Kind | The user | What happens |
|---|---|---|
| starting | "Weck mich morgen um sieben." | `skill_open(wecker)`; `wecker` with `time: 07:00`, `days: morgen`; complete (the rest optional): the finish sets it: "Dein Wecker klingelt morgen um 7 Uhr." |
| the usual step | "Mit Musik." | the target tool with `music: ja` on the open thread, or anew when it ended, as today |
| asking back | "Stell mir einen Wecker." | `wecker` with no field; "Für wann?" |
| an interruption | (while it asks "Für wann?") "Mach das Licht aus." | the light through Home Assistant's tool; the thread waits |
| ending | "Doch nicht." | `thread_cancel` |

## Steps

1. **The term and the target tool** (glossary: "target tool"; built from the target, offered with its skill,
   `act_on_house`). Fails: a target whose field name is no valid tool parameter name (letters, digits, `_`) is a
   problem of the skill at loading (a log line and the skill's problem, as other skill errors), the skill's other
   tools are offered; a call with a field the target does not have is refused by Mira's check of tool arguments
   ([Schemas](schemas.md), step 1) with the field and the fields allowed, as the tool's error to the model; a check
   that fails, an unknown thread, a database write that fails: the tool's error as today. TT-01 to TT-06.
2. **`thread_confirm(id)` only the yes**; a target tool takes an optional `id` for a waiting proposal (decided 4A).
   Fails: no open thread by that id at the asker's place: the tool's error (`noThread`) and a log line, as today.
   TT-07, TT-08, TT-11.
3. **`thread_fill` gone, `thread_start` for plan targets only** (decided 6B): its list names only plan targets; a
   field target given to it is refused with the tool's error naming that target's own tool. Every text that names
   them (texts.go, calendar.go, the 13 skill texts) names the target tool; `skill_open`'s list carries the remote
   agents' names (decided 5C). Fails: none at run time beyond that refusal; the repository's check finds a text still
   naming a tool that is gone (a test over the skills and the texts). TT-09, TT-10, TT-12.
4. **The evals again** (below): what the model makes of it is written down in the eval reports.

## Evals to run again after building

Every scenario that starts, fills or confirms a thread:

- calendar and to-dos: `termin-eintragen`, `termin-kalender-waehlen`, `termin-absagen`, `todo-faellig`;
- alarm and memory: `wecker`, `merken`;
- tasks: `aufgabe`;
- the inbox's proposals: `postfach-alle`, `postfach-teilweise`, `postfach-aenderung`, `postfach-nein`,
  `postfach-auswahl`, `postfach-still`, `postfach-anweisung`, `postfach-vorlesen`, `postfach-frist`,
  `postfach-termin-frist`;
- plan targets: `liste-durchgehen`, `liste-nicht-drauf`, `liste-zuruecksetzen`, `frist-letzter-tag`,
  `frist-kuendigungsfrist`, `frist-korrektur`, `frist-loeschen`, `kochen-portionen`, `kochen-umrechnen`,
  `essensplan-kochen`, `ab-eine-lesen`, `ab-zwei-lesen`, `geraet-eins-lesen`, `geraet-zwei-lesen`;
- remote agents: `hermes-recherche`, `hermes-genannt`, `waermepumpe-erklaeren` (it must not start a thread).

On one cloud setup (`gemini-flash` or the setup of the release) in full; the other setups with these scenarios only
(`--scenario`).

## Decided (2026-12-06, the maintainer)

1. **Name** (1A): the target's name itself (`termin`, `wecker`).
2. **Field types** (2A): every field stays a text; the "-" for "deliberately not needed" keeps working.
3. **The request** (3C): not a parameter; the thread's request is the user's sentence of the turn, taken by the code.
4. **Waiting proposals** (4A): the target tool takes an optional `id` (that thread, not the turn's), then
   `thread_confirm(id)`: two calls per thing.
5. **Remote agents' names** (5C): both, the list in `skill_open` by Mira and the skill's description by its author.
6. **Plan targets** (6B): they keep a generic start, `thread_start` for plan targets only: no open keys there.

