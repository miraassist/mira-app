# Going through a list – spec

Status 2026-11-28: decided (decisions 1 to 10); steps 1 to 4 built, step 3 run on the test HA (2026-11-28). Builds on [Threads](threads.md) (a thread with a
plan, written by Mira's code), [To-dos with a due date](todo-due.md) (the exposed to-do lists, `todo.get_items`) and
Home Assistant's to-do lists. Terms: [Glossary](../glossary.md), Calendars and lists, Threads. Scenarios:
[list-walk.feature](list-walk.feature).

## Goal

Going through a list by voice: packing for a holiday, a checklist before leaving the house. The person names a to-do
list of Home Assistant and goes through it, not in its order:

- „Lass uns die Packliste Skiurlaub durchgehen.“ Mira takes that list and says how many entries are open.
- „Socken und Hemden hab ich.“ Both are ticked, under their names on the list („Socken (5 Paar)“).
- „Was kommt als Nächstes?“ The next open entry in the list's order.
- „Fehlt noch was?“ How many are open and the first three.
- Everything ticked: Mira says so and offers to set the list back to open, for the next trip.

Packing goes through the whole house, so the thread follows the person from satellite to satellite.

## The building blocks it hangs on

- **A thread with a plan, written by Mira's code** ([Threads](threads.md), Plans; the answering machine and the
  device thread do the same): the plan is the list as it is in Home Assistant, with a checkbox per entry. It keeps
  which list is being gone through across turns and satellites, and every turn's context shows its state without a
  tool call.
- **Home Assistant's to-do list is the one truth.** It holds the state; the plan is written anew from it at
  every call of the tool. A tick on a phone or in the dashboard shows in the next call.
- **Home Assistant's to-do actions**: `todo.get_items` reads the list (every status, in its order), `todo.update_item`
  sets an entry to `completed` or back to `needs_action`. Both are checked on the test HA (2026-11-28): `get_items`
  keeps the list's order; `update_item` takes the entry's exact name, also with the non-admin token.

Departure: ticking goes through Mira's tool, not Home Assistant's `HassListCompleteItem`. That intent finds an entry
only by its exact name („Socken“ does not find „Socken (5 Paar)“, test HA 2026-11-28), ticks one entry per call, and
leaves the plan behind the list. The tool takes several exact names at once and writes the plan after.

## Decisions

| # | Question | Decision | Why |
|---|---|---|---|
| 1 | Bound to whom (2026-11-28, maintainer) | The person (`bound: person`, the default) | Packing goes through the house: the thread follows the person to every satellite. Nobody recognised: the room, as for every person thread (threads.md, Assignment) |
| 2 | „Fehlt noch was?“ (2026-11-28, maintainer) | The number of open entries and the first three in the list's order | Short enough to hear; more on request |
| 3 | After everything is ticked (2026-11-28, maintainer) | Mira offers to set the list back to open; a yes sets every completed entry to `needs_action` | A packing list is used again |
| 4 | Where the state lives | In Home Assistant's list; the plan is rewritten from it at every call | One truth; ticks made elsewhere count |
| 5 | Matching „Socken“ to „Socken (5 Paar)“ | The model, from the open entries the tool returns; it passes the exact names | Matching words to entries is language; the tool checks that each name is on the list |
| 6 | Counting and „next“ | Code: the tool returns the counts, the next entry and the first three | Deterministic work is code, not the model |
| 7 | A name the list does not have | Not ticked; the answer names it with the open entries | Nothing is ticked by a guess |
| 8 | Long lists | The plan holds up to 150 entries (open first, in order); the counts are always complete | A plan holds at most 8,000 characters |
| 9 | Timeout | 2 hours after the last activity; an all-ticked plan stays open 30 minutes (`done_after`), so the offer to set it back can be answered | Packing takes a while, with pauses |
| 10 | Who starts the thread (decided while building, 2026-11-28) | `list_walk` with `start`, only when the list exists; the guide tells the model not to call `thread_start` | With `thread_start` first, an unknown list left an empty thread open for two hours (test HA, 2026-11-28) |

## What it does

### The skill `liste-durchgehen`

German, like every skill, in the group „Kalender und Alltag“. A plan target (`plan: true`, `timeout: 2h`), bound to
the person. Its guide tells the model:

- start with `list_walk` and `action: start` and the list's name; say the list and how many are open;
- „hab ich“, „ist eingepackt“, „erledigt“: `action: check` with the exact names from the open entries; a word that
  matches no entry is asked back, not guessed;
- „was kommt als Nächstes“: the next entry from the tool's answer or the plan in the context;
- „fehlt noch was“: the number open and the first three;
- „das hab ich doch nicht“: `action: uncheck`;
- everything ticked: say so and offer to set the list back; on yes `action: reset`, which ends the thread;
- „Schluss“, „hören wir auf“: `thread_cancel`, the list stays as it is.

### The tool `list_walk`

Mira's own tool, offered with the skill `liste-durchgehen`. Arguments: `action` (`start`, `status`, `check`,
`uncheck`, `reset`), `list` (the list's name, for `start`), `items` (exact names, for `check` and `uncheck`).

Step by step, and what it costs:

1. **The list.** `start` finds the exposed to-do list by its name or entity id (the snapshot of exposed entities, as
   the skill `todo`; no call to Home Assistant). The other actions take the list from the thread's plan (its second
   line, `Liste: todo.…`).
2. **Read.** `todo.get_items` for that list, without a status filter: one call to Home Assistant.
3. **Change** (`check`, `uncheck`, `reset`). One `todo.update_item` per entry: `check` and `uncheck` as many as names
   given; `reset` as many as completed entries. Then `todo.get_items` once more.
4. **Plan.** The plan is written from the list (`SetPlan`; it starts the thread at the turn's place when none runs).
5. **Answer.** The list's name; counts (open, done); the next open entry; the first three open; every open entry with
   its exact name (up to 150); names not found.

A turn waits for all of it: for a list of 20 entries and two ticks, three calls to Home Assistant in the house
network, well under a second. `reset` grows with the number of completed entries (one call each).

### Error paths

| Where | What happens | Who learns of it |
|---|---|---|
| `start` with a name no exposed list has | Nothing starts | The answer names the exposed lists; log line `list_walk: unknown list` with the name |
| Any action without `start` and without a thread of the skill | Nothing happens | The answer says to start with the list's name |
| `todo.get_items` fails or answers what does not parse | Nothing is changed, the plan stays | The answer says the list cannot be read now; log line with the list, the error and the answer's start |
| One `todo.update_item` fails | The others are still done; the plan is written from the list as it is | The answer names the entries not changed; log line per entry with the error |
| A name not on the list (or not open for `check`, not done for `uncheck`) | Not changed | The answer names it and lists the open entries |
| Arguments that do not parse, an unknown action | Nothing happens | The tool's error, with the arguments |
| `SetPlan` fails | The list is changed already; the plan is not | The tool's error; log line with the thread error |

## Whose list may be walked (decided 2026-12-22)

`list_walk` refuses a person's own list for anyone but its owners, so it neither reads nor checks its items; a voice
Mira does not know may walk the house's lists only. The rule, its errors and the case without speaker recognition:
[Own calendars](personal-calendars.md), Who reads which calendars and lists (step 4).

## Steps

1. **The tool `list_walk`** in `internal/todo` (decisions 4 to 8), with its error paths. LD-01 to LD-08.
2. **The skill `liste-durchgehen`** and the tool in the service (offered with the skill, the plan through the
   threads). LD-09, LD-10.
3. **End to end** on the test HA with the fake satellite (run 2026-11-28, Gemini as on the test Mira): start („acht
   offen, als Nächstes Socken (5 Paar)“); „Socken und Hemden hab ich“ ticked both under their names on the list;
   next; what is missing (six, the first three); two more ticked in a new conversation (the thread was taken up);
   one reopened („doch nicht“); the rest ticked, the offer to set back, yes: every entry open, the thread ended; an
   entry not on the list („Föhn“) not ticked; „Schluss“ ended the thread with the list as it was; an unknown list
   named the exposed lists and started no thread. Left for the maintainer: hearing it at a real satellite, and
   going from one room to another with a recognised voice.
4. **The guide** (de/en): "Eine Liste durchgehen" under "Kalender und Listen"; its evals are
   `evals/scenarios/53` to `55`.

## Later

- A list made by the model („Mach mir eine Packliste für Skiurlaub mit zwei Kindern“), written into a new to-do list
  of Home Assistant. Home Assistant creates a local list only through its setup (`local_todo`), not by an action.
