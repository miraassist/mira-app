# Routines – Spec

Status 2026-12-12: steps 1 to 5 built, with the eval scenarios of step 3 (on gemini-flash-lite-voice: 9 of 9). Decisions by the
maintainer; the state table checked on the test HA the same day. A job's own model, which the nightly search needs
([Scheduled jobs](scheduled-jobs.md), decision 15), is built.

## Goal

People do the same things by hand again and again: the living room light off at half past ten, the shutters down an
hour after sunset, the hall light on when someone comes home in the dark, the coffee machine on after the bathroom
light. Mira notices such a **routine** and offers once to take it over: "Mir ist aufgefallen … Ich würde … Passt
das?" A yes switches on a **task**, the building block Mira already has, prepared
beforehand and switched off.

A routine is not only a time. It may hang on the sun ("an hour after sunset"), on an event ("when the front door
opens", "when someone comes home") or on a condition that holds each time ("only when it is dark", "only on
workdays").

Not the goal: Mira automating the house on her own. Nothing acts without a yes.

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **Home Assistant's recorder and logbook** | Every state change of the house with its context (who caused it: a person, an automation, Mira, the device), for as long as the recorder keeps it | None: Mira reads it, filtered at the source by entity and time; she keeps only what Home Assistant does not know (decision 10) |
| **A scheduled job** ([Scheduled jobs](scheduled-jobs.md)), with its own model (decision 15 there) | The nightly search, on a model the user chooses for it (a strong one, with thinking; time does not matter) | A job template of the skill `routine-anbieten`, always on, its first job at night |
| **Mira's tasks** ([Tasks](tasks.md), `tasks.Manager`: saving with the integration's check and the label "Mira", switching on and off, deleting) | The automation saved switched off, switched on by a yes, deleted by a no | **The automation is written by code** from the night's draft, not by the planner of `aufgabe` (decision 3) |
| **The watch offer** ([Device watch](device-watch.md)) | A thread started by code, an entry of a message leading to it, its yes and no as tools of the offer's skill | A target of its own, `routine-anbieten`, built the same way; its field is the routine's key |
| **Messages** ([Messages](messages.md)) | An entry said with "Übrigens …" after a voice turn or when asked for ("Hast du eine Nachricht?", the LED ring) | None |
| **Problems and repairs** ([Problems and repairs](repairs.md)) | The note that the recorder keeps too little (decision 12) | None |

## Decided

| # | Question | Decision |
|---|---|---|
| 1 | Where routines come from (2026-12-12) | **User actions by hand and by voice.** Switchings by hand (a switch, the app, a dashboard) are where most routines arise; Mira's own voice commands come with them, since they carry the clearest intent |
| 2 | How Mira offers (2026-12-12) | **Always as an entry of a message**, to whose routine it is (decision 7): said with "Übrigens …" after a voice turn of that person or room, or when someone asks for their messages. Mira never asks at a time of her own, only when someone is speaking with her. The entry: kind `simple`, importance 1, `dedupe_key` `routine:<routine key>`, **expiry 12 hours**, spoken "Mir ist aufgefallen: <wording> <proposal> Passt das?", both written by the night's model with the dossier before it: what the person does, and what Mira would do from now on and why; leading to the offer's thread. **At most one offer a day** in the whole house |
| 3 | What an offer brings (2026-12-12) | **The task, written by code and saved switched off before the offer.** The night's draft is already the automation's structure, so after the nightly job the code writes the automation of the one routine it offers: the draft's trigger (`time` at its minute; `sun` with its offset; `event` a state trigger on the event's entity and state), its conditions (`sun below/above horizon` on `sun.sun`; `workday`/`no workday` on the workday sensor; `<person> home` on the person's entity; `weather <state>` on the weather entity), its days (a weekday condition; `workdays` the workday sensor when there is one), and the switching that repeats the user action (`turn_on`/`turn_off`, `open_cover`/`close_cover`/`set_cover_position`, `set_hvac_mode`, a script's `turn_on`); titled with the entity's name, its summary when it switches. Saved as one of Mira's tasks (the integration's check, the label "Mira") and switched off at once. **A yes switches it on; a no deletes it.** The planner of `aufgabe` is not used: tried on the test HA (2026-12-12, the eval scenarios of step 3), it saw neither `sun.sun` nor the persons (not exposed to Assist), asked back for a measure as for a watch, took a watch's blueprint, or wrote no trigger |
| 4 | Devices for safety (2026-12-12) | Locks, alarm panels and everything labelled "Mira: nachfragen" (a garage door) **are not offered**: a task may not switch them (the integration's check), and nothing else would come of it |
| 5 | Which switchings count | The domains `light`, `switch`, `cover`, `climate`, `fan`, and `scene`/`script` run by a person. Not counted: media players (play and pause would make routines of TV habits; as context in a scene they stay), what decision 4 leaves out, what carries the label "Mira: nicht überwachen", what an automation or Mira did on her own (the context, state table rows 1 to 4) |
| 6 | Counting is code, judging is the model's (2026-12-12) | The code finds a **candidate**: the same action on the same entity on at least 5 different days within the window (decision 12), and lays out its scenes (decision 11). A scheduled job of `routine-anbieten` at night, on the model the job names, calls `routine_dossiers`, judges each dossier (a routine a person would want taken over, or a visit, a holiday, chance such as "the fridge runs, then the hall light"), and for each routine calls `routine_found` with what it hangs on (a time, the sun with an offset, an event, conditions), its days, its wording (what the person does) and its proposal (what Mira would do and why, decision 2). The code checks the draft against the dossier (the event and the conditions must be in it) before it keeps it |
| 7 | Whose routine | A routine is the person's whose scenes are at least half of its scenes: by voice the recognised person, by hand the person Home Assistant names (`context.user_id`); else the house's. The offer goes to whose it is |
| 8 | Answers and repetition (2026-12-12) | **A no is kept for good** per routine: its key, the entity, the action and what it hangs on (the same light at another time or on another event is another routine). A yes is kept too: the routine is a task. **An offer nobody answers** ends with its entry after 12 hours; its automation is deleted, and the routine is offered again when a later night finds it again. A routine whose task the code cannot write (a condition without its entity, a switching no task repeats) is kept as `cannot` and not offered again; one whose task cannot be saved waits for the next night |
| 9 | What is already a task | A routine whose entity and action an existing task of Mira or an automation of the house already does on most of its days is no candidate |
| 10 | What Mira keeps herself (2026-12-12: "only what is not in Home Assistant") | **Only Mira's own switchings**: Home Assistant sees the owner's user switch (state table, row 4), not the person who spoke. Table `user_actions`: time, entity, action, person, area and channel; every successful call of Home Assistant's switching tools, on every channel. One by voice or Telegram is a voice action (a user action with its person); one in the background (a job, an agent on its own) is Mira on her own: it only marks the logbook's entry as hers (decision 14). Kept 6 weeks, deleted by the nightly cleanup. Everything else Mira reads from the recorder at night, filtered at the source |
| 11 | Scenes and dossiers (2026-12-12) | A **scene** is one user action with what surrounded it: time, weekday, workday or not (`binary_sensor.workday*` when there is one), offset from sunset and sunrise, who was home, brightness (an illuminance sensor of the area; the sun below the horizon is "dark"), the weather condition, and what changed in the 15 minutes before: doors and windows, presence, media players, motion in the same area, other user actions. A **dossier** is a candidate's scenes (at most 30, the newest) with what the code counted: what holds in every scene, what came before in at least half of them and in how many **control windows** (the same 15 minutes the day before, when the action did not come within an hour of it), the spread of the time and of the sun's offset (median and the median distance to it; the time of day on the clock, so 23:50 and 00:10 lie 20 minutes apart), and **what of this entity and action was already answered** (a no, a task: by what it hangs on). The model gets dossiers, never the recorder's rows |
| 12 | How far back (2026-12-12) | **As far as the recorder keeps**, at most 6 weeks. When it keeps less than 3 weeks (Home Assistant's default is 10 days), a repair says so and how to raise it (`recorder: purge_keep_days`); routines are still found, on fewer days |
| 13 | Too many candidates | At most 20 dossiers a night, those with the most days first; the rest wait for the next night |
| 14 | Mira's own switchings (2026-12-12, from the state table, row 4) | Mira's calls carry the owner's user like a person's click. A logbook entry that matches one of Mira's voice actions (the same entity and state, within 5 seconds after her successful call) is hers: it counts once, as the voice action with its person, not again as the owner's by hand |
| 15 | The found routine (2026-12-12) | **Table `routines`**, one row per routine key (entity, action and what it hangs on: `time`, `sunset`, `sunrise`, `event:<event>`; not its minute, so a routine found again replaces its draft): whose it is, the model's draft (trigger, conditions, days, wording), when it was found, when it was offered with its thread and its automation, and the answer (`yes`, `no`, `cannot`; none while open or unanswered) |
| 16 | Cleanup (2026-12-12) | A routine without an answer and without a task waiting for one goes when the night has not found it for 6 weeks (it is out of the whole window; found again, it comes back): in the store's cleanup with the voice actions ([Database](../database.md)). A routine with an answer stays, so nothing comes again; they grow only with the answers, at most one a day. A routine whose entity is gone from Home Assistant goes after the nightly job, with its answer and a task waiting for one |
| 17 | The model is told (rule "What the code models, the model is told") | The skill `routine-anbieten` explains judging the dossiers and the answers to an offer; the tool descriptions of `routine_dossiers`, `routine_found`, `routine_accept`, `routine_decline` say what each does |
| 18 | The logbook in parts (2026-12-27) | **One call per day of the window**, not one for all six weeks: in one house the one call, over the 126 switched entities exposed to Mira, did not come within the 15 seconds a call has, night after night; by day the same call took 1.5 seconds and a single day at most 0.24. Why it is slow at night is not known (assumption: the recorder's data is not in memory then); a day's part keeps each call small. Each call begins an hour earlier than its day, because Home Assistant names a cause only when it lies in the same call; the entries of that hour are dropped. A day that cannot be read ends the search: with days missing, the counts would be wrong |

## Example dialogues

**The offer after a voice turn** (the night found: living room light off, daily, 22:20 to 22:45; its task written and
switched off):

> Anna (22:40): „Mach das Licht im Wohnzimmer aus.“
> Mira: „Erledigt. Übrigens: Mir ist aufgefallen, du machst fast jeden Abend gegen halb elf das Wohnzimmerlicht aus.
> Ich würde es künftig um halb elf ausschalten, wenn es dunkel ist; dann musst du abends nicht mehr daran denken.
> Passt das?“
> Anna: „Ja.“ → `routine_accept`: the task is switched on.
> Mira: „Gut, ab heute mache ich das.“

**On request** (the LED ring shows a message):

> Stefan: „Hast du eine Nachricht für mich?“
> Mira: „Mir ist aufgefallen: Wenn du abends heimkommst und es dunkel ist, machst du gleich das Flurlicht an. Ich
> würde es künftig einschalten, sobald die Haustür aufgeht und es dunkel ist; dann stehst du nicht im Finstern.
> Passt das?“
> Stefan: „Nein, das will ich selbst.“ → `routine_decline`: the task is deleted, the no kept for good.
> Mira: „In Ordnung, das schlage ich nicht wieder vor.“

**Unanswered:** nobody hears the entry within 12 hours; it expires, the next night deletes the switched-off task, and
the routine comes again when a later night finds it again.

## The state table (checked on the test HA, 2026-12-12)

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | A light switched by a person (the dashboard, the app, the API) | the user's call | the logbook entry has `context_user_id`, `context_event_type: call_service`, `context_domain` the light's domain (`light`) | the logbook over the websocket, `logbook/get_events` with `entity_ids` (`when` in seconds), filtered at the source | 2026-12-12: `light.turn_on` with the owner's token: `context_user_id` the owner, `call_service`, `light`/`turn_on`; the websocket gives the same fields as `/api/logbook` |
| 2 | A light switched at the device | the device | the entry has no `context_*` fields | as row 1 | 2026-12-12: `watch_fake.set` (the fake writes its state without a context): the entry has only `state`, `entity_id`, `name`, `when` |
| 3 | A light switched by an automation | the automation | `context_event_type: automation_triggered`, `context_entity_id` the automation; **`context_user_id` may be set too** (the user who fired its trigger) | as row 1; left out by `context_event_type` (also `script_started`), not by a missing user | 2026-12-12: an automation on an event fired with the owner's token: `automation_triggered`, `automation.routinen_probe`, and the owner's `context_user_id` |
| 4 | A light switched by Mira | a tool call of Mira (Home Assistant's MCP `intent__HassTurnOff`) | `context_user_id` **the owner's** (Mira works with the owner's token, [HACS default](hacs-default.md)), `call_service`, `context_domain: homeassistant` | **not from the entry**: the user is the same as a person's click, and `homeassistant` is no sure mark (assumption: a card may call `homeassistant.turn_on` too). Mira knows her own (decision 14) | 2026-12-12: `intent__HassTurnOff`/`On` on "Küchenlicht": the owner's `context_user_id`, `call_service`, `homeassistant`/`turn_off` |
| 5 | The states around a scene | — | the recorder's states of the scene's context entities in a window | `/api/history/period/<start>?filter_entity_id=…&end_time=…&minimal_response&no_attributes` (or `history/history_during_period`), one call per scene; times in UTC with `Z` (`+00:00` is read as a space and refused) | 2026-12-12: a 20-minute window over the front door and the kitchen light: both entities, the door with its state at the start |
| 6 | How far the recorder reaches | — | a window 3 weeks back returns no state for `sun.sun` | the history of `sun.sun` over one day, 21 days ago (Home Assistant names no `purge_keep_days` through its API) | 2026-12-12: the test HA (default 10 days): 21 days back 0 states, 11 days back its first state of 2026-12-01 |

Interrupting and cancelling: nothing waits on these signals; the nightly job reads them once. The offer waits for no
signal: it is an entry, answered in a turn.

## What it does

1. **Noting voice actions** (decision 10). The conversation engine writes a voice action when a switching tool
   (Home Assistant's `HassTurnOn`, `HassTurnOff`, `HassSetPosition`, a script) succeeds in a turn.
2. **Scenes and dossiers** (decisions 5, 9, 11, 12, 13). The tool `routine_dossiers`: it reads the user actions of the
   window (the logbook, rows 1 to 4; Mira's voice actions), finds the candidates, builds each scene from the recorder
   (row 5), counts, names what was already answered, and returns at most 20 dossiers. When the recorder reaches less
   than 3 weeks (row 6), it makes the repair.
3. **The nightly job** (decision 6): the job template `suchen` of `routine-anbieten`, its first job at 3:45, with the
   task to judge the dossiers and call `routine_found` for each routine. `routine_found` checks the draft against the
   dossier, refuses a routine already answered, and keeps it (decision 15). The skill is always on, as
   `ueberwachung-anbieten`; its job can be switched off and given its model on the skills page.
4. **Offering** (decisions 2, 3, 4, 7). After the job ended well: the switched-off tasks of offers nobody answered are
   deleted; then, unless a routine was offered today, the oldest routine without an answer and not offered since the
   night found it last gets its task written and saved switched off, its thread of `routine-anbieten` (code-started:
   `thread_start` refuses it; at whose routine it is) and its entry. The job's line `scheduled task done` comes after
   it.
5. **The yes and the no** (decision 8). `routine_accept` switches the task on and ends the offer as done;
   `routine_decline` deletes the task, keeps the no and ends the offer. The nightly cleanup (decision 16).

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | A voice action cannot be written (the database) | A warning naming the entity; the action is lost, the turn goes on |
| 2 | The logbook or the history cannot be read (Home Assistant away, an answer that does not parse) | The tool's error to the job's model, naming the call, its day and the number of entities; a warning in the log (`the search failed`); the next night tries again |
| 2 | One scene's history cannot be read | The scene is left out, with a warning naming the entity and the time; the dossier says it has one scene less |
| 2 | The recorder reaches less than 3 weeks | A repair (decision 12); the search goes on with what there is |
| 3 | The model's draft names an event or a condition that is not in the dossier, a switching no task repeats, or a routine already answered | `routine_found` refuses it with the reason; the model may correct it or leave the routine out |
| 3 | The job's run fails (the model, its time) | As every job: the last result on the page and a warning; nothing is offered that night |
| 4 | The code cannot write the task (a condition without its entity, a switching no task repeats) | A warning naming the routine and the reason; the routine is kept as `cannot` (decision 8) and the next one is tried |
| 4 | The house cannot be read | A warning; nothing is offered that night |
| 4 | The task cannot be saved (Home Assistant or the integration's check refuses it) or switched off, the thread or the entry cannot be made | A warning naming the routine and the step; what was made of it is undone (a saved task deleted, a thread cancelled); the routine waits for the next night, and the next one is tried |
| 4 | An unanswered offer's task cannot be deleted | A warning naming the task; it stays switched off and is tried again the next night |
| 5 | Switching the task on or deleting it fails | The tool's error; Mira says it could not; the offer stays open |
| 5 | The cleanup cannot read or delete | A warning; the next night tries again |

### Cost

- Noting: one row per voice action.
- The night: one history call of the sun over the window (it also gives the recorder's reach and the sunsets), one
  logbook call per day of the window (42, one after the other; days the recorder no longer has come back empty) over the
  entities of decision 5, one read of the states of the sensor domains (the device classes);
  then **two history calls per scene** (its 15 minutes and its control window), only for the candidates' scenes: at
  most 20 dossiers × 30 scenes × 2 = 1,200 calls a night, each over a few entities and 15 minutes; counting in code.
  No list is fetched whole to be filtered here.
- The model: one job run a night, only with dossiers; its rounds and time as the chosen model needs (thinking
  welcome). The dossiers (at most 20 × 30 scenes) are a few thousand tokens.
- Offering: at most one a night, after the job: one read of the house (the registries and the states of the sensor
  domains, as for the search), the task written in code, one save (with the integration's check), one switching off,
  one thread, one entry. No model.
- The answer: one switching on or one deletion.
- Privacy: the dossiers say who was home when. With a cloud model they leave the house at night; the model's privacy
  setting applies as everywhere.

## Open

- Nothing.

## Scenarios

`RO-01` to `RO-06`, `RO-08` to `RO-10`, `RO-13` to `RO-17`, `RO-23` in [routines.feature](routines.feature).

## Steps

1. **Noting voice actions** (decisions 7, 10): the table, the engine, the cleanup. RO-01, RO-03 (built 2026-12-12:
   `intent__HassTurnOn`, `intent__HassTurnOff`, `intent__HassSetPosition` (the position in steps of 10) and a
   script's tool; the switched entities from Home Assistant's answer, `data.success`; a media player left out; an
   answer that does not parse leaves a warning with its start and notes nothing).
2. **Scenes and dossiers** (decisions 5, 9, 11, 12, 13): the search (`internal/routines`), its source over the
   websocket (`logbook/get_events`, `history/history_during_period` with several entities), the house from the
   registries and the states, the repair. RO-02, RO-04 to RO-06, RO-13, RO-14 (built 2026-12-12).
3. **The nightly job** (decision 6): the skill `routine-anbieten` with its job template, `routine_found` and its
   check. RO-15; the eval scenarios `routine-flur`, `routine-sonne`, `routine-zufall` hand the job fixed dossiers
   ([Evals](evals.md), Routines) (built 2026-12-12: `routine_dossiers` numbers the night's dossiers and keeps them
   for `routine_found`; the draft's event must be one of the dossier's `before` and not the action itself, its
   conditions in `always`, the sun only with the dossier's offset from it, the switching one a task repeats, the days
   `daily`, `workdays`, `weekends` or weekdays, a wording and a proposal; a refusal names what the dossier has).
4. **Offering** (decisions 2, 3, 4, 7): the task written and switched off, the thread, the entry, one a day. RO-08,
   RO-09 (built 2026-12-12: `AfterJob` of the scheduler; the task written by `routines.Task`, saved by `SaveDraft` and
   switched off; the entry in the night's words).
5. **The yes and the no** (decisions 8, 16): `routine_accept`, `routine_decline`, the cleanup. RO-10, RO-16, RO-17
   (built 2026-12-12). The eval scenarios of step 3 check the offered task too (`routine_task`): written from the
   analysis and switched off; the spoken yes and no are not an eval of their own.
