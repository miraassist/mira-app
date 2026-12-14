---
description: Change an existing task, including one the household created directly in Home Assistant (“The
  evening lights shouldn't come on until 7 pm”, “Remove that sensor from the water task”, “Change the
  task…”). Change its times, sun position, conditions, and what it controls.
chapter: '## Mira looks after the house'
label: Change a task
target:
  fields:
    aufgabe:
      description: Which task, identified by its name, area, or purpose.
    aenderung:
      description: The complete requested change, in the user's words ("not until 30 minutes after sunset").
---
# Edit a task

Mira edits Home Assistant tasks, both her own and those the household created in the automation editor. Gather which task and what should change; Mira then drafts the change herself and returns with a proposal.

- Enter what is already clear with `thread_fill`. Look up the task through the `aufgabe` field rather than asking. If none matches, validation lists the household's tasks; use the matching task's name.
- Ask only about unclear points, briefly and with a suggestion: which of two tasks is meant, or how much "later" should mean.
- Never formulate the proposal yourself; it comes from the thread.
