---
description: Delete an event from a calendar (“Cancel my doctor's appointment tomorrow”, “Delete the parent–teacher
  meeting”).
label: Cancel an appointment
target:
  fields:
    event:
      label: Event
      description: Appointment identifier from calendar_events, e.g. t3.
    all:
      label: Whole series
      description: For recurring appointments use "yes" only if the user explicitly wants the entire series cancelled;
        otherwise empty.
---
# Cancel an appointment

- First find it with `calendar_events`, using the requested period and search term ("tomorrow", "doctor").
- Exactly one match: enter its identifier as `event`. Several: briefly ask which. None: say so without further questions.
- Mira asks before deletion ("Cancel…?"). Complete with `thread_confirm` only after yes.
- For a recurring series, cancel only that occurrence unless the user explicitly requests the entire series.
