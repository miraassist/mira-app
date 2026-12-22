# A person's own calendars and lists – spec

Status 2026-12-22: steps 1 (the service), 2 (the integration) and 3 (the documents) built, not released; step 4 (who reads which calendars and lists) built 2026-12-22, not released. Scenarios: [personal-calendars.feature](personal-calendars.feature).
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

## Who reads which calendars and lists (decided 2026-12-22)

Until now a person's own calendar was kept from the others only where `calendar_events` read without a calendar
named and the speaker was known ([Day overview](day-overview.md), decision 2); a calendar named was read for anyone
("Was hat Elke morgen?"), and `todo_due` and `list_walk` read any list by its name, `list_walk` also checking its
items. The maintainer's rule, written into each spec it touches rather than into one of its own: **my calendar and
my to-do list may be seen by me only; what one may see, one may change.** It is the rule Mira lays over Home
Assistant by the speaker's voice; who goes another way is not covered.

| # | Question | Decision |
|---|---|---|
| 10 | Reading (maintainer) | A person's own calendar or list (step 1: chosen, else the convention; "Pakete <login or name>" stays the person's, as [Day overview](day-overview.md) found it) is read only for its owners. **Naming it no longer opens it**: [Day overview](day-overview.md), decision 2 falls. A calendar or list without an owner is the house's and read for anyone, as today |
| 11 | Changing | **Seeing is changing**: adding, cancelling and checking an item follow the same owners (adding did already, step 2) |
| 12 | Who is asking | The turn's person: a recognised speaker, the person's own chat, alone at home. A background run asks as its owner ([Scheduled jobs](scheduled-jobs.md), a job's owner): a person reads theirs, `alle` reads every calendar and list; a run without an owner reads the house's only. Mira's own code without a person (the mail calendar) keeps naming any calendar, as today |
| 13 | Without speaker recognition (maintainer, 1A) | **No exception**: an own calendar or list is reached by voice only where Mira knows the person anyway (alone at home); in the person's own chat always; for a voice Mira does not know, only the house's. The person's settings say it in one sentence under the two fields (maintainer, A): "Per Sprache nur mit Stimmerkennung; im eigenen Chat immer." (en: "By voice only with voice recognition; in your own chat always."). Where nobody has chosen own calendars and no calendar is named like a person, every calendar is the house's and nothing changes |
| 14 | A calendar named in a skill's setting (the briefing's `kalender`) | The same rule: an own calendar named there is read only for its owners; for the house's briefing it is left out. The setting is for the house's calendars (the waste, a family calendar) |
| 15 | Home Assistant's own tools | Not covered: Home Assistant's `todo__get_items` (read-only, served to the model over its MCP server) reads any exposed list. Mira cannot stop it; the guide names the limit. Mira does not use Home Assistant's `calendar_get_events` ([Calendar](calendar.md), Reading) |

### What it does, step by step

1. **The asker** (decision 12) comes with the tool's invocation (`tools.Invocation` `Person`), as for adding; a
   background run sets its owner there; `alle` is a flag of the invocation, not a person.
2. **`calendar_events`**: with `calendar` named, a calendar that has owners and not the asker among them is not read;
   the answer names the calendars the asker may read (as adding does). Without `calendar`: the house's calendars and
   the asker's own (the filter of day-overview decision 2, now by the owners of step 1 for every asker, the unknown
   one included: then only the house's).
3. **`todo_due`** and **`list_walk`** ([To-dos](todo-due.md), [Going through a list](list-walk.md)): a list named
   that has owners and not the asker among them is refused, as `calendar_events` refuses; `list_walk` cannot check its
   items then. (`todo_due` always names its list.)
4. **Cancelling** (`termin-absagen`, the check `calendar`): as today, another person's calendar is refused (step 4
   above), now also for an unknown asker.
5. **The briefing** (`briefing__tag`, the jobs): reads through `calendar_events` and `todo_due` with the asker of the
   turn or the job's owner; a calendar of the setting `kalender` follows step 2 (decision 14).
6. **What the model is told** (in the same step): the descriptions of `calendar_events`, `todo_due` and `list_walk`
   say that a person's own calendars and lists are read only for that person, also when named, and that for a voice
   Mira does not know only the house's are read; a refused name answers with the calendars or lists the asker may use,
   without saying what the refused one holds.
7. **The person's settings**: the sentence of decision 13, always shown (a short text, not depending on whether
   speaker recognition is set up): on the page under the two fields of a person's card (also the panel's) and under
   the table of persons; in the integration's options step "Persons" in its description, because Home Assistant
   gives the fields of a person's section no text of their own (their keys are the persons').

### What it costs

Nothing new is fetched: the owners come from the persons and `calendarList`/`todoLists`, which every use reads
already (step 1). A refused name costs no read of the calendar. A job with owner `alle` reads what it names, as
today.

### Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| A calendar or list named that belongs to others | not read, not changed | the tool's answer names what the asker may use; no log line (it is the rule, not a fault) |
| A calendar of the setting `kalender` that belongs to others, in a run for the house or another person | left out of that run | a log line where the briefing reads, naming the calendar and that it is a person's own (the setting holds a calendar the house's briefing may not read) |
| The persons or the calendars cannot be read | as today: the use fails with the error of `calendarList` or `todoLists` | the caller's error |

### Example dialogues

Anna has "Anna privat" and "Anna Arbeit"; "Familie" has no owner; Anna and Ben are at home; speaker recognition knows
both, unless said otherwise.

- **Another person's calendar, named**: Ben: "Was hat Anna morgen?" – Mira: "In Annas Kalender kann ich für dich
  nicht schauen. Im Familienkalender steht morgen …"
- **An unknown voice**: a guest: "Was steht morgen an?" – Mira reads "Familie" only.
- **Alone at home, no speaker recognition**: Anna, alone at home: "Was steht morgen an?" – her own and "Familie".
- **Own chat**: Anna in her chat: "Was steht morgen in Anna Arbeit?" – read.
- **Checking another's list**: Ben: "Geh mit mir Annas Einkaufsliste durch." – Mira: "Annas Liste kann ich mit dir
  nicht durchgehen. Möglich: Einkauf, Ben."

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
4. **Who reads which calendars and lists** (decided 2026-12-22, decisions 10 to 15): the asker of every read (the
   turn's person, the job's owner, `alle`); `calendar_events`, `todo_due`, `list_walk` and cancelling by the owners;
   the briefing's setting; the descriptions; the sentence in the person's settings (service page and integration).
   Scenarios OK-13 to OK-18 (OK-18 also in pytest in the integration's repository). **Fails:** as in the table above.
   Built 2026-12-22: `calendar.Query.All` and the refusal `readNotThat`; `todo` `mayRead`; `mira.turn()`'s `foreign`
   (the briefing drops a refused calendar of its setting); a task's calendar (`Upcoming`) is Mira's own code and reads
   with `All`. The integration names the sentence in the options step's description (step 7).
