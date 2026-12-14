# Deadlines and contracts – spec

Status 2026-12-14: decided while building (decisions 2 to 23, to be confirmed by the maintainer; 1 and 24 are the
maintainer's); steps 1 to 5 built (not released). Scenarios: [deadlines.feature](deadlines.feature). Terms:
[Glossary](../glossary.md), Calendars and lists (deadline, end, notice period, lead time, deadline thread, deadline
reminder, resting thread).

## Goal

"Mein Handyvertrag läuft bis 15. Juni, drei Monate Kündigungsfrist, erinner mich zwei Wochen vorher." Today Mira can
put a to-do with a due date on the person's list ([To-dos with a due date](todo-due.md)), and the briefing names it
when it is due. Two things are missing:

1. **Working out the deadline.** "Three months before the 15th of June" is arithmetic; the model gets month ends
   and "zum Monatsende" wrong, and a deadline one day too late costs a year of contract. The model fills fields;
   code works out the last day to cancel and the reminder days.
2. **A reminder that speaks up by itself and follows up.** On the reminder day Mira says it at the satellite (or
   writes it), asks "Hast du schon gekündigt?", and comes back until the person says yes or the last day has
   passed.

## The building blocks it hangs on

- **A tool of a skill** ([Threads](threads.md), Tools and context; `todo_due`, `voicemail_list`): the skill `fristen`
  brings `frist_anlegen` (setting up) and `fristen` (listing). The deadline is worked out in the tool, in Go.
- **The building block `todo.create`** ([To-dos with a due date](todo-due.md)): the deadline goes onto the person's
  own to-do list with the last day as its due date, by the same list rule. Home Assistant shows it, and the
  personal briefing names it when it is due or overdue (`todo_due`).
- **A thread started by code with a plan** ([Threads](threads.md), Plans; the watch offer of
  [Device watch](device-watch.md), step 8, and the answering machine): the **deadline thread** carries the deadline
  until it is done. Its plan is facts written by the code, with one checkbox ("erledigt"). The yes is the plan's own
  tool, `thread_plan check`; cancelling is `thread_cancel`, or "Beenden" on the Plans tab
  ([Ending a plan on the page](plan-end.md)).
- **A message with a delivery time** ([Messages](messages.md), Creating; the kind `reminder`): each reminder is a
  scheduled message, delivered by the notifier like a reminder: spoken in the room it was asked in, at the
  satellite asked, otherwise sent privately; retried as [Retries](retry.md), row 2, says.
- **An entry that leads to a thread** ([Messages](messages.md), Kinds of messages): the reminder's entry leads to
  the deadline thread, so the answer at the satellite joins it (Assignment 3a), and the thread ending withdraws the
  reminders still scheduled (decision 12 there).
- **A kind taken by a skill** ([Messages](messages.md), decisions 30 and 33): the kind `deadline`, taken by `fristen`,
  whose section `## Ansage` tells the model how to word it.

Departures, with the reason:

- **A new kind `deadline`, not `reminder`** (decision 7): a reminder has no thread and no skill; its words are its
  text. A deadline reminder leads to a thread and asks a question; the model words it by the skill's instruction,
  as every kind with a taker ([Messages](messages.md), decision 29: what the code models, the model is told). It is
  scheduled like a reminder (a delivery time, not gathered).
- **A resting thread** (decision 9, new in [Threads](threads.md)): a deadline thread lives for months. Shown as
  waiting in every turn of its person (Assignment 3c), with its skill's instructions (a plan's guide goes with it),
  it would cost every turn several hundred characters per deadline, for months, and offer itself as the newest open
  thread to every thread tool. It rests until its first reminder is due.
- **Setting up by a tool, not by a thread the model starts** (decision 5): a target's thread is cancelled when a
  second one of the same target starts at the place ([Threads](threads.md), `begin`), so one thread per deadline
  cannot be started by `thread_start`. The tool has the fields as its parameters, and the code starts the thread
  (`CodeStarted`, as the watch offer).
- **Departure: `Ended` is told how the thread ended** ([Threads](threads.md); decision 13): the to-do is ticked when the thread is done, taken off
  when it is cancelled, left when it expired. Until now `Ended` got the thread as it was before its end.

## Decided while building (2026-11-28, to be confirmed)

The maintainer chose the three points (working out the deadline in code, the reminder that speaks up by itself, the
follow-up) and left the rest to Claude; each decision below is to be confirmed.

| # | Question | Decision | Reason |
|---|---|---|---|
| 1 | Automatic renewal to the next year | Not part of this (the maintainer, 2026-11-28); under Later | |
| 2 | What the model fills, what the code works out | The model fills what is said: what is to be done, the end, the notice period, "zum Monatsende", the last day when it is said directly, the lead time, the list. The code works out the last day, the reminder days and every date it says; the model never adds or subtracts dates | Deterministic is code (CLAUDE.md, design rules) |
| 3 | How a notice period is counted | Back from the end: the period ends with the end and begins the day after the last day. Months and years count by the calendar; a day the month does not have is its last day (the 30th of May, three months back: the 28th of February, so the last day is the 27th). Weeks are 7 days | The way §§ 187, 188 BGB count a period, read backwards. Where the backward count is ambiguous (a day the month does not have), the earlier day: a reminder one day early is a nuisance, one day late costs a year |
| 4 | "Zum Monatsende" with an end that is no month's end | The notice period is counted back from the last month's end on or before the end (end 15 June, three months zum Monatsende: from 31 May, last day 28 February) | The earlier reading again; a contract that may end only at a month's end ends at the last one before its end |
| 5 | Setting up: a thread or a tool | A tool, `frist_anlegen`, with the fields as parameters; the model asks for what is missing before it calls it | See Departures; the tool answers at once with the dates, as `calendar.create` |
| 6 | A month without a day ("läuft bis Ende Juni") | `end` takes `YYYY-MM`: its last day | Said often; the model must not work out how long a month is |
| 7 | The reminder's kind | A new kind `deadline`, taken by `fristen` | See Departures |
| 8 | How often Mira reminds | At most three times, at 9:00 each: on the reminder day (the lead time before the last day), on the day halfway between it and the last day (when that is a day of its own), and on the last day. "Nein" or no answer: the next one comes. After the last one nothing more; the thread expires at the end of the last day, and the to-do stays on the list, overdue, so the briefing names it | Bounded, simple, and the last word on the last day; the briefing is the reminder after it, as for every to-do ([To-dos with a due date](todo-due.md), decision 5) |
| 9 | Resting | The deadline thread rests until its first reminder is due: not shown waiting (3c), not taken as the newest open thread by a thread tool. The reminder's answer (3a), `thread_take` and the tools of `fristen` reach it; from the first reminder on it is shown like every thread | See Departures |
| 10 | Lead time not said | 14 days | A common choice; the answer names the reminder days, so the person can say another |
| 11 | Time of day | 9:00, Mira's time zone | A deadline is a day; 9:00 is after the morning routine and outside every quiet hours' default |
| 12 | A reminder day already past (a lead time longer than the time left) | Reminder days at or before now are dropped; when the first one is dropped, the next 9:00 that is not after the last day's 9:00 takes its place. Nothing left (the last day is today and 9:00 has passed): no thread and no reminder; the to-do goes on the list, and the answer says today is the last day | Nothing is set for a time that has passed; the answer is the reminder then |
| 13 | What becomes of the to-do | Done (the plan's box ticked, the thread ends done): ticked (`todo.update_item`, `status: completed`). Cancelled ("Lösch die Frist", "Beenden" on the page, or replaced): taken off the list (`todo.remove_item`). Expired: left, overdue | The to-do is the deadline's trace in Home Assistant; it must say what the thread says |
| 14 | The same thing again ("Nein, der Vertrag läuft bis Juli") | `frist_anlegen` with the same `what` (letter case and spaces do not matter) for the same owner replaces the open deadline thread: the old one is cancelled (its reminders go, its to-do is taken off), then the new one is set up. The answer says it replaced it | A correction is said as a new deadline; two of the same would remind twice |
| 15 | A deadline already passed | Nothing is set up; the answer names the last day and how long ago it was, and the end when that is still to come | The person must know at once; a reminder for the past helps nobody |
| 16 | Bounds | `what` at most 80 characters (a to-do's item); the last day at most 5 years ahead; the lead time at most a year (366 days); the notice period at most 5 years | A larger value is a mishearing more often than a wish |
| 17 | Whose the deadline is | The turn's owner (Assignment 2): the person when recognised, else the satellite's room, else the chat. The reminders go to the person, else to the house (spoken in the room). A turn with none of them (no person, no room, no chat) is refused | The rule every thread follows; no second rule for deadlines |
| 18 | Where it is spoken | As a reminder: in the room it was set up in, at the satellite asked; set up in a chat or the companion app, sent privately | The building block's rule; no setting |
| 19 | Mira's inbox and deadlines | The inbox hands nothing to `fristen`: a deadline in a mail stays a to-do of the skill `todo`; confirmed 2026-12-04 (the maintainer, A), no longer Later | Kept small: the inbox's things are proposals of a field target started by code; the deadline thread is a plan started by the tool. A contract's deadline in a mail would need its own reading rule, a second target of `fristen` for the finding and a way to set up a deadline without a turn (`frist_anlegen` takes the owner and the room from the turn): more change in the core than reminders on such a to-do are worth |
| 20 | Several deadlines | Each has its own thread, its own to-do and its own reminders | |
| 22 | Always on or switched on | Switched on on the page like the other skills, not one of the built-in targets (`builtinTargets`) | Not every household needs it; it brings threads and messages of its own |
| 23 | A date without a year ("läuft bis Ende September") | The model leaves the year out (`MM-DD`, `MM`); the code takes the next such day on or after today, for the end (not the last day: a contract ending in January whose notice period has passed is said to have passed, not moved a year) and for the last day. A passed date given with a year is refused with the hint to call again without one, if no year was said |  Seen on the test HA 2026-11-28: Flash Lite wrote 2026-09 for "Ende September" in November, and the deadline counted as passed. Choosing the year is date work, so code (decision 2) |
| 24 | How the model writes a period (2026-12-14, maintainer) | `notice` and `lead` are ISO 8601 durations of one unit (`P3M`, `P2W`, `P30D`, `P1Y`); words ("3 Monate") are no longer read, and a combined duration (`P1Y3M`) or a time (`PT20M`) is the tool's error naming the forms | A tool's argument is no word of a language ([Languages](i18n.md), decision 18); the trial with Italian found the old German and English word list. ISO 8601 rather than `3m`: Mira's times already use `+20m` for minutes, and the models know the standard |
| 21 | "Welche Fristen habe ich?" | The tool `fristen` lists the owner's open deadline threads with their ids, last days and next reminders | A resting thread is not in the context; the list is how the model finds one before its reminder ("Ich habe den Handyvertrag schon gekündigt") |

## What it does

### Working out the deadline

Input (the parameters of `frist_anlegen`, filled by the model):

| Parameter | Meaning |
|---|---|
| `what` | required, at most 80 characters: what is to be done, "Handyvertrag kündigen"; the to-do's item |
| `end` | the end, `YYYY-MM-DD`, or `YYYY-MM` for the last day of a month; without a year said, `MM-DD` or `MM` (decision 23) |
| `notice` | the notice period, an ISO 8601 duration of one unit: `P3M`, `P2W`, `P30D`, `P1Y` (case ignored; decision 24); empty or `-` when there is none (the last day is the end) |
| `month_end` | true when the notice period is "zum Monatsende" |
| `last_day` | the deadline itself, `YYYY-MM-DD` (`MM-DD` without a year), when the person names it ("bis 15. März kündigen"); then `end`, `notice` and `month_end` stay empty |
| `lead` | the lead time, as `notice`; empty: 14 days (decision 10) |
| `list` | the to-do list's name; "standard" or empty for the list rule of `todo.create` |

Step by step (code, no call outside):

1. Either `last_day`, or `end` (with `notice` and `month_end` or without); both or neither is the tool's error
   naming what to give.
2. A date without a year is the next such day on or after today (decision 23). `end` as a month is its month's last
   day. With `month_end`, an end that is no month's last day becomes the last
   day of the month before (decision 4).
3. The last day: the day after the end, minus the notice period (months and years by the calendar, a missing day
   is the month's last day), minus one day (decision 3). Without a notice period, the end.
4. Bounds (decision 16); the last day before today is refused (decision 15).
5. The reminder days (decision 8): the last day minus the lead time; the day halfway between it and the last day
   (rounded down, kept only when it is neither of the two); the last day. Each at 9:00 in Mira's time zone; those at
   or before now are dropped, the first replaced by the next 9:00 as decision 12 says.

**Errors:** every one is the tool's error, in words for the model, naming the parameter and its value ("`notice`
\"3 Monate\" passt nicht; erwartet ist eine Dauer nach ISO 8601 mit einer Einheit: P3M …"); a log line with the person and
the reason. Nothing is set up.

### Setting up: `frist_anlegen`

Step by step:

1. Work out the deadline (above).
2. The owner (decision 17): the turn's place by Assignment 2; none → refused.
3. Replace (decision 14): the owner's open deadline threads are read (Mira's database, 1 query); one with the same
   `what` is cancelled (its reminders go with it, its to-do is taken off, step 4 of Following up).
4. The to-do: `todo.create` with `what` as the item, the last day as the due date, the description "Frist von Mira:
   …" (the end, the notice period, the reminder days), the list, the person. Its refusals and errors are the tool's
   (nothing else is set up).
5. With reminder days left: the deadline thread (target `fristen`, a plan) is started by code at the owner's place,
   with
   - the plan, facts written by the code: what, the last day in words, the end and the notice period, the reminder
     days, the to-do and its list, and one checkbox "- [ ] erledigt";
   - its fields (not shown to the model as fields; for the code): `what`, `last_day`, `list` (the entity), `item`,
     `reminders` (the times, `YYYY-MM-DD HH:MM`, comma-separated);
   - its expiry: the start of the day after the last day (decision 8);
   - resting until the first reminder (decision 9).
6. The deadline reminders: one scheduled message of kind `deadline` per reminder day, its entry leading to the
   thread; its text says what, the last day, how many days are left ("noch 14 Tage", "heute ist der letzte Tag"),
   the next reminder or that it is the last one, and asks whether it is done. Receiver: the person, else the house.
   Set up by voice: spoken in that room, at that satellite.
7. The answer: the last day in words, the reminder days, the list; "ersetzt" when step 3 replaced one; "heute ist der
   letzte Tag" when no reminder is left.

**What it costs:** 1 read of the to-do lists' states and 1 call `todo.add_item` (`todo.create`); replacing adds 1
call `todo.remove_item`. In Mira's database 1 read of the open threads (grows with the open threads of all places,
as `OpenThreads`), 1 write of the thread, at most 3 writes of messages. The turn waits for all of it, well under a
second besides Home Assistant's two calls. Nothing runs after the turn.

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| A parameter does not fit (above) | nothing is set up | the model (the tool's error), a log line |
| No owner (decision 17) | nothing is set up | the model: "Ich weiß nicht, für wen …"; a log line |
| Reading the open threads (replace) | nothing is set up | the tool's error; a log line with the error |
| `todo.create` refuses (the list) or Home Assistant fails | nothing else is set up, not retried | the tool's error with the building block's words (it logs) |
| Starting the thread fails (database) | the to-do stays on the list; no reminder | the tool's error says the to-do is there but Mira cannot remind; a log line with the error |
| A reminder cannot be written (database) | the thread is cancelled (the reminders written go with it; the to-do is taken off) | the tool's error; a log line with the error |

### The reminder

The notifier delivers a due deadline reminder as every scheduled message ([Messages](messages.md); `Remind`): it waits
for its satellite to be idle, the model words it with the section `## Ansage` of `fristen` and the thread's plan
(`notify.compose`), and the satellite says it and listens (`start_conversation`). Not at a satellite: the text is
sent privately to the person, else to every person with a channel. A delivery that fails is tried again 5 times,
15 to 60 s apart ([Retries](retry.md), row 2); given up, its log line says so, and the next reminder comes as
planned.

**What it costs:** as a reminder: one model call to word it, one call to Home Assistant to say it (or one notify
call per person).

### Following up

1. **The answer to the reminder** at that satellite (within the follow-up window) joins the deadline thread
   (Assignment 3a): the turn has the thread's plan and the skill's instructions. From the first reminder on, the
   thread is shown to its owner's turns as every thread (3c), until it ends.
2. **"Ja, habe ich"**: the model ticks the box (`thread_plan check`, step 1). The plan is done; the thread stays open
   5 minutes for "doch nicht" (`done_after`, `thread_plan uncheck`), then ends done.
3. **"Nein", "noch nicht", or no answer**: nothing changes; the next reminder comes on its day. The skill tells the
   model to say when (the message's text names it) or that it was the last one.
4. **The thread ends** (`Ended`, told how): done → the to-do is ticked (`todo.update_item` with the item and `status:
   completed`); cancelled → the to-do is taken off (`todo.remove_item`); expired → nothing. Either way the reminders
   still scheduled are withdrawn ([Messages](messages.md), decision 12).
5. **Before the reminder** ("Ich habe den Handyvertrag schon gekündigt", "Lösch die Frist für das Fitnessstudio"):
   the model lists the deadlines (`fristen`), takes the thread (`thread_take`), and ticks it or cancels it.

**What it costs:** ticking 1 call `todo.update_item`, run by the threads' loop 5 minutes after the yes (no turn waits
for it); cancelling 1 call `todo.remove_item`, which the turn that cancels waits for (`thread_cancel`, or
`frist_anlegen` replacing one), as does the page's "Beenden".

**Errors:**

| What fails | What happens | Who learns of it |
|---|---|---|
| Home Assistant refuses or cannot be reached for ticking or taking off the to-do | not retried; the to-do stays as it is | a log line with the list, the item and the error; a message of kind `simple` to the owner: "Ich konnte „…“ auf der Liste … nicht abhaken" (or "nicht löschen") |
| The thread's fields cannot be read (no list or item) | nothing is done with the to-do | a log line with the thread |

### Listing: `fristen`

Read-only. Step by step: the open deadline threads at the turn's places (its person, its room, its chat), resting
ones included (1 query of Mira's database); per thread one line: id, what, the last day in words, the next reminder
(from the thread's `reminders` after now) or "keine Erinnerung mehr". Nothing open: one line saying so.

**What it costs:** 1 database query; the answer grows with the open deadlines, one line each.

**Errors:** the database cannot be read → the tool's error, a log line.

### The skill `fristen`

German, category "Kalender und Alltag". Its frontmatter: the target (`plan: true`, `bound: person`, `timeout: 24h`,
`done_after: 5m`), `takes: deadline`. Its prose: when to call `frist_anlegen` and what to ask for first (what, and
either the end with the notice period or the last day; nothing about the lead time when it is not said); to fill
dates as `YYYY-MM-DD` without working anything out; to say the tool's dates as they come; the follow-up (yes →
`thread_plan check` 1; no → say when the next reminder comes; "lösch die Frist" → `thread_cancel`); before a
reminder `fristen` and `thread_take`. Its section `## Ansage`: a deadline reminder says what is to be done by when
and how many days are left, and asks whether it is done ("Hast du schon gekündigt?").

What the code models, the model is told: the kind `deadline` by `## Ansage`; the resting thread by the skill's
prose (`fristen` lists what is not in the context); the plan's single box by the skill's prose.

### Deliberately not

- **Automatic renewal** (decision 1).
- **A to-do ticked in Home Assistant ends the thread**: Mira does not watch the lists (Later).
- **A reminder at another time than 9:00**, or on other days: the lead time is the one choice.
- **Mira's inbox as a source** (decision 19).
- **A setting**: none.

## Steps

1. **Working out the deadline** (`internal/deadline`, `Compute`): DL-01 to DL-09, DL-26, DL-27.
2. **The building blocks in the core**: the kind `deadline` (stored, scheduled, not gathered); the resting thread
   (`threads.rests_until`, `Begin.RestsUntil`, a code start at a turn's place); `Ended` told how. DL-10 to DL-13.
3. **The skill and its tools**: `frist_anlegen`, `fristen`, the thread's end and the to-do, the skill `fristen` with
   `## Ansage`. DL-14 to DL-25.
4. **The run end to end on the test HA** (2026-11-28, Flash Lite as the main model, through Mira's conversation API
   with the fake Show's device and `techo5_fake.say`): set up ("Handyvertrag … bis 15. Juni, drei Monate …", the list
   asked for and named; "Stromvertrag … Ende September, ein Monat zum Monatsende"), the first reminder made due in
   the database and said by `start_conversation` (the satellite `responding`, then `listening` in its state
   history), the second answered "Nein, noch nicht" through the whole pipeline (the turn joined the thread, read the
   plan, changed nothing; the last reminder still waited), the last answered "Ja, hab ich gekündigt" (`thread_plan
   check`; five minutes later the thread done and the to-do ticked in Home Assistant), "Welche Fristen habe ich?",
   "Lösch die Frist für den Stromvertrag" (`fristen`, `thread_take`, `thread_cancel`; the to-do taken off), a
   correction ("Nein, Moment, er läuft bis Ende April": replaced), a deadline passed. Found on the way and fixed
   before the commit: the model wrote a year nobody said (decision 23), and its words for a passed deadline and for
   "nein" were vague (the refusal's text and the skill's prose). No scenarios (a run, not a test). Left for the
   maintainer: how the reminder sounds at a real satellite, and an answer by voice.
5. **The guide** (de/en): "Fristen und Verträge" under "Kalender und Listen".

## Later

- **Automatic renewal**: after the end, when not done, the deadline moves to the next term ("verlängert sich um ein
  Jahr").
- **A to-do ticked in Home Assistant** ends its deadline thread (a subscription to the list's changes).
- **"Zum Quartalsende"** and other ends than a month's.
