---
description: 'Collection dates from the waste calendar: when each type of waste will be collected, with
  a reminder the evening before.'
chapter: '## Skills: the waste collection, for example'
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
