# Routines – Spec

Status 2026-12-12: steps 1 to 5 built, with the eval scenarios of step 3 (on gemini-flash-lite-voice: 9 of 9). Decisions by the
maintainer; the state table checked on the test HA the same day. A job's own model, which the nightly search needs
([Scheduled jobs](scheduled-jobs.md), decision 15), is built. Steps 6 and 7 (who counts as a person, a cover's movement
and its positions; decisions 18 to 28) are built 2026-12-27. Steps 8 and 9 (how long the recorder keeps, told by the
integration; decisions 29 to 32, [issue 28](https://github.com/miraassist/mira-app/issues/28)) are built
2026-12-28.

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
| 12 | How far back (2026-12-12) | **As far as the recorder keeps**, at most 6 weeks. When it keeps less than 3 weeks (Home Assistant's default is 10 days), a repair says so and how to raise it (`recorder: purge_keep_days`); routines are still found, on fewer days. How Mira learns it: decision 29 |
| 13 | Too many candidates | At most 20 dossiers a night, those with the most days first; the rest wait for the next night |
| 14 | Mira's own switchings (2026-12-12, from the state table, row 4) | Mira's calls carry the owner's user like a person's click. A logbook entry that matches one of Mira's voice actions (the same entity and state, within 5 seconds after her successful call) is hers: it counts once, as the voice action with its person, not again as the owner's by hand |
| 15 | The found routine (2026-12-12) | **Table `routines`**, one row per routine key (entity, action and what it hangs on: `time`, `sunset`, `sunrise`, `event:<event>`; not its minute, so a routine found again replaces its draft): whose it is, the model's draft (trigger, conditions, days, wording), when it was found, when it was offered with its thread and its automation, and the answer (`yes`, `no`, `cannot`; none while open or unanswered) |
| 16 | Cleanup (2026-12-12) | A routine without an answer and without a task waiting for one goes when the night has not found it for 6 weeks (it is out of the whole window; found again, it comes back): in the store's cleanup with the voice actions ([Database](../database.md)). A routine with an answer stays, so nothing comes again; they grow only with the answers, at most one a day. A routine whose entity is gone from Home Assistant goes after the nightly job, with its answer and a task waiting for one |
| 17 | The model is told (rule "What the code models, the model is told") | The skill `routine-anbieten` explains judging the dossiers and the answers to an offer; the tool descriptions of `routine_dossiers`, `routine_found`, `routine_accept`, `routine_decline` say what each does |
| 18 | The logbook in parts (2026-12-27) | **One call per day of the window**, not one for all six weeks: in a house with about 1,500 switchable entities the one call did not come within the 15 seconds a call has, and the search failed every night (all days together took 17 seconds, a day at most 2.7). Decision 28 makes the calls much smaller; the parts keep them small in any house. Each call begins an hour earlier than its day, because Home Assistant names a cause only when it lies in the same call; the entries of that hour are dropped. A day that cannot be read ends the search: with days missing, the counts would be wrong |
| 19 | A cover's movement (2026-12-27, [issue 19](https://github.com/miraassist/mira/issues/19)) | A cover says what caused it only when it starts: Home Assistant drops a context 5 seconds after the call (`CONTEXT_RECENT_TIME_SECONDS`), so the `open` at the end of a longer movement has no cause and looked like a switching by hand (state table, rows 7 to 10). **A movement therefore counts as one switching: its cause and its time are those of its start (`opening`, `closing`), its action is its end (`open`, `closed`).** Decisions 5, 9 and 14 then apply to it as to a light: by an automation it is no user action and counts as "an automation already does it"; by a person it has its person; one of Mira's is matched at its start. `opening` and `closing` are never an action of their own. An `open` or `closed` without a movement before it (a cover that reports no `opening`) counts as before |
| 20 | How start and end are brought together | **By the entity and the order of the logbook's entries**, not by a context id (the end has a new one) and not by a duration. The search already reads all entries of the window in one call, oldest first; while it goes through them it keeps, per cover, the start of the movement that is under way. The next `open` or `closed` of the same cover ends it. **Nothing is stored**: it is a map in memory for this one pass over the logbook, gone with it; the next night reads the window anew. No table, no new call to Home Assistant |
| 21 | Movements without a clean end | The end must fit the direction: `closing` then `open` (stopped halfway) or `opening` then `closed` counts as nothing (a person's; an automation's movement stopped by a person stays the automation's), neither as a user action nor as an automation's, because opening or closing the cover fully would not repeat it. A new `opening` or `closing` before the end (a reversal) drops the first movement and starts another. `unavailable` and `unknown` in between change nothing. A movement still under way at the end of the window is left out; one whose start lies before the window counts by its end alone. `opening` stopped halfway ends in `open` like a full one: the logbook does not tell them apart |
| 22 | What stays a user action | An entry without a cause and without a movement before it stays a user action, so a wall switch still counts (decision 1). A cover's own timer, and a device without a state in between that reports more than 5 seconds after the call, look the same in the logbook and are not told apart |
| 23 | Only what the last search found is offered (2026-12-27) | A routine waiting for its offer that the last search did not find again is not offered: it is no longer true, or was found wrongly before step 6. Found again, it is offered as before; its row goes after 6 weeks (decision 16) |
| 24 | Movements between two positions (2026-12-27) | A cover moved from 80 % to 20 % stays `open` all the way: no change of state, so no logbook entry, and its position changes carry no cause (row 11). **They are read at night from Home Assistant's recorded action calls** (`logbook/get_action_calls`, row 12; decided 2026-12-27 over listening all day and a table of her own: nothing is stored, and past weeks count at once), which name the cover, the target position and who called. A `cover.set_cover_position` by a person is the user action `position <n>` (in steps of 10, as Mira's own; 0 is `closed`, 100 is `open`), `open_cover` and `close_cover` are `open` and `closed`, at the time of the call. **A person's call** has a user and no other trigger; one by an automation, a script or a scheduler counts as "an automation already does it"; one without a user and a trigger counts as nothing. What the logbook then says of the cover in the call's direction is that call's and does not count again: a movement that starts, or an end without one, at most 3 minutes after it. That time is only a safety net: a cover without `opening` and `closing` gives no signal but its end. Such an action is no event another routine could hang on (`before`): no state trigger sees a position. A call for an area or a device is resolved with the house's structure. A position set at a wall switch is not found: nobody recorded who or what it was |
| 25 | A satellite's own parts (2026-12-27) | **Not counted: every entity on a satellite's device, or on a device that hangs off one** (`via_device_id`: a ring, a microphone): its screen, its LED ring, night mode, alarms, the muted microphone. They switch by themselves or by Mira, often without a cause, and in a house with many satellites they took all 20 places of a night. Found by the house's structure (`SatelliteDevices`), not by names; left out of the logbook call already. A lamp that only stands in the same room stays. Wall switches keep counting (decision 22) |
| 26 | `unavailable` and `unknown` | Never an action, and neither is the state an entity comes back with: a light that is `on` after a restart was not switched by anyone. Read in the same pass as decision 20: the entry before it of the same entity says so |
| 27 | What counts as an automation | Every cause that is not a person's call: besides `automation_triggered` and `script_started` also another integration's, such as `scheduler_triggered`. A `call_service` without a user is no person's either and counts as nothing |
| 28 | Only what is exposed to Mira (2026-12-27) | The search reads only the entities exposed to Assist: what Mira may not switch she cannot take over. Before, it read every entity Home Assistant had not switched off. While the integration has not sent what is exposed, the search ends with an error and a warning |
| 29 | How long the recorder keeps (2026-12-28, [issue 28](https://github.com/miraassist/mira-app/issues/28)) | **The integration reads it from Home Assistant's recorder and tells the service**: the days set (`purge_keep_days`), whether it deletes at all (`auto_purge`), and the time of its oldest state (state table, row 13). Until then Mira took the oldest state of `sun.sun` for it, because Home Assistant's API does not name the setting. That was wrong: a recorder with an `include` list without `sun` has no state of it, so with 42 days set the repair said "only 0 days" |
| 30 | When the repair comes | **Only by the setting**: `auto_purge` is on and `purge_keep_days` is less than 21. It names the days set. A history that is still young (a new database, the setting raised last week) makes no repair: nothing is left for the user to do, and the search uses the days there are. After the setting is raised and Home Assistant restarted, the repair goes with the next status read |
| 31 | When the setting is not known | **No repair, and no guess** from any entity's history: an older integration, or a Home Assistant whose recorder does not give the values. It leaves a log line |
| 32 | The sun | Only a part of a scene (decision 11), never a measure of the recorder. A house that does not record `sun.sun` has scenes without the sun; the search says so in the log |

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
| 6 | How far the recorder reaches (**replaced by row 13**, decision 29) | — | a window 3 weeks back returns no state for `sun.sun` | the history of `sun.sun` over one day, 21 days ago (Home Assistant names no `purge_keep_days` through its API) | 2026-12-12: the test HA (default 10 days): 21 days back 0 states, 11 days back its first state of 2026-12-01 |
| 7 | A cover opened by an automation | the automation's `cover.open_cover` | `opening` with `automation_triggered`; `open` 9 s later **without any `context_*`** | as row 1; the end joined to its start (decision 20) | 2026-12-27, `cover.hall_window`: `opening` `automation_triggered`, `automation.probe_issue19`; `open` with no cause |
| 8 | A cover opened or closed by a person | the user's call | `closing` with `call_service` and the user; `closed` 10 s later without any `context_*` | as row 7 | 2026-12-27: the same both ways |
| 9 | A closing cover stopped halfway | the user's `cover.stop_cover` | `closing` with its cause, then `open` with the cause of the **stop** (`call_service`) | as row 7; counts as nothing (decision 21) | 2026-12-27: stopped after 7 s: `open`, `call_service`, `stop_cover`. An automation's movement stopped by a person: `opening` `automation_triggered`, `open` `stop_cover`; it stays the automation's |
| 10 | A cover reversed | a second call while it moves | `closing`, then `opening`, each with its own cause, then `open` without one | as row 7; the second movement counts (decision 21) | 2026-12-27: reversed after 2 s: as named |
| 11 | A cover moved between two positions | a scheduler's `cover.set_cover_position` | the state stays `open`; only `current_position` changes (first after 5 s, then at the end), without any cause; no logbook entry | not from the logbook (decision 24) | 2026-12-27, read in a real house's recorder: a Z-Wave cover, 20 % to 100 % and back |
| 12 | Who called an action | any call | `logbook/get_action_calls`: `domain`, `service`, `service_data` (`entity_id`, `position`), `when`; `context_user_id` for a person, `context_event_type` `automation_triggered` or `scheduler_triggered` else | the command over the websocket, one call per day; admin only (Mira has the owner's token) | 2026-12-27: test HA (2026.12): a person's calls with the user alone, the automation's with `automation_triggered` and the user; a real house: `scheduler_triggered` without a user |
| 13 | How long the recorder keeps | Home Assistant starts with its configuration (the setting changes only with a restart) | in Home Assistant's own process, `homeassistant.helpers.recorder.get_instance(hass)`: `keep_days`, `auto_purge`, `states_manager.oldest_ts` (seconds, `None` without a state) | the integration reads them and sends them with its status read, every minute (step 9) | 2026-12-28 (2026.12.0), read by a throwaway component: default configuration: 10, on, the oldest state the same as `min(last_updated_ts)` in the database, though `sun.sun` begins later; `include` without `sun`, 42 days, a new database: 42, on, `None`, and `sun.sun` has 0 states (issue 28); `auto_purge: false`, 5 days: 5, off, `None`. The values are there when a component that loads after the recorder is set up |

Interrupting and cancelling: nothing waits on these signals; the nightly job reads them once. The offer waits for no
signal: it is an entry, answered in a turn.

## What it does

1. **Noting voice actions** (decision 10). The conversation engine writes a voice action when a switching tool
   (Home Assistant's `HassTurnOn`, `HassTurnOff`, `HassSetPosition`, a script) succeeds in a turn.
2. **Scenes and dossiers** (decisions 5, 9, 11, 12, 13). The tool `routine_dossiers`: it reads the user actions of the
   window (the logbook, rows 1 to 4; Mira's voice actions), finds the candidates, builds each scene from the recorder
   (row 5), counts, names what was already answered, and returns at most 20 dossiers.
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
6. **How long the recorder keeps** (decisions 29 to 31). The integration reads the three values (row 13) at each of its
   status reads and sends them as optional query parameters of `GET /v1/status`, as it does with Music Assistant's
   version: `recorder_keep_days` (a whole number), `recorder_auto_purge` (`true` or `false`), `recorder_oldest`
   (seconds since the epoch; left out without a state). The service keeps the last values in memory, heard only from
   the integration; a read without them clears them. The repair is made from them when the problems are gathered, so
   it is in the answer of the same read. `routine_dossiers` gives the model `recorder_days`: the days since the
   oldest state, at most 42; left out when it is not known, never 0 for "not known".

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | A voice action cannot be written (the database) | A warning naming the entity; the action is lost, the turn goes on |
| 2 | The logbook or the history cannot be read (Home Assistant away, an answer that does not parse) | The tool's error to the job's model, naming the call, its day and the number of entities; a warning in the log (`the search failed`); the next night tries again |
| 2 | One scene's history cannot be read | The scene is left out, with a warning naming the entity and the time; the dossier says it has one scene less |
| 2 | A cover's movement has no end that fits (decision 21) | Nobody: it is no error, the movement is only no candidate; the search's log line counts those left out (`movements_dropped`) |
| 2 | The action calls cannot be read (Home Assistant away) | A warning naming the day and the error; the search goes on without positions |
| 2 | `sun.sun` has no history (not recorded) | A warning in the search's log: the scenes come without the sun; the search goes on |
| 6 | The recorder is set to keep less than 3 weeks | A repair with the days set (decision 30); the search goes on with what there is |
| 6 | The integration cannot read the values (no recorder; Home Assistant changed them: they are attributes of its recorder, not a promised interface) | A warning in Home Assistant's log naming what failed, once per start; the parameters are left out, the status read goes on; no repair |
| 6 | The service was told nothing (an older integration, or the row before) | The search's log line says `recorder=unknown`; no repair |
| 6 | A value does not parse | A warning in the service's log naming the parameter and its text; it counts as not told; the status is answered |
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
- How long the recorder keeps: no call of its own and no database query; three attributes read in memory, once a
  minute, sent with a request that goes out anyway.
- The night: one history call of the sun over the window (the sunsets and sunrises), one
  logbook call per day of the window (42, one after the other; days the recorder no longer has come back empty) over the
  entities of decision 5, one read of the states of the sensor domains (the device classes);
  then **two history calls per scene** (its 15 minutes and its control window), only for the candidates' scenes: at
  most 20 dossiers × 30 scenes × 2 = 1,200 calls a night, each over a few entities and 15 minutes; counting in code.
  No list is fetched whole to be filtered here.
- A cover's movements (decision 20): no further call; one pass over the entries already read, one start kept per cover.
- Positions (decision 24): one call per day the recorder keeps. **Home Assistant cannot filter it**: it answers with every
  action call of the day (a real house: 5,200 calls, 1.8 MB, 0.4 s), of which only the domain `cover` is kept and the
  rest dropped at once. The calls' data can hold secrets (an alarm code): it is never logged, also not in an error.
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

`RO-01` to `RO-06`, `RO-08` to `RO-10`, `RO-13` to `RO-37` in [routines.feature](routines.feature).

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
6. **A cover's movement, and who counts as a person** (decisions 19 to 23, 25 to 28; built 2026-12-27): `userActions` (`internal/routines/actions.go`) joins start and
   end. RO-18 to RO-22, RO-24 and RO-27 to RO-30, as unit tests with the entries of the state table, rows 7 to 10. The model is told nothing new:
   a dossier's action is still `open` or `closed`, its scenes now lie at the start of the movement.
7. **Movements between two positions** (decision 24; built 2026-12-27; `logbook/get_action_calls` is there since Home Assistant 2026.11, Mira's oldest): RO-25, RO-26, HC-04, the eval scenario `routine-position`. The skill `routine-anbieten` is
   told in the same step what the action `position 20` means.
8. **How long the recorder keeps, the service** (decisions 29 to 32; built 2026-12-28, `cmd/mira/recorder.go`): the parameters of `GET /v1/status`
   (`docs/openapi.yaml` too), the repair from them, `recorder_days` and its words in the description of
   `routine_dossiers`, the sun no longer a measure, the log lines. RO-13 (its test is rewritten: it measured the sun),
   RO-31 to RO-35, as unit tests.
9. **How long the recorder keeps, the integration** (decisions 29 to 31; built 2026-12-28): reading and sending the values,
   `recorder` in the manifest's `after_dependencies`; the repair's text `routines_problem` in all languages, which says
   today that the problem goes after three weeks: it goes after the restart. RO-36, RO-37 in pytest, against Home
   Assistant's real recorder. With it the guide, in both
   languages: when this repair goes. Not in the guide: that `sun` belongs in an `include` list (2026-12-28: whoever
   leaves the sun out does it on purpose).

   Older partners ([Versions](versions.md)): an older service ignores the parameters and keeps measuring the sun until
   it is updated; an older integration sends none, so there is no repair. No minimum is raised.
