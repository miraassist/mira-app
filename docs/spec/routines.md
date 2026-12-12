# Routines – Spec

Status 2026-12-12: draft. Decisions 1 to 4 by the maintainer; decisions 5 to 14 proposed, to be confirmed; nothing
built. The state table is not checked yet; the questions under "Open" are not decided.

## Goal

People do the same things by hand again and again: the living room light off at half past ten, the shutters down at
dusk, the coffee machine on after the bathroom light. Mira notices such a **routine** and offers once, at a fitting
moment, to take it over. A yes makes a **task**, the building block Mira already has; it asks first and acts only
on a yes, until the person says "Mach das ab jetzt einfach".

Not the goal: Mira automating the house on her own. Nothing changes without a yes, and nothing that acts without
asking comes into the house without a second yes.

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **The watch offer** ([Device watch](device-watch.md), decisions 11, 15, 19, 50 to 54) | A thread of the house started by code, an entry of a message that offers, the yes drafting a task through the skill `aufgabe`, a declined list so an offer is never repeated | A target of its own, `routine-anbieten`, built the same way; its fields are the routine, not a device and a blueprint |
| **Tasks** ([Tasks](tasks.md), skill `aufgabe`, finisher `tasks.automation`) | What a yes becomes: an automation labelled "Mira", listed, switched off and deleted as every task | The draft comes from the routine, not from the user's words |
| **The asking task** (new, step 5) | A task that asks first | No building block asks at a satellite at a task's time and acts on the yes; open question 1 |
| **Mira's own turns** (`chat_messages`, tool calls) | The voice side of the user actions | None: the conversation engine notes a switching tool call as a user action when it succeeds |
| **A state trigger filtered at the source** ([MCP connections](mcp-connections.md), subscriptions) | The hand side of the user actions | New: one subscription over the switched domains, with the context that tells a person from an automation |

## Decided

| # | Question | Decision |
|---|---|---|
| 1 | Where routines come from (2026-12-12, maintainer) | **User actions by hand and by voice, from the start.** Switchings by hand (a switch, the app, a dashboard) are where most routines arise; Mira's own voice commands come with them, since they carry the clearest intent |
| 2 | Where the offer comes (2026-12-12, maintainer) | **A routine found in voice commands: at the end of the turn that repeats it**, by voice ("Erledigt. Das sagst du fast jeden Abend um halb elf. Soll ich das künftig übernehmen?"). **A routine found in switchings by hand: an entry of a message** to the person or the house; nobody is speaking with Mira at that moment |
| 3 | What a yes makes (2026-12-12, maintainer) | **An asking task**: at the routine's time Mira asks at the satellite ("Soll ich das Wohnzimmerlicht ausmachen?") and acts on the yes. "Mach das ab jetzt einfach" (or the page) makes it a task that acts without asking |
| 4 | Devices for safety (2026-12-12, maintainer) | Locks, alarm panels and everything labelled "Mira: nachfragen" (a garage door) are offered too, but **only as an asking task**; they never become a task that acts without asking |
| 5 | Which switchings count (proposed) | The domains `light`, `switch`, `cover`, `climate`, `fan`, `media_player` (on/off/play/pause only), `lock`, `alarm_control_panel`, and `scene`/`script` run by a person. Not counted: what carries the label "Mira: nicht überwachen"; what an automation or Mira did on her own (the context, state table rows 1 to 4) |
| 6 | What makes a routine (proposed) | Code, not the model (counting is code, judging is the model's): the same action on the same entity (or the same scene), **at least 5 times on at least 5 different days within 3 weeks**, at a time of day whose spread is under 45 minutes, or under 30 minutes measured from sunset or sunrise (then the routine follows the sun, not the clock); its days a set of weekdays (every day, Monday to Friday, weekend). A **follow-up** (B after A) needs B within 10 minutes after A on at least 5 days and B's share after A at least three times its share at other times |
| 7 | The model's part (proposed) | Once a night, only when the code found new routines: the model judges whether each is a routine a person would want taken over (not a visit, a holiday, a week of illness), words the offer, and drafts the task (time or sun, the action, the days). One model call per night with candidates, none without |
| 8 | Whose routine (proposed) | A voice routine is the recognised person's; one without a known person is the area's satellite's. A routine by hand is the person's when Home Assistant names the user (`context.user_id`), else the house's. An offer goes to whose routine it is |
| 9 | How often Mira offers (proposed) | **At most one offer a day** in the whole house. A no is kept per routine (entity, action, time or follow-up) for good, in `routines_declined`; "später" waits 14 days. An offer that is not answered ends with its thread after 7 days and counts as later |
| 10 | What is kept, how long (proposed) | `user_actions`: time, entity, action, source (voice, hand), person or area, a sun offset; **kept 6 weeks**, then deleted by the nightly cleanup. No texts of turns, no values beyond the action (on, off, a scene, a position rounded to 10 %) |
| 11 | What is already a task | A routine whose entity and action an existing task of Mira or an automation of the house already does at that time is not offered |
| 12 | The voice offer's moment | The conversation engine knows a routine found the night before; when a turn's switching matches it (same entity, action, within the routine's time window), the turn's context gets one line for the model: the routine, worded by the night's model call, and that it may offer it at the end of the answer. The model offers by calling `routine_offer` (it starts the offer's thread) and saying the sentence; it may leave it out (a hurried turn, a question in the turn) |
| 13 | The message's offer | An entry of kind `simple` to whose routine it is, importance 1, `dedupe_key` `routine:<routine key>`, expiry 7 days, spoken "Mir ist aufgefallen: Du machst werktags gegen 6:45 das Badlicht an und gleich danach die Kaffeemaschine. Soll ich die Kaffeemaschine künftig einschalten, wenn das Badlicht angeht?" |
| 14 | The model is told (rule "What the code models, the model is told") | The skill `routine-anbieten` explains a routine offer, the asking task, and "Mach das ab jetzt einfach"; the tool descriptions of `routine_offer`, `routine_accept`, `routine_decline` say what each does; the asking task's question is worded when the task is drafted, not at its run |

## Example dialogues

**Offer at the end of a voice turn** (the night before found: living room light off, daily, 22:20 to 22:45):

> Anna: „Mach das Licht im Wohnzimmer aus.“
> Mira: „Erledigt. Das sagst du fast jeden Abend um halb elf. Soll ich dich künftig um die Zeit fragen, ob ich es
> ausmachen soll?“
> Anna: „Ja.“
> Mira: „Gut. Ab morgen frage ich dich um halb elf im Wohnzimmer.“

`routine_offer` started the thread; the yes is `routine_accept`, which drafts the asking task through `aufgabe` and
saves it (the draft is shown in one sentence, as `aufgabe` does).

**The asking task at its time:**

> Mira (22:30, Wohnzimmer): „Soll ich das Wohnzimmerlicht ausmachen?“
> Anna: „Ja.“ → the light goes off. („Nein“ or no answer: nothing happens.)

**From asking to acting:**

> Anna: „Das Licht am Abend kannst du ab jetzt einfach ausmachen.“
> Mira: „Mach ich. Ab morgen mache ich das Wohnzimmerlicht um halb elf aus, ohne zu fragen.“

For a lock or the garage door (decision 4): „Das frage ich lieber weiter jedes Mal, es geht um die Haustür.“

**An offer from switchings by hand** (an entry, read out when Stefan asks for his messages):

> Mira: „Mir ist aufgefallen: Du machst werktags gegen 6:45 das Badlicht an und gleich danach die Kaffeemaschine.
> Soll ich dich künftig fragen, ob ich die Kaffeemaschine einschalte, wenn das Badlicht angeht?“
> Stefan: „Nein, das will ich selbst.“
> Mira: „Gut, dann lasse ich das.“ → `routine_decline`, kept for good.

**Later:**

> Stefan: „Frag mich später nochmal.“ → the offer waits 14 days.

## The state table (each row to be checked on the test HA before building)

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | A light switched in the dashboard by a person | the user's click | `state_changed` with `context.user_id` set, `context.parent_id` empty | a state trigger over the entities of decision 5 with `to: null` (state changes only, no attributes); the trigger's `to_state.context` | open |
| 2 | A light switched at the device (a wall switch, the bulb) | the device | `context.user_id` and `parent_id` empty | as row 1 | open |
| 3 | A light switched by an automation | the automation | `context.parent_id` set (the automation's trigger context), or the automation's own context | as row 1; left out | open |
| 4 | A light switched by Mira | a tool call of Mira | `context.user_id` is Mira's user | as row 1; left out here, noted by the engine as a voice action instead | open |
| 5 | A media player's attribute changes (position, volume) | playing | no state change | `to: null` does not fire | open |

Interrupting and cancelling: nothing waits on these signals; a missed one is a user action less, no flow breaks.

## What it does

1. **Noting user actions.** The conversation engine writes a voice action when a switching tool (Home Assistant's
   `HassTurnOn`, `HassTurnOff`, `HassSetPosition`, a script) succeeds in a turn with a person or an area. A
   subscription (one state trigger over the entities of decision 5, refreshed when the entity registry changes)
   writes a hand action for rows 1 and 2.
2. **Finding routines.** A nightly job (after the memory's, at 3:45) groups the last 3 weeks by decision 6, drops
   what is declined, already a task (decision 11) or offered, and hands the rest to the model (decision 7). What the
   model keeps is the night's routines, with their wording and draft.
3. **Offering.** Voice routines by decision 12; routines by hand by decision 13; both through a thread of the
   target `routine-anbieten` (code-started, as `ueberwachung-anbieten`), with the routine in its fields; at most one a
   day (decision 9).
4. **The yes and the no.** `routine_accept` ends the offer's thread as done and saves the drafted asking task
   through the finisher `tasks.automation`; `routine_decline` keeps the no; "später" moves it 14 days.
5. **The asking task.** At its time it asks at the satellite of its area (or of the person) and acts on the yes;
   open question 1 decides how.
6. **From asking to acting.** The skill `aufgabe` changes an asking task into one that acts, except for the devices
   of decision 4.

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | The subscription cannot be made or breaks | A warning in the log with the error; it is made again with the connection, as every subscription. Routines by hand stop while it is down; nothing else |
| 1 | A user action cannot be written (the database) | A warning naming the entity; the action is lost, the turn goes on |
| 2 | The model call fails or its answer does not parse | A warning with the start of the answer; the night's candidates wait for the next night; nothing is offered from them |
| 3 | Starting the offer's thread fails | The tool's error to the model, which leaves the offer out; a warning |
| 4 | Saving the task fails (Home Assistant refuses the automation) | The tool's error; Mira says the task could not be saved, as `aufgabe` does; the offer stays open |
| 5 | The satellite cannot ask (off, busy) | The asking task asks again once after 5 minutes; then nothing is done, a line in the task's log |

### Cost

- Noting: one row per user action; a house with 100 switchings a day writes 100 rows, 4,200 in 6 weeks. The
  subscription sends only state changes of the chosen entities.
- Finding: one query over 6 weeks of rows a night, in code; **one model call a night**, only with new candidates.
- Offering: a voice offer adds one line to a turn's context only when the turn's switching matches a routine; no
  extra model round. A message's offer is one entry.
- The asking task: one spoken question at its time, one turn for the answer.

## Open

1. **How an asking task asks.** No building block asks at a satellite at a task's time and acts on the yes.
   - **A:** A new action of the integration, `mira.ask` (question, area or person, the actions to run on a yes): the
     service speaks it (`start_conversation`) with a thread whose yes runs the actions. An interface change, optional
     on both sides
   - **B:** The task sends an entry (`mira.send_message`) whose thread's yes runs the actions; no new action, but the
     question comes as a message, not at its time
2. **Media players.** Counting play and pause risks routines like "pause at 20:15" from a TV habit.
   - **A:** count them
   - **B:** leave media players out at first

## Scenarios

`RO-01` to `RO-12` in [routines.feature](routines.feature).

## Steps

1. **Noting user actions** (decisions 5, 8, 10): the table, the voice side, the subscription, the cleanup. RO-01 to
   RO-03. Needs the state table checked.
2. **Finding routines** (decisions 6, 7, 11): the nightly job, the model's judgement. RO-04 to RO-06.
3. **Offering** (decisions 2, 9, 12, 13, 14): the target `routine-anbieten`, its skill, the tools. RO-07 to RO-09, and
   eval scenarios for the voice offer.
4. **The yes and the no** (decisions 3, 9). RO-10.
5. **The asking task** (decisions 3, 4; open question 1). RO-11.
6. **From asking to acting** (decisions 3, 4). RO-12.
