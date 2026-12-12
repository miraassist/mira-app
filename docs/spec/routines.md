# Routines – Spec

Status 2026-12-12: steps 1 to 5 built, with the eval scenarios of steps 3 and 4 (on gemini-flash-lite-voice: 12 of 12). An asking task saved now calls `mira.ask`, which step 6 builds. Decisions 1 to 21 by the maintainer (5 to 14 as proposed; 6, 7 and 10
revised by 15 to 19); the state table checked on the test HA the same day, decision 22 follows from it. A job's own
model, which the nightly search needs ([Scheduled jobs](scheduled-jobs.md), decision 15), is built.

## Goal

People do the same things by hand again and again: the living room light off at half past ten, the shutters down an
hour after sunset, the hall light on when someone comes home in the dark, the coffee machine on after the bathroom
light. Mira notices such a **routine** and offers once, at a fitting moment, to take it over. A yes makes a
**task**, the building block Mira already has; it asks first and acts only on a yes, until the person says "Mach das
ab jetzt einfach".

A routine is not only a time. It may hang on the sun ("an hour after sunset"), on an event ("when the front door
opens", "when someone comes home") or on a condition that holds each time ("only when it is dark", "only on
workdays").

Not the goal: Mira automating the house on her own. Nothing changes without a yes, and nothing that acts without
asking comes into the house without a second yes.

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **Home Assistant's recorder and logbook** | Every state change of the house with its context (who caused it: a person, an automation, Mira, the device), for as long as the recorder keeps it | None: Mira reads it, filtered at the source by entity and time; she keeps only what Home Assistant does not know (decision 15) |
| **A scheduled job** ([Scheduled jobs](scheduled-jobs.md)), with its own model (decision 15 there) | The nightly search, on a model the user chooses for it (a strong one, with thinking; time does not matter) | A job template of the skill `routine-anbieten`, on by default with its first job at night |
| **The watch offer** ([Device watch](device-watch.md), decisions 11, 15, 19, 50 to 54) | A thread of the house started by code, an entry of a message that offers, the yes drafting a task through the skill `aufgabe`, a declined list so an offer is never repeated | A target of its own, `routine-anbieten`, built the same way; its fields are the routine, not a device and a blueprint |
| **Tasks** ([Tasks](tasks.md), skill `aufgabe`, finisher `tasks.automation`) | What a yes becomes: an automation labelled "Mira", listed, switched off and deleted as every task | The draft comes from the routine (time, sun, trigger, conditions), not from the user's words |
| **The asking task** (new, step 6) | A task that asks first | No building block asks at a satellite at a task's time and acts on the yes: the new action `mira.ask` (decision 20) |
| **Repairs** | The note that the recorder keeps too little (decision 17) | None |

## Decided

| # | Question | Decision |
|---|---|---|
| 1 | Where routines come from (2026-12-12, maintainer) | **User actions by hand and by voice, from the start.** Switchings by hand (a switch, the app, a dashboard) are where most routines arise; Mira's own voice commands come with them, since they carry the clearest intent |
| 2 | Where the offer comes (2026-12-12, maintainer) | **A routine found in voice commands: at the end of the turn that repeats it**, by voice ("Erledigt. Das sagst du fast jeden Abend um halb elf. Soll ich das künftig übernehmen?"). **A routine found in switchings by hand: an entry of a message** to the person or the house; nobody is speaking with Mira at that moment |
| 3 | What a yes makes (2026-12-12, maintainer) | **An asking task**: at the routine's moment Mira asks at the satellite ("Soll ich das Wohnzimmerlicht ausmachen?") and acts on the yes. "Mach das ab jetzt einfach" (or the page) makes it a task that acts without asking |
| 4 | Devices for safety (2026-12-12, maintainer) | Locks, alarm panels and everything labelled "Mira: nachfragen" (a garage door) are offered too, but **only as an asking task**; they never become a task that acts without asking |
| 5 | Which switchings count | The domains `light`, `switch`, `cover`, `climate`, `fan`, `lock`, `alarm_control_panel`, and `scene`/`script` run by a person. Not counted: what carries the label "Mira: nicht überwachen"; what an automation or Mira did on her own (the context, state table rows 1 to 4) |
| 6 | What makes a routine (revised by decision 16) | **Counting is code, judging is the model's.** The code finds a **candidate**: the same action on the same entity (or the same scene) on at least 5 different days within the window (decision 17), and lays out its scenes and what they share (decision 16). Whether it is a routine, and on what it hangs (a time, the sun, an event, a condition), the model decides (decision 18) |
| 7 | The model's part (revised by decision 18) | Once a night, as a scheduled job, only when there are new candidates |
| 8 | Whose routine | A voice routine is the recognised person's; one without a known person is the area's satellite's. A routine by hand is the person's when Home Assistant names the user (`context.user_id`), else the house's. An offer goes to whose routine it is |
| 9 | How often Mira offers | **At most one offer a day** in the whole house. A no is kept per routine (entity, action, what it hangs on) for good, in its row of `routines` (decision 25); "später" waits 14 days. An offer that is not answered ends with its thread after 7 days and counts as later |
| 10 | What is kept, how long (revised by decision 15) | Only the voice actions, 6 weeks |
| 11 | What is already a task | A routine whose entity and action an existing task of Mira or an automation of the house already does at that moment is not offered |
| 12 | The voice offer's moment | The conversation engine knows a routine found the night before; when a turn's switching matches it (same entity, action, within the routine's moment), the turn's context gets one line for the model: the routine, worded by the night's run, and that it may offer it at the end of the answer. The model offers by calling `routine_offer` (it starts the offer's thread) and saying the sentence; it may leave it out (a hurried turn, a question in the turn) |
| 13 | The message's offer | An entry of kind `simple` to whose routine it is, importance 1, `dedupe_key` `routine:<routine key>`, expiry 7 days, spoken "Mir ist aufgefallen: Wenn du abends heimkommst und es dunkel ist, machst du gleich das Flurlicht an. Soll ich dich künftig fragen, ob ich es einschalte, wenn du heimkommst?" |
| 14 | The model is told (rule "What the code models, the model is told") | The skill `routine-anbieten` explains a routine offer, the asking task, and "Mach das ab jetzt einfach"; the tool descriptions of `routine_dossiers`, `routine_found`, `routine_offer`, `routine_accept`, `routine_decline` say what each does; the asking task's question is worded when the task is drafted, not at its run |
| 15 | What Mira keeps herself (2026-12-12, maintainer: "only what is not in Home Assistant") | **Only Mira's own switchings**: Home Assistant sees the owner's user switch (state table, row 4), not the person who spoke. Table `user_actions`: time, entity, action, person, area and channel; every successful call of Home Assistant's switching tools, on every channel. One by voice or Telegram is a voice action (a user action with its person); one in the background (a job, an agent on its own) is Mira on her own: it only marks the logbook's entry as hers (decision 22). Kept 6 weeks, deleted by the nightly cleanup. Everything else (switchings by hand, doors, presence, brightness, weather) Mira reads from the recorder at night, filtered at the source |
| 16 | The preparation in code (2026-12-12, maintainer) | **Scenes and dossiers.** A **scene** is one user action with what surrounded it: time, weekday, workday or not (`binary_sensor.workday*` when there is one), offset from sunset and sunrise, who was home, brightness (an illuminance sensor of the area, else the sun's elevation), the weather condition, and what changed in the 15 minutes before: doors and windows, presence, media players, motion in the same area (as one line per area), other user actions. A **dossier** is a candidate's scenes (at most 30, the newest) with what the code counted: what holds in every scene, what came before in at least half of them and in how many **control windows** (the same 15 minutes the day before, when the action did not come within an hour of it; "how much more often than at other times"), the spread of the time and of the sun's offset (their median and the median distance to it; the time of day on the clock, so 23:50 and 00:10 lie 20 minutes apart). The model gets dossiers, never the recorder's rows |
| 17 | How far back (2026-12-12, maintainer, 1C) | **As far as the recorder keeps**, at most 6 weeks. When it keeps less than 3 weeks (Home Assistant's default is 10 days), a repair says so and how to raise it (`recorder: purge_keep_days`); routines are still found, on fewer days |
| 18 | The model's judgement (2026-12-12, maintainer) | A scheduled job of `routine-anbieten` at night, on the model the job names (a strong one with thinking; its time does not matter): the model calls `routine_dossiers` (code: the night's dossiers), judges each (a routine a person would want taken over, or a visit, a holiday, chance such as "the fridge runs, then the hall light"), and for each routine calls `routine_found` with what it hangs on (a time, the sun with an offset, an event, conditions), its days, its wording and the asking task's question. The code checks the draft against the dossier (the event and the conditions must be in it) before it keeps it |
| 19 | Too many candidates | At most 20 dossiers a night, those with the most days first; the rest wait for the next night |
| 20 | How an asking task asks (2026-12-12, maintainer, 1A) | **A new action of the integration, `mira.ask`**: question, area or person, and the actions to run on a yes. The service speaks the question at the satellite (`start_conversation`) with a thread whose yes runs the actions; a no or no answer does nothing. An interface change, optional on both sides: an older service refuses the unknown action with an error the task's log shows, an older integration has no action and the draft says the integration needs updating |
| 21 | Media players (2026-12-12, maintainer, 2B) | **Left out at first**: play and pause would make routines of TV habits. Decision 5 without `media_player`; as context in a scene (what came before) they stay |
| 22 | Mira's own switchings (2026-12-12, from the state table, row 4) | Mira's calls carry the owner's user like a person's click, so the logbook cannot tell them apart. A logbook entry that matches one of Mira's voice actions (the same entity and state, within 5 seconds after her successful call) is hers: it counts once, as the voice action with its person, not again as the owner's by hand. The two lists joined are the night's logbook entries of one entity and Mira's few voice actions of it |
| 23 | The found routine (2026-12-12, built with step 3) | **Table `routines`**, one row per routine key: the entity, the action and what it hangs on (`time`, `sunset`, `sunrise`, `event:<event>`; not its minute, so a routine found again the next night replaces its row), whose it is (a person's when at least half of its scenes are theirs, else the house's, decision 8), whether it was found in voice actions (more than half of its scenes by voice, decision 2), the model's draft (trigger, conditions, days, wording, question) and when it was found. Steps 4 and 5 add the offer and the answer to it. **Dark** is the sun below the horizon at the action (`sun below horizon` in a scene's `always`), decision 16's sun for brightness |
| 24 | Offering, as built (2026-12-12, built with step 4) | **The moment** of a routine is the median time of day of its scenes; a switching within twice their spread, at least 30 minutes, repeats it (for every kind: the clock time is what the dossier knows of each). **The offer's question** is the model's too, written at night beside the wording (`offer` in `routine_found`). **The voice offer**: after the turn's switching is noted, a matching voice routine (same entity and action, its person or one of the house's, within its moment, no offer yet today) adds its line after Home Assistant's answer and opens `routine-anbieten` in the conversation, so `routine_offer` is there in the next round and in no other turn. `routine_offer` starts the offer's thread where the turn's thread would live (StartHere). **The entry's offer**: after the job `suchen` ended well, the oldest routine by hand not yet offered gets its thread (the person's, else the house's) and its entry; the job's line `scheduled task done` comes after it. **The target is not bound to the house** (as `ueberwachung-anbieten` is): an offer is whose routine it is (decision 8). `routine-anbieten` is code-started: `thread_start` refuses it. What was offered is left out of the next nights' search |
| 25 | The answer, as built (2026-12-12, built with step 5) | **The asking task is written by code**, not drafted by a model: the draft's trigger (`time` at its minute; `sun` with its offset; `event` a state trigger on the event's entity and state), its conditions (`sun below/above horizon` on `sun.sun`; `workday`/`no workday` on the workday sensor; `<person> home` on the person's entity; `weather <state>` on the weather entity), its days (a weekday condition; `workdays` the workday sensor when there is one), and one action, `mira.ask` with `question`, `person` (whose routine it is) or else `area` (the entity's), and `actions`: the switching that repeats the routine (`turn_on`/`turn_off`, `open_cover`/`close_cover`/`set_cover_position`, `lock`/`unlock`, `set_hvac_mode`, the alarm panel's arm and disarm, a script's `turn_on`). Saved as one of Mira's tasks (`SaveAutomation`: the integration's check, the label "Mira"). A condition or a switching it cannot write is refused already at night by `routine_found` (the switching) or at the yes (the condition), naming it. **The answers are kept in the row** (`answer`: yes, no, later; `again_at`), not in a table `routines_declined` of their own: the row is kept for good either way. `routine_decline` takes `later: true` for "später"; there is no tool of its own for it. **A routine may be offered** when it never was, when its "later" waited 14 days, or when nobody answered its offer: 7 days of its thread and 14 of a later. The integration's check lets `mira.*` through; the actions inside `mira.ask` are checked in step 6 |

## Example dialogues

**Offer at the end of a voice turn** (the night before found: living room light off, daily, 22:20 to 22:45):

> Anna: „Mach das Licht im Wohnzimmer aus.“
> Mira: „Erledigt. Das sagst du fast jeden Abend um halb elf. Soll ich dich künftig um die Zeit fragen, ob ich es
> ausmachen soll?“
> Anna: „Ja.“
> Mira: „Gut. Ab morgen frage ich dich um halb elf im Wohnzimmer.“

`routine_offer` started the thread; the yes is `routine_accept`, which drafts the asking task through `aufgabe` and
saves it (the draft is shown in one sentence, as `aufgabe` does).

**A routine after the sun** (by hand, an entry):

> Mira: „Mir ist aufgefallen: Die Rollläden im Wohnzimmer gehen fast jeden Abend etwa eine Stunde nach
> Sonnenuntergang runter. Soll ich dich künftig um die Zeit fragen?“

**A routine on an event with a condition** (by hand, an entry):

> Mira: „Wenn du abends heimkommst und es dunkel ist, machst du gleich das Flurlicht an. Soll ich dich künftig
> fragen, ob ich es einschalte, wenn du heimkommst?“
> Stefan: „Ja.“ → an asking task: trigger Stefan comes home, condition dark, the question at the hall's satellite.

**The asking task at its moment:**

> Mira (22:30, Wohnzimmer): „Soll ich das Wohnzimmerlicht ausmachen?“
> Anna: „Ja.“ → the light goes off. („Nein“ or no answer: nothing happens.)

**From asking to acting:**

> Anna: „Das Licht am Abend kannst du ab jetzt einfach ausmachen.“
> Mira: „Mach ich. Ab morgen mache ich das Wohnzimmerlicht um halb elf aus, ohne zu fragen.“

For a lock or the garage door (decision 4): „Das frage ich lieber weiter jedes Mal, es geht um die Haustür.“

**No and later:**

> Stefan: „Nein, das will ich selbst.“ → `routine_decline`, kept for good.
> Stefan: „Frag mich später nochmal.“ → the offer waits 14 days.

## The state table (checked on the test HA, 2026-12-12)

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | A light switched by a person (the dashboard, the app, the API) | the user's call | the logbook entry has `context_user_id`, `context_event_type: call_service`, `context_domain` the light's domain (`light`) | the logbook over the websocket, `logbook/get_events` with `entity_ids` (`when` in seconds), filtered at the source | 2026-12-12: `light.turn_on` with the owner's token: `context_user_id` the owner, `call_service`, `light`/`turn_on`; the websocket gives the same fields as `/api/logbook` |
| 2 | A light switched at the device | the device | the entry has no `context_*` fields | as row 1 | 2026-12-12: `watch_fake.set` (the fake writes its state without a context): the entry has only `state`, `entity_id`, `name`, `when` |
| 3 | A light switched by an automation | the automation | `context_event_type: automation_triggered`, `context_entity_id` the automation; **`context_user_id` may be set too** (the user who fired its trigger) | as row 1; left out by `context_event_type` (also `script_started`), not by a missing user | 2026-12-12: an automation on an event fired with the owner's token: `automation_triggered`, `automation.routinen_probe`, and the owner's `context_user_id` |
| 4 | A light switched by Mira | a tool call of Mira (Home Assistant's MCP `intent__HassTurnOff`) | `context_user_id` **the owner's** (Mira works with the owner's token, [HACS default](hacs-default.md)), `call_service`, `context_domain: homeassistant` | **not from the entry**: the user is the same as a person's click, and `homeassistant` is no sure mark (assumption: a card may call `homeassistant.turn_on` too). Mira knows her own: an entry that matches one of her voice actions (decision 15: entity, state, within 5 seconds of her successful call) is hers (decision 22) | 2026-12-12: `intent__HassTurnOff`/`On` on "Küchenlicht": the owner's `context_user_id`, `call_service`, `homeassistant`/`turn_off` |
| 5 | The states around a scene | — | the recorder's states of the scene's context entities in a window | `/api/history/period/<start>?filter_entity_id=…&end_time=…&minimal_response&no_attributes` (or `history/history_during_period`), one call per scene; times in UTC with `Z` (`+00:00` is read as a space and refused) | 2026-12-12: a 20-minute window over the front door and the kitchen light: both entities, the door with its state at the start |
| 6 | How far the recorder reaches | — | a window 3 weeks back returns no state for `sun.sun` | the history of `sun.sun` over one day, 21 days ago (Home Assistant names no `purge_keep_days` through its API) | 2026-12-12: the test HA (default 10 days): 21 days back 0 states, 11 days back its first state of 2026-12-01 |

Interrupting and cancelling: nothing waits on these signals; the nightly job reads them once.

## What it does

1. **Noting voice actions** (decision 15). The conversation engine writes a voice action when a switching tool
   (Home Assistant's `HassTurnOn`, `HassTurnOff`, `HassSetPosition`, a script) succeeds in a turn with a person or an
   area.
2. **Scenes and dossiers** (decisions 16, 17, 19). The tool `routine_dossiers`: it reads the user actions of the
   window (the logbook, rows 1 to 4; Mira's voice actions), finds the candidates, builds each scene from the
   recorder (row 5), counts, and returns at most 20 dossiers. It leaves out what is declined, already a task
   (decision 11) or offered. When the recorder reaches less than 3 weeks (row 6), it makes the repair.
3. **The nightly job** (decision 18): the job template `suchen` of `routine-anbieten`, its first job at 3:45, with
   the task to judge the dossiers and call `routine_found` for each routine. `routine_found` checks the draft against
   the dossier and keeps the routine (decision 23). The skill is always on, as `ueberwachung-anbieten`; its job can
   be switched off and given its model on the skills page.
4. **Offering.** Voice routines by decision 12; routines by hand by decision 13; both through a thread of the
   target `routine-anbieten` (code-started, as `ueberwachung-anbieten`), with the routine in its fields; at most one a
   day (decision 9).
5. **The yes and the no.** `routine_accept` ends the offer's thread as done and saves the drafted asking task
   through the finisher `tasks.automation`; `routine_decline` keeps the no; "später" moves it 14 days.
6. **The asking task.** At its moment it asks at the satellite of its area (or of the person) and acts on the yes;
   through `mira.ask` (decision 20).
7. **From asking to acting.** The skill `aufgabe` changes an asking task into one that acts, except for the devices
   of decision 4.

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | A voice action cannot be written (the database) | A warning naming the entity; the action is lost, the turn goes on |
| 2 | The logbook or the history cannot be read (Home Assistant away, an answer that does not parse) | The tool's error to the job's model, naming the call and its start; the job's run ends with it as its last result and a warning in the log; the next night tries again |
| 2 | One scene's history cannot be read | The scene is left out, with a warning naming the entity and the time; the dossier says it has one scene less |
| 2 | The recorder reaches less than 3 weeks | A repair (decision 17); the search goes on with what there is |
| 3 | The model's draft names an event or a condition that is not in the dossier | `routine_found` refuses it with the reason; the model may correct it or leave the routine out |
| 3 | The job's run fails (the model, its time) | As every job: the last result on the page and a warning; the dossiers wait for the next night |
| 4 | Starting the offer's thread fails | The tool's error to the model, which leaves the offer out; a warning |
| 5 | Saving the task fails (Home Assistant refuses the automation) | The tool's error; Mira says the task could not be saved, as `aufgabe` does; the offer stays open |
| 5 | The routine's condition cannot be written as Home Assistant's (a person without a person entity, no workday sensor), or the house cannot be read | The tool's error naming it; the offer stays open |
| 6 | The satellite cannot ask (off, busy) | The asking task asks again once after 5 minutes; then nothing is done, a line in the task's log |

### Cost

- Noting: one row per voice action.
- The night: one history call of the sun over the window (it also gives the recorder's reach and the sunsets), one
  logbook call over the entities of decision 5, one read of the states of the sensor domains (the device classes);
  then **two history calls per scene** (its 15 minutes and its control window), only for the candidates' scenes: at
  most 20 dossiers × 30 scenes × 2 = 1,200 calls a night, each over a few entities and 15 minutes; counting in code.
  No list is fetched whole to be filtered here.
- The model: one job run a night, only with dossiers; its rounds and time as the chosen model needs (thinking
  welcome). The dossiers (at most 20 × 30 scenes) are a few thousand tokens.
- Offering: every switching of a turn reads the table `routines` once (one row per routine found, a few dozen at
  most); a voice offer adds one line to the tool's result and `routine-anbieten`'s tools to the turn's next round
  only when the switching matches a routine; no extra model round. A message's offer is one entry, after the night's
  job, with one read of the table.
- The asking task: one spoken question at its moment, one turn for the answer.
- Privacy: the dossiers say who was home when. With a cloud model they leave the house at night; the model's privacy
  setting applies as everywhere.

## Open

- Nothing.

## Scenarios

`RO-01` to `RO-15` in [routines.feature](routines.feature).

## Steps

1. **Noting voice actions** (decisions 8, 15): the table, the engine, the cleanup. RO-01, RO-03 (built 2026-12-12:
   `intent__HassTurnOn`, `intent__HassTurnOff`, `intent__HassSetPosition` (the position in steps of 10) and a
   script's tool; the switched entities from Home Assistant's answer, `data.success`; a media player left out; an
   answer that does not parse leaves a warning with its start and notes nothing).
2. **Scenes and dossiers** (decisions 5, 6, 11, 16, 17, 19): the search (`internal/routines`), its source over the
   websocket (`logbook/get_events`, `history/history_during_period` with several entities), the house from the
   registries and the states, the repair. RO-02, RO-04 to RO-06, RO-13, RO-14 (built 2026-12-12; offered as the tool
   `routine_dossiers` with the skill in step 3; declined and offered routines are left out once steps 4 and 5 keep
   them).
3. **The nightly job** (decision 18): the skill `routine-anbieten` with its job template, `routine_found` and its
   check; needs a job's own model. RO-15; eval scenarios for the model's judgement (a dossier of a real routine, one
   of chance). (Built 2026-12-12 without the eval scenarios: `routine_dossiers` numbers the night's dossiers and keeps
   them for `routine_found`; the draft's event must be one of the dossier's `before` and not the action itself, its
   conditions in `always`, the sun only with the dossier's offset from it, the days `daily`, `workdays`, `weekends` or
   weekdays; a refusal names what the dossier has. A scene says the sun's state, decision 23. The eval scenarios
   `routine-haustuer`, `routine-sonne`, `routine-zufall` hand the job fixed dossiers ([Evals](evals.md), Routines).)
4. **Offering** (decisions 2, 9, 12, 13, 14): the target, the tools. RO-07 to RO-09, and eval scenarios for the voice
   offer. (Built 2026-12-12 as decision 24: the line after the switching (`RoutineHint` of the conversation engine),
   `routine_offer`, the entry after the job (`AfterJob` of the scheduler), one offer a day; the eval scenario
   `routine-angebot` starts with a routine found the night before whose moment is the run's time. The answer to an
   offer is step 5.)
5. **The yes and the no** (decisions 3, 9). RO-10. (Built 2026-12-12 as decision 25: `routine_accept`, `routine_decline`
   with `later`, the asking task written by code. No eval scenario yet: a yes saves an automation calling
   `mira.ask`, which comes with step 6; the scenarios of the answers come with it.)
6. **The asking task** (decisions 3, 4, 20): `mira.ask` in the integration and the service. RO-11.
7. **From asking to acting** (decisions 3, 4). RO-12.
