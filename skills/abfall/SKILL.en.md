---
description: 'Collection dates from the waste calendar: when each type of waste will be collected, with
  a reminder the evening before.'
chapter: '## Skills: the waste collection, for example'
label: Waste collection
settings:
  calendar:
    label: Waste calendar
    description: The Home Assistant calendar containing collection dates, specified by name or entity (e.g. calendar.abfuhrtermine).
      It must be exposed to Assist.
  types:
    label: Waste types
    description: Waste types of interest as comma-separated name fragments, e.g. "Restabfall, Wertstoff" (general
      waste, recyclables). Empty means all.
jobs:
  abfuhr:
    label: Waste collection
    description: Reminder about tomorrow's waste collection
    task: Use calendar_events (calendar "{{calendar}}", from and to both tomorrow's date) to check whether any selected
      waste type is collected tomorrow. Use only its results. If nothing matches, importance 0 and empty spoken.
      Otherwise importance 1; spoken briefly names tomorrow's collection, e.g. "General waste is collected tomorrow.
      Remember to put the bin out."
---
# Waste collection

The calendar "{{calendar}}" contains this household's collection dates. Read it with `calendar_events` (calendar: "{{calendar}}") rather than guessing dates.

Waste types of interest: {{types}}
Mention collections of other types, such as a mobile hazardous-waste collection, only if the user explicitly asks.

- "When is general waste collected?": give the next matching date, including weekday and date; query a longer period (`to` four weeks ahead).
- If the next collection is today, you do not know whether it has already happened. Say it is today and, if it has not been collected yet, put the bin out quickly. Also give the following collection date.
- Give only dates returned by `calendar_events`. Do not extrapolate dates from collection intervals.
- "What's being collected this week?": give matching collections in the next seven days.
- Calendar names are long ("Restabfall (privat) 2-Rad 02-woechentl."); simply say "general waste" or "recyclables".
- If the user wants a reminder, use `reminder_set` to set one for the evening before.
