# Scheduled jobs – spec

Status 2026-12-12: steps 1 to 4 built and released; step 5 built 2026-12-10; step 6 (a job's own model) built 2026-12-12; step 7 (a job's owner) built 2026-12-22, not released. Scenarios: [scheduled-jobs.feature](scheduled-jobs.feature).

## Goal

What a skill does at a time is fixed today by its author: the skill's `SKILL.md` declares its schedules, each with a
time and a task ([Schedules on Mira's page](schedules.md)). The user can change a time and switch a schedule off on
the page "Zeitplan", nothing more. Whether a skill has one schedule or two is the author's choice and makes no sense
to the user: `x-recherche` has two (morning and evening, each with its own window), `youtube` one. Where the
schedules are written, the user does not find: in the skill's file.

A **scheduled job** brings together what belongs together: what runs, with which parameters, when, and whether it is
on. The user makes and manages them on the skill; the skill only offers what can be scheduled, as **job templates**.

## Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where scheduled jobs are kept | In `mira.yaml` under the skill (1A): the one truth, the page writes it. Not chosen: Mira's database (B) |
| 2 | What a skill brings | Its job templates and first scheduled jobs made from them, which the user changes or deletes (2B). Not chosen: only templates, nothing running until the user makes a job (A) |
| 3 | Parameters such as topics and recipient | Belong to the scheduled job (3A); the skill's settings keep only what holds for all its jobs (a login, a calendar of the house) |
| 4 | Skills that have schedules today | All are changed to job templates (4A): `abfall`, `briefing`, `warnungen`, `youtube`, and the user's own (`x-recherche`) |
| 5 | The terms | "scheduled job" / „geplanter Auftrag“ and "job template" / „Auftragsvorlage“ (glossary). Not „Aufgabe“: that is a Home Assistant automation |
| 6 | Where they are managed | On the skill's entry in "Fähigkeiten": make, change, switch on and off, delete. The page "Zeitplan" stays: it lists the scheduled jobs by name, and there their time is changed and they are run now |
| 7 | More than one time | One time per job (1B); a second time is a second job, which may have other parameters (the evening with other topics) |
| 8 | When the first jobs are written | When the skill is switched on on the page (2A): its `first` jobs go into `mira.yaml` at once, so the file shows what runs |
| 9 | A first job whose required parameter has no value | It is not made (3B); the skill's section says that nothing is scheduled yet and offers **Neu** with the template |
| 10 | The window of a job that runs more often | The task is told when this job last ran (4A), `{{since}}`, so that a second time does not bring the same items again |
| 11 | Mira's own schedule | Stays as it is (5A): rebuilding the profiles at night is no skill's job |
| 12 | What exists today | Stays working (6A, below, Compatibility): `schedules` in a `SKILL.md` is read as before, `schedules` in `mira.yaml` is moved to `jobs` the next time the page writes the skill's entry. Deprecated later, with its own decision; not now |
| 14 | A time for an API in UTC (2026-12-01, the maintainer, 3A) | `{{since_utc}}`: the same time as `{{since}}`, in UTC as RFC 3339 (`2026-11-30T17:00:00Z`), for a tool that takes such a time (X's `start_time`). The model does not convert times: converting is the code's (seen 2026-12-01: a job of X searched "the last 14 hours", worked out by the model, and found nothing although there were posts) |
| 13 | The skill's entry showed the jobs twice (added 2026-11-20, before the release) | The row "Zeitpläne" on the skill's entry, which listed the same schedules with a link "Ändern" to "Zeitplan", is gone: the jobs show only in the section **Geplante Aufträge**, where **Ändern** opens the job's form (the maintainer) |
| 15 | A job's own model (2026-12-12, the maintainer, A) | **A job may name one of the configured models** (`model: smart` in its entry, chosen on the page from the models of the tab Models). Its run is the agent `skill.task` with that model; without one it takes `skill.task`'s model as today. For a night's long run on a strong model with thinking, as the routines' search ([Routines](routines.md)). `model` is a job key like `template` and `cron`: a template cannot have a parameter of that name. **Fails:** the page does not save a model that is not configured, naming it; a job whose model was removed since does not run: its run ends with the agent's error `no model "x"`, in the log and as the job's last result on the page, until the job names another or none. Not chosen: a model per template (the skill's writer does not know the house's models) |
| 16 | A job's owner (2026-12-22, the maintainer) | **A template may name an owner**: `owner: <person key>`, `owner: alle`, or a parameter (`owner: "{{fuer}}"`, as `to`). The run then asks as that person: their own calendars and lists, their messages and reminders, their memory, as a turn of theirs would ([Own calendars](personal-calendars.md), decision 12; [Messages](messages.md), sender and receiver). `alle` reads every person's (for a run over the whole house: the routines' search, [Routines](routines.md), decisions 6 and 7). **Without an owner** a run reads only what is the house's. `per_person` stays the special case that runs once per person with that person as owner; a template cannot have both. **`to` stays the receiver only** (the maintainer, D): it sets where the result goes, not whose data the run reads. Not chosen: an owner per job in `mira.yaml` (the skill's writer knows what its task reads) |

## The building blocks it hangs on

- **The skills' schedules** ([Schedules on Mira's page](schedules.md)): the scheduler, the background run of a skill
  with its tools, the result as a message (`importance`, `spoken`, `details`), `per_person`, `to`, `urgent`, the last
  run in `kv`, run now. All of that stays; what changes is where a schedule comes from: from a scheduled job in
  `mira.yaml` instead of the skill's file.
- **A skill's entry in `mira.yaml`** written by the page ([Editing](editing.md)), as for settings and the time of a
  schedule today (`skills.<skill>.schedules.<name>`, which this replaces).

## In the skill: job templates

```yaml
# skills/youtube/SKILL.md
metadata:
  mira:
    jobs:
      liste:                                   # the template's key
        description: Neue Videos auf YouTube zu Themen
        parameters:
          themen:     { description: 'Themen, mit Komma, z. B. "Home Assistant Voice, lokale KI"', required: true }
          empfaenger: { description: Wer die Liste bekommt (Name der Person). Leer heißt das ganze Haus. }
        to: "{{empfaenger}}"
        task: >-
          Stell die Liste neuer YouTube-Videos zusammen, wie es die Anleitung unter „Tägliche Liste“ sagt.
          Die Themen: {{themen}}
        first:                                 # decision 2: the first scheduled job, made when the skill is switched on
          - { name: morgens, cron: "0 7 * * *", parameters: { empfaenger: "" } }
```

- **A template** has a `description` (for the page), `parameters` (as a skill's settings: `description`,
  `required`, `secret`), the `task` with `{{parameter}}` and the skill's settings, and as today `per_person`, `to`,
  `urgent`.
- **`first`**: scheduled jobs the skill brings (decision 2), with a name, a time and parameters; a required parameter
  without a value makes the first job wait until the user gives it (open point 3).
- **`{{since}}`** in a task: when this scheduled job last ran, as a time (`2026-11-20 07:00`, in Mira's time zone);
  at its first run, or after its last run was lost, the template's `window` before now (`window: 24h`, default
  `24h`). The template's prose says what it means ("alles seit {{since}}"); a tool that takes a time (`youtube__suche`
  with `seit`) gets it from there (decision 10). **`{{since_utc}}`** is the same time in UTC, `2026-11-30T17:00:00Z`,
  for a tool that wants that form (decision 14); both work in `schedules` of a `SKILL.md` too.
- The shipped skills are changed to `jobs` in the same step (decision 4). `schedules` in a `SKILL.md` keeps working
  (decision 12, Compatibility).

## In `mira.yaml`: scheduled jobs

```yaml
skills:
  youtube:
    client_id: …                               # settings of the skill
    jobs:
      morgens:                                 # the job's name, chosen by the user
        template: liste
        cron: "0 7 * * *"
        enabled: true
        themen: Home Assistant voice satellite, Echo Dot Home Assistant
        empfaenger: stefan
      abends:
        template: liste
        cron: "0 18 * * *"
        themen: lokale KI
```

- **`jobs` missing** under a skill (a skill switched on by hand in `mira.yaml`, or before this change): the skill's
  `first` jobs hold, as the skill's own time holds today. **`jobs` present** (also empty, `jobs: {}`): only these;
  deleting the last one leaves `jobs: {}`. Switching a skill on on the page writes its `first` jobs (decision 8);
  one whose required parameter has no value is left out (decision 9).
- **A name** is a key: small letters, digits and `-`, unique within the skill; it is the schedule's name on the page
  "Zeitplan" and in `kv` (`schedule:<skill>:<name>`).
- **`skills.<skill>.schedules`** (a changed time, written by the page since 0.15.0) is read as a change of the job
  of that name, and moved to `jobs` when the page next writes the entry (Compatibility).

## Compatibility (decision 12)

Since 0.15.0 users may have three things: their own skills with `schedules` in `SKILL.md` (the guide describes it),
changed times under `skills.<skill>.schedules.<name>` in `mira.yaml`, and the last runs in `kv`. All keep working,
without a restart doing anything and without the user doing anything:

- **`schedules` in a `SKILL.md`** is read as before: each schedule becomes a job template of its name with no
  parameters of its own (its `{{setting}}` filled from the skill's settings, as today) and a first job of the same
  name with its `cron`. Mira cannot change these files (they are the user's, or a skill source's in memory). A skill
  with both `schedules` and `jobs` does not start, with the reason.
- **`schedules.<name>` in `mira.yaml`**: its `cron` and `enabled` change the job `<name>`. When the page next writes
  the skill's entry (any change of the skill, a job or a time), it writes the jobs as `jobs` and drops `schedules`;
  the log says so once (`schedules moved to jobs`). Nothing else rewrites the file.
- **A name the skill no longer has** in `schedules` (an old entry): as today, a problem of the skill's entry; when
  the page moves the entry, it drops that name and the log names it.
- **The last run** stays: the key `schedule:<skill>:<name>` is the job's name.
- **Deprecated later**: `schedules` in `SKILL.md` and `mira.yaml` stay readable until a decision of their own; the
  guide describes `jobs` and says that `schedules` still works.

For `x-recherche` that means: it keeps running with its jobs "morgen" and "abend", managed on the skill like any;
to give the evening other topics, its `SKILL.md` is changed to `jobs` by its owner.

## On the page

On the skill's entry in "Fähigkeiten", a section **Geplante Aufträge**; the entry shows its jobs only there
(decision 13):

- one line per scheduled job: name, template, when in words, on/off, the last run (as on "Zeitplan");
- **Neu**: choose a template (when the skill has more than one), a name, its parameters (a form as for settings),
  time of day and weekdays; **Speichern**;
- a schedule without a name ([Schedules](schedules.md), A schedule has a name) has its line too, under its
  description or "ohne Namen", with when, on/off and the next run, and the hint "Gib dem Zeitplan im SKILL.md einen
  Namen (name), um ihn hier zu ändern." in place of the buttons, as on "Zeitplan" (added 2026-12-10, step 5; until
  then it was missing here, SJ-23);
- per job: **Ändern** (the job's form: the parameters and the time, on and off), **Löschen** (with the page's
  dialog), **Jetzt ausführen**.
- A job made, changed or deleted here holds after Mira's restart, which the page offers as for a changed setting; a
  time changed on "Zeitplan" holds at once, as today.

The page "Zeitplan" lists every scheduled job as it lists schedules today, under its skill and by its name, with
time, switch and "run now", and a link to the skill's section.

## A job's owner (decided 2026-12-22, decision 16)

```yaml
# skills/routine-anbieten/SKILL.md
    jobs:
      suchen:
        owner: alle        # the nightly search judges every person's scenes
```

1. **Loading**: `owner` is a template key like `to`; a person key, `alle` or `{{parameter}}`. A template with both
   `owner` and `per_person` is the skill's problem with the reason (the skill does not start, as `schedules` and
   `jobs` both do).
2. **The run**: the runner fills `owner` like `to` and passes it as the run's person (`RunTask(ctx, skill, owner, …)`,
   as `per_person` does for each person), `alle` as a flag of the run's invocation, not as a person. A filled
   parameter that names no person, or is empty, means no owner.
3. **The page**: a job whose template has an owner shows it on its line ("für Anna", "für alle Personen"), so the
   user sees whose data it reads. The owner is the template's; the user changes it only through a parameter the
   template offers.
4. **What the model is told**: a run's task gets one line on whose behalf it runs (the person, every person, or the
   house), as a turn's person is named; the descriptions of the personal tools say the rest
   ([Own calendars](personal-calendars.md), step 6; [Messages](messages.md), step 5).

**Without speaker recognition** nothing changes: an owner is named by the template, not by a voice.

**What it costs**: nothing new; the owner is resolved in memory at the run's start.

| What fails | Who learns of it | What happens |
|---|---|---|
| `owner` names a person who does not exist (any more) | a log line at the run's start naming the job and the key | the run runs without an owner (only the house's), as a `to` that names nobody is the house |
| `owner` and `per_person` both | the skill's problem with the reason | the skill does not start |
| A personal tool in a run without an owner | the tool's answer: only the house's, a named person's calendar refused ([Own calendars](personal-calendars.md)) | the run goes on with what it may read |

## Errors

| What is wrong | Who learns of it | What happens |
|---|---|---|
| A job names a template the skill does not have | the skill's entry and Repairs; the log at load | the job does not run; the other jobs and the skill do |
| A required parameter has no value | the job's line on the page ("Themen fehlt") | the job does not run until it has one |
| A time that is no cron | refused on saving; at load a problem of the job | as above |
| A job's name twice | refused on saving | — |
| `schedules` and `jobs` both in a `SKILL.md` | the skill's problem with the reason | the skill does not start |
| `schedules.<name>` in `mira.yaml` for a name the skill does not have | the skill's problem, as today | the entry is refused; moving it drops the name with a log line |
| Moving `schedules` to `jobs` fails (the file cannot be written) | the page's error, as for every save | `mira.yaml` stays as it was; the old entry keeps working |
| A run fails | as today: the last run, the log | as today |

## Costs

As today per run. Loading reads the jobs from `mira.yaml`; nothing grows but with the number of jobs.

## Steps

1. **Templates and jobs in the service** (`internal/skills`): `jobs` in `SKILL.md` and in `mira.yaml`, the schedules
   made from the jobs, `{{since}}` filled by the runner, the compatibility of `schedules` (both places), a wrong job
   as a problem of the skill that leaves it running (a repair). Scenarios SJ-01 to SJ-08.
2. **The page**: the section "Geplante Aufträge" on the skill (`GET` with the catalog, `PUT` and `DELETE
   /v1/ui/skills/{skill}/jobs/{name}`), switching on writes the first jobs, every write of the skill's entry moves
   `schedules` to `jobs`, "Zeitplan" writes a time under `jobs`. Scenarios SJ-10 to SJ-14.
3. **The shipped skills on `jobs`**: `abfall`, `briefing` (its settings stay settings), `warnungen`, `youtube` (its
   topics and recipient become the job's parameters, its search takes `seit`); the guide (de, en). Scenarios SJ-20
   and SJ-21.
4. **`{{since_utc}}`** (decision 14) in the runner, the guide's list of placeholders. Scenario SJ-22.
5. **A schedule without a name on the skill's entry** (the page, `cmd/mira` jobs): its line with the hint, no
   buttons. Fails: nothing beyond the line; a schedule that cannot be read is the skill's problem as before. Scenario
   SJ-23.
6. **A job's own model** (decision 15): the key `model` in a job's entry, the runner passing it to `skill.task`, the
   job's form with the models, the check on saving; the guide (de, en). Fails as decision 15 says. Scenarios SJ-24
   and SJ-25 (built 2026-12-12).
7. **A job's owner** (decision 16): `owner` in a template (person, `alle`, a parameter), the runner passing it as the
   run's person or the `alle` flag, the line on the job's entry and in the task; `routine-anbieten:suchen` gets
   `owner: alle`, and `routine_dossiers` and `routine_found` answer only in a run with owner `alle`. Fails as in the
   table above. Scenarios SJ-26 to SJ-28. Built 2026-12-22 (`skills.OwnerEveryone`, `tools.WithEveryone`).
