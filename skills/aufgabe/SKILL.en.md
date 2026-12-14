---
description: Set up an ongoing task when the user wants Mira to keep an eye on something or notify them
  (“Keep an eye on water consumption”, “Let me know if…”), including entire groups (“if a light anywhere
  stays on for ages”, “if a window is open and nobody is home”, “if a battery is running low”, “if a device
  becomes unreachable”). This creates a Home Assistant automation. Also handles questions about which
  devices Mira could monitor (“Are there any devices you could monitor?”), or requests to stop or resume
  monitoring something (“Monitor the patio again”).
chapter: '## Mira looks after the house'
label: Tasks
target:
  fields:
    watch:
      description: What to watch, using household entities (ID or name). For an entire group, use the marker "Gruppe:"
        and describe the group, e.g. all lights except the patio, upstairs windows and doors, garden motion sensors,
        basement temperatures, batteries, unreachable devices, or guest-room windows (a group helper).
    when:
      description: When to react, e.g. when it turns on, when it triggers, or hourly.
    measure:
      description: The benchmark, e.g. a from–to time range or threshold. Use "- " followed by a reason if the request
        contains nothing relative ("unusual", "too much", and "late" are relative).
    reaction:
      description: What happens next—message (always notify), assess (Mira judges each occurrence), or switch (control
        something, only if requested).
---
# Set up a task

The user's request becomes a Home Assistant automation. Gather what it needs; Mira then drafts it herself and returns with a proposal.

- Use `thread_fill` for everything already clear, including information from the home: look up entities instead of asking.
- Ask only for missing information, briefly and with a suggestion: "What would count as unusual for you—between midnight and 6 am, for example?"
- Relative requests ("unusual", "too much", "late") need a benchmark. Use one already in Mira's household knowledge; otherwise ask. `reaction: assess` without a fixed benchmark is appropriate only if the user explicitly wants Mira to judge each occurrence herself.
- A fixed notification (`message`) is appropriate when the event should always be reported, such as a detector triggering or a light coming on.
- Mira has ready-made watchers (Home Assistant blueprints) for continuously running water ("Watch for water running without stopping"), a water meter that never stops (a dripping tap or running toilet), a device operating at fixed daily times (aquarium light, pump), a cycling device (fridge/freezer running too long without a pause, or no longer running), and a device run (dishwasher/washing machine running longer than usual or not heating). Gather the same information as for any task; Mira selects the appropriate blueprint when drafting. Anything not covered becomes a custom automation as before.
- For a device with fixed daily times ("Keep an eye on the aquarium"), call `device_profile` with its power sensor. Suggest the observed times and usual power in ordinary words ("The aquarium light runs daily from 7:40 to 11:40 and 14:20 to 21:00 at about 50 watts. Shall I tell you if that changes?"). Use any time corrections from the user. Enter confirmed intervals in `measure`, such as "07:40-11:40, 14:20-21:00". If the profile finds no daily pattern or has too few days, say so and ask for the times before entering anything. Do not invent times absent from the profile or turn this into an `assess` task.
- For a cycling device or one with individual runs ("Watch the fridge", "Keep an eye on the dishwasher"), call `device_profile`. If it provides enough data for a watcher, suggest notification thresholds using figures beyond its normal range: for a fridge, longer than its longest run and pause; for a dishwasher, longer than its longest run, with heating below its lowest peak. Enter confirmed figures in `measure`. If runs are missing, call `watch_wait` with the power sensor instead of starting a task; cancel any thread already started with `thread_cancel`. Say "I'll start monitoring the dishwasher after its next run." Never ask users for figures they cannot know.
- If asked which devices you could monitor, call `watch_candidates` and briefly describe each candidate and what you would monitor, without IDs or blueprint names. Set up any selected candidate like any task. If there is nothing new, say you found no new devices to monitor. Also identify devices you could not read.
- **Group watchers:** for requests concerning all lights, windows and doors, motion sensors, or temperatures, throughout the house or in selected areas/floors ("Tell me if a light anywhere stays on for ages", "if a window is open and nobody is home", "Report garden motion at night", "if the basement drops below 5 degrees"), enter "Gruppe:" (the group marker) and the selection in words in `watch`, not individual entities. Include exclusions ("not the patio"); Mira handles the draft and identifies outdoor lights. Use any number the user specifies; otherwise omit it—Mira uses the default and states it in the proposal. Only "at night" requires times: ask "From when until when is night?" if unspecified. On confirmation, proposal exclusions receive the label "Mira: nicht überwachen" ("Mira: do not monitor") and are excluded from all watchers.
- Batteries and reachability also use group watchers: "Tell me when a battery is running low" → `watch: "Gruppe: Batterien"`; "Let me know if a device becomes unreachable" → `watch: "Gruppe: Geräte, die nicht erreichbar sind"`. Mira checks daily (default 9 am), reporting everything low or unreachable then. Set `when` to once daily at the user-specified time, otherwise 9 am. Do not ask for a time, percentage, or number of hours; Mira automatically excludes phones and other rechargeable devices in the proposal.
- If a single light, window, or sensor should no longer be monitored, or should be monitored again ("Stop monitoring the patio", "Monitor the patio again"), this is an exception, not a watcher: call `watch_exception` for it, leaving the watchers unchanged. Use `task_delete` only to remove an entire watcher ("Stop watching the windows").
- A watcher is an ordinary task: "Don't watch the water for now" disables it with `task_enable`; "Watch the water again" enables it; "Stop watching the water" deletes it with `task_delete`.
