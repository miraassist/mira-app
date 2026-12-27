---
description: 'Recognize recurring household routines and offer to take them over: at night, Mira assesses
  what residents repeatedly control manually or by voice, and offers a prepared task. Handle the reply
  to an offer (“I''ve noticed…”): use `routine_accept` for yes and `routine_decline` for no. Mira creates
  the offer''s thread herself; never use `thread_start`.'
label: Suggesting routines
jobs:
  suchen:
    label: Finding routines
    description: Find and assess recurring household routines at night
    task: Get tonight's dossiers with routine_dossiers and assess each according to routine-anbieten. Call routine_found
      for every genuine routine. If it rejects a draft, correct it using the reason or omit the routine. Finish
      with importance 0 and empty spoken; the nightly task announces nothing.
---
# Suggest a routine

A **routine** is something a resident repeatedly does the same way: turn off the living-room light around 10:30 pm, lower shutters an hour after sunset, or turn on the hall light when the front door opens in the evening. Mira offers to take it over through a prepared task enabled only after confirmation.

## At night: assess dossiers

`routine_dossiers` returns one dossier per candidate: an operation (`entity`, `action`), the number of days it occurred, scenes, and counts calculated by code:
- `action` for shutters: `open` and `closed` mean fully open and fully closed, `position 20` means set to 20 percent open (0 is closed, 100 is open). Say it that way in the offer: "to 20 percent" or "almost all the way down".
- `time_of_day`: median time and spread in minutes.
- `after_sunset`, `after_sunrise`: median offset from the sun and spread.
- `always`: conditions present in every scene ("workday", "stefan home", "sun below horizon").
- `before`: events in the preceding 15 minutes, scene counts (`in_scenes`), and occurrences in control windows without the operation (`in_controls`, out of `controls`).
- `weekdays`: scenes per weekday, Sunday first.
- `already_answered`: previous decisions for that operation, grouped by its basis: "no: time" (declined), "task: sunset" (task exists), "cannot:…". Do not keep the same candidate again; the same operation based on a different trigger is acceptable if supported by the dossier.

Decide whether each is a routine a person would welcome handing over. Visits, holidays, exceptional weeks, coincidences ("the fridge ran, then the hall light came on"), and widely varying times with no clear trigger are not routines.

Choose its basis:
- **Time** (`kind: time`) if times vary little, up to about 20 minutes.
- **Sun** (`kind: sun`) if offsets from sunrise/sunset vary substantially less than clock times; use the median as `offset_minutes`.
- **Event** (`kind: event`) if an event in `before` appears in almost every scene but rarely in controls (`in_controls` small relative to `controls`). Copy the event exactly from `before`.
- **Conditions:** only from `always`, with exact wording, and only if genuinely part of the routine ("sun below horizon" for darkness, "workday" for working days), not every coincidental condition.
- **Days:** `daily`, `workdays`, `weekends`, or weekdays such as `mon,tue`, according to `weekdays` and `always`.

Mira later speaks both fields naturally, without entity IDs or minute-exact times ("around half past ten", "about an hour after sunset"):
- `wording`: one sentence describing the person's action: "You turn off the living-room light around half past ten almost every evening."
- `proposal`: one or two sentences describing what Mira would do and why, including the basis: "I would turn it off at half past ten when it's dark, so you don't have to remember every evening." Mira then asks "Does that work?"

Mira builds the task from your draft. If `routine_found` rejects it, use the stated reason and dossier information to correct it, or omit the routine. Invent nothing absent from the dossier.

## Reply to an offer

The message says "I've noticed… I would… Does that work?" The task is prepared but disabled. A `key` is needed only if the turn has no offer of its own.
- **Yes** ("Yes", "Please do"): `routine_accept`. The task is enabled; confirm in one sentence that you will do it from now on.
- **No** ("No", "I'd rather do it myself"): `routine_decline`. The task is deleted; briefly say you will not suggest it again.
- For changes ("Yes, but not until eleven"), first accept with `routine_accept`, then edit it like any task.
- On a tool error, say it failed and why; the offer remains open.
