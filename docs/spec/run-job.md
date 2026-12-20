# Starting a scheduled job from Home Assistant – spec

Status 2026-12-20: built (steps 1 to 3), from service 0.56.0 and the integration that names it (`RUN_JOB_SERVICE`). Scenarios: [run-job.feature](run-job.feature). Builds on
[Scheduled jobs](scheduled-jobs.md) (the job, its time, "run now") and [Permissions](permissions.md). From issue #14
of the integration's repository, point 1.

## Goal

A scheduled job runs at one fixed time (decision 7 of [Scheduled jobs](scheduled-jobs.md)). Home Assistant often knows
the right moment better: wake-up times that differ per day, schedule helpers, a sleep mode, presence. Instead of
teaching Mira those triggers, **Home Assistant starts the job**: an action `mira.run_job` in any automation, with
whatever trigger the user already has.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | How Home Assistant starts a job (2026-12-20, maintainer) | An action `mira.run_job` with the skill and the job. No button entity per job: jobs come and go on the page, and entities would have to follow |
| 2 | Binding a job to an entity (issue #14, point 2; 2026-12-20, maintainer) | **Not built.** An automation with any trigger (a schedule helper, an `input_datetime`, a state change in a time window) and `mira.run_job` does it; Mira does not rebuild Home Assistant's triggers |
| 3 | A job only Home Assistant starts (2026-12-20) | Its time is **switched off** on the page. A job that is off still runs when it is started (today's "run now" already does, `Runner.RunNow`); no new kind of job without a time. The page says so beside the switch |
| 4 | The name of the action (2026-12-20) | `mira.run_job`, verb first, as the integration's other actions (`send_message`, `ack_message`) and as the issue names it |
| 5 | The right (2026-12-20) | A new right `jobs.run` for the roles `admin`, `user` and `automation`: an automation starts it without a user, a script a user starts with them. Not `skills.try` (the page's right for trying a skill) |
| 6 | What the action waits for | Only for the start: the job runs in the background as a scheduled run does, its result is its message as always. An automation that needs the result waits for the message, not for the action |

## What it does, step by step

1. **The action** `mira.run_job` with `skill` (the skill's key, as in `mira.yaml`) and `job` (the job's key). The
   integration calls `POST /v1/jobs/{skill}/{job}/run` with the caller's context, as its other actions do.
2. **The service** finds the job and queues it as "run now" does: after the job that runs now, also one that is off.
   It answers `202` with `{"started": true}` at once.
3. **The run** is the scheduled run: the skill's task in the background, per person when the job says so, its result
   a message to the job's receiver, its last run kept for `{{since}}`.
4. **The page**: the job's form shows how to start it from Home Assistant (the action with its two keys, to copy), and
   beside the switch "Aus" that a job that is off still runs when Home Assistant or "Jetzt ausführen" starts it
   (German, English, Italian).

## What it costs

| Step | Does | Costs | Waits? |
|---|---|---|---|
| the action | one call to the service | one HTTP request; the job is looked up in memory | the automation, milliseconds |
| the run | as a scheduled run of the job | the job's model calls and tools, as at its time | no one |

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| The skill or the job does not exist | `404`, nothing runs | the action's error naming the skill and the job |
| The job has an issue (a parameter missing, its skill off) | `400`, nothing runs | the action's error with the issue's text, as the page shows it |
| The job runs or waits already | `409`, it is not queued twice | the action's error "the job runs already"; an automation that may hit it uses `continue_on_error` |
| The caller lacks `jobs.run` | `403` | the action's error |
| The service is older than the one with the route (it would answer `404` as for an unknown job) | the integration refuses before calling | the action's error naming the service version needed |
| The service is not reached | as the integration's other actions | the action's error |
| The run fails | as a scheduled run that fails ([Scheduled jobs](scheduled-jobs.md)) | its log line and the page's last run |

## Steps

1. **The service**: the route `POST /v1/jobs/{skill}/{job}/run`, the right `jobs.run` and its roles (the table in
   [Permissions](permissions.md)), the errors. RJ-01 to RJ-05 in Go. Built 2026-12-20; a skill that is off is told
   from an unknown one by the skills installed (read from their folders only on this error).
2. **The integration**: the action `mira.run_job` (fields, texts in German, English and Italian), the check of the
   service version (`RUN_JOB_SERVICE`, 0.56.0, the first release with the route). RJ-06, RJ-07 in pytest
   (`tests/ha/test_run_job.py` in miraassist/mira). Built 2026-12-20.
3. **The page and the guide**: the form's line to copy, the text beside "Aus"; a paragraph in the guide's chapter on
   scheduled jobs (both languages) with a made-up example (a briefing started when a sleep mode turns off). RJ-08 in
   Go. Built 2026-12-20: the line to copy in the job's form and, opened, under Schedules; the text beside the
   switch in both places.
