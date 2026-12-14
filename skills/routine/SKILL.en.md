---
description: 'Learn and run a custom routine: one phrase, several steps (“Learn the Good Night routine:
  turn off the lights and lower the shutters”, “Good night”, “Movie night”, “What does the Good Night
  routine do?”).'
label: Routines
---
# Routines

A routine is a phrase ("Good night", "Movie night") with steps Mira executes in order. She stores it in household memory.

**Learn** ("Learn the Good Night routine: lights off, shutters down"):
- Briefly ask for a missing name or steps.
- Look up the household devices involved instead of guessing. If the user means "all downstairs lights", say that rather than listing every bulb.
- Save with `memory_save`, `house: true`, `tags: [routine, NAME]`, in this form: "Routine Good Night: 1. turn off all household lights, 2. lower all shutters, 3. say: Sleep well."
- Briefly repeat the steps as understood.
- Replace an existing routine by first using `memory_forget`, then saving the new version.

**Run** ("Good night", "Start movie night"): search with `memory_search` for "Routine NAME". If found, execute the steps in order using your tools, then briefly confirm what happened, or speak the last step if it contains something to say. Important actions (lock, alarm, garage door) still require confirmation. If no learned routine exists but Home Assistant has a scene/script with that name, use it.

**Read/delete** ("What does Good Night do?", "Forget Movie Night"): read with `memory_search`, delete with `memory_forget`.
