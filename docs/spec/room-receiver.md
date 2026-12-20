# Messages to rooms, floors and labelled areas – spec

Status 2026-12-20: specified, nothing built. Scenarios: [room-receiver.feature](room-receiver.feature). Builds on
[Messages](messages.md) (the receiver, the kinds, who sees which open messages) and
[Rooms with several satellites](satellites-rooms.md). From issue #13 of the integration's repository.

## Goal

A message to the house is announced in every room; a message to a person goes to that person's channels and is spoken
only where the person counts as there. In a house shared by two households, or with people living on different floors,
many messages concern one part of the house (the washing machine of one flat, the heating of the top floor): the house
is too coarse, a person too narrow and meant for privacy. A **part of the house** becomes a receiver between the two:
a room, a floor, or the areas Home Assistant marks with one label ("Wohnung oben").

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | What a part of the house is (2026-12-20, maintainer) | A **receiver** of its own, beside the person and the house; not a filter on messages to the house. So the rule "one unheard message per kind and receiver" ([Messages](messages.md), decision 3) holds unchanged, and nothing has to filter the entries of one message by rooms |
| 2 | When it is the receiver (2026-12-20, maintainer) | **Only when it is named**: by the automation (`mira.send_message`, `mira.assess`), by the task, or in conversation ("Sag in der Küche …"). Without a name the receiver stays as today. Mira never derives a room herself (not from the area of the device that triggered an automation: the washing machine stands in the cellar, its message concerns a flat) |
| 3 | Where else such a message is seen (2026-12-20, maintainer) | **Only in its rooms**: the announcement, the ring and the screen, the afterword ("Übrigens"), `messages_read` and `messages_list`, the line "Wartet noch" in a turn at a satellite of one of its rooms. Not in a person's own chat (Telegram), not elsewhere (a turn without a room, an agent's run). A part of the house is a border for the rest of it |
| 4 | An important one nobody heard (2026-12-20, maintainer) | **It stays in its rooms**: no private route (not over the persons' channels, not by phone). It waits until heard or expired, as a message to the house waits for a room. An urgent one is announced at once in its rooms, also in quiet hours |
| 5 | Exactly one place, and which (2026-12-20, maintainer) | A message names **one** place: a room (`area`), a floor (`floor`) or a label of Home Assistant's areas (`label`: every area that carries it). No lists: several rooms that belong together are grouped in Home Assistant, by a floor or by a label on their areas, not in Mira. Mira does not rebuild that grouping |
| 6 | Which rooms a place has (2026-12-20) | A room is an area with a satellite ([Glossary](../glossary.md)). A place's rooms: the room itself; the rooms on the floor; the rooms whose area carries the label. A place without a room cannot be a receiver: nobody would hear the message. Heard in one of its rooms, the message is heard for all of them, as a message to the house is |
| 7 | How it is stored (2026-12-20, maintainer) | In the column `messages.receiver`, as today a text, with the prefix the threads' places use (`threads.place`): `house`, a person's key, `area:<id>`, `floor:<id>`, `label:<id>`. One place, no list; no new column, no migration. In the code the store gives a **typed receiver** (`store.Receiver{Kind, ID}`, the kinds house, person, area, floor, label) instead of the text, so no reader compares texts, and a reader that does not handle the new kinds does not pass review unseen |
| 8 | Floors and labels (2026-12-20) | The message keeps the floor or the label; which rooms carry it the notifier knows from Home Assistant's area registry, read at its start (each area's `floor_id` and `labels`), with the names of floors and labels from their registries. An area moved to another floor, or a label added or taken off, counts from the notifier's next start (any change of the rooms or of the configuration, or the service's start) |
| 9 | Which kinds (2026-12-20) | `simple`, `urgent` and `reminder` (a delivery time) may go to a place. `private` and `confidential` are for one person and are refused with a place. The kinds Mira's code makes (answering machine, found devices, inbox, replies) keep their receivers |
| 10 | The fields of the actions (2026-12-20) | `area`, `floor` and `label` in `mira.send_message` and `mira.assess`, at most one of them (Home Assistant's area, floor and label selectors, one each). `mira.check`'s `areas` and `floors` keep their meaning (what is checked); a place as its receiver is not part of this spec |
| 11 | `notify.mira_*` (2026-12-20) | No notify entity per place: the house and each person keep theirs. A message to a place needs `mira.send_message` |

## What changes, step by step

### Sending

1. **From an automation**: `mira.send_message` with one of `area`, `floor`, `label` and no `receiver`, or
   `receiver: house`. The integration passes it on in `POST /v1/messages`; the service checks it (decisions 6, 9),
   makes the receiver (decision 7) and puts the message as today.
2. **From a task**: `mira.assess` with one of the three passes it on; the message the task's verdict makes gets that
   receiver. `mira.decide` does not send a message of its own and is not part.
3. **A task made in conversation** ("Achte auf die Waschmaschine und sag oben Bescheid"): the model that writes the
   automation sets `area`, `floor` or `label` of `mira.assess` when the user names a room, a floor or a labelled part
   of the house. The task drafting's instruction names the fields ([Tasks](tasks.md)).
4. **In conversation** ("Sag in der Küche, dass das Essen fertig ist", "Hinterlass fürs Obergeschoss: …", "Sag der
   Wohnung oben …"): the tool `message_send` takes in `to` the name of a room, a floor or a label besides `house` and
   a person. Order when names are the same: a person, a room, a floor, a label. Its description says when: only when
   the user names the place; "Sag allen" stays the house, "Sag Anna" a person.

### Delivering (the notifier)

| Place | A message to the house (today) | A message to a part of the house (new) |
|---|---|---|
| announcement on entering, the morning announcement | every room set to announce | only its rooms |
| the ring, the screen | every room | only its rooms |
| the afterword ("Übrigens: …") | a turn in any room | a turn in one of its rooms |
| `messages_read`, `messages_list`, "Wartet noch" at a satellite | every room | only its rooms |
| a person's own chat (Telegram) | listed | **not listed** (decision 3) |
| elsewhere (no room, an agent's run) | listed | **not listed** |
| important and not heard by `notifier.escalate_to_telegram` | sent over every person's channel | **stays waiting** (decision 4) |
| urgent (`notifier.urgent`) | at once, also in quiet hours: privately to everyone, on every satellite, and with Mira FRITZ!Box's line a call ([Calls for urgent messages](urgent-calls.md)) | at once in its rooms, also in quiet hours; **nothing private, no call** (decision 4) |
| own room (`notifier.own_message_hold`) | held in the room it was left in | the same rule, within its rooms |

Each place in the code that today reads "not the house, so a person" handles the typed receiver's kinds (decision 7):
the notifier's route (`route`), the private sending (`sendPrivate`), the ring's choice (`indicate.go`), the chat's view
(`forReceiver`), `messages_list`, the line "Wartet noch", the language of a message (`forMessage`: the language of the
room, of a floor's or label's first room by name), and the readers outside the notifier (tools, tasks, deadlines,
alarms).

### What the model is told

- `message_send`: the field `to` names rooms, floors and labels, and when to use them (step 4 above).
- `messages_read` and the announcement's wording: a message to a part of the house is worded like one to the house;
  it carries no extra line (the room hears it, so it is for them).
- The task drafting: the fields `area`, `floor` and `label` of `mira.assess` (step 3 above).

## What it costs

| Step | Does | Costs | Waits? |
|---|---|---|---|
| sending to a place | checks it against the rooms the notifier knows, writes the message | no call to Home Assistant; one database write, as today | the caller, milliseconds |
| the notifier's start | reads Home Assistant's area, floor and label registries | three WebSocket calls (`config/area_registry/list`, `config/floor_registry/list`, `config/label_registry/list`) per start; grow with the number of areas, floors and labels (a few hundred bytes each) | no turn |
| delivering | as today, with the receiver compared to the room | nothing new | as today |
| `message_send` with a place's name | finds the name among the persons, rooms, floors and labels the notifier read | no call | the turn, milliseconds |

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| A place without a room (an area without a satellite, a floor or a label on no room's area) | refused, nothing is stored | the caller's error naming the place ("Garten has no satellite; nobody would hear it"); in conversation the model says so |
| A place Home Assistant does not know | refused | the caller's error naming it |
| More than one of `area`, `floor`, `label`; one of them with a person as `receiver`; one with `confidentiality: confidential` | refused (decisions 5, 9) | the caller's error naming the conflict |
| `message_send` gets a name that is no person and no place | refused, as an unknown receiver today | the model, from the tool's answer naming the name |
| The integration's service is older than the one that knows places as receivers (an older service would read past the fields and announce in the whole house) | the integration refuses the action before sending | the action's error naming the service version needed; no message |
| A registry cannot be read at the notifier's start | the notifier starts; messages to floors and labels find no room and wait; messages to rooms are delivered; names of floors and labels are unknown to `message_send` | log warning `could not read the floors and labels of the rooms; their messages wait` with the registry and the error; read again at the next start |
| A waiting message names a place that has no room any more (a satellite removed, an area moved, a label taken off) | it waits until its expiry | log warning at the notifier's start naming the message and its receiver |
| The store reads a receiver text it does not know (a prefix of a newer service, a damaged row) | the message is left out of every delivery and list | log warning naming the message and the text's start, once per read |

## Steps

1. **The receiver in the service**: the typed receiver in the store and its readers (decision 7), the checks
   (decisions 6, 9), `POST /v1/messages` and the task's verdict with `area`, `floor`, `label`, the notifier's places
   (the table above), the registries at its start, the error lines. RE-01 to RE-10 in Go.
   **Fails:** as the table Errors says, each with its test.
2. **In conversation**: `message_send` with a place's name, its description; the task drafting's instruction.
   RE-11, RE-12 in Go; an eval scenario each for "Sag in der Küche …" and for a task with "sag oben Bescheid" (RE-13,
   RE-14).
3. **The integration**: the fields `area`, `floor` and `label` of `mira.send_message` and `mira.assess` (selectors,
   texts in German, English and Italian), passed on; refused with a service older than step 1's release. RE-15, RE-16
   in pytest.
4. **The guide**: a paragraph in the messages' chapter (both languages) with a made-up example, also how to put a
   label on the areas of a flat; the glossary's row "receiver".

## Open

1. A place as the receiver of `mira.check` (decision 10).
