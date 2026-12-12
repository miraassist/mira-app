# Tools cut by the user's intent – candidates

Status 2026-12-12: a list of candidates, nothing decided. Each candidate that is taken becomes a decision in the spec
of its part (as music did, [Music](music-players.md), parts 9 and 10).

## The principle

A tool is cut by what the user wants, not by the API beneath it. When the model has to chain calls (search, then
play; read, then take, then create) only to pass data from one to the next, every link costs a model round, tokens
and a chance to drop a step. What can be decided without the model (which player, which calendar, which items) is
code ("Deterministic is code"); the model names the intent and the words the user said. Seen with music (2026-12-12):
"Spiel SWR3" went from four searches and a play in about 6 s to one call in 2 s.

## When a chain becomes code: only where the model would act mechanically (the maintainer, 2026-12-12)

Cutting by intent moves steps from the model into code, against "agentic, not code". So it is done only where the
model, given the same request, would or should always make the same calls: where no judgement of the model is asked
for. The test, per step of a chain:

- **Mechanical**: the step follows from a rule the skill's prose or the code already states (read these sources,
  take this calendar, play on this player, the kind of the thread decides the tool). The model only executes a
  checklist, and its failures are the ones code does not make: a step forgotten, a name guessed. Such a step may
  become code.
- **Judgement**: what is worth saying, in which order and words; whether a message is an appointment, a deadline
  or nothing; which headline fits a topic; whether a fact from memory fits the case. Such a step stays the model's,
  even when it costs a round.

A candidate is taken only for its mechanical steps; where judgement and mechanics are interleaved, the candidate
falls back until the two can be cut apart.

## How the candidates are weighed (the maintainer, 2026-12-12)

Only mechanical steps (above) are weighed at all; then:

1. **How often it happens in practice**: Mira's live log, not the evals (the evals count what is tested). Source:
   the live log of 2026-12-05 to 2026-12-12, 115 turns, 86 of 87 sessions by voice. One week; to be read again with a
   longer log.
2. **How reliable it is**: errors in the live log, and the evals' failures, above all of a weaker model (Qwen4
   35B-A3B over OpenRouter, 2026-12-12, 246 of 267 runs; Gemini Flash Lite, the live model). Mindestens so wichtig
   wie Häufigkeit und Zeitersparnis (the maintainer).
3. **What it saves in the single case**: model rounds and seconds. Least weight: a rare flow may take long as long
   as it works.

## In the live week

- Rounds per turn: 0 rounds 24, 1 round 69, 2 rounds 15, 3 rounds 4, 4 rounds 1, 6 rounds 2.
- Tool calls: 161. Music 74 of them (`media_player__search_media` 45 with 6 errors, `media_player__play_media` 13,
  `music_move` 6, `music_play` 2, pause, unpause, next 4); `messages_read` 29; `skill_open` 10; switching lights 10;
  `calendar_events` 5 (2 errors); threads 10 (3 errors); the rest one or two each.
- Errors in the week (besides music, fixed by parts 9 and 10 of the music spec):
  - `calendar_events` with "Pakete" twice: "Kalender \"Pakete\" gibt es nicht. Möglich: … Pakete stefan …"
    (2026-12-06, 2026-12-11).
  - `thread_fill` on a thread with a plan twice: "ein Vorgang mit Plan hat keine Felder; nutze thread_plan"
    (2026-12-12).
  - `thread_cancel` without a thread once (2026-12-05).
  - `HassMediaNext` with the area "Bad" while the music played elsewhere once (2026-12-07).

## The candidates, ranked

| # | Candidate | Mechanical? | In practice (live week) | Reliability | Saves | Rank |
|---|---|---|---|---|---|---|
| 1 | **Music** by name in one call, on the right player | yes: the player follows from rules (decisions 50, 56, 57) | the most frequent by far (74 of 161 calls) | 6 errors in the week, wrong player (2026-12-10, 2026-12-12) | 3 rounds, about 4 s | **done** (music parts 9 and 10, 2026-12-12) |
| 2 | **The day's overview** ("Was steht heute an?"): calendar, due todos and messages in one read | the reading yes (the skill's prose lists the sources as a checklist); saying it, and the news, no: they stay the model's | daily; two sessions with 4 to 6 calls (`skill_open`, `calendar_events` ×2 to 3, `todo.get_items`, `messages_read`) | Qwen4 left the todos out once (`briefing-todo`, 2 of 3) | 3 to 5 rounds | **high** |
| 3 | **A skill's tool opens its skill**: no round for `skill_open` before the first tool (branch `skill-tools-prefix`, steps 1 and 2 built, parked) | yes: always the same round before the first tool | 10 calls in the week, in every skill | Qwen4 opened `kochen` and stopped (`essensplan-kochen`, 1 of 3) | 1 round per skill turn | **high** |
| 4 | **A skill's calendar by its role**, not by a name the model guesses (`calendar_events` with "Pakete" where the calendar is "Pakete stefan") | yes: a rule instead of a guessed name | the parcels' calendar, a few times a week | 2 of 5 `calendar_events` failed in the week | an error round | **high** (reliability) |
| 5 | **Music control** (next, previous, pause, resume) on the player that plays, found by Mira as `volume` does (decision 51), not by an area the model passes | yes: as `volume` (decision 51) | 4 calls in the week | 1 error: "next" in the bathroom while the music played elsewhere | an error round | **medium** |
| 6 | **Thread steps by intent**: the model picks `thread_fill` or `thread_plan` by the thread's kind | yes: the thread's kind decides the tool | threads 10 calls in the week | 2 errors today (`thread_fill` on a plan); Qwen4 started threads where none was wanted (`liste-durchgehen`, `frist-kuendigungsfrist`, 2 of 3 each) | an error round | **medium** |
| 7 | **Taking all messages from the inbox** ("Trag alle ein") in one call | only the loop: whether a message is an appointment, a deadline or nothing is judgement | none in the week | the least reliable flow: `postfach-alle` 0 of 3 with both models, `postfach-teilweise` Gemini 0 of 3, Qwen4 2 of 3, `postfach-frist` and `postfach-termin-frist` Qwen4 2 of 3 | n rounds for n messages | **falls back**: judgement and loop interleaved |
| 8 | **The meal plan**: "verschieben" as one call (it creates the new day and leaves the old one, `essensplan-verschieben` 2 of 3); "einkaufen" misses the same two items every run (`essensplan-einkaufen` 0 of 3: a fixed cause, to be found first, assumption: not a chain) | "verschieben" yes (always create and delete); "einkaufen" is one tool already | none in the week | as said | 1 round | **low**, the bug of "einkaufen" first |
| 9 | **An appointment with the default calendar from memory** (`thread_start` → `memory_search` → `thread_fill`): the tool reads the memory itself | the look-up yes, whether it fits the case no | one appointment thread in the week | the evals pass | 1 round | **low**, the look-up only |
| 10 | **Ordering groceries** (open, read the list, fill the basket, prepare, order, tick the list off: 5 calls, 6 rounds) | mostly; the yes before the order is the user's | none in the week; rare by nature | the evals pass with both models | 5 rounds | **low**: rare, and it works ("hauptsache er läuft zuverlässig", the maintainer) |
| 11 | **A random pick at a thread's start** (`thread_start` → `random_pick` → `thread_plan`) | yes | none in the week | the evals pass | 1 round | **low** |

## What is not a candidate

- Home Assistant's other tools are cut by intent already (`HassTurnOn`, `HassSetPosition`, the vacuum, the climate);
  their only weakness here is the player of 5 and the area the model passes.
- Flows that are multi-step by nature (adding a device: pairing, Wi-Fi, assigning) ask the user between the steps;
  their chain is the dialogue, not data passed through the model.
