# Home Assistant's intent answers where nothing succeeded – spec

Status 2026-12-22: step 1 built (2026-11-20); step 2, the empty answer of the countdown timer tools, decided
(2026-12-22) and built (not released). Scenarios: [intent-results.feature](intent-results.feature).

## Goal

A tool of Home Assistant's Assist API (the MCP server `ha`) that acted on nothing must reach the model as a failure,
so that Mira does not say it worked.

Seen on live (2026-11-20 19:13): "Lass die Musik hier weiter spielen" in the area Bad unten. The model called
`ha__media_player__HassMediaUnpause` with `name: "Dot 2"` and `area: "Bad unten"`; Home Assistant answered

```json
{"speech": {}, "response_type": "action_done",
 "data": {"success": [{"name": "Bad unten", "type": "area", "id": "bad_unten"}],
          "failed":  [{"name": "Dot 2", "type": "entity", "id": "media_player.dot_2"}]}}
```

Home Assistant's log had `music_assistant_models.errors.QueueEmpty: The queue is empty.` for the Dot 2 (its queue had
moved to the kitchen). The answer was no error, and Mira said "Musik läuft weiter".

## How Home Assistant comes to this answer

`ServiceIntentHandler.async_handle_states` in Home Assistant's `homeassistant/helpers/intent.py` (2026.11):

1. Before any call it puts the matched floors, else the matched areas, into `success_results`, as the place it acted
   in.
2. It calls the action for each matched entity; an entity whose call raised goes to `failed_results`, the others to
   `success_results` (type `entity`).
3. Only when `success_results` is empty does it raise an error ("Failed to call … for …"). With an area or a floor
   named, step 1 has filled it already, so a call where every entity failed still answers `action_done`.

Without an area or a floor, the same call raises, and the MCP server answers it as an error.

## Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | What Mira does | Marks such an answer as an error herself, as Home Assistant does without an area (B). Not chosen: a sentence for the model on how to read the answer (A); only reporting it to Home Assistant (C) |
| 2 | A partial success (some entities succeeded, some failed) | Stays a success; Home Assistant's answer goes through unchanged and the model sees `failed` itself (1A) |
| 3 | A spec first | Yes, this one (2A) |

## The rule

An answer of a tool of the MCP server `ha` counts as an error when all of these hold:

- it is no error already;
- its text is a JSON object with `"response_type": "action_done"`;
- `data.failed` has at least one entry;
- `data.success` has no entry of `"type": "entity"`.

Then Mira sets the result's error flag; the text stays Home Assistant's JSON, so the model reads which entities
failed. The types come from Home Assistant's fixed list (`IntentResponseTargetType`): only `floor` or `area` are put
into `success` before a call, everything acted on is an `entity`.

## What is not touched

- An answer with any entity in `success` (a partial success), or without `failed`.
- An answer that is no JSON object, or has another `response_type` (`query_answer`, `error`).
- The tools of every other MCP server, and Mira's own tools.

## Errors and traces

The rule itself cannot fail: what does not parse is left as it is. When it marks an answer, the log has one line:
`home assistant acted on nothing` with the tool and the failed entities.

## Costs

None: one parse of a text the call returned anyway; no call to Home Assistant.

## The empty answer of the countdown timer tools (decided 2026-12-22, the maintainer)

Reported in issue #22 of miraassist/mira-app (Claude Haiku 5.5, 0.56.0): "Timer auf 10 Minuten" started the timer on
the satellite (`HassStartTimer`, no error), and Mira said "Der Timer läuft nicht: Das Gerät hat keine Rückmeldung
gegeben." The eval `timer-starten` shows the same with Claude Haiku: 2 of 3 runs doubted that the timer ran
(`evals/results/claude-haiku.json`). Flash lite read the same answer of `HassCancelTimer` as "nothing happened" on
2026-11-22 ([Scheduled actions](scheduled-actions.md), "Welche Timer habe ich?").

### What Home Assistant answers

Checked on the test HA over its MCP server as the fake Show (2026-12-22, Home Assistant 2026.12):

| Call | Answer |
|---|---|
| `HassStartTimer` with a duration (the timer runs), with or without a name | `{"speech": {}, "response_type": "action_done", "data": {"success": [], "failed": []}}`, no error |
| `HassIncreaseTimer`, `HassDecreaseTimer`, `HassPauseTimer`, `HassUnpauseTimer`, `HassCancelTimer` on a running timer | the same empty answer, no error |
| `HassStartTimer` without a duration | error "Received invalid slot info for HassStartTimer" |
| `HassCancelTimer`, `HassPauseTimer`, `HassIncreaseTimer` with no timer | error "Timer not found" |
| `HassTimerStatus` | `speech_slots.timers` with the time left, the name and the device |
| `HassCancelAllTimers` | `speech_slots.canceled` with the number |

A success of these six tools thus looks like a call that acted on nothing: empty `success`, empty `speech`.

### Decided

| # | Question | Decision |
|---|---|---|
| 4 | Replace the timer tools by a tool of Mira's, or their answer | Only the answer (A). Not chosen: a tool `countdown_timer` that hides Home Assistant's eight timer tools (B): a timer is one call already, nothing for the model to chain ([Tools cut by intent](intent-tools.md)), and Home Assistant's parameters, which it rebuilt in 2026.12, would have to be followed by Mira; a line added after the answer, as for `HassCancelTimer` until now (C) |
| 5 | Which answer is replaced | Only the exact empty answer above. Any other answer, an error, one with `speech_slots` or with an entry in `success` or `failed`, stays as it is: should Home Assistant answer with more one day, the replacement stops by itself |
| 6 | What the sentence says | That it is done, without the call's arguments (no duration, no name): the model passed them itself, and Mira does not depend on Home Assistant's parameter names |

### The rule

The answer of `HassStartTimer`, `HassCancelTimer`, `HassIncreaseTimer`, `HassDecreaseTimer`, `HassPauseTimer` or
`HassUnpauseTimer` (a tool name ending in `__` and one of these) is replaced by one sentence in the user's language
when it is no error and its text is a JSON object with exactly the keys `speech` (empty object), `response_type`
(`action_done`) and `data`, which has exactly `success` and `failed`, both empty. The sentences (German):

| Tool | Sentence |
|---|---|
| `HassStartTimer` | "Erledigt: Der Kurzzeit-Timer läuft; das Gerät klingelt, wenn er abgelaufen ist." |
| `HassCancelTimer` | "Erledigt: Der Kurzzeit-Timer ist abgebrochen; ein Schlaf-Timer ist davon nicht betroffen." |
| `HassIncreaseTimer` | "Erledigt: Der Kurzzeit-Timer ist verlängert." |
| `HassDecreaseTimer` | "Erledigt: Der Kurzzeit-Timer ist verkürzt." |
| `HassPauseTimer` | "Erledigt: Der Kurzzeit-Timer ist angehalten." |
| `HassUnpauseTimer` | "Erledigt: Der Kurzzeit-Timer läuft weiter." |

The sentence is the result the model reads; Home Assistant's JSON does not reach it. The line after `HassCancelTimer`
added until now ([Scheduled actions](scheduled-actions.md)) is this sentence now. The rule sits beside the timers'
other additions (`internal/timer`, the sleep timers after `HassTimerStatus`), which know the user's language; the
registry calls it after the MCP host's rule of step 1.

### Errors and traces

The rule cannot fail: an answer that does not parse or does not match is left as it is, and the model reads Home
Assistant's answer as before. A replacement is no error and writes no log line; the turn's log has the tool with
`error=false` as before.

### Costs

None: one parse of a text the call returned anyway; no call to Home Assistant.

## Steps

1. **The rule in the MCP host** (`internal/mcp`, for the server the app names as Home Assistant's). Scenarios IR-01
   to IR-05. Built.
2. **The empty answer of the countdown timer tools** (`internal/timer`, a hook of the registry that replaces an MCP
   tool's answer). Scenarios IR-06 to IR-09; the eval `timer-starten` with Claude Haiku. Built.
