# Removing Mira – Spec

Status 2026-12-08: decisions 1 to 5 taken; the trial on the test HA done (table below). Steps 1 to 4 built. Scenarios:
[removal.feature](removal.feature).

## Goal

A user who removes Mira finds Mira's automations, scripts and blueprints still in Home Assistant, and labels nobody
uses any more. Without Mira they do nothing useful: a task calls `mira.assess`, a watch uses a blueprint of Mira's,
and a skill script is a tool of a skill. After this spec, removing the integration takes them away with it.

## What Mira leaves in Home Assistant

| What | Where | Made by |
|---|---|---|
| Tasks, watches, one-time timers, alarms | `automations.yaml`, with the labels "Mira", "Mira: einmalig", "Mira: Wecker"; noted in the service's table `own_automations` | the service, through Home Assistant's automation config API |
| Skill automations | `automations.yaml`, id `mira_skill_<skill>_<id>`, label "Mira"; in `own_automations` | the service ([Skill files](skill-files.md)) |
| Skill scripts | `scripts.yaml`, id `mira_skill_<skill>_<id>` | the service, through the script config API |
| Mira's blueprints | `blueprints/automation/mira/` | the service (`blueprint/save`, [Device watch](device-watch.md)) |
| Skill blueprints | `blueprints/automation/mira_skills/<skill>/`, `blueprints/script/mira_skills/<skill>/` | the service ([Skill files](skill-files.md)) |
| Mira's labels | "Mira", "Mira: nachfragen", "Mira: einmalig", "Mira: Wecker", "Mira: privater Bereich", "Mira: nicht überwachen" | the integration (`labels.py`) |

## Decisions (2026-12-08)

1. **Everything of Mira's goes** when the integration is removed: the automations and scripts above, the blueprints,
   the labels. The tasks the user made by voice too: without Mira they cannot run (`mira.assess`, her blueprints).
2. **No question before**: Home Assistant shows no dialog of the integration when an entry is removed. The guide says
   what goes with it.
3. **The service deletes the automations, the scripts and the blueprints; the integration deletes its labels.** The
   service saved them through Home Assistant's config APIs with the owner's token, and deletes them the same way
   ([HACS default catalog](hacs-default.md), decision 2: the integration writes no automation YAML); only the service
   knows its notes (`own_automations`) and forgets them with it. The labels are the integration's own, in Home
   Assistant's label registry. The integration asks the service in `async_remove_entry`, before it lets go of it
   (`/v1/unpair`): the only moment Home Assistant tells it is removed. The HA app gets no such moment: the Supervisor
   only stops its container, as at a restart (assumption: no uninstall hook of an app is known).
4. **A service that cannot be reached leaves things behind**: the automations, the scripts and the blueprints stay; a
   warning in Home Assistant's log says so, and the guide says: remove the integration first, then the HA app.
5. **A service that keeps running** (its Home Assistant token in `mira.yaml`, not the integration's) makes the skill
   blueprints, automations and scripts anew at its next start ([Skill files](skill-files.md)) and Mira's blueprints at
   its next watch; that stays so: a rare case, and the user removes the HA app too.

## Checked on the test HA (2026-12-08)

The order of deleting rests on one signal: when a blueprint is free to delete.

| Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|
| Blueprint in use | `blueprint/delete` while an automation uses it | refused, `home_assistant_error` "Blueprint in use" | the answer | 2026-12-08 (HA 2026.12.0) |
| Automation gone | `DELETE /api/config/automation/config/<id>` | answer 200; the entity's state removed (`state_changed` with `new_state` null) in the same instant | the answer, then `automation.reload`, which returns once the automations are loaded from the file | 2026-12-08 |
| Blueprint free | `blueprint/delete` after the automation's delete | answer success; the file is gone | the answer | 2026-12-08 |

Home Assistant removes the entity of a deleted automation in a task it starts after its answer (`post_write_hook`),
so the answer alone does not promise the blueprint is free; the full `automation.reload` (and `script.reload`) after
all deletes does: it loads the automations from the file, and the deleted ones are no longer there. A deleted
automation that does not exist answers 400 "Resource not found": it is gone already, and counts as deleted.

## What it does

### Step by step: the service's cleanup (`POST /v1/cleanup`)

Only the integration's token: a partner's or a companion's is refused (403, [Access tokens](access-tokens.md)); answers
when done, with what was deleted and what stayed. Runs while Mira keeps running:
nothing is stopped, the service lets go only at `/v1/unpair` afterwards.

1. **Take over the old ones**: the automations labelled as Mira's before `own_automations` existed are noted, as at
   every start (`automation.TakeOver`; one `mira/automation/list` per label, once). Fails: a log line, the cleanup
   goes on with the notes it has.
2. **Delete Mira's automations**: every id in `own_automations`, one `DELETE` of the automation config API each, and
   its note dropped. Retried by [Retries](retry.md) (a lost connection, a timeout, a 429, a 5xx; at most 3 attempts,
   1 s, then 2 s); "Resource not found" counts as deleted; another refusal or giving up: a log line with the id and
   the answer, the note stays, the cleanup goes on, and the answer names it under `failed`.
3. **Delete the skill scripts**: every script the switched-on skills declare (`mira_skill_<skill>_<id>`), one
   `DELETE` of the script config API each, as in 2. A script of a skill that is switched off or gone is not known and
   stays, and so does its blueprint (refused as in use, step 5): Home Assistant lists no scripts by id prefix
   without fetching all of them.
4. **Reload**: `automation.reload` when an automation was deleted, `script.reload` when a script was: the signal that
   their entities are gone. Fails: a log line; the blueprints are tried all the same (one still in use is refused
   and named).
5. **Delete the blueprints**: one `blueprint/list` for automations and one for scripts; every path under `mira/` or
   `mira_skills/` gets one `blueprint/delete`. "Blueprint in use" (an automation of the user's own uses it, made
   without Mira): it stays, a log line names it, the answer names it under `kept`. Other refusals: retried as in 2
   (Home Assistant's `home_assistant_error` may pass), then `failed`. A list that fails: `failed` names it, no
   blueprint of that domain is deleted.
6. **Answer** `{"automations": n, "scripts": n, "blueprints": n, "kept": [...], "failed": [...]}` and one log line
   with the counts. Without Home Assistant (not connected): 503 with the reason; nothing deleted.

**Costs**: one HTTP call per automation and per skill script, two reloads, two blueprint lists, one call per
blueprint; grows with the number of Mira's automations (a house with 50 tasks: about 50 calls of a few milliseconds).
No model call.

### Step by step: removing the integration (`async_remove_entry`)

1. The assistants get their former agent back (as before).
2. The service gives persons and rooms back to its page (as before).
3. **New: the service cleans up** (`POST /v1/cleanup`, bounded at 120 s: it grows with the automations). Its answer
   goes into Home Assistant's log: one info line with the counts; a warning for each `kept` and `failed`. The service
   cannot be reached, refuses or times out: a warning "Mira's automations, scripts and blueprints stay in Home
   Assistant: <error>", and removing goes on. A service before this one (404): the same warning.
4. The service lets go (`/v1/unpair`, as before).
5. **New: the labels go**: each of Mira's labels is deleted from the label registry; Home Assistant takes it off every
   entity, area and automation that carries it. A label the user already deleted is skipped.
6. The token is kept to pair again (as before).

The interface stays compatible both ways ([Versions](versions.md)): an older integration never calls `/v1/cleanup`; a
newer integration with an older service gets 404 and warns (3). No minimum version changes.

## Example of the log

```
INFO  Mira cleaned up: 12 automations, 2 scripts, 9 blueprints deleted
WARNING Mira's blueprint mira/device_run.yaml stays: an automation that is not Mira's uses it
```

## Steps

1. **The service's cleanup** (`internal/removal`, `POST /v1/cleanup`; the script config API's delete in
   `internal/ha/ws`). Built: unit tests UN-01 to UN-06.
2. **The integration asks for it and deletes its labels** (`async_remove_entry`). Built: pytest UN-07 to UN-09.
3. **Home Assistant's side as the cleanup relies on it**: a compat check (`testha compat`, HC-11) saves a probe
   blueprint and an automation from it, sees `blueprint/delete` refused, deletes the automation, reloads, and sees
   the blueprint deleted. Built.
4. **The guide** (German and English): what removing the integration takes away, and the order: the integration
   first, then the HA app. Built.
