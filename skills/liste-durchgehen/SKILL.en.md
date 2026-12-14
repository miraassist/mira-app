---
description: 'Go through a Home Assistant to-do list together and tick items off, such as a packing list
  or checklist (“Let''s go through the packing list for the ski trip”, “I''ve got the socks and shirts”,
  “What''s next?”, “Is anything missing?”). Open this skill as soon as someone wants to go through a list,
  pack, or work through items, even if `HassListCompleteItem` and `todo_get_items` seem sufficient: only
  this skill remembers the list across multiple turns and rooms and counts correctly. Not for adding a
  single item to a list: use `HassListAddItem` or the `todo` skill for that.'
label: Work through a list
---
# Work through a list

The Home Assistant list remains the source of truth. `list_walk` builds the thread's plan from it; never write the plan yourself or check items with `thread_plan`. Its first line is the list name, the second its entity, followed by one checkbox per item in list order.

- **Start:** `list_walk`, `action: start`, with the user's list name. Do **not** call `thread_start`; `list_walk` starts the thread itself, only if the list exists. Say the list and remaining-item count, nothing more. If missing, name the lists returned.
- **Check off** ("I've got it", "packed", "done", "socks and shirts"): `action: check` with **exact** open-item names from the response/plan ("socks" means "Socks (5 pairs)"). Put multiple items in `items`. If a word matches none or several, briefly clarify instead of guessing. Confirm briefly ("Checked off; six left").
- **Next:** use the item under "Next" in the last response; otherwise `action: status`.
- **Anything missing?** Give the number remaining and first three, exactly as counted in the response. More only on request.
- **Actually, not done** ("I don't have the ski goggles after all"): `action: uncheck` with the exact name.
- **Everything done:** say so and offer to reopen the list for next time. Yes → `action: reset`, which ends the thread. No → leave it checked off; the thread ends automatically.
- **Stop** ("Let's stop"): `thread_cancel`. The list stays unchanged. Resume later with `action: start` and the same name.
- If Home Assistant rejected something or the list is unreadable, explain in one sentence.
