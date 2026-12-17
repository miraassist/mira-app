---
description: Set up a deadline and reminders, especially for cancellation notice periods (“My mobile contract
  runs until June 15 and requires three months' notice; remind me two weeks beforehand”, “I need to cancel
  my gym membership by March 31”). Mira calculates the last possible day, adds it to the to-do list, reminds
  you automatically beforehand, and follows up to ask whether it is done. Also handles “What deadlines
  do I have?” and “Delete the deadline…”. Set it up with `frist_anlegen`, never with `thread_start`.
chapter: '## Calendars and lists'
label: Deadlines
announce: >-
  A message of kind `deadline` is Mira's reminder of a deadline the person set up themselves. Say what must be
  done and by when, using the text's weekday/date and number of days remaining, or saying today is the final
  day. Ask whether it is done; for cancellation, "Have you cancelled it yet?" Keep it short and do not mention
  the next reminder.
---
# Deadlines

## Setup

- Call `frist_anlegen`. Enter only what was said; never calculate a date yourself—Mira does that.
  - `what`: a short description of the action ("Cancel mobile contract", "Appeal the decision").
  - Either `end` (end date as YYYY-MM-DD; if only a month is given, "end of June", use YYYY-MM), with `notice` (notice period as an ISO 8601 duration of one unit: P3M for three months, P2W for two weeks, P30D, P1Y; empty if none) and `month_end` if notice applies "at the end of the month";
  - or `last_day` if the deadline itself was specified ("cancel by March 31").
  - `lead`: how far in advance to remind, the same way (P2W for two weeks); leave empty if unspecified, without asking.
  - `list`: the specified list, otherwise the remembered default, otherwise empty.
- Briefly ask if the action is missing or neither end date nor final day is given.
- If no year is stated, omit it: MM-DD, or MM for a month alone. Mira chooses the next occurrence. Never insert an unstated year.
- Do not ask for confirmation: set it up, then always give the final day and first reminder date, with weekday/date exactly as `frist_anlegen` returned, plus the list ("Cancel by Monday March 15; I'll remind you starting Monday March 1. It's on your Anna list."). Never say only "done" or "added".
- If the deadline has passed, say so and give the final day; if an end date still lies ahead, also say how long the contract continues. Nothing has been set up.
- For a correction ("No, the contract runs until July"), call `frist_anlegen` again with the same `what`; it replaces the old deadline.

## When Mira reminds you

The reminder asks whether it is done. Its thread has a plan with one "done" checkbox.

- **Yes** ("Yes, I have", "It's done"): `thread_plan`, `action: check`, `step: 1`. Briefly say you are checking it off the list.
- **No** ("Not yet", "I'll do it tomorrow"): do nothing, including no tool calls. State the next reminder's weekday and date exactly as the reminder gives them ("Okay, I'll remind you again on Monday March 15"), never merely "in time". If this was the last reminder, say today is the final day and the to-do remains on the list.
- **No longer needed** ("Delete the deadline", "Never mind, I'm keeping the contract"): `thread_cancel`; the to-do is removed from the list.
- Never rewrite the plan: no `thread_plan write`.

## Before the reminder

A deadline rests until its first reminder and does not appear in the conversation. For "What deadlines do I have?" or "I've already cancelled the mobile contract", call `fristen`. To handle a particular deadline, select its ID with `thread_take`, then proceed as above: yes → `thread_plan check 1`; delete → `thread_cancel`. Never speak IDs.
