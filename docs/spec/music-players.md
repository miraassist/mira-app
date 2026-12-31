# Music with Music Assistant – spec

Status 2026-12-10: steps 1, 2 and 4 to 10 built and released in 0.29.0, step 11 (decision 50, "hier" is the device the user speaks to) in 0.43.0 (on live, seen 2026-12-10), step 12 (one tool for every volume, decisions 51 to 55) in 0.43.2; step 3, the run on live, is open; step 5 (radio) tried on the test HA; step 8 (ducking): its setting back changed after live (decision 35), the players that lower themselves recognised by their manufacturer (decision 39), not run end to end on the test HA. Steps 13 and 14 (decisions 56 to 58, after live 2026-12-10) built 2026-12-10, row T2 tried on the test HA, on live (local build); not released. Steps 15 and 16 (`music_play`, decisions 59 to 62, after live 2026-12-12): row P3 tried on the test HA, built 2026-12-12, on live (local build). Step 17 (by name in one call, decisions 63 to 66, after live 2026-12-12) built 2026-12-12. Steps 18 and 19 (a stopped player as the source, podcasts by type, decisions 67 and 68, after live 2026-12-19): rows I1, I2, N7, N8 tried on the test HA, built 2026-12-19, not released. Step 20 (a part of an item through Music Assistant's interface, decisions 69 to 76) built 2026-12-19, not released. Step 21 (a device without a player of its own, decision 78) built 2026-12-27, not released. Step 22 (a volume while nothing plays is the satellite's speaker, decision 79) built 2026-12-30, not released. Scenarios: [music-players.feature](music-players.feature).

## Goal

Music is played with Home Assistant's own tools `media_player__search_media` and `media_player__play_media`. They
work only with a player that can search and play from Music Assistant. The model does not know which players those
are: Home Assistant's house structure names every exposed player with its area, not the integration it comes from.
Seen on live (2026-11-20): "Spiel die Musik in der Küche" went first to "Show Küche Speaker", which is no Music
Assistant player, and failed ("No entities supported the required features"); only the second call reached the
kitchen's Music Assistant player.

Part 1: Mira tells the model which exposed players are Music Assistant's, per area, so that it picks one of them for
music. Part 2: "Nimm die Musik mit in die Küche" moves what plays, with its queue and position, to another room;
today Mira can only pause and start the artist anew elsewhere (seen on live 2026-11-20: another song). Further ideas
(grouping rooms, queueing, more of the same, favourites, announcements that lower the music) come later, each with
its own decision.

## The building blocks it hangs on

- **The house structure** (`internal/ha/structure`): Mira reads Home Assistant's registries (areas, devices,
  entities) and keeps a snapshot; an entity's row has its integration (`platform`). It is rebuilt when the
  registries or the exposure change ([Context](context.md), 1.3).
- **Layer 1 of the prompt**, the system message ([Context](context.md), 1): rules, Home Assistant's house structure,
  the house profile. It is the shared prefix of every channel; it changes only when the house changes.

## Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | What Mira adds | Which exposed players come from Music Assistant, per area, as a section of layer 1 after Home Assistant's house structure; with one sentence that music is played on one of them (A) |
| 2 | A default player per room | Not part of it: where an area has several Music Assistant players the model picks one, or the user names it. Asking back is not wanted |
| 3 | Not chosen | Mira rewriting a call to another player (a silent intervention); only an instruction "name the area, not a player" (fails in an area with several players) |

## What it does

- **Which players:** the entities of the domain `media_player` whose registry row has `platform: music_assistant`,
  exposed to Assist, not disabled. A player of another integration (the speaker of a satellite, a TV) and one not
  exposed are not named: the model could not play on it with Home Assistant's tools anyway.
- **The section**, in the language of the turn, after the house structure and before the house profile:

  ```
  ## Musik (Music Assistant)
  Musik und Radiosender spielst du mit media_player__search_media und music_play nur auf diesen Playern, mit ihrem
  Namen; music_play spielt die Ergebnisse der Suche. Andere Lautsprecher können keine Musik aus Music Assistant
  spielen.
  - Wohnzimmer: Onkyo, Wohnzimmer
  - Küche: Küche
  - ohne Bereich: CarPlay
  ```

  A player's name is the one Home Assistant shows (its label, as in the house structure); the areas in the order of
  their names, the players within an area too. Without any such player the section is not there.
- **When it changes:** it is part of the shared prefix and changes only with the house structure: a Music Assistant
  player added, removed, renamed, moved to another area, exposed or no longer exposed. Then the prefix hash changes as
  for any change of the house; otherwise not.

## What the model is told

The section is the instruction itself ("What the code models, the model is told"): it says which players play music
and that the others cannot.

## Part 2: taking the music along (`music_move`)

### Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 4 | Where the tool comes from | A tool of Mira's own, as `radio_play`, offered in every turn while Home Assistant has an exposed Music Assistant player (1A). Not chosen: a script of a skill `musik`, which the model would open first |
| 5 | Where the music comes from | Mira finds it herself: the Music Assistant player that plays; with several, the one in the area the user speaks in; otherwise the tool names them and the model asks (2A). Not chosen: leaving it to Music Assistant ("the first playing player") |
| 6 | Where it goes | A room or a player: a room with one Music Assistant player is that player; with several the model names one (3A), knowing them from part 1 |
| 49 | A word that is both a player's name and an area's (added 2026-11-20 after live) | Where a tool looks for the player that plays (`music_move`'s `from`, the `player` of `music_queue`, `music_more` and `music_seek`), the word stands for both: the named player and all players of that area are the candidates, and among them the one that plays is taken as in step 3. Where music goes (`music_move`'s `to`, the players `music_group` adds or takes out), a name wins over an area as before. Reason, seen on live: "Spring zehn Sekunden vor" in the living room, the model called `music_seek` with `player` "Wohnzimmer"; a Music Assistant player named "Wohnzimmer" (an Echo Dot, idle) is in the area Wohnzimmer beside the Onkyo, which played. The name won, only the idle Dot was a candidate, and the tool answered that no music plays there (the maintainer) |
| 50 | "Hier", "auf diesem Gerät" (added 2026-11-29 after live) | The player of the device the user speaks to, never the room: a room is said by its name ("spiel im Wohnzimmer weiter"). The model leaves `to` out for it. That device's own Music Assistant player is found from Home Assistant's device registry: a Music Assistant player on the same device, else the one whose device has the same name as the integration gave it (not the name a user gave it), the same manufacturer and the same model (1A); Home Assistant links the two devices in no other way. Without exactly one such player (a phone, a device without one, a turn without a device, two that match), nothing moves: the tool says so and names the players of the turn's area, else all, and the model asks (2A). Only for `music_move` for now (3B). Reason, seen on live: "Spiele die Musik hier weiter" at an Echo Dot in the living room; the model passed the room, a player named "Wohnzimmer" (another Echo of that room) won by its name, and the speaker behind the user played (the maintainer) |
| 56 | The room the user speaks in, as `to` (added 2026-12-10 after live) | Mira, not the model, keeps "hier" to the device (1A): when `to` is the area of the turn (its name or alias), or the name of a player named like that area (decision 49's case), and the turn's device has its own player as decision 50 finds it, that player is the target. A player with a name of its own in the same room ("auf dem Onkyo") stays the target, and so does a room the user does not speak in. Without a player of the device, `to` is taken as before. Reason, seen on live (2026-12-10 08:04): "Bitte Musik hier weiter abspielen" and "Bitte die Musik hierher transferieren" at the Dot 2 in the living room; the music went twice to the player named "Wohnzimmer" (another Echo of that room, unavailable since 2026-12-05), not to the Dot 2's own player. That the model passed "Wohnzimmer" is an assumption: without `to` the tool would have taken the Dot 2's player, and the arguments were not logged (the maintainer: "Hier ist hier und nicht irgendwo im Raum") |
| 57 | A target that is not there (added 2026-12-10 after live) | Never a target (2B): a player whose state is `unavailable`, or that Home Assistant does not report, is not moved to. Named, the tool says it is not reachable and names the players of the turn's area that are there; within an area, it is left out before the area's players are counted (decision 6). Nothing moves. Reason, seen on live (2026-12-10): `music_assistant.transfer_queue` to an unavailable player succeeded in 9 ms, the source played on, and the tool said the music was moved; Home Assistant does not refuse such a move, as this part assumed until then |
| 78 | A device without a player of its own (added 2026-12-27, issue #25; the maintainer) | Without `to` (`music_move`) or `player` (`music_play`), the only Music Assistant player of the turn's area that is there (decision 57) is the target. "Hier" stays the device as soon as it has its own player, also when that one is not reachable. None or several there, or a turn without an area: Mira asks as decision 50 says. Changes decisions 50 (2A) and 60. Reason: a self-built ESPHome satellite without a player, a single Music Assistant player in its room, and Mira asked for the only possible answer; the room as `player` took that player already. Not chosen: a setting for the music player of a satellite |
| 58 | When the tool says "moved" (added 2026-12-10 after live) | Only when the target reports `playing` after the call (2B); the action's success alone is no longer the result. Without that signal within the bound of step 6, the tool says the move was asked for but the target has not started playing, and the model tells the user. Replaces "not waited for" of row T2 |

### What Music Assistant does (checked on live, 2026-11-20)

`music_assistant.transfer_queue` with the target player and `source_player`, without `auto_play`:

| # | Transition | Signal | How Mira learns of it | Checked on live |
|---|---|---|---|---|
| T1 | transfer called | HTTP 200 / the action's success | the call's answer, under 2 s | 2026-11-20 18:16: Show Five (kitchen) → Dot 2 (Bad unten) |
| T2 | the target plays | the target's state `playing`, the same title, the position carried on (17 s after 17 s in the kitchen) | since decision 58: from a subscription opened before the call (step 6), the first state of the target after the subscription's first (the state it had) with `playing` and the source's `media_content_id`; it may come before the call's answer | as T1; on live 2026-12-10 08:04:54 Schlafzimmer → Show Five: the call took 448 ms, `playing` in the same second (state history). On the test HA 2026-12-10 08:28:39 Echo Sauna → Show Bad (radio `library://radio/1`): call sent at .213, the target's `media_content_id` at .563 (still `idle`), `playing` at .571, the call's answer at .576: the signal comes **before** the answer (state history) |
| T3 | the source stops | the source's state `idle`, no title | not waited for | as T1 |
| T4 | transfer to an unavailable target | HTTP 200, the action's success (9 ms); the target stays `unavailable`, the source plays on; Music Assistant logs nothing | none: decision 57 keeps such a target out before the call | on live 2026-12-10 08:04:08 and 08:04:28 Schlafzimmer → "wohnzimmer" (state history, Music Assistant's log) |

The target keeps its own volume. Until 2026-12-10 nothing waited for a state; since decision 58 the tool waits for
row T2 (step 6).

Interrupting and cancelling: the turn ending or cancelled while the tool waits ends the wait and closes the
subscription; the move is not undone (it was asked for), and a log line says the wait was cut, with the target. A
second `music_move` while one waits opens its own subscription; neither touches the other's.

### What the tool does

`music_move(to, from?)`, described to the model as taking the music that plays along to another room or player
("Nimm die Musik mit in die Küche", "Mach die Musik im Bad weiter", "Hol die Musik her", "Verschieb die Musik
hierher", and "Lass die Musik hier weiterlaufen" when it plays in another room; added 2026-11-20 after live, where
that sentence was taken as "unpause").

1. **The Music Assistant players** are those of part 1. Without one the tool is not offered.
2. **The target** (`to`): left out, it is the player of the device the user speaks to (decision 50): the Music Assistant player on the turn's device (`DeviceID`), else the one whose device has the same name as the integration gave it, the same manufacturer and the same model, read from the house structure (no call). Not exactly one (with two that match, a log line names the device and both): the players of the turn's area are the candidates, and once their states are read (step 3) the only one that is there is the target (decision 78). Several there, or none: the tool says the device has no player of its own and names those that are there (all of the area when none is), and nothing is moved. When the area has no player or the turn no area, it says so with all players, and no state is read. Given, `to` is a player's name (as the house structure has its names and aliases) or an area (its name or
   alias). An area with one Music Assistant player is that player; with several, the tool answers with their names
   and nothing is moved, so the model names one; an area or name without one: the tool says so. A player named like
   an area ("Wohnzimmer") is that player: a name wins over an area. **The room the user speaks in** (decision 56):
   when `to` is the turn's area, or a player named like it, and the device has its own player (as without `to`),
   that player is the target; a player with a name of its own stays the target. **Not there** (decision 57): a
   target whose state (read in step 3) is `unavailable` or missing is no target: named, the tool says it is not
   reachable and names the players of the turn's area that are there; in an area, such players are left out before
   they are counted. Nothing moves.
3. **The source** (`from`, optional; a room or a player): given, the candidates are the player of that name and the
   players of that area alike (decision 49: a player named like its area does not hide the area's other players);
   neither: the tool says so with the players. Without `from`, the candidates are all Music Assistant players. Mira
   reads the states of the candidates, of the target's candidates and of the players of the turn's area, for the
   answer of decision 57 (one `GetStates`, filtered to them). Those that play count; when none
   plays, those paused. One of them: that one. Several: the one in the area of the turn's satellite; when that is
   none of them, the tool answers with their names and areas, and the model asks. None: the tool says that no music
   plays.
4. **Source and target the same**: the tool says that it plays there already; nothing is called.
5. **The move:** `music_assistant.transfer_queue` with the target as entity and `source_player`. A log line names
   the source, the target, `to` as the model gave it (or none) and how the target was found (the device's own
   player, a name, an area, the room the user speaks in, the only player there in the turn's area), so a later case shows what the model passed.
6. **The target plays** (decision 58, row T2): before the call Mira subscribes to the target's state
   (`subscribe_entities` filtered to that one entity). Its first state is the one the target had and does not count;
   the first later state with `playing` and the source's `media_content_id` (read in step 3; a source without one:
   `playing` alone) ends the wait, also
   when it comes before the call's answer (row T2), and the tool answers once both are in; the answer names source and target by their names and areas, for the model to say in its
   words. The bound is 10 s (`// real time:` a safety net, as nothing reports that a player will never start; on live
   the target played within the second of the call); then the tool says the move was asked for but the target has
   not started playing, with its name, and the model tells the user. The target turning `unavailable` while Mira
   waits ends the wait at once with the same sentence. The subscription is closed when the wait ends, in every case.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| Reading the states fails | the tool's error: the players cannot be read now | one line with the error |
| Home Assistant refuses the move | the tool's error with Home Assistant's message | one line with the source, the target and the error |
| An unknown room or player, several in an area, none playing | a sentence saying so, with the names to choose from | nothing (no error) |
| "Here" without exactly one player of the device, and not exactly one there in the turn's area (decision 78) | a sentence saying so, with the players of the area to choose from | one line when two match, with the device and both; one line with the area's players and how many are there |
| The target is not reachable (decision 57) | a sentence saying so, with the players of the turn's area that are there | one line with the target and its state |
| The subscription to the target cannot be opened | the tool's error: the move cannot be watched; nothing is called | one line with the target and the error |
| The target does not play within 10 s, or turns unavailable (decision 58) | a sentence: the move was asked for, the target has not started playing | one line with source, target, its last state and the time waited |
| The turn ends or is cancelled while the tool waits | nothing (the turn is gone) | one line: the wait was cut, with the target |

### Its costs

Per call: one `GetStates` filtered to the candidates of step 3, the target's and the turn's area's players, one
subscription filtered to the
target, and one `call_service`; the turn waits for the call and for the target to play (within the second on live,
at most 10 s). The subscription is closed when the tool answers; nothing runs afterwards.

## Part 3: a player more, a player less (`music_group`)

### Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 7 | Fixed groups | Set up in Music Assistant's settings, not by voice. Mira only adds a player to what plays and takes one out again ("Spiel das auch im Bad", "Nimm das Bad wieder raus") |
| 8 | "Überall" | Every Music Assistant player |
| 9 | To which player the others are added | The one that plays, found as the source of `music_move` (part 2) |
| 10 | A room with several Music Assistant players | All of them are added (1A) |
| 11 | Taking out the player that plays | Mira does what Music Assistant does with `unjoin` on it (2A): the music goes on on the others, there it stops (row G3, checked on live) |
| 12 | A fixed group player plays (set up in Music Assistant, such as `werkstatt_stereo`) | Mira adds to it all the same; what Music Assistant refuses comes back as Home Assistant's error (3A). Adding to a fixed group works: tried by the maintainer, 2026-11-20 |
| 13 | Volume | Who joins keeps its own volume (4A), as the target of `music_move` |

### What Home Assistant does

`media_player.join` on the player that plays, with `group_members` the players to add; `media_player.unjoin` on a
player to take it out. Both are Home Assistant's actions; the Music Assistant players report the feature
(`GROUPING`). Which players can play together is Music Assistant's matter (an Echo with another kind of speaker, say);
what it refuses comes back as Home Assistant's error.

| # | Transition | Signal | How Mira learns of it | Checked on live |
|---|---|---|---|---|
| G1 | a player added | the join's success; the playing player's `group_members` holds it | the call's answer | 2026-11-20 19:30 on live: `join` on Show Five (playing) with Dot 2, HTTP 200; after 4 s both `playing` the same title, both list `[show_five, dot_2]` as `group_members`, each keeps its volume |
| G2 | a player taken out | the unjoin's success; it is no longer in `group_members` | the call's answer | open |
| G3 | the player that plays taken out | the leader stops (`idle`), the other member plays on alone, the group is gone (`group_members` empty) | the call's answer; the states after it | 2026-11-20 19:30 on live: `unjoin` on Show Five, HTTP 200; after 4 s Show Five `idle`, Dot 2 `playing` the same title at 40 s, both without members |
| G4 | a player added to a fixed group player | the join's success | the call's answer | 2026-11-20, tried by the maintainer: works |

### What the tool does

`music_group(add?, remove?)`, described to the model as adding rooms or players to the music that plays, or taking
them out ("Spiel das auch im Bad", "Mach die Musik überall an", "Nimm das Bad wieder raus").

1. **`add`**: rooms or players, as the target of `music_move` (a name wins over an area, decision 49); `all` is every Music Assistant player (an identifier since 2026-12-14, [Languages and countries](i18n.md), decision 18; before, "alle" or "überall")
   but the one that plays. A room with several players: all of them. The player that plays is found as the source
   of `music_move`; when none plays, the tool says so. Then one `media_player.join` on it with all of them.
2. **`remove`**: rooms or players, found as `add`; one `media_player.unjoin` per player. A player that is not in the group is left
   out of the call and named in the answer.
3. **The answer** names what was added or taken out, with the rooms.

### Its errors and costs

As `music_move`: reading the states fails, Home Assistant refuses (the tool's error with its message, a log line), an
unknown room or player, none plays (a sentence). Per call one `GetStates` filtered to the Music Assistant players and
one `join`, or one `unjoin` per player taken out; the turn waits for them.

## Part 4: radio through Music Assistant

### Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 14 | How radio plays where there are Music Assistant players | As music: Home Assistant's `media_player__search_media` and `media_player__play_media` on a Music Assistant player. Mira's own `radio_play` ([Radio](radio.md)) is offered only while Home Assistant has no exposed Music Assistant player. Reason: what can be taken along or grouped must not depend on whether music or a station plays; nobody can be told why one moves and the other does not |
| 15 | Not chosen | Keeping `radio_play` beside Music Assistant (radio stays on the satellite's own speaker, which Music Assistant does not know: no `music_move`, no `music_group`); `radio_play` playing on the Music Assistant player (the station's name for the screen does not reach the device, see below) |

### What Music Assistant does (checked on the test HA, 2026-11-20)

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| R1 | "Spiel SWR1" at the Show, with its Music Assistant player exposed | the model calls `search_media` and `play_media` on the Music Assistant player; it plays the station (`media_content_id` `radiobrowser://radio/…`, `media_album_name` the station) | the tools' answers | 2026-11-20 on the test HA, said by the maintainer: it plays |
| R2 | the station on the device's screen | Music Assistant streams to a TECHO5 device over Sendspin, not `play_media`: the device gets title, artist, album and a picture; for a station the album is its name, the artist is empty | — (the device's matter) | 2026-11-20: the device's log `sendspin now playing … album=SWR3`; the screen shows "Music Assistant" on top and the station's logo as the background |
| R3 | `esphome.<node>_media_station` before Music Assistant plays | the device takes the name for the next `play_media`, which does not come over Sendspin | — | 2026-11-20: logged by the device (`the next play_media is a station`), no effect on the screen |

So the station's name on a TECHO5 device's screen is a matter of its firmware (showing the album as the station when
no artist comes); Mira calls nothing for it on this path.

### What changes

1. **`radio_play`** is offered only while there is no exposed Music Assistant player (the same condition as
   `music_move`, negated). A house without Music Assistant keeps it as before, with the station's name on the device.
2. **The section of part 1** says that music and radio stations are played on these players ("Musik und Radiosender
   spielst du …"); it is the instruction for the model, no other text changes.

### What is lost against `radio_play`, where Music Assistant plays

- The search once more without the space ("SWR 3"): Music Assistant's search is the matter of Home Assistant's tool.
  Whether it finds "SWR 3" is to be checked on live.
- The station's name through `media_station` (row R3); see above.

### Its errors and costs

Nothing of Mira's own: the search and the play are Home Assistant's tools, their errors come back in the turn as for
music. No call of its own; the condition reads the house structure.

## Part 5: queueing (`music_queue`)

"Spiel danach Bohemian Rhapsody", "Setz das auf die Liste": Home Assistant's own tools cannot do it.
`media_player__play_media` has only `media_content_id`, `media_content_type` and the player (name, area or floor),
no enqueue: every play replaces the queue (checked on the test HA, 2026-11-20, Home Assistant 2026.11.1).

### Decided (2026-11-20, the maintainer)

| # | Question | Decision |
|---|---|---|
| 16 | Where the tool comes from | A tool of Mira's own, as `music_move`, offered while Home Assistant has an exposed Music Assistant player; the call is Music Assistant's `music_assistant.play_media` with `enqueue`, which Home Assistant's Assist tools lack |
| 17 | What is queued | A hit of `media_player__search_media`: the model searches first, on the player that plays, and passes the hit's `media_content_id` (a Music Assistant URI) and its `media_content_type`. Mira searches nothing herself |
| 18 | Where | The player that plays (or is paused), found as the source of `music_move` (part 2); a room or player the user names, as `music_move`'s `from` |
| 19 | When | "next" (after the current item: "Spiel danach …", "Als Nächstes …") or "end", the default ("Setz das auf die Liste", "Häng … hinten an", "Reih … ein"); Music Assistant's `enqueue` `next` and `add` |
| 20 | Nothing plays | No queue to add to: the tool says so, and the model plays the hit with `media_player__play_media` instead (a sentence, no error) |
| 21 | A radio station plays (it does not end by itself) | Queued all the same (A); the answer says that the item comes after the station, that is only when the user says "weiter" ("next"). A station is known by the player's `media_content_id`: a Music Assistant URI with `://radio/` in it (seen on the test HA: `library://radio/1`, `radiobrowser://radio/…`) |

### What Music Assistant does (checked on the test HA, 2026-11-20)

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| Q1 | the model searches on a Music Assistant player | `media_player__search_media` returns Music Assistant URIs as `media_content_id` (`deezer--…://track/4091937401`, also artists and albums) | the tool's answer, in the turn | 2026-11-20 on the test HA |
| Q2 | an item added at the end | `music_assistant.play_media` with the player as `entity_id`, `media_id` the URI, `enqueue: add`: HTTP 200; `music_assistant.get_queue` shows the queue's items going from 1 to 2 | the call's answer; nothing is waited for | 2026-11-20 on the test HA |
| Q3 | adding does not start playback | the player stays as it was (`idle` in the check) | — | 2026-11-20 on the test HA, as Q2 |
| Q4 | an item added after the current one | as Q2 with `enqueue: next` | the call's answer | open: `next` is Music Assistant's mode for it, not checked separately |
| Q5 | a station plays | the player's `media_content_id` is `library://radio/…` or `radiobrowser://radio/…` | the states read of step 2 below | 2026-11-20 on the test HA (the URIs seen) |

Interrupting and cancelling: there is nothing to interrupt, the call is one action and nothing is waited for. What is
queued is taken out in Music Assistant, not by voice.

### What the tool does

`music_queue(media_content_id, media_content_type?, when?, player?)`, described to the model (in German and English)
as putting a song, an album, an artist or a playlist into the queue of the music that plays without interrupting it,
with the example sentences of decision 19; it says to search first with `media_player__search_media` on the player
that plays and to pass the hit, and that `media_player__play_media` replaces what plays.

1. **The arguments**: without `media_content_id`, or with `when` neither "next" nor "end", the tool's error names
   the arguments; nothing is read or called.
2. **The player**: `player` given, it is found as the source of `music_move` (a player's name or an area; a word that
   is both stands for both, decision 49); an unknown one: the tool says so with the players. The candidates are the
   named player and that area's players, without `player` all Music Assistant players. One `GetStates`, filtered to the candidates, with their attributes. Among
   them the one that plays, else the one paused, as the source of `music_move`: with several, the one in the turn's
   area; otherwise the tool names them and the model asks, then calls again with `player`. None: the sentence of
   decision 20.
3. **The call**: `music_assistant.play_media` on the player with `media_id`, `enqueue` (`next` or `add`) and, when
   given, `media_type` (the hit's `media_content_type`).
4. **The answer** names the player with its area and whether the item comes next or at the end, for the model to say
   in its words; when the player's `media_content_id` is a station (decision 21), it adds that the item comes only
   when the user says "weiter".

### What the code models, the model is told

The tool's description is the instruction: when to use it instead of `media_player__play_media`, and that the hit of
the search is what it takes. The station case is told in the answer of that call. The section of part 1 does not
change: it names the players, which is all `music_queue` needs from it.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| No `media_content_id`, an unknown `when` | the tool's error with the arguments | nothing (the caller logs the tool's error) |
| Reading the states fails | the tool's error: the players cannot be read now | one line with the error |
| Home Assistant refuses (an unknown URI, the player unavailable) | the tool's error with Home Assistant's message | one line with the player, the media id, the enqueue mode and the error |
| An unknown room or player, several playing, none playing | a sentence saying so, with the names to choose from or the hint to play instead | nothing (no error) |

### Its costs

Per call one `GetStates` filtered to the candidates and one `call_service`; the turn waits for both. Nothing runs
afterwards, nothing is waited for (adding does not change the player's state, row Q3). The model's search before it
is Home Assistant's tool and its cost.

## Part 6: more of the same (`music_more`)

"Spiel mehr davon", "Mehr in der Art", "Spiel Ähnliches", "Spiel was wie Queen": Music Assistant appends similar
music when `music_assistant.play_media` is called with `radio_mode`. Home Assistant's own
`media_player__play_media` has no `radio_mode` (only `media_content_id`, `media_content_type` and the player by name,
area or floor; checked on the test HA, 2026-11-20, Home Assistant 2026.11.1), and Music Assistant offers no switch or
entity for it in Home Assistant either.

### Decided (2026-11-20)

| # | Question | Decision |
|---|---|---|
| 22 | Where the tool comes from | A tool of Mira's own, as `music_queue`, offered while Home Assistant has an exposed Music Assistant player; the call is `music_assistant.play_media` with `radio_mode` (the maintainer) |
| 23 | Similar to what | To the item that plays ("Spiel mehr davon", "Mehr in der Art", "Spiel Ähnliches"), or to a search hit when the user names one ("Spiel was wie Queen": the model searches with `media_player__search_media` first and passes the hit's `media_content_id`) (the maintainer) |
| 24 | When | After the item that plays: it plays to its end, the similar music is appended (`enqueue: add`) (the maintainer). Not chosen: replacing what plays at once |
| 25 | Where | The player that plays (or is paused), found as in `music_queue` (decision 18); a room or player the user names (`player`) |
| 26 | Nothing plays | Nothing is called: without a hit the tool says that nothing plays; with a hit it says, as `music_queue` (decision 20), to play the hit with `media_player__play_media` instead |
| 27 | A radio station plays and no hit is given | Nothing is called: the tool says that "more of this" works with songs, not with a station, and that the model may search a song or an artist the user names. A station's URI as the seed is not tried (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 28 | A station plays and a hit is given | Appended all the same, as `music_queue` (decision 21): the answer says it comes only when the user says "weiter" (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 29 | The player that plays has no `media_content_id` | Nothing is called: the tool says the player does not tell what plays, and the model asks the user what the music should be like, then calls again with a hit; a log line names the player (taken in the build, 2026-11-20; for the maintainer to confirm) |

### What Music Assistant does (checked on the test HA, 2026-11-20)

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| M1 | similar music appended to a track | `music_assistant.play_media` on the playing player as `entity_id`, `media_id` the playing track's URI (its `media_content_id`, `deezer--…://track/4091937401`), `enqueue: add`, `radio_mode: true`: HTTP 200 | the call's answer; nothing is waited for | 2026-11-20 on the test HA: the Show playing "Queen - Bohemian Rhapsody", a queue of 1 item |
| M2 | what plays goes on | the same title plays on (8 s after the call) | — | as M1 |
| M3 | the queue grows | `music_assistant.get_queue`: 26 items, the next one "Alphaville - Big in Japan" | — (not read by Mira) | as M1 |
| M4 | an artist's or an album's URI as the seed (a hit of "Spiel was wie Queen") | as M1 | the call's answer | open |

Interrupting and cancelling: there is nothing to interrupt, the call is one action and nothing is waited for. What is
appended is taken out in Music Assistant, or skipped with "weiter"; "Stopp" stops the player as always.

### What the tool does

`music_more(media_content_id?, player?)`, described to the model (in German and English) as playing more music of the
kind after the current item, with the example sentences of decision 23; it says that without `media_content_id` the
music is like what plays, and that for a kind the user names the model searches first with
`media_player__search_media` on the player that plays and passes the hit.

1. **The arguments**: both optional; arguments that are no JSON object are the tool's error with them; nothing is
   read or called.
2. **The player**: as step 2 of `music_queue` (part 5): `player` found as the source of `music_move` (decision 49), an unknown one
   answered with the players; one `GetStates` filtered to the candidates; the one that plays, else the one paused;
   with several, the one in the turn's area, else the tool names them and the model asks, then calls again with
   `player`. None: the sentence of decision 26.
3. **The seed**: the hit when given; otherwise the player's `media_content_id`. A station (`://radio/` in it, as in
   decision 21) without a hit: the sentence of decision 27. No `media_content_id`: decision 29.
4. **The call**: `music_assistant.play_media` on the player with `media_id` the seed, `enqueue: add` and
   `radio_mode: true`.
5. **The answer** names the player with its area and that similar music (like the current item, or like the hit)
   follows after the current item, for the model to say in its words; after a station, decision 28.

### What the code models, the model is told

The tool's description is the instruction: when to use it, and that a hit of the search is passed only when the user
names what the music should be like. The station, nothing-plays and no-content cases are told in the answer of that
call. The section of part 1 does not change.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| Arguments that are no JSON object | the tool's error with the arguments | nothing (the caller logs the tool's error) |
| Reading the states fails | the tool's error: the players cannot be read now | one line with the error |
| Home Assistant refuses (an unknown URI, the player unavailable) | the tool's error with Home Assistant's message | one line with the player, the seed and the error |
| The player that plays has no `media_content_id` | a sentence: ask the user what it should be like | one line with the player |
| An unknown room or player, several playing, none playing, a station without a hit | a sentence saying so, with the names to choose from or what to do instead | nothing (no error) |

### Its costs

Per call one `GetStates` filtered to the candidates and one `call_service`; the turn waits for both. Nothing runs
afterwards, nothing is waited for (row M2). Music Assistant finds the similar music itself (row M3). The model's
search before it, when the user names a kind, is Home Assistant's tool and its cost.

## Part 7: lowering the music while a satellite listens (ducking)

A satellite (an Echo Show with Mira's firmware) lowers its own playback while it listens. Other players in its room
(an AV receiver as a Music Assistant player, say) stay loud during the turn and its follow-up questions. Neither Home
Assistant nor Music Assistant offers this: only community blueprints on the satellite's states; Music Assistant
lowers only for its own `play_announcement`.

### The concept it hangs on

No thread, no tool: a watch of Mira's own for as long as she runs, as the persons are watched
([Home Assistant integration](ha-integration.md), Watching states), on the house structure of part 1 (the Music
Assistant players with their areas and their devices' manufacturers, the satellites' areas). The lowering itself is
no tool. A volume the user asks for goes through Mira's tool `volume`, which the ducker's goroutine answers
(decisions 51 to 55); Home Assistant's volume tools are hidden from the model.

### Decided (2026-11-20)

| # | Question | Decision |
|---|---|---|
| 30 | Who lowers | Mira herself, for the Music Assistant players in the satellite's area: lowered when the satellite starts listening, set back when it is idle again (the maintainer) |
| 31 | A volume command during the turn ("lauter", "leiser", "auf 30 %") | It counts as the new volume: it is not overwritten when the turn ends (the maintainer). How: decisions 51 to 55 (since 2026-11-30; before, decision 35) |
| 32 | How far down | To a third of the player's volume, in whole percent, at least 1 %; no setting (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 33 | Which players | The Music Assistant players of part 1 (exposed) in the satellite's area that are `playing` when it starts listening; a paused or idle one, and one that starts during the turn, is not touched (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 34 | A player that plays on the satellite itself | Not lowered: its firmware lowers its own playback (the maintainer). The rule is per player: every other playing player of the area is lowered, the players of a group too. Recognised since 2026-11-20 by its device's manufacturer, in any area: decision 39 |
| 35 | Setting back | Changed 2026-11-20 after live: devices round the volume to their own steps (Mira set 0.08, the player reported 0.06), so comparing values took Mira's own volume for a command of the user and left the music quiet. Now no value is compared: when the last satellite of the area is idle, every lowered player gets its remembered volume back, unless during the turn the model called one of Home Assistant's volume tools (`HassSetVolume`, `HassSetVolumeRelative`) for it and Home Assistant carried the call out: that call is the signal of decision 31, not the value. Muting and unmuting (`HassMediaPlayerMute`, `HassMediaPlayerUnmute`) do not count: setting the volume back does not touch the mute. Which players a call reaches, kept simple: a `name` → the lowered players of that name (or alias, as the house structure resolves names, in the call's `area` if it names one); else an `area` → the lowered players of that area; else a `floor` → every lowered player (the house structure knows no floors); no target → the lowered players of the turn's area (Home Assistant takes the satellite's area). Only a call of a turn from an area that is lowered counts. A volume changed in another way (an app, a remote) is overwritten. A player stopped during the turn is set back too (the maintainer, 2026-11-20). Fixed 2026-11-30 after a user's report (0.43.1): Home Assistant's MCP server names these tools with their domain before the intent (`ha__media_player__HassSetVolumeRelative`, seen on live), while the build compared the bare intent (`HassSetVolumeRelative`); no call was ever recognised, and every volume command of a turn was overwritten when it ended (live 2026-11-30: the Onkyo set back to 0.39 after each "lauter"). Now the part after the last `__` is compared, with and without the domain. **Replaced 2026-11-30** (decisions 51 to 55): the volume tool calls are no longer watched; Home Assistant's volume tools are hidden, and the tool `volume` sets the volume that setting back uses. What stays: setting back reads no state and sets every lowered player to its remembered volume |
| 36 | Which satellites | Every `assist_satellite` with an area (its entity's, else its device's, as the house structure finds a satellite's area); one without an area lowers nothing (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 37 | Reading the players fails when setting back | No longer applies (2026-11-20, with decision 35): setting back reads no state, so there is no read to fail |
| 38 | A Mira restart during a turn | The remembered volumes are lost: the players stay lowered until the user turns them up. A nuisance only; nothing is stored (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 39 | Players that lower themselves | Mira never lowers a Music Assistant player whose device's manufacturer in Home Assistant's device registry is `TECHO5` or `EchoLocal`, in any area, not only the satellite's own (the maintainer, 2026-11-20). These devices lower their own playback while they listen. Seen on live 2026-11-20: Mira lowering an Echo Dot 2 with the TECHO5 firmware lowered the device's volume itself, so her spoken answer on it was too quiet to understand, and the volume change showed on its LED ring and hid the "listening" animation. On live every Echo and Show with the firmware has the manufacturer `TECHO5`, one Echo Dot 2 `EchoLocal`; other players have their own (`Google Inc.`, `Samsung Electronics`, `Music Assistant` for a sync group, "Unknown manufacturer" for an AV receiver). It replaces the check by the satellite's device id, which never held (a Music Assistant player is a device of its own) and is gone. The manufacturer comes from the device registry through the house structure (part 1), read from the structure at each turn: a changed manufacturer counts from the next rebuild (the registry events), and like a changed model it is no change that fetches Home Assistant's prompt again (the structure counts as the same, MU-04); it changes nothing in what the model is told |

### The signals (checked on the test HA, 2026-11-20)

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| D1 | a turn with a follow-up question ("Stell einen Wecker" → "Wann soll der Wecker klingeln?") | the satellite's state `idle` → `listening` (0.0 s) → `processing` (0.0) → `responding` (1.3) → `listening` (3.3, the follow-up) → `idle` (11.3, listening timed out). It does not pass `idle` between the answer and the follow-up: `listening` to `idle` spans the whole conversation | `subscribe_entities` filtered to the domain `assist_satellite` | checked on the test HA (2026-11-20), on the fake satellite, with a state subscription on that entity |
| D2 | `media_player.volume_set` on a Music Assistant player | the call answers in under 10 ms (HTTP 200); the player's `volume_level` shows the new value about 0.3 s later |
| D3 | a volume command of the turn | Mira's tool `volume` (decisions 51 to 55), run in the ducker's goroutine | the tool's request on the ducker's channel; the turn waits for the answer | no state of Home Assistant: the new volume replaces the remembered one (lowered), or `media_player.volume_set` at once (not lowered) | the call's answer | no signal of Home Assistant to check: it is Mira's own call; the run on live is left for the maintainer (2026-11-30) |

A turn is the time from `listening`, `processing` or `responding` to any other state (`idle`, also `unavailable`):
the follow-up question keeps the music low (row D1). Nothing is waited for: lowering and setting back follow the
satellite's state changes; no time is computed.

### What it does

1. **The watch**: at the start one subscription, `subscribe_entities` filtered to the domain `assist_satellite`
   (Home Assistant filters; no other state comes), restored after a reconnect like every subscription. Its handler
   only signals a goroutine (a channel of one; signals that come while it works fold into one); the goroutine reads
   the satellites' states the watch keeps and compares them with the last ones. A satellite seen the first time
   (Mira's start, a new satellite) is only recorded.
2. **A satellite starts a turn** (from a state outside the turn to one in it): its area from the house
   structure (decision 36). When another satellite of the area is in a turn already, it only joins it (nothing is read
   or called). Otherwise the Music Assistant players of the area, without those whose device's manufacturer is
   `TECHO5` or `EchoLocal` (decisions 34 and 39), are read once (`GetStates` filtered to them, with `volume_level`); each that is `playing` with a
   volume goes to a third (decision 32) with `media_player.volume_set`; its volume before and Mira's are remembered in
   memory. A player whose third is not below its volume (1 % or less) is left. One log line names the satellite, the
   area and the players with both volumes.
3. **A volume command during the turn** (row D3): the tool `volume` (decisions 51 to 55, below).
4. **The last satellite of the area ends its turn** (to a state outside the turn, or removed): nothing is read; each
   remembered player is set back with `media_player.volume_set` to its remembered volume: the one before, or the one
   the tool `volume` gave it in the turn. One log line names the players set back.

### Interrupting and cancelling

| What happens | What Mira does |
|---|---|
| The wake word again during the turn | The satellite stays in the turn (`listening`): nothing is called, the music stays low |
| "Stopp", "Abbrechen", silence | The satellite goes to `idle`: the music is set back (a player the user stopped too) |
| The follow-up question, a new turn while lowered (row D1) | The satellite does not pass `idle`: the music stays low until the last `idle` |
| A second satellite in the same room starts listening | It joins: nothing more is lowered; the music comes back when both are idle |
| A satellite in another room | Its own area, its own players |
| The satellite becomes unavailable or is removed during the turn | As `idle`: the music is set back |
| "Spiel Musik" during the turn | The player that starts is not touched (decision 33) |
| A volume command during the turn | The tool `volume` (decisions 51 to 55): its volume is the one set back to; a volume changed in an app or with a remote is set back |
| Mira restarts during the turn | Decision 38 |

### Its errors

| What fails | Who learns of it | What happens |
|---|---|---|
| The subscription cannot start | the log: `background task stopped` with the task `ducking` and the error | no ducking until Mira's next start |
| Reading the players fails when a turn starts | one log line with the satellite, the area, the players and the error | nothing is lowered for this turn |
| Home Assistant refuses `volume_set` when lowering | one log line with the player, both volumes and the error | that player stays as it is; the others go down |
| Home Assistant refuses `volume_set` when setting back | one log line with the player, its volume and the error | that player stays lowered; the user turns it up |
| A satellite without an area | — (no error) | nothing is lowered |

### Its costs

One subscription for as long as Mira runs, filtered to the satellites; every state change of a satellite is a
message and a comparison in memory, without a call. Per turn in an area with Music Assistant players: one `GetStates`
filtered to them and one `volume_set` per playing player when it starts, one `volume_set` per lowered player when it
ends. The turn does not wait for any of it. Hiding Home Assistant's volume tools costs a check of each MCP tool's
name when the tools are listed or called. An area without Music Assistant players costs
nothing. It grows with the number of Music Assistant players in the satellite's area.

### The volume (`volume`, added 2026-11-30 after live)

Seen on live (2026-11-30, 0.43.1, the Onkyo in the living room): "Musik lauter" while the Onkyo played at 0.52. Mira
had lowered it to 0.17. The model called Home Assistant's `HassSetVolumeRelative` four times, by names it guessed:
"Onkyo" (refused, several entities share it), the area (the Music Assistant player, 0.17 to 0.19), "TX-NR676E" (the
Onkyo integration's entity of the same receiver, one step) and "wohnzimmer" as a name (refused). The volume tool
calls were kept (decision 35), so the music ended at 0.21 instead of louder than 0.52; in the next turns the call
went to "TX-NR676E", which is no lowered player, and Mira set the Music Assistant player back, so "lauter" was lost.
The receiver has four media players in Home Assistant (Music Assistant, Onkyo, Cast, DLNA), two of them exposed,
with one volume (the state history shows a change of one in the other half a second later) and no device in common.
Two faults: Home Assistant's relative tools step from the lowered volume, and the model picks the player by a name.

| # | Question | Decision |
|---|---|---|
| 51 | Who picks the player | Mira, never the model: the players she lowered in the turn's area, which play the music the user means ("Den Spielenden im Raum kennt Mira ja schon, sie hat ihn eben abgesenkt", the maintainer). Not lowered (no satellite turn, or a player that lowers itself): the exposed media players that play in the turn's area, of Music Assistant or not (radio without Music Assistant plays on a satellite's speaker). The model names an area only when the user says one ("Musik in der Küche lauter"), and a device only when the user names one that is not the music ("Fernseher leiser") |
| 52 | From which volume "lauter" steps | From the volume before Mira lowered it, never from the lowered one. Mira keeps the new volume as the one she sets back to when the turn ends; while she speaks the music stays low (the maintainer) |
| 53 | How big a step is | 10 percentage points; "zwei Stufen lauter" is 20; a level in percent is taken as it is; the result stays within 0 and 100 % (the maintainer: "lauter muss einen größeren Schritt machen"; Home Assistant's step was one step of the device, 1.25 % on the receiver, 2 % on Music Assistant) |
| 54 | A device the user names | The tool resolves the name as the house structure resolves names and aliases (exposed media players, in the named area if one is said): one → that player, from its volume before when Mira lowered it, else from its volume now, at once; none or several → nothing is set, the tool says so (with the candidates) and the model asks. Floors are no target (the house structure knows none) |
| 55 | Home Assistant's volume tools | One tool for every volume (the maintainer: "EIN Tool anbieten, was das einfach für alles kann, und die anderen Lautstärke-Tools raus nehmen. Das schließt Modellfehler einfach aus"): `HassSetVolume` and `HassSetVolumeRelative` of Home Assistant's server are hidden, with or without the domain before the intent: not listed, and a call of one is an unknown tool. Muting stays with Home Assistant (it does not touch the volume). A departure from "do not rebuild what Home Assistant offers", for the name of a device only, given by the live case above. Decision 35's watch of the volume tool calls is gone |
| 79 | A volume without a device or a room ("lauter", "Lautstärke auf 40 Prozent"; added 2026-12-30, issue #31; the maintainer) | Something plays in the room: that, as decision 51. Nothing plays: the speaker of the satellite that heard it, also when it is idle. Mira decides it by what plays, not by the user's words: "Musik lauter" while nothing plays is the satellite too. The room the user speaks in counts as not named, as in decision 56 ("lauter hier im Wohnzimmer"; the maintainer, 2026-12-31); in another room where nothing plays, nothing is set. Reason: Home Assistant's volume tools are hidden (decision 55), so while nothing plays the satellite's volume could only be changed by its name. Not chosen: always the satellite's speaker (the issue's proposal; "lauter" while music plays would no longer reach the music); an argument by which the model says whether the user spoke of music (one more thing for the model to get wrong, for a rare case) |

**Example dialogues** (the Onkyo plays at 52 % in the living room; the user speaks to the Show there, which lowers
it to 17 %):

- "Musik lauter" → `volume` with `step` 1 → "Lauter gestellt." → when the Show is idle, the Onkyo plays at 62 %.
- "Mach die Musik zwei Stufen leiser" → `step` -2 → after the turn 32 %.
- "Musik auf 20 Prozent" → `level` 20 → after the turn 20 %.
- "Lauter" while the Onkyo plays → `step` 1 → as "Musik lauter": after the turn the Onkyo plays at 62 %.
- "Stell die Lautstärke auf 40 Prozent" while nothing plays in the room → `level` 40 → the Show's speaker is at 40 % at
  once → "Ich bin jetzt auf 40 Prozent." (decision 79)
- "Zwei Stufen leiser" while nothing plays and the Show is at 70 % → `step` -2 → the Show is at 50 % at once.
- "Lauter hier im Wohnzimmer" there while nothing plays → `step` 1, `area` "Wohnzimmer" → the Show, as without `area`;
  "Lauter in der Küche", where nothing plays → the tool says no music plays there.
- "Mach lauter" in the Telegram chat while nothing plays → `step` 1 → no satellite, so the tool says no music plays.
- "Fernseher leiser" → `step` -1, `name` "Fernseher" → the TV at once 10 points quieter than now.
- In the Telegram chat, "Mach die Musik in der Küche lauter" → `step` 1, `area` "Küche" → the kitchen's playing player
  at once 10 points louder than now (nothing is lowered there).

**What it does** (`internal/music`, the ducker's loop):

1. The tool takes `step` (whole steps, positive louder, negative quieter) or `level` (percent), exactly one; `area`
   and `name` only when the user says them. Wrong arguments: an error naming them.
2. It hands the request to the ducker's goroutine and waits for its answer (one loop writes the lowered players).
   The goroutine first takes in the satellites' states, as on any signal, so a lowering that is due is done before.
3. **A name** (decision 54): resolved to one exposed media player; lowered by Mira → as 4, for that player; else as
   5, for that player whatever its state (one without a volume: the tool says it is off or not reachable).
4. **Lowered** (the area of the request, the turn's area without `area`, is lowered): for each lowered player the new
   volume is its remembered volume plus `step` × 10 points, or `level`, rounded to whole percent and kept within 0 and
   100 %; it replaces the remembered volume. Nothing is called now: setting back at the turn's end sets it.
5. **Not lowered**: the area's exposed media players (of Music Assistant or not) are read once (`GetStates` filtered
   to them); each that plays
   with a volume gets its new volume, from its volume now, at once with `media_player.volume_set`. A turn without an
   area and without `area`: the players that play anywhere; more than one area: nothing is set, the tool names them,
   and the model asks the user which room. Nothing plays there: step 6.
6. **No music plays** (decision 79): without `name`, and without `area` or with the turn's own, the speaker of the turn's device gets the new
   volume at once, from its volume now, whatever its state. It is the media player on the satellite's device, where
   Mira plays her sounds (`speakerOf`, as the alarm takes it), exposed or not (one not exposed goes by its
   device's name). Its state comes with the read of step 5,
   so there is no second one. With another `area`, or when the turn has no device (a chat) or the device no media
   player: nothing is set, and the tool says no music plays there. Another player of the room is never taken. Music
   that Mira lowered plays, so this step never meets a lowered player.
7. One log line names the players and both volumes ("volume after the turn" or "volume set"); for step 6 it says that
   no music played and the satellite's speaker was taken.

**What the model is told**: the tool's description says it sets every volume; without `name` it is the music that
plays, whose player the tool finds itself; a step is 10 %, for the music from the volume it had before Mira listened;
`name` only for a device the user names that is not the music, `area` only for a room the user names. Since step 22:
while nothing plays it is the device the user speaks to; and the result of step 6 says that no music plays and that this is now the
volume of the device the user speaks to, so the model does not speak of music. Home
Assistant's volume tools are not offered. The result names the players and their new volume, and says when the music
comes back with it (after the answer).

**Its errors**: the arguments wrong (both, neither, a level outside 0 to 100): the tool's error with the arguments.
An `area` Mira does not know: the tool says so with the areas that have media players. A name that reaches
no media player or several: the tool says so (with the candidates). The satellite's speaker has no volume (off or not reachable): the tool says so,
as for a named device; nothing is set. Reading the players fails: the tool's error with
the cause, a log line; nothing is set. Home Assistant refuses `volume_set` (not lowered): the tool's error naming the
player and the cause, a log line. The ducker does not run (Mira stops): the tool's error. Setting back refused at
the turn's end: as above, the existing log line.

**Its costs**: lowered: no call to Home Assistant; the turn waits for the ducker's goroutine, which may be busy with
a lowering or setting back of another area (one `volume_set` per player there). Not lowered: one `GetStates` filtered
to the area's exposed media players (or the named one) and one `volume_set` per player set. It grows with the
number of players in the area. The satellite's speaker (step 6): the same one `GetStates` with one entity more, and one
`volume_set`; the turn waits for both.

**Its signal** (step 6): the answer of `volume_set`, as for every player not lowered; no state is waited for. That the
call sets an idle satellite's speaker is known from the alarm ([Alarm](alarm.md), row 1, 2026-11-22, fake Show and
Show).

## Part 8: winding within the song (`music_seek`)

"Spring dreißig Sekunden vor", "Geh eine Minute zurück", "Geh an den Anfang": Home Assistant has the action
`media_player.media_seek`, but its Assist tools offer the model no seek. Seen on live (2026-11-20): for "Spring dreißig
Sekunden vor" the model called `HassMediaNext` without a target, nothing changed on the playing Onkyo, and it answered
"Dreißig Sekunden springen kann ich nicht, ich hab stattdessen zum nächsten Titel gewechselt."

### Decided (2026-11-20)

| # | Question | Decision |
|---|---|---|
| 40 | Where the tool comes from | A tool of Mira's own, as `music_queue`, offered while Home Assistant has an exposed Music Assistant player; the call is `media_player.media_seek` (the maintainer) |
| 41 | What it takes | `seconds`, relative (positive forward, negative back: "Spring 30 Sekunden vor", "Geh eine Minute zurück", "Spul zwei Minuten vor"), or `position`, an absolute place in seconds from the start ("Geh an den Anfang" = 0, "Spring zu Minute drei" = 180); exactly one of them (the maintainer) |
| 42 | Where | The player that plays (or is paused), found as in `music_queue` (decision 18); a room or player the user names (`player`) (the maintainer) |
| 43 | The current place | Home Assistant's convention: while `playing`, `media_position` + (now − `media_position_updated_at`); while `paused`, `media_position`. Now is the code's clock (the maintainer). Without `media_position_updated_at` the position is taken as it is (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 44 | Before the start | A relative target before 0 is 0 (the maintainer) |
| 45 | Beyond the end | Nothing is called: the tool says that the song ends earlier, with its length and the current place, and the model tells the user. Not chosen: winding to just before the end (taken in the build, 2026-11-20, as the simpler of the two; for the maintainer to confirm) |
| 46 | No length known (`media_duration` missing) | The target is not limited at the end; Music Assistant decides (taken in the build, 2026-11-20; for the maintainer to confirm) |
| 47 | No position known (`media_position` missing) | A relative seek calls nothing: the tool says that the player does not tell its place; an absolute one is called (the maintainer) |
| 48 | A radio station plays (`://radio/` in `media_content_id`, decision 21) | Nothing is called: the tool says that a station cannot be wound (the maintainer) |

### What Home Assistant does (checked on live, 2026-11-20, read only)

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| S1 | a Music Assistant player can seek | `supported_features` has SEEK (bit 2; on live 8320575) | — (not read by Mira: a refusal is Home Assistant's) | 2026-11-20 on live, read only |
| S2 | the place in the song | `media_position` (seconds), `media_position_updated_at` (the time of that position), `media_duration` (seconds); the Onkyo playing: position 0 at 20:14:50Z, duration 1052 | the states read of step 2 below | 2026-11-20 on live, read only |
| S3 | the seek | `media_player.media_seek` with `entity_id` and `seek_position` (seconds) | the call's answer; nothing is waited for | open, to be checked on live by the maintainer |
| S4 | the new place shows in the state | `media_position` and `media_position_updated_at` change | — (not read by Mira) | open, to be checked on live by the maintainer: how fast it shows |

Interrupting and cancelling: there is nothing to interrupt, the call is one action and nothing is waited for. Winding
back is another call; "Stopp" stops the player as always.

### What the tool does

`music_seek(seconds?, position?, player?)`, described to the model (in German and English) as winding within the song
that plays, with the example sentences of decision 41, and that it is the tool for this, not `HassMediaNext` (which
goes to the next song).

1. **The arguments**: no JSON object, both `seconds` and `position`, neither of them, or a `position` below 0: the
   tool's error names the arguments; nothing is read or called.
2. **The player**: as step 2 of `music_queue` (part 5): `player` found as the source of `music_move` (decision 49), an unknown one
   answered with the players; one `GetStates` filtered to the candidates, with their attributes; the one that plays,
   else the one paused; with several, the one in the turn's area, else the tool names them and the model asks, then
   calls again with `player`. None: the tool says that no music plays there.
3. **The target**: a station: decision 48. `position`: the target. `seconds`: the current place (decision 43) plus
   `seconds`, no position known: decision 47; before 0: decision 44. Rounded to whole seconds. A target beyond
   `media_duration`: decision 45; without it: decision 46.
4. **The call**: `media_player.media_seek` on the player with `seek_position` the target.
5. **The answer** names the player with its area and the new place (m:ss, h:mm:ss from an hour), for the model to say
   in its words.

### What the code models, the model is told

The tool's description is the instruction: when to use it (winding within the song), the two ways of saying where
to, and that `HassMediaNext` is not for it. The station, no-position, beyond-the-end and nothing-plays cases are told
in the answer of that call. The section of part 1 does not change.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| Arguments that are no JSON object, both or neither of `seconds` and `position`, a `position` below 0 | the tool's error with the arguments | nothing (the caller logs the tool's error) |
| Reading the states fails | the tool's error: the players cannot be read now | one line with the error |
| Home Assistant refuses (a player that cannot seek, unavailable) | the tool's error with Home Assistant's message | one line with the player, the target position and the error |
| An unknown room or player, several playing, none playing, a station, no position known, beyond the end | a sentence saying so, with the names to choose from or the song's length | nothing (no error) |

### Its costs

Per call one `GetStates` filtered to the candidates and one `call_service`; the turn waits for both. Nothing runs
afterwards, nothing is waited for (the new place is not read, row S4).

## Part 9: playing on the right player (`music_play`, added 2026-12-12 after live)

Seen on live (2026-12-12 09:42): "Spiel SWR3" at the Dot 2 in the living room. The model called Home Assistant's
`media_player__search_media` and then `media_player__play_media` with the player "Wohnzimmer" (another Echo of that
room, unavailable since 2026-12-05). Home Assistant's log at 09:42:00.060: "Referenced entities
media_player.wohnzimmer are missing or not currently available"; the tool's answer was a success (79 ms), no player
changed its state, and Mira said the music plays. Two causes, both of `music_move` before decisions 56 to 58:

- **Home Assistant matches unavailable players.** Its tools pick one player by `player_name`, `player_area` or
  `player_floor` among those with the features to search and play (`homeassistant/components/media_player/llm.py`,
  2026.12); an unavailable Music Assistant player keeps its `supported_features` (read on live, 2026-12-12) and is
  matched.
- **Home Assistant skips an unavailable entity without an error.** An entity service leaves out entities that are not
  available and only logs the warning above (`homeassistant/helpers/service.py`, `entity_candidates`); the call
  succeeds.

The model's choice of the player ("Wohnzimmer" for "here") is the cause of decision 56, which only `music_move` fixed.

### Decided (2026-12-12, the maintainer)

| # | Question | Decision |
|---|---|---|
| 59 | Who plays | A tool of Mira's own, `music_play`, replaces Home Assistant's `media_player__play_media` (A), as `volume` replaced the volume tools (decision 55): hidden while there is an exposed Music Assistant player, with or without the domain before the name; a call of it is an unknown tool. Without Music Assistant players it stays. A departure from decision 3 ("not chosen: Mira rewriting a call") and from "do not rebuild what Home Assistant offers", given by the live case: Home Assistant's tool cannot know the device the user speaks to, and it reports success for a player that is not there |
| 60 | Where it plays | As the target of `music_move` (decisions 50, 56 and 57): without `player` the device's own player, else the only one there in the turn's area (decision 78); the room the user speaks in (or a player named like it) is the device's own player; a player's name or another area otherwise; a player not there is never a target |
| 61 | When it says "plays" | As decision 58: only when the target reports `playing` with the new media after the call, at most `PlayBound` (10 s) |
| 62 | Searching (superseded 2026-12-12 by decision 64) | Stays Home Assistant's `media_player__search_media`: Music Assistant's ids (`library://…`) hold on every Music Assistant player, so the player of the search does not bind the play. Its player is still the model's choice; a search on a player that is not there fails with Home Assistant's error, and the model searches again. A tool of Mira's own for searching is a later decision |

### What Music Assistant does

`media_player.play_media` on a Music Assistant player with `media_content_id` and `media_content_type`, as Home
Assistant's tool calls it:

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| P1 | play called on an available player | the action's success | the call's answer | as Home Assistant's tool, on live every day |
| P2 | the target plays a station | the target's state `playing` and `media_content_id` the station's id (`library://radio/1`) | the subscription of step 4 | the same signal as row T2 of part 2, on the test HA 2026-12-10 |
| P3 | the target plays an album or a playlist | `playing`, `media_content_id` the first track's id, not the album's | the subscription of step 4 | on the test HA 2026-12-12 08:52 Echo Sauna, `library://album/1751` (Queen II): call sent at .932, `media_content_id` `library://track/29193` at 28.806 (still `idle`), `playing` at .816, the call's answer at .820: before the answer, as row T2 (state history) |
| P4 | play called on an unavailable player | the action's success, no state change, Home Assistant logs "missing or not currently available" | none: decision 60 keeps such a target out before the call | on live 2026-12-12 09:42 (log, state history) |

Interrupting and cancelling: as part 2 (the turn ending or cancelled ends the wait and the subscription; the play is
not undone).

### What the tool does

`music_play(media_content_id, media_content_type, player?)`, described to the model as playing a result of
`media_player__search_media` (or a URL) on a Music Assistant player; `player` only when the user names a room or a
player, left out for "hier" and for the room the user speaks in.

1. **The arguments**: no JSON object, or no `media_content_id` or `media_content_type`: the tool's error naming the
   arguments; nothing is called.
2. **The target**: as step 2 of `music_move` (decisions 50, 56, 57, 78), with `player` in place of `to`; the same answers
   when there is none, several or one not there.
3. **The states**: one `GetStates` filtered to the target's candidates and the players of the turn's area.
4. **The play** (decision 61): Mira subscribes to the target's state (`subscribe_entities` filtered to it); its first
   state does not count. Then `media_player.play_media` on the target with `media_content_id` and
   `media_content_type`. The first later state with `playing` and a `media_content_id` that is the one asked for, or
   another than the target had at the first state (an album plays its first track, row P3), ends the wait; also
   when it comes before the call's answer. The answer names the player with its area. Without it within
   `PlayBound`, or when the target turns unavailable, the tool says the play was asked for but does not start there.
   The subscription is closed when the tool answers.
5. **The log line** names the target, `player` as the model gave it (or none), how the target was found, the media
   id and the time waited.

### What the code models, the model is told

- `music_play`'s description and the description of `player` say that "hier" and the room the user speaks in leave
  `player` out, and that a device without a player of its own plays on the only one in the room (decision 78;
  `music_move`'s description and `to` say the same).
- The section of part 1 names `music_play` instead of `media_player__play_media` ("Musik und Radiosender spielst du
  mit media_player__search_media und music_play nur auf diesen Playern").
- `media_player__search_media`'s results carry Home Assistant's instruction to call `media_player__play_media`; Mira
  does not change it (decision 62). The section says that `music_play` plays them.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| Arguments missing or no JSON object | the tool's error naming them | nothing (the caller logs the tool's error) |
| Reading the states fails | the tool's error: the players cannot be read now | one line with the error |
| No target, several, one not there | a sentence saying so, with the players to choose from (as `music_move`) | one line for a target not there, with its state |
| The subscription cannot be opened | the tool's error; nothing is played | one line with the target and the error |
| Home Assistant refuses the play | the tool's error with Home Assistant's message | one line with the target, the media id and the error |
| The target does not play within 10 s, or turns unavailable | a sentence: the play was asked for, it does not start there | one line with the target, the media id, its last state and the time waited |
| The turn ends or is cancelled while the tool waits | nothing (the turn is gone) | one line: the wait was cut, with the target |

### Its costs

Per call: one `GetStates` filtered to the target's candidates and the turn's area's players, one subscription
filtered to the target, one `call_service`; the turn waits for the call and for the target to play (at most 10 s).
Nothing runs afterwards. Against Home Assistant's tool: one read and one subscription more.

## Part 10: by name, in one call (added 2026-12-12 after live)

Seen on live (2026-12-12 10:01, after part 9): "Spiel SWR3" at the Dot 2 played on the Dot 2, but took Home
Assistant's `media_player__search_media` four times before `music_play` (about 4 s and three model rounds): with
`player_area` "Wohnzimmer" "Multiple entities matched", twice with `player_name` "Wohnzimmer" (the unavailable Echo)
"Service call requested response data but did not match any entities". Home Assistant's tools know the turn's device
only by its area (`async_get_match_preferences` in `homeassistant/helpers/llm.py`, 2026.12), so "here" can at best be
the room. And the search is not needed to play: Music Assistant's `music_assistant.play_media` takes "URI or name of
the item", its type "auto-determined if omitted", with `artist` and `album` to narrow a name (its action's
description in Home Assistant), and Mira calls it already for `music_queue` and `music_more`.

### Decided (2026-12-12, the maintainer)

| # | Question | Decision |
|---|---|---|
| 63 | How music is played | In one call (A): `music_play` takes what to play by its name (or a URI), with the type, the artist and the album when the user says them, and the player as before (decision 60); Mira calls `music_assistant.play_media`, which finds the item itself. Replaces `media_content_id` and `media_content_type` of part 9: the model searches nothing first. "Einfacher für das Modell" (the maintainer) |
| 64 | Searching | Home Assistant's `media_player__search_media` is hidden as well while there is an exposed Music Assistant player, with or without the domain before the name; a call of it is an unknown tool. Mira has no search tool of her own: asking whether a song exists is no use case of a voice assistant (the maintainer); a name not found comes back as Music Assistant's error (row N2); several versions are narrowed with `artist` and `album` (row N5). Supersedes decision 62 |
| 65 | Queueing and "more like" | `music_queue` and `music_more` take what they add by name the same way (the item, its type, artist and album), as they call the same action; their `media_content_id` goes. Otherwise a queue would still need the search that is gone |
| 66 | When `music_play` says "plays" (amends decision 61) | With a name Mira does not know the item's id beforehand. A target that did not play at the subscription's first state: the first later `playing`. A target that played already: the call's success (Music Assistant replaced what plays; with the same item, nothing may change that Mira could see). Seen on live: the Dot 2 stood `idle` with SWR3's id, so "the id asked for or another than before" would never have counted "Spiel SWR3" |

### What Music Assistant does (checked on the test HA, 2026-12-12)

`music_assistant.play_media` on a Music Assistant player (Echo Sauna), without `enqueue`:

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| N1 | a station by name (`media_id` "SWR3", `media_type` radio) | HTTP 200 after 0.58 s; `playing`, `media_content_id` `library://radio/1` | the subscription (decision 66) | 2026-12-12 09:19:22 |
| N2 | a name that is not found (with and without `media_type`) | HTTP 500, "Could not resolve ['…'] to playable media item"; the player unchanged | the call's error | 2026-12-12 09:19:23 |
| N3 | an album by name without a type ("Queen II") | HTTP 200; `playing`, the album's first track | the subscription | 2026-12-12 09:19:24 |
| N4 | the player plays already when the call succeeds | — | decision 66: the call's success | follows from N1 and N3; nothing to wait for |
| N5 | a track by name with `artist` ("Bohemian Rhapsody", Queen) | HTTP 200; `playing`, Music Assistant's first match: the live version of "Live Magic" | the subscription | 2026-12-12 09:19:24; the user narrows with the album |
| N6 | `enqueue` `next` or `add`, `radio_mode`, with a name (`music_queue`, `music_more`) | as rows Q2 and M2 with a URI | the call's answer | not tried separately: the same action resolves the name as in N1 to N3 |

### What changes

1. **`music_play(media, media_type?, artist?, album?, player?)`**, described as playing music, an album, an artist,
   a playlist or a station by its name in one call ("Spiel SWR3", "Spiel Queen II", "Spiel Bohemian Rhapsody von
   Queen"); `media_type` one of artist, album, track, playlist, radio, audiobook, podcast, only when the user says it
   or it is plain (a station); `artist` and `album` only when the user names them. The target as in part 9 (step 2).
   The call: `music_assistant.play_media` on the target with `media_id` and, when given, `media_type`, `artist`,
   `album`. The wait: decision 66. The log line names `media` and the type in place of the id.
2. **`music_queue(media, media_type?, artist?, album?, when?, player?)`** and **`music_more(media?, media_type?,
   artist?, album?, player?)`**: `media` in place of `media_content_id`, the rest as parts 5 and 6; their descriptions
   no longer say to search first. Where they said to play with `media_player__play_media` (decisions 20 and 26),
   they say `music_play`.
3. **Hidden while there is an exposed Music Assistant player**: Home Assistant's `media_player__search_media` and
   `media_player__play_media` (decisions 59 and 64).
4. **The section of part 1**: "Musik und Radiosender spielst du mit music_play nur auf diesen Playern, mit ihrem
   Namen; music_play findet das Stück selbst. Andere Lautsprecher können keine Musik aus Music Assistant spielen."

### What the code models, the model is told

The descriptions of `music_play`, `music_queue` and `music_more` and the section say that the item is given by its
name and that nothing is searched first; none of them names Home Assistant's media tools any more.

### Its errors

As part 9, and:

| What fails | The model gets | The log gets |
|---|---|---|
| No `media` (`music_play`, `music_queue`), or no JSON object | the tool's error naming the arguments; nothing is called | nothing (the caller logs the tool's error) |
| A `media_type` that is not one of Music Assistant's | the tool's error naming it and the types; nothing is called | nothing |
| Music Assistant finds nothing for the name (row N2) | the tool's error with Home Assistant's message ("Could not resolve …"), for the model to say that nothing was found | one line with the target, the name, the type and the error |

### Its costs

`music_play`: as part 9, one call less in the turn than search and play, and one model round less. `music_queue`
and `music_more`: as before, without the search before them.

## Part 11: a stopped player as the source, and podcasts by type (added 2026-12-19 after live)

Seen on live (2026-12-19): an episode of a podcast played on the Show Bad and was stopped there at 09:14:26 (`idle`;
title and `media_content_id` `…://podcast_episode/…` stay in its state, state history).
At 09:17 at the Dot 2 in the living room, "Ich habe vorhin oben im Bad den Podcast …", then "Ja, genau": the model
called `music_move` with `from` "Bad"; the tool answered that no Music Assistant player plays, as step 3 of part 2
counts only players that play or are paused. "Dann spiel es hier neu": `music_play` with `media` the show's name, the
episode's number and its guest, and no `media_type`, failed with "Could not resolve … to playable media item" (row N2); in the
Bad the model had passed `media_type` podcast and Music Assistant had found the podcast. The model then said things
the tools had not said (the podcast "liegt nur auf dem Bad-Display"; a wrong number for the episode); those are
the model's, not the tools' (chat history of the turns).

### Decided (2026-12-19, the maintainer)

| # | Question | Decision |
|---|---|---|
| 67 | A stopped player as the source of `music_move` | Counts, after those that play and those paused (1A): a player `idle` whose state still has a `media_content_id` (its queue is there). Also without `from` (2A): several such players are named by the tool, the model asks which (as step 3 of part 2 does for several that play). Such a source is moved with `auto_play` true (row I2; without it the target takes the queue and stays `idle`, row I1); a source that plays or is paused is moved as before |
| 68 | Podcasts and audiobooks in `music_play` | The model gives `media_type` podcast or audiobook whenever the user asks for one (2A); the descriptions of `music_play`, `music_queue` and `music_more` say so. Not chosen: Mira retrying with another type after row N2 |

### What Music Assistant does (checked on the test HA, 2026-12-19)

The test HA's Music Assistant is the one of a real house: each row played sound there (with the maintainer's go:
the Show of the test HA, `media_player.show_2`, as the source, the Show in the kitchen, `media_player.show_five_2`,
as the target). Before each move the source played "Bohemian Rhapsody" for 12 s and was stopped (`media_stop`:
`idle`, its `media_content_id` and `media_position` 11 stay).

| # | Transition | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| I1 | `transfer_queue` from a source `idle` with an item, without `auto_play` | HTTP 200 (27 ms); the target takes the queue (the source's `media_content_id`, position 11) but stays `idle`; the source loses its item | none: nothing plays, so decision 67 sets `auto_play` | 2026-12-19 09:33:02 |
| I2 | as I1 with `auto_play` true | HTTP 200 (161 ms); the target `playing` with the source's `media_content_id`, from position 11 (where it was stopped); the source `idle` without an item | the subscription of part 2, step 6 (row T2's signal) | 2026-12-19 09:33:28 |
| N7 | `play_media` of a podcast by the show's name with `media_type` podcast | HTTP 200 (1.6 s); `playing` the **oldest** episode at 75 s, not the newest | the subscription (decision 66) | 2026-12-19 09:33:42 |
| N8 | the name of the live case (show, "Folge", number, guest) with `media_type` podcast | HTTP 500 "Could not resolve …" (row N2): an episode is not found by a name with its number and guest, with the type or without | the call's error | 2026-12-19 09:33:50; without the type on live 09:17:58 |
| N9 | `play_media` with `media_type` podcast_episode and the episode's title (also with its number, also with `artist`) | HTTP 500 "The data provided is invalid or could not be processed" in 13 to 30 ms: Home Assistant's check of the call refuses the type before Music Assistant sees it | the call's error | 2026-12-19 09:45:42 |
| N10 | `play_media` with the episode's URI (`…://podcast_episode/…`, as a player's state shows it) | HTTP 200 (1.2 s); `playing` that episode | the subscription | 2026-12-19 09:45:47 |
| N11 | finding an episode through Home Assistant: `music_assistant.search` (types podcast_episode and podcast), `get_library` (type podcast_episode), `media_player/browse_media` of the show | search: only shows, no episodes; `get_library`: "Unsupported media type podcast_episode"; browsing: "Media not found"; Home Assistant's `media_browser.py` says "podcasts are left out because we cannot browse their episodes" | — | 2026-12-19, no sound |

So `media_type` podcast plays a show from its oldest episode, and through Home Assistant an episode can be played
only by its URI, which only a player's state holds (rows N9 to N11). Decision 68 alone does not
play a numbered episode; part 12 does, through Music Assistant's own interface.

### What changes

1. **`music_move`, step 3**: when none of the candidates plays or is paused, those `idle` with a `media_content_id`
   count; the target itself is none of them. One: that one; several: the tool names them with their areas and the
   model asks, without preferring the turn's area (in the room the user speaks in, other players often hold an old
   item, and the music meant comes from elsewhere). Such a source is moved with `auto_play` true (row I2), and the
   wait of step 6 is the same (row T2's signal).
2. **The descriptions** of `music_play`, `music_queue` and `music_more` say that a podcast or an audiobook is asked
   for with `media_type` podcast or audiobook (decision 68). What the code models, the model is told: the tool
   description of `music_move` says that a room where the music was stopped counts as `from`.

### Its errors

As part 2; a stopped source that does not start on the target gives the sentence of decision 58 (the move was asked
for, the target has not started playing).

### Its costs

None more: the states are read anyway (part 2, step 3).

## Part 12: a part of an item (a podcast's episode, an audiobook's chapter) through Music Assistant's own interface (added 2026-12-19)

The names of shows, episodes and books in the examples of parts 11 and 12 are chosen at random; the trials ran with
other items of the house's library.

Part 11 showed that through Home Assistant an episode cannot be found (rows N9 to N11). Music Assistant's own
interface (a WebSocket at the server's address, `/ws`) can: it lists a show's episodes and searches them, for every
provider of Music Assistant. Mira gets an optional token for it; with the token she finds the episode there and plays
it through Home Assistant as before, without it everything stays as it is (the maintainer, 2026-12-19).

### Decided (2026-12-19, the maintainer)

| # | Question | Decision |
|---|---|---|
| 69 | Where Music Assistant's address comes from | From Home Assistant (1B): every Music Assistant player's device has `configuration_url` `{server_url}/#/settings/editplayer/{player_id}` (the integration's `entity.py`); Mira takes the part before `/#/` of the **target player's** device, read from the house structure (no call). Two Music Assistant servers are no problem: each player names its own. No setting for the address |
| 70 | Where the token lives | `music_assistant.token` in mira.yaml, as a reference `${…}` to the secrets file, which is encrypted with `MIRA_SECRET_KEY` as every token entered on the page ([Editing](editing.md), Secrets). Entered on Mira's page, which shows only whether it is set (1B) |
| 71 | What the interface is used for | Only for the parts of an item (decision 72), not for searching what to play (1A): for other media Home Assistant's `play_media` by name lets Music Assistant search already (part 10), and a list of hits read out is not wanted (decision 64). Audiobooks were tried (rows B1 to B6): the interface finds them no better than Home Assistant does |
| 72 | How the model asks for a part | One field `part` ("Teil"), for a podcast's episode and an audiobook's chapter alike (the maintainer: not two fields). In `music_play` (3A; in one call, without a model round more, 2A): with `media_type` podcast an episode by its number ("12"), words of its title ("Kompost") or `newest`; with `media_type` audiobook a chapter by its number. In `music_seek` (1A): a chapter of the audiobook that plays, by its number, `next`, `previous` or `restart` |
| 73 | Whose token | A Music Assistant user with the role `user`, not `admin` (4B): searching and listing episodes need no more (row A1) |
| 74 | Without the token, or the interface fails | The behaviour of today (2): without the token the tools do not offer `part` at all (their schemas are those of today); with the token and a failure, `part` is left aside and the show plays through Home Assistant's action by its name (part 10, from its oldest episode, row N7), with no word of its own in the turn; a failure of the interface leaves its log line. The guide says what the token adds |
| 75 | The connection | One per call: connect, `auth`, the commands, close (taken in the build; about 10 ms for `auth`, row A1). No connection is kept: parts are asked for seldom |
| 77 | The token is tried before it is saved (2026-12-19, the maintainer: 2A) | On "Übernehmen" the page's save connects to the server of the first device of a Music Assistant player (decision 69) and sends `auth` with the token; only when it is taken, the token is saved. Refused: "Music Assistant hat den Token abgelehnt"; not reachable: the page says so with the address and the error; no such device in Home Assistant: the page says so. Nothing is saved in these cases. As a model's key is tried before it is saved ([Editing](editing.md)) |
| 76 | Which chapter is "next" | From the place now (`media_position`, as `music_seek` reads it, decision 43): the chapter that holds it is the current one; `next` is the start of the one after it, `previous` of the one before it, `restart` of the current one; a number N is the chapter with `position` N−1 ("Chapter N"). Taken in the build |

### What Music Assistant's interface does (checked 2026-12-19, server 2.11.0b10, schema 124)

Through the WebSocket `ws://{server}/ws`: the server sends its info first; a command is
`{"message_id", "command", "args"}`, its answer carries the same `message_id` and `result`, or `error_code` and
`details`.

| # | Step | Signal | Checked |
|---|---|---|---|
| A0 | a command without `auth` | `error_code` 20, "Authentication is required." | 2026-12-19 |
| A1 | `auth` with the token of a user with the role `user` | `result.authenticated` true, the user and its role, in 8 ms | 2026-12-19, user "mira" |
| A2 | `music/search`, `search_query` the show's name (two spellings), `media_types` [podcast] | the show, from the library (`library://podcast/…`) or from a provider (`deezer--…://podcast/…`), 40 to 670 ms | 2026-12-19 |
| A3 | `music/search` with an episode's title | no hits: the search finds shows, not episodes | 2026-12-19 |
| A4 | `music/podcasts/podcast_episodes`, `item_id` and `provider_instance_id_or_domain` of the show, `search` the episode's number, with or without "#", or its guest's name | exactly that episode, its `uri` `deezer--…://podcast_episode/…`, 28 to 650 ms | 2026-12-19 |
| A5 | the same with `search` a word that is in three titles | those three episodes | 2026-12-19 |
| A6 | the same without `search`, `limit` 1 | the newest episode first | 2026-12-19 |
| A7 | `sort_field` `release_date` | `error_code` 3, "invalid": not a sort field; the default order is newest first | 2026-12-19 |
| A8 | the episode's `uri` played through Home Assistant (`music_assistant.play_media`, row N10) | `playing` that episode | 2026-12-19 09:45:47 |

### Audiobooks (tried 2026-12-19)

The house's Music Assistant holds several hundred audiobooks; radio plays come one item per episode, numbered in
their names in several forms ("001 Title", "Folge 1: Title", "01/Title"); none of those has chapters (`music/audiobooks/get`: `chapters` empty). Through Home Assistant (`play_media`,
`media_type` audiobook, on the test HA's Show, sound) and through the interface (`music/search`, `media_types`
[audiobook]):

| # | Asked for | Home Assistant plays | The interface finds |
|---|---|---|---|
| B1 | an episode of a radio play series by its title | the library's item of that title, right | the same first, then a provider's item of the same title |
| B2 | the title, with `artist` the series | the provider's item of that title, right | — |
| B3 | the series and "Folge 1" | another episode (126), **wrong**, reported as `playing` | episodes 126, 125, 127, 100: episode 1 not among them |
| B4 | a book's title that two editions have | the provider's edition, not the library's | the provider's first, the library's second |
| B5 | another series and "2" | its episode 8, **wrong** | 8, 7, 2, 1: "2" third |
| B6 | `music/audiobooks/library_items` with `search` the series (its author) | — | nothing: the library's search looks at names only |

**Chapters of one large file** (a novel, `library://audiobook/12`, an m4b of about 17 hours from the
local files):

| # | Step | Result | Checked |
|---|---|---|---|
| C1 | `music/audiobooks/get` of the library item | `chapters` empty; `metadata.chapters` 258 entries, each `position`, `name` ("Chapter 1" … "Chapter 258"), `start` and `end` in seconds (8 to 16 ms); the same from the file provider. Home Assistant shows none of it (the player's state has `media_position` and `media_duration` only) | 2026-12-19 |
| C2 | `media_player.media_next_track` while it plays | HTTP 200; the position stays (3 s): no jump to the next chapter | 2026-12-19 10:33:18, test HA's Show, sound |
| C3 | `media_player.media_seek` to 227.3 (the start of chapter 3) | `playing` at 227 | 2026-12-19 10:33:22 |
| C4 | stopped at 228, then `play_media` of the same audiobook again | `playing` at 227: Music Assistant resumes where it stopped, through Home Assistant already | 2026-12-19 10:33:29 |

So for audiobooks the interface searches as Home Assistant does: a title is found either way; a series and a number
are found by neither (B3, B5). Picking the number out of the hits would mean reading titles of every kind ("001 …",
"Folge 1: …", "01/…"); not done (decision 71).

### What changes

1. **`part` is offered only with the token** (decision 74): `music_play` and `music_seek` list it only while
   `music_assistant.token` is set; without it their schemas and descriptions are those of today.
2. **`music_play(…, part?)` with `media_type` podcast** (rows A2 to A8), before the play:
   1. **The address**: from the target's device (decision 69); a target without one: as without `part`, with a log
      line naming the player.
   2. **Connect and `auth`** (row A1).
   3. **The show**: `music/search` with `media` and `media_types` [podcast], `limit` 5; the first hit. None: the tool
      says the show is not found; nothing plays.
   4. **The episode**: `music/podcasts/podcast_episodes` of the show with `search` the part (for `newest` no search),
      `limit` 5 (`newest`: 1). One: that one. None: the tool says so with the show's name; nothing plays. Several: the
      tool names their titles, the model asks which; nothing plays.
   5. **Play**: the episode's `uri` as `media` of the play of part 10, without `media_type`; the wait is decision 66.
3. **`music_play(…, part?)` with `media_type` audiobook** (rows C1 to C4): the play of part 10 as without `part`;
   once it plays (decision 66), the chapters of the item that plays (its `media_content_id`, read from the target's
   state after the play) as in 5, and a jump to the chapter's start with `media_seek` (row C3). A chapter not there
   (none, or N beyond the last): the book plays where it stood, and the answer says the chapter is not there, with
   the number of chapters.
4. **`part` with another type, or without one**: left aside, with a log line; the play as without it.
5. **The chapters** of an item: `music/audiobooks/get` with the item's id and provider, read from its URI
   (`library://audiobook/12`: provider `library`, id `12`; `{provider}://audiobook/{id}` the same way);
   `metadata.chapters`, each with `position`, `start` and `end` in seconds (row C1).
6. **`music_seek(…, part?)`**: the player as before (decision 42); the item that plays must be an audiobook (`://audiobook/`
   in its `media_content_id`), else the tool says that chapters are there only in audiobooks. Its chapters as in 5,
   the target by decision 76, and `media_seek` to the target's start, as `position` does. No chapters: the tool says
   the book has none; nothing is wound.
7. **The setting** (decision 70): one field on Mira's page for the token; mira.yaml `music_assistant: token:`. It is
   tried before it is saved (decision 77): one connection with `auth` (with the retry of Its errors when the server
   is not reached), a log line when it is refused or not reached.

### What the code models, the model is told

- With the token, `music_play`'s schema has `part`: "the part of what plays: for a podcast an episode by its number,
  words of its title or newest; for an audiobook a chapter by its number; only when the user asks for one"; the
  type's description says that an episode or a chapter is given as `part`, the show or the book as `media`.
- With the token, `music_seek`'s schema has `part` ("a chapter of the audiobook that plays: its number, next,
  previous or restart"), and its description names the chapters ("Nächstes Kapitel", "Spring zu Kapitel 12").
- The answers name what played: the episode's title, the chapter's number and the number of chapters.

### Its errors

| What fails | The model gets | The log gets |
|---|---|---|
| No token | nothing: `part` is not offered (decision 74) | nothing |
| The player's device has no `configuration_url` | `music_play`: as without `part`; `music_seek`: a sentence that chapters cannot be read now | one line with the player |
| Connecting fails, the connection is lost, a timeout (retryable) | after the retries, as for the device without an address | a line per retry and one on giving up, with the address and what happens instead |
| `auth` refused (wrong or revoked token; fatal) | as for the device without an address | one line with the address and Music Assistant's `details` |
| A command answers with `error_code` (fatal) | as for the device without an address | one line with the command, its arguments and `details` |
| An answer that does not parse | as for the device without an address | one line with the command and the start of the answer |
| Show, episode or chapter not found, several episodes, no chapters, not an audiobook | a sentence saying so (with the titles to choose from, or the number of chapters) | nothing (no error) |

The retry ([Retries](retry.md), `internal/retry`): a refused or lost connection and a timeout are retryable, twice,
waiting 0.5 s and 1 s; each call's bound is 10 s (`// real time:` a safety net; the server answered within 0.7 s).
Everything else is fatal.

### Its costs

An episode: one WebSocket connection, `auth`, `music/search` and `music/podcasts/podcast_episodes` (together about
0.1 to 1.4 s on live), then the play of part 10. A chapter: the play (or, in `music_seek`, one `GetStates`), one
connection with `auth` and `music/audiobooks/get` (about 20 ms on live; the answer grows with the chapters, 258 in
the largest tried), one `media_seek`. Nothing else grows: `limit` 5. Without `part`: nothing more.

## Errors

| What fails | Who learns of it | What happens |
|---|---|---|
| The registries cannot be read | the log, as for every rebuild (`structure rebuild failed`) | the last structure stays, with its players |
| The model still picks another player | the user, by Home Assistant's error in the turn, as today | nothing of Mira's own; the model may try again |
| Music Assistant is not installed | — | no section |

## Costs

No call of its own: the registries are read anyway. The section grows with the number of exposed Music Assistant
players (a line per area, a name per player; on live about 20 names, a few hundred characters), once in the shared
prefix.

## Steps

1. **The players in the structure and the section in layer 1** (`internal/ha/structure`, `internal/prompt`,
   `internal/conversation`, `internal/music`). Scenarios MU-01 to MU-04.
2. **`music_move`** (`internal/music`). Scenarios MU-05 to MU-09.
3. **On live**: "Spiel … in der Küche" goes to the Music Assistant player at once; "Nimm die Musik mit ins Bad"
   moves it. Left for the maintainer (it plays music in the house).
4. **`music_group`** (part 3; `internal/music`, `cmd/mira`). Scenarios MU-10 to MU-17. Built 2026-11-20; the run on live
   (adding, taking out, row G2) is left for the maintainer.
5. **Radio through Music Assistant** (part 4; `cmd/mira`, `internal/music`). Scenarios MU-18 and MU-19. Built 2026-11-20.
6. **`music_queue`** (part 5; `internal/music`, `cmd/mira`). Scenarios MU-20 to MU-26. Built 2026-11-20; the run on
   live ("Spiel danach …" while music plays, row Q4) is left for the maintainer.
7. **`music_more`** (part 6; `internal/music`, `cmd/mira`). Scenarios MU-27 to MU-33. Built 2026-11-20; the run on
   live ("Spiel mehr davon" while music plays, "Spiel was wie Queen", row M4) is left for the maintainer.
8. **Ducking** (part 7; `internal/music`, `cmd/mira`, `internal/tools`). Scenarios MU-35, MU-37 to MU-41
   (MU-34 and MU-36 retired). Built 2026-11-20; setting back changed the same day after live (decision 35: a volume
   tool call is the signal, no value is compared), and the players that lower themselves are recognised by their
   device's manufacturer (decision 39). The run end to end on the test HA (a turn with a follow-up on the fake
   satellite while a Music Assistant player of its area plays) is open.
9. **`music_seek`** (part 8; `internal/music`, `cmd/mira`). Scenarios MU-42 to MU-48. Built 2026-11-20; the run on
   live ("Spring dreißig Sekunden vor" while music plays, rows S3 and S4) is left for the maintainer.
10. **A player named like its area, where the player that plays is looked for** (decision 49; `internal/music`: one
    helper for `music_move`'s `from` and the `player` of `music_queue`, `music_more` and `music_seek`). Scenario MU-49.
    Built 2026-11-20; the run on live ("Spring zehn Sekunden vor" in the living room while the Onkyo plays) is left
    for the maintainer.
11. **"Hier" is the device the user speaks to** (decision 50; `internal/music`, `cmd/mira`). Scenarios MU-50 to
    MU-52. Built 2026-11-29. Not run end to end and without an eval: the test HA's Music Assistant players are those
    of a real house, so a move plays music there. The run on live ("Spiel die Musik hier weiter" at the Dot 2 in the
    living room) is left for the maintainer.
12. **One tool for every volume** (`volume`, decisions 51 to 55; `internal/music`, `internal/tools`, `cmd/mira`).
    Scenarios MU-53 to MU-58; MU-40 narrowed to setting back. Built 2026-11-30 as a fix after live (0.43.2); the run
    on live ("Musik lauter", "Musik auf 20 Prozent" while the Onkyo plays) is left for the maintainer.
13. **The room the user speaks in is the device; a target not there is none** (decisions 56 and 57;
    `internal/music`, `cmd/mira`). Scenarios MU-59 to MU-61. The tool's description says the room the user speaks
    in stands for the device (MU-61): what the code models, the model is told. The log line of step 5 with `to`.
    Built 2026-12-10; the run on live ("Spiel die Musik hier weiter" at the Dot 2) is left for the maintainer.
14. **"Moved" only when the target plays** (decision 58, row T2; `internal/music`, `cmd/mira`). Scenarios MU-62 and
    MU-63. Row T2 tried on the test HA 2026-12-10 with the maintainer's go: the signal comes before the call's
    answer, so the subscription is opened first and its states count from then on. Built 2026-12-10
    (`haws.Client.WatchEntity`); the run on live is left for the maintainer.
15. **Row P3 on the test HA** (part 9): `media_player.play_media` of an album on a Music Assistant player with a
    subscription to it, and the state that comes; it plays music in the house (with the maintainer's go). Its result
    goes into row P3, and step 4 of part 9 follows it. Done 2026-12-12 with the maintainer's go.
16. **`music_play`** (part 9, decisions 59 to 62; `internal/music`, `cmd/mira`). Scenarios MU-64 to MU-69. Built
    2026-12-12; the run on live ("Spiel SWR3" at the Dot 2) is left for the maintainer.
17. **By name, in one call** (part 10, decisions 63 to 66; `internal/music`, `cmd/mira`). Scenarios MU-75 to MU-80.
    Rows N1 to N5 tried on the test HA 2026-12-12 with the maintainer's go. Built 2026-12-12; the run on live ("Spiel
    SWR3" at the Dot 2: one call, one model round) is left for the maintainer.
18. **Rows I1, I2, N7 and N8 on the test HA** (part 11): done 2026-12-19 with the maintainer's go.
19. **A stopped player as the source, podcasts by type** (decisions 67 and 68; `internal/music`, `cmd/mira`).
    Scenarios MU-81 to MU-83. Built 2026-12-19, not released; the run on live ("Spiel den Podcast aus dem Bad hier
    weiter" at the Dot 2 after stopping it in the Bad) is left for the maintainer.
20. **A part of an item through Music Assistant's interface** (part 12, decisions 69 to 76): rows A0 to A8, B1 to
    B6 and C1 to C4 tried 2026-12-19. To build: the client of Music Assistant's interface (`internal/massapi`),
    `part` in `music_play` and `music_seek`,
    the setting and its field on the page, and the guide (de, en): what the token adds (a single episode; without
    it a show plays from its first episode) and how to make a token of a user with the role `user`. Scenarios to be
    written with the build: MU-84 to MU-94. Built 2026-12-19, not released; the run on live (a podcast's episode by its number, an audiobook from a
    chapter on, "Nächstes Kapitel" at the Dot 2, with the token on the page) is left for the maintainer.
21. **A device without a player of its own takes the only one in its room** (decision 78, issue #25;
    `internal/music`). Scenarios MU-96 to MU-98; MU-51 narrowed to rooms with several players. The descriptions of
    both tools and the guide (de, en) say it. Built 2026-12-27.
22. **A volume while nothing plays is the satellite's speaker** (decision 79, issue #31; `internal/music`,
    `cmd/mira`). Scenarios MU-99 to MU-102; MU-56 narrowed. The tool's texts in German, English and Italian,
    and the guide (de, en) say it. What the model decides is an eval (`evals/scenarios`): "Stell die Lautstärke auf
    40 Prozent" calls `volume` with `level` 40, without `name` and `area`
    (`125-lautstaerke-ohne-musik.yaml`; `setup.volumes` and `volume` in `entity_state` are new in the runner). Built
    2026-12-30; the run on live is left for the maintainer.
