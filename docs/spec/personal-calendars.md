# A person's own calendars and lists – spec

Status 2026-12-21: steps 1 (the service), 2 (the integration) and 3 (the documents) built, not released. Scenarios: [personal-calendars.feature](personal-calendars.feature).
Builds on [Calendars and to-do lists](calendar.md) (Adding, Personal calendars) and
[To-dos with a due date](todo-due.md) (Which list). From issue #17 of the integration's repository.

## Goal

Today a person's **own calendar** is found by its name alone: the exposed calendar named like the person or like the
login of their Home Assistant user ([Calendar](calendar.md), Personal calendars); a person's **own to-do list** the
same way ([To-dos](todo-due.md), decision 1). That gives a person at most one calendar and one list, and it forces
renaming calendars that already have good names ("Arbeit", "Schule", a Google calendar). Many people keep two or more.

**A person's settings get the calendars and the to-do lists that are theirs**, several each. The personal briefing,
adding an appointment or a to-do, and every other use of "the person's own" take them. Without a choice the naming
convention stays as today.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | A setting or not (2026-12-21, maintainer) | **A setting per person**: `calendars` and `todo_lists`, each a list. This departs from "There is no setting for this" ([Calendar](calendar.md), Personal calendars): one calendar per person, found by its name, does not fit a household where people keep a private and a work or school calendar, and a default in the memory only names where to *write*, not which calendars the briefing reads |
| 2 | The convention beside a choice (2026-12-21, maintainer) | **A choice replaces the convention for that person**: who has chosen calendars has exactly those as their own, a calendar named like them is then no longer theirs. Per field: who has chosen calendars but no lists keeps the convention for lists (decided while specifying) |
| 3 | One calendar for several persons (2026-12-21, maintainer) | **Allowed**: a calendar may be chosen by several persons ("Anna & Ben"). It is the own calendar of each of them; for every other person it is another person's, as today. The same for lists |
| 4 | Adding with several own calendars and none named (2026-12-21, maintainer) | **Mira asks** among the person's own calendars, unless the memory names a default ("Mein Kalender ist Arbeit"), which the model passes as `calendar` as today. After the answer she offers to remember it, as today. With exactly one own calendar it is taken without asking, as today |
| 5 | To-do lists too (2026-12-21, maintainer) | **Yes, the same way**: `todo_lists` beside `calendars`, the same rules (decisions 2 to 4) for [Which list](todo-due.md) |
| 6 | How a choice names a calendar (2026-12-21) | **By its entity** (`calendar.anna_arbeit`, `todo.anna`), not by its name: a calendar renamed in Home Assistant stays chosen. The forms offer only exposed calendars and lists, showing their names |
| 7 | Who may set it (2026-12-21) | **An admin**, as the channels: a person choosing a calendar as their own makes it another person's for everyone else, so it is no setting of one's own (`PERSON_OWN_FIELDS` stays `accept_from`, `alone_is_me`) |
| 8 | A chosen calendar that is gone (2026-12-21) | A chosen calendar or list that no longer exists or is no longer exposed is left out of the person's own, with a log line where it is read, and the integration raises a repair naming the person and the entity, until it is exposed again or the choice is changed. The convention does **not** step in (decision 2): the person then has fewer own calendars, which the repair says |
| 9 | Several own calendars in a skill (2026-12-21) | `{{person_calendar}}` and `{{person_list}}` become the names of all the person's own, joined by ", " ("-" without one), so a skill's task names all of them. A Starlark tool's `mira.turn()` gets `calendars` and `lists` (lists of names) beside `calendar` and `list`, which stay the first of them for skills written before |

## Where it is set

- **With the integration** (Home Assistant's add-on or the integration's own setup): the person's settings, stored on
  the person entity's options (`options["mira"]`, `custom_components/mira/managed.py`), with the fields `calendars`
  and `todo_lists` beside `channels`, `accept_from`, `alone_is_me` and `voice_threshold`. They are set in the
  integration's options (step "Persons", a multiple entity selector each, only exposed `calendar.*` and `todo.*`) and
  on the panel's person cards (Persons list, a person's card), as the channels are. The integration sends them with the
  person to the service (`person_to_agent`), which writes them to `mira.yaml` as every person field.
- **Without the integration**: `persons.<key>.calendars` and `persons.<key>.todo_lists` in `mira.yaml`, set on the
  page's table of persons.

```yaml
persons:
  anna:
    entity: person.anna
    channels: [notify.mobile_app_anna]
    calendars: [calendar.anna_privat, calendar.anna_arbeit]   # her own; without it: the convention
    todo_lists: [todo.anna]
```

### The interface between the integration and the service

Both fields are optional both ways ([Versions](versions.md)):

- **A new integration and an older service**: the older service takes only the person fields it knows
  (`config.PersonFields`) and leaves the two out; its persons keep the convention. Nothing breaks; the choice takes
  effect once the service is updated. `MIN_SERVICE` is not raised.
- **An older integration and a new service**: no fields come, every person keeps the convention.
- `person_from_agent` gives the two back to the forms, empty when the service sends none.

## What it does, step by step

1. **A person's own calendars** (one function for every use, `cmd/mira`): for the person P,
   1. if P has `calendars`: those of them that are among the exposed calendars (`calendarList`, which Mira reads
      anyway for each use). One that is not is left out; where the person's own are listed (the `per_person` jobs,
      `mira.turn()`) with a log line `a chosen calendar or to-do list is not exposed; it is left out of the person's
      own` with the person and the entity (decision 8);
   2. else the convention as today: the exposed calendar named like P's login, else like P.
   The **owners of a calendar** are every person whose own calendars hold it by this rule: none, one or several
   (decision 3). The same for to-do lists with `todo_lists` and `todoLists`.
2. **Adding an appointment** ([Calendar](calendar.md), Adding; `calendarFor`) for P:
   1. a calendar named (`calendar`): it must be writable and either have no owner or have P among its owners;
   2. else, if P has exactly one own writable calendar: that one;
   3. if P has several own writable calendars: none is taken; the answer names P's own writable calendars and asks
      which (decision 4). The skill's prose offers to remember the answer, as today;
   4. else (P has none): the only writable calendar that has no owner;
   5. else none: the answer lists the writable calendars P may use and asks which.
   Mira's own code without a person (the mail calendar) may name any writable calendar, as today.
3. **Adding a to-do** ([To-dos](todo-due.md), Which list): the same order with P's own lists; the default in P's memory
   is passed by the model as `list`, as today.
4. **Cancelling and the check `calendar`** ([Calendar](calendar.md), "default"): "default" is P's own calendar when
   P has exactly one; with several it asks among them, as Adding does. Another person's is refused as today: a calendar
   whose owners do not include P.
5. **The personal briefing and every `per_person` skill schedule** (`reachablePeople`): each person gets all their own
   calendars and lists; `{{person_calendar}}` and `{{person_list}}` are their names joined by ", " (decision 9).
6. **The briefing on request** (`mira.turn()`, `turnSpeaker`, `skills/briefing/tools.star`): `briefing__tag` reads
   the day's events of every own calendar of the speaker (one `calendar_events` call each, as it reads each of the
   briefing's calendars today) and the due to-dos of every own list (one `todo_due` call each).
7. **The model is told** (decision 9, and the rule that what the code models the model is told): the briefing's
   prose and its `persoenlich` task (de, en, it) say "her own calendars" and "her own to-do lists" instead of "the
   calendar named like her"; the refusal of step 2.3 says that these are the person's own calendars and asks which;
   the descriptions of `calendar_create` and of the to-do skill's `list` say that a person may have several own
   calendars or lists and that Mira asks when none is named.
8. **The repair** (integration, decision 8): beside `sync_area_repairs`, in `_resend` (`__init__.py`: on a change of
   the exposure, a new entity, a change of the device registry) and after the person settings are saved
   (`save_settings`), the integration compares each person's chosen entities with the entity registry and the
   exposure. `_rooms_changed` also schedules `_resend` when a `calendar.*` or `todo.*` entity is removed or renamed
   (entity registry, action `remove` or `update` of its id). An entity that does not exist or is not exposed raises the
   repair `person_list_missing_<person entity>` (one per person, naming the entities, with the next click: expose it
   again under Settings → Voice assistants → Expose, or change the person's calendars); open repairs no longer wanted
   are deleted, as `sync_area_repairs` does.

### What it costs

Nothing new is fetched. `calendarList` and `todoLists` (one state read each, filtered to the domain) run for each use
already; the owners are found in memory over the persons and their choices, which grows with persons × chosen
entities (a household: a few dozen comparisons). `briefing__tag` makes one `calendar_events` call more for every
further own calendar and one `todo_due` call more for every further own list of the speaker; they run one after the
other, as today's reads do. The integration's check of step 8 reads the entity registry and the exposure in memory; it runs with the debounced
`_resend`, so a burst of changes checks once.

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| A chosen calendar or list is not exposed or no longer exists | it is left out of the person's own; the convention does not step in | a log line where it is read (step 1.1); the repair of step 8 |
| The calendars or lists cannot be read (Home Assistant away) | as today: the use fails with the error of `calendarList` or `todoLists` | as today: the caller's error, the briefing names its source as not readable |
| A form or the page sends an entry that is no `calendar.*` (in `calendars`) or no `todo.*` (in `todo_lists`) | nothing is stored | the form's error naming the entry, as for a channel that is no `notify.*` (`normalize_person`) |
| The service is older than the integration | the fields are not taken; the persons keep the convention | nobody: the choice takes effect after the update (see the interface above) |
| Adding with several own calendars and none named | nothing is entered | the answer asks which of P's own calendars (step 2.3) |

## Example dialogues

Anna has chosen "Anna privat" and "Anna Arbeit"; Ben has chosen nothing and has the calendar "Ben" by the convention;
"Anna & Ben" is chosen by both.

- **Adding, none named**: Anna: "Trag mir morgen um zehn Zahnarzt ein." – Mira: "In welchen Kalender – Anna privat
  oder Anna Arbeit?" – Anna: "Privat." – Mira enters it and offers: "Soll ich mir merken, dass Termine in Anna privat
  kommen?"
- **Adding with the memory's default**: Anna has said "Mein Kalender ist Anna privat". Anna: "Trag mir Freitag Yoga
  ein." – entered in "Anna privat", no question.
- **Adding to a shared one**: Ben: "Trag in Anna & Ben Samstag Kino ein." – entered: Ben is one of its owners.
- **Refused**: Ben: "Trag in Anna Arbeit Montag Meeting ein." – Mira: "In Anna Arbeit kann ich für dich nichts
  eintragen. Möglich: Ben, Anna & Ben, Familie."
- **Briefing**: Anna's personal morning briefing names the appointments of "Anna privat", "Anna Arbeit" and
  "Anna & Ben", and the due to-dos of her own lists.

## Steps

1. **The service** (minor version): `config.Person` gets `calendars` and `todo_lists`; one function gives a person's
   own calendars and lists and a calendar's owners (step 1), used by `calendarFor`, the to-do list rule, the check
   `calendar`, `reachablePeople` and `turnSpeaker`; `{{person_calendar}}`, `{{person_list}}` and `mira.turn()` as
   decision 9; `briefing__tag` reads every own calendar and list; the texts for the model (step 7); the page's table
   of persons and `mira.example.yaml` for a setup without the integration. Scenarios OK-01 to OK-09. Built
   2026-12-21 (`cmd/mira/owned.go`); the page's person cards show the two fields with the integration too.
2. **The integration** (minor version, released with the service): the two fields in `PERSON_FIELDS`,
   `normalize_person`, `person_to_agent` and `person_from_agent`; the options step "Persons" and the panel's person
   cards; the repair of step 8. Scenarios OK-10 to OK-12. Built 2026-12-21 (`managed.py`: `PERSON_OWN`,
   `own_choices`, `sync_own_repairs`; tests in `tests/ha/test_personal_calendars.py`). A field a form leaves out
   stays as it was (`PERSON_KEPT`, so an older panel does not clear the choice); the options form, which shows both,
   clears a selector left empty.
3. **Documents**: the guide (de, en) on persons and calendars, [Calendar](calendar.md) (Personal calendars) and
   [To-dos](todo-due.md) (decision 1) point here; the glossary's "own calendar" and "to-do list".
