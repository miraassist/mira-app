# Quiet mode per room – spec

Status 2026-12-20: steps 1 to 4 built (service 0.56.0 and the integration that names it, `ROOM_QUIET_SERVICE`); step 4 with [the room receiver](room-receiver.md). Scenarios: [room-quiet.feature](room-quiet.feature). Builds on the
house's quiet mode (`switch.mira_quiet_mode`, `PUT /v1/quiet_mode`), the quiet hours (`notifier.quiet_hours`), the
ring at night ([Messages](messages.md), The ring at night) and the rooms ([Rooms with several satellites](satellites-rooms.md)).
From issue #14 of the integration's repository, point 3; goes with [Messages to rooms, floors and labelled areas](room-receiver.md).

## Goal

The quiet mode silences the whole house: when one person goes to bed, nobody else gets announcements either. A **room**
gets a quiet mode of its own, a switch in Home Assistant that automations drive with whatever they know (a bed
sensor, a sleep mode, a schedule helper). One person's bedtime then silences only their part of the house.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | What it is (2026-12-20, maintainer) | **A switch per room** in Home Assistant, as the house's quiet mode is one. Its state is kept by the Mira service, per room |
| 2 | What a room in quiet mode does (2026-12-20) | It behaves as the house does in quiet hours, for that room only: the table below. Other rooms notice nothing |
| 3 | Its area (2026-12-20) | The integration puts each room's switch into the room's area **once, when it creates it**, by the area's id in the entity registry (not `suggested_area`, which goes by name and makes a missing area). The user may move it afterwards; which room it silences stays the room it was made for (its unique id) |
| 4 | Several rooms at once (2026-12-20) | `switch.turn_on` aimed at a floor or a label would switch **every** switch there, a socket too. So the integration offers an entity action **`mira.set_quiet`** (field `quiet`, on or off): its target (entities, areas, floors, labels) reaches only Mira's quiet switches, as Home Assistant resolves the target of an entity action to the integration's own entities. The house's switch takes it too |
| 5 | Not an entity category (2026-12-20) | The switches have no `entity_category`: Home Assistant leaves entities with one out when it resolves an area, a floor or a label (`helpers/target.py`, `primary_entities_only`) |
| 6 | Where the state lives (2026-12-20) | In Mira's database, one key per room (`quiet_mode:<area>` in `kv`); it outlives a restart. The status names the rooms in quiet mode (`quiet_rooms`, a list of area ids, new and optional) |
| 7 | Quiet hours per room by times, or bound to an entity (issue #14) | **Not built**: an automation switches the room's quiet mode at its times or on its entity's change; Mira does not rebuild Home Assistant's triggers |
| 8 | A room that goes away (2026-12-20) | Its switch is removed with it (the integration's rooms); the service drops the room's key when the rooms it is sent no longer have it, with a log line |

### A room in quiet mode

| | In the room | As |
|---|---|---|
| announcement on entering, the morning announcement | none; the messages wait | the house in quiet hours |
| the afterword ("Übrigens: …") | none | the house in quiet hours |
| the ring | dimmed and steady | the ring at night ([Messages](messages.md)) |
| an urgent message | announced all the same | the house in quiet hours and in quiet mode |
| a reminder due in the room | sent privately, not spoken | the house's quiet mode |
| a turn ("Wie spät ist es?") | answered as always: who asks wants an answer | |
| alarms, timers, music, the radio | not touched | |
| a message to this room ([room receiver](room-receiver.md)) | waits until the quiet mode ends | |
| other rooms | as without it; a message to the house is announced there | |

When the quiet mode of the room ends, the next motion there announces what waits, as after quiet hours; the ring
returns to its style at the next minute's round.

## What it does, step by step

1. **The integration** makes one switch per room it knows (the areas of its satellites), named "Ruhemodus <Raum>" /
   "Quiet mode <room>" / "Modalità silenziosa <stanza>", and puts it into the room's area (decision 3). It reads the
   state from the status (`quiet_rooms`).
2. **Switching** (the switch itself or `mira.set_quiet`): the integration calls `PUT /v1/rooms/{area}/quiet_mode`
   with `{"enabled": true|false}` (right `quiet_mode.set`, as the house's); the service writes the key and answers with
   the new state; the integration refreshes its status.
3. **The notifier** reads a room's key where it reads the house's quiet mode today (on motion, at a reminder) and in
   the minute's round for the ring and the afterword.

## What it costs

| Step | Does | Costs | Waits? |
|---|---|---|---|
| switching | one call to the service, one database write | one HTTP request; a status refresh after it | the automation, milliseconds |
| on motion, a reminder | one more database read (the room's key) | one `kv` read | no turn |
| the minute's round | the keys of the rooms with an indicator | one `kv` read per such room | no turn |
| the integration | one switch per room | one entity per room; one entity registry write per new switch | no one |

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| The key cannot be written | `500`, the state stays | the switch's or the action's error |
| The key cannot be read on motion or at a reminder | nothing is announced there now (errs towards quiet); the reminder is retried as a failed delivery | the error of the motion's handling, as for the house's quiet mode today; log line with the room |
| The key cannot be read in the minute's round | the ring keeps what it showed; tried again at the next round | log line with the room and the error |
| `PUT` for an area that is no room | `404` | the switch's or the action's error naming the area |
| The service is older than the one with the route (an older one answers `404`) | the integration makes no room switches; `mira.set_quiet` on a room's switch fails | a log line of the integration naming the service version needed, once; the action's error |
| The area of a new switch cannot be set | the switch stays without an area; it still works by its entity id | a log warning of the integration with the switch and the error |
| `mira.set_quiet` aimed at an area, floor or label without Mira's switches | Home Assistant calls nothing (its rule for entity actions) | the automation's trace shows no entity |

## Steps

1. **The service**: the key per room, `PUT /v1/rooms/{area}/quiet_mode`, `quiet_rooms` in the status, the notifier's
   places (the table A room in quiet mode), the key dropped with its room, the error lines. RQ-01 to RQ-05, RQ-07 and
   RQ-08 in Go. Built 2026-12-20. A room is an area with a satellite (`satellites` in `mira.yaml`); on motion the
   room's key is read before the house's, so a failed read names the room. The model reads no quiet mode (neither
   the house's nor a room's), so no instruction changes.
2. **The integration**: the switch per room, its area once, `mira.set_quiet` as an entity action, texts in German,
   English and Italian, the check of the service version. RQ-09 to RQ-12 in pytest (`tests/ha/test_room_quiet.py`
   in miraassist/mira; it runs Home Assistant's own target resolution for floors, areas and labels). Built
   2026-12-20. "Once" is kept in the switch's entity registry options (`area_set`).
3. **The guide**: a paragraph (both languages) with a made-up example of a bedtime automation for a floor; the
   glossary's rows "quiet mode" and "quiet hours". Built 2026-12-20.
4. **With the room receiver** ([Messages to rooms, floors and labelled areas](room-receiver.md)): a message to a room
   in quiet mode waits until the quiet mode ends. RQ-06 in Go, built with the room receiver (found building
   step 1: messages to rooms do not exist yet). Built 2026-12-20: nothing new was needed; a room in quiet mode
   announces nothing, and a due message to a part of the house is spoken only in its rooms not in quiet mode.
