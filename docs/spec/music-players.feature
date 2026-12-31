# Scenarios of docs/spec/music-players.md. Every scenario has a number (MU-01, …); the Go test that checks it carries
# the number in its name (TestMU01_…). @step1 is the players in the prefix, @step2 music_move, @step4 music_group, @step5 radio through Music Assistant,
# @step6 music_queue, @step7 music_more, @step8 ducking, @step9 music_seek, @step10 a player named like its area
# where the player that plays is looked for, @step11 "hier" is the device the user speaks to.

Feature: MU Music with Music Assistant

  @step1
  Scenario: MU-01 The exposed Music Assistant players are in the prefix, per area
    Given exposed players of Music Assistant in the living room, the kitchen and without an area
    When the prompt's prefix is built
    Then its system message has the section Musik after the house structure, with one line per area and the names
    And the sentence that music plays only on these players

  @step1
  Scenario: MU-02 Other players are not named
    Given the speaker of a satellite, a Music Assistant player that is not exposed and one that is disabled
    When the section is built
    Then none of them is in it

  @step1
  Scenario: MU-03 Without Music Assistant players there is no section
    Given a house without Music Assistant
    When the prompt's prefix is built
    Then its system message has no section Musik

  @step1
  Scenario: MU-04 The section changes only with the players
    Given a built house structure
    When it is built again from the same registries, and then with a Music Assistant player renamed
    Then the structure is the same the first time and differs the second time

  @step2
  Scenario: MU-05 music_move is there only with Music Assistant players
    Given a house with exposed Music Assistant players, and one without
    When Mira offers her tools
    Then music_move is offered in the first and not in the second

  @step2
  Scenario: MU-06 The source is the player that plays
    Given the kitchen's player plays and the others do not
    When music_move runs with to "Bad" and no from
    Then the music moves from the kitchen's player
    And with players playing in the kitchen and the living room it moves the one in the area of the turn's satellite
    And when that is neither, nothing moves and the answer names both

  @step2
  Scenario: MU-07 The target is a room with one player, or a player by name
    Given the bathroom with one Music Assistant player and the living room with two
    When music_move runs with to "Bad", with to "Wohnzimmer" and with to "Onkyo"
    Then the first moves to the bathroom's player, the second moves nothing and names both, the third moves to Onkyo

  @step2
  Scenario: MU-08 The move is Music Assistant's transfer_queue
    Given the kitchen's player plays
    When music_move runs with to "Bad"
    Then music_assistant.transfer_queue is called with the bathroom's player and source_player the kitchen's
    And the answer names both players with their rooms

  @step2
  Scenario: MU-09 What cannot be moved says why
    Given no player plays, or the target is the player that plays, or Home Assistant refuses the move
    When music_move runs
    Then the answer says that no music plays, that it plays there already, or Home Assistant's error, and the log has the refusal

  @step4
  Scenario: MU-10 music_group is there only with Music Assistant players
    Given a house with exposed Music Assistant players, and one without
    When Mira offers her tools
    Then music_group is offered in the first, with the examples "Spiel das auch im Bad", "Mach die Musik überall an" and "Nimm das Bad wieder raus", and not in the second

  @step4
  Scenario: MU-11 A room is added to the player that plays
    Given the kitchen's player plays
    When music_group runs with add "Bad"
    Then media_player.join is called on the kitchen's player with group_members the bathroom's
    And the answer names both with their rooms, and the log has the join
    And with players playing in the kitchen and the living room the one in the area of the turn's satellite leads
    And several rooms in one add are one join

  @step4
  Scenario: MU-12 "Überall" adds every other player
    Given the kitchen's player plays
    When music_group runs with add "all" (an identifier, docs/spec/i18n.md, decision 18; words are no longer read)
    Then one join on the kitchen's player adds every other Music Assistant player

  @step4
  Scenario: MU-13 A room with two players adds both; who is in the group already is left out
    Given the kitchen's player plays and the living room has two players
    When music_group runs with add "Wohnzimmer"
    Then both are added in one join
    And when one of them is in the kitchen's group already, only the other is added
    And when all are in it already, nothing is called and the answer says so

  @step4
  Scenario: MU-14 A player is taken out with unjoin; one not in a group is named
    Given the bathroom's player plays in a group with the kitchen's
    When music_group runs with remove "Bad, Onkyo"
    Then media_player.unjoin is called on the bathroom's player and not on Onkyo
    And the answer names the bathroom's player as taken out and Onkyo as in no group, and the log has the unjoin

  @step4
  Scenario: MU-15 The player that plays can be taken out
    Given the kitchen's player leads a group with the bathroom's
    When music_group runs with remove "Küche"
    Then media_player.unjoin is called on the kitchen's player

  @step4
  Scenario: MU-16 Unknown rooms and no music say so
    Given no player plays, or a room without a Music Assistant player, or players playing in two rooms, neither the turn's
    When music_group runs
    Then nothing is called and the answer says that no music plays, that the room is unknown with the players, or names both
    And a call with neither add nor remove is the tool's error

  @step4
  Scenario: MU-17 What Home Assistant refuses is the tool's error
    Given Home Assistant refuses the join or the unjoin, or the states cannot be read
    When music_group runs
    Then the tool's error has Home Assistant's message and the log has a line

  @step5
  Scenario: MU-18 radio_play is there only without Music Assistant players
    Given a house with an exposed Music Assistant player, and one without
    When Mira offers her tools
    Then radio_play is offered in the second and not in the first

  @step5
  Scenario: MU-19 The section says that radio stations play on these players too
    Given exposed Music Assistant players
    When the section is built
    Then its rule names music and radio stations

  @step6
  Scenario: MU-20 music_queue is there only with Music Assistant players
    Given a house with exposed Music Assistant players, and one without
    When Mira offers her tools
    Then music_queue is offered in the first only, its description has the example sentences in German and English
    And it tells the model to search first with media_player__search_media and that media_player__play_media replaces what plays

  @step6
  Scenario: MU-21 "next" and "end" are Music Assistant's enqueue next and add on the player that plays
    Given the kitchen's player plays
    When music_queue runs with a hit of the search and when "next", "end" or none
    Then music_assistant.play_media is called on the kitchen's player with the hit and enqueue "next", "add" and "add"
    And the states are read once, filtered to the Music Assistant players, and the answer names the player, its room and next or the end
    And a paused player is queued on as well

  @step6
  Scenario: MU-22 With music in several rooms the turn's room wins, else the tool names them
    Given players play in the kitchen and in the living room
    When music_queue runs in a turn in the kitchen, and in one in the bathroom
    Then the first is queued on the kitchen's player, the second calls nothing and names both for the model to ask

  @step6
  Scenario: MU-23 A room or a player the user names is where it is queued
    Given players play in the kitchen and in the living room
    When music_queue runs in the kitchen with player "Wohnzimmer", "Onkyo" or "Garage"
    Then the first two are queued on the living room's player that plays, reading only the named players
    And "Garage" calls nothing and the answer names the players

  @step6
  Scenario: MU-24 When nothing plays, the model is told to play the item instead
    Given no Music Assistant player plays, or none in the room named
    When music_queue runs
    Then nothing is called and the answer says that no music plays and to play the hit with media_player__play_media

  @step6
  Scenario: MU-25 After a radio station the item is queued all the same, and the answer says it comes on "weiter"
    Given the kitchen's player plays a station (its media_content_id library://radio/1 or radiobrowser://radio/…)
    When music_queue runs
    Then the hit is queued and the answer says that it comes only when the user says "weiter"
    And with a song playing the answer says nothing of a station

  @step6
  Scenario: MU-26 What fails is the tool's error and names its input
    Given Home Assistant refuses the call, the states cannot be read, the media_content_id is missing or when is unknown
    When music_queue runs
    Then the tool's error has Home Assistant's message or the arguments, nothing is queued
    And a refusal's log line names the player, the media id and the enqueue mode

  @step7
  Scenario: MU-27 music_more is there only with Music Assistant players
    Given a house with exposed Music Assistant players, and one without
    When Mira offers her tools
    Then music_more is offered in the first only, its description has the example sentences in German and English
    And it tells the model to search first with media_player__search_media when the user names what it should be like
    And both its arguments are optional

  @step7
  Scenario: MU-28 Without a hit, the seed is the item that plays, appended in radio mode
    Given the kitchen's player plays a song
    When music_more runs without media_content_id
    Then music_assistant.play_media is called on the kitchen's player with the song's media_content_id, enqueue "add" and radio_mode
    And the states are read once, filtered to the Music Assistant players, and the answer names the player, its room and that similar music follows
    And a paused player is used as well, also when the tool is called without arguments

  @step7
  Scenario: MU-29 With a hit, the hit is the seed, after a station too
    Given the kitchen's player plays a song, or a station
    When music_more runs with a hit of the search
    Then the hit is the seed and the answer says that music like the hit follows
    And after a station the answer says that it comes only when the user says "weiter"

  @step7
  Scenario: MU-30 The player is found as music_queue's
    Given players play in the kitchen and in the living room
    When music_more runs in the kitchen, in the bathroom, and in the kitchen with player "Wohnzimmer", "Onkyo" or "Garage"
    Then the kitchen's player is used, the bathroom's turn names both for the model to ask, the named ones use the living room's player
    And "Garage" calls nothing and the answer names the players

  @step7
  Scenario: MU-31 When nothing plays, nothing is called; with a hit the model is told to play it
    Given no Music Assistant player plays
    When music_more runs without a hit and with one
    Then nothing is called, the first answer says that no music plays and the second to play the hit with media_player__play_media

  @step7
  Scenario: MU-32 A station or a player that does not say what it plays calls nothing without a hit
    Given the kitchen's player plays a station (library://radio/1 or radiobrowser://radio/…), or has no media_content_id
    When music_more runs without a hit
    Then nothing is called; for the station the answer says that "more of this" works with songs, not a station
    And without a media_content_id the answer tells the model to ask the user, and a log line names the player

  @step7
  Scenario: MU-33 What fails is the tool's error and names its input
    Given Home Assistant refuses the call, the states cannot be read, or the arguments are no JSON object
    When music_more runs
    Then the tool's error has Home Assistant's message or the arguments, nothing is appended
    And a refusal's log line names the player and the seed

  # MU-34 (the players that play go down, without one of the satellite's own device) was retired on 2026-11-20
  # with decision 39: the players that lower themselves are recognised by their device's manufacturer, in any
  # area; replaced by MU-41.

  @step8
  Scenario: MU-35 The follow-up question keeps the music low; idle sets it back
    Given the kitchen's player plays at 60 %
    When the kitchen's satellite goes listening, processing, responding, listening (the follow-up), processing, responding
    Then the player is lowered once, to 20 %
    And when the satellite is idle, or unavailable, the player is set back to 60 %, also when it was stopped during the turn

  # MU-36 (a volume found changed at the end of the turn stays) was retired on 2026-11-20 with the change of
  # decision 35 after live: devices round the volume, so no value is compared any more; replaced by MU-40.

  @step8
  Scenario: MU-37 Two satellites in one room: the music comes back when both are idle
    Given two satellites in the living room
    When the first starts listening, then the second, then the first is idle
    Then the music is lowered once and stays low
    And it is set back when the second is idle too, or is removed

  @step8
  Scenario: MU-38 What fails leaves a log line and the rest goes on
    Given reading the players fails, or Home Assistant refuses volume_set for one player, or the watch cannot start
    Then a failed read when lowering lowers nothing for the turn, with a log line naming the players
    And a refused player stays as it is while the others go down and come back
    And a refused setting back leaves a log line that the player stays lowered
    And a watch that cannot start is the background task's error

  @step8
  Scenario: MU-39 The subscription's handler only signals
    Given ducking runs on a watch of the satellites
    When many state changes come at once on the connection's read loop
    Then the handler never blocks, and the goroutine lowers and sets back from the satellite's states

  @step8
  Scenario: MU-40 Setting back sets the volume before, without reading the players
    Given in the living room the Onkyo (70 %), the Sonos (50 %) and a Cast group (90 %) were lowered while a satellite there listens
    When the satellite is idle and the Onkyo reports 6 % (the device rounded Mira's 23 %)
    Then all three are set back to their volumes before, without reading their states
    # Until 2026-11-30 also: a volume tool call of Home Assistant kept the players it reached (decision 35); replaced by MU-53 to MU-58.

  @step8
  Scenario: MU-41 While a satellite listens, the players that play in its area go down to a third, but not those that lower themselves
    Given in the living room the Onkyo plays at 70 %, the Sonos is paused, and two players whose devices' manufacturer is TECHO5 and EchoLocal play
    And Mira has seen the satellites' states once
    When the living room's satellite starts listening
    Then the living room's players are read once, without the TECHO5 and EchoLocal players
    And only the Onkyo is set to 23 % with media_player.volume_set, and a log line names it with both volumes
    And a satellite without an area lowers nothing and reads nothing
    And a player at 1 % or less is left as it is (its third is not below it)
    And the manufacturer is the one the device registry gives the player's device

  @step9
  Scenario: MU-42 music_seek is there only with Music Assistant players, and says it is not HassMediaNext
    Given a house with exposed Music Assistant players, and one without
    When Mira offers her tools
    Then music_seek is offered only in the first, with seconds, position and player, none of them required
    And its description in German and English has the example sentences and says that HassMediaNext is not for winding

  @step9
  Scenario: MU-43 Relative: from the current place by the clock while playing, from the position while paused
    Given the kitchen's player plays at 1:00, reported 10 s ago, in a song of 5:00
    When music_seek runs with seconds 30
    Then media_player.media_seek is called with seek_position 100 and the answer names 1:40 and the player with its room
    And with seconds -120 the target is 0
    And when the player is paused at 1:00 with the same report, seconds 30 gives 90

  @step9
  Scenario: MU-44 Absolute: the position is the target, also without a known place or length
    Given the kitchen's player plays
    When music_seek runs with position 0, or 180 without media_position and media_duration
    Then media_seek is called with 0, or with 180

  @step9
  Scenario: MU-45 Beyond the end, a station or no known place: nothing is called
    Given the kitchen's player plays at 4:50 in a song of 5:00, or a station, or does not report media_position
    When music_seek runs with seconds 30, or position 400
    Then nothing is called, and the answer says that the song ends at 5:00, that a station cannot be wound, or that the player does not tell its place
    And a station is not wound with position either

  @step9
  Scenario: MU-46 The player is found as music_queue's
    Given players play in the kitchen and in the living room
    When music_seek runs in the kitchen, in the bathroom, and in the kitchen with player "Wohnzimmer", "Onkyo" or "Garage"
    Then the first seeks on the kitchen's player, the second calls nothing and names both
    And "Wohnzimmer" and "Onkyo" seek on the Onkyo, "Garage" calls nothing and names the players
    And when nothing plays nothing is called and the answer says so

  @step9
  Scenario: MU-47 Exactly one of seconds and position
    Given the kitchen's player plays
    When music_seek runs with both, with neither, with a position below 0, or with arguments that are no JSON object
    Then the tool's error names the arguments and nothing is read or called

  @step9
  Scenario: MU-48 What fails is the tool's error and names its input
    Given Home Assistant refuses the seek, or the states cannot be read
    When music_seek runs
    Then the tool's error has Home Assistant's message or the read's error, with a log line
    And a refusal's log line names the player and the target position

  @step10
  Scenario: MU-49 Where the player that plays is looked for, a player named like its area stands for the area too
    Given the living room has an idle player named "Wohnzimmer" and the Onkyo, which plays
    When music_seek, music_queue or music_more runs with player "Wohnzimmer", or music_move with from "Wohnzimmer"
    Then the Onkyo is wound, gets the item or more of the same, or its music moves
    And when the player named "Wohnzimmer" plays, it is the one taken
    And music_move with to "Wohnzimmer" still moves to the player named "Wohnzimmer"

  @step11
  Scenario: MU-50 "Hier" is the player of the device the user speaks to, not the room
    Given the living room with three Music Assistant players, one of them named "Wohnzimmer"
    And the turn comes from a satellite whose device has the same name, manufacturer and model as the player "Dot 2"
    When music_move runs without to
    Then the music moves to "Dot 2"
    And a Music Assistant player on the satellite's own device wins over one matched by its name

  @step11
  Scenario: MU-51 Without a player of its own, nothing moves and the tool names the room's players
    Given a turn from a device with no matching Music Assistant player, a turn without a device, and a device two players match, in a room with several players
    When music_move runs without to
    Then nothing moves, the answer says the device has no player of its own and names the players of the turn's area
    And with two that match the log names the device and both

  @step11
  Scenario: MU-52 The tool tells the model to leave to out for "hier"
    When Mira offers music_move
    Then its description says that "hier" and "auf diesem Gerät" leave to out, and a room is said by its name
    And to is not required

  @step12
  Scenario: MU-53 "Musik lauter" while Mira lowered the music: from the volume before, set when the turn ends
    Given in the living room the Onkyo played at 70 % and Mira lowered it while the Show listens
    When the model calls volume with step 1 in a turn of the living room
    Then nothing is called now, the music stays low while the turn lasts
    And when the Show is idle the Onkyo is set to 80 %, and a log line names it with both volumes
    And the tool's result names the Onkyo at 80 % and that the music comes back with it after the answer
    And the request runs in the ducker's goroutine: a lowering that is due is done before; a ducker that stopped is the tool's error

  @step12
  Scenario: MU-54 Steps and a level, within 0 and 100 %
    Given the Onkyo was lowered from 70 %
    Then step -2 sets it back to 50 %, level 20 to 20 %, step 6 to 100 %, step -9 to 0 %
    And both step and level, neither, a level outside 0 to 100, or a step that is no whole number is the tool's error naming the arguments

  @step12
  Scenario: MU-55 Not lowered: the area's playing players at once, from their volume now
    Given in the kitchen a Music Assistant player plays at 40 % and nothing is lowered there
    When the model calls volume with step 1 and area "Küche" (or in a turn of the kitchen without area)
    Then the kitchen's players are read once and the playing one is set to 50 % at once with media_player.volume_set
    And Home Assistant refusing it is the tool's error naming the player, with a log line
    And reading the players failing is the tool's error with the cause; nothing is set
    And a speaker that is no Music Assistant player counts too (radio without Music Assistant)
    And in a turn whose area Mira lowered nothing in (only a player that lowers itself plays), that player is set at once
    And a log line names the players set with both volumes

  @step12
  Scenario: MU-56 Nothing plays, several rooms, an unknown area, a name
    When no player plays in the area and the turn has no satellite, the tool sets nothing and says no music plays there (with a satellite: MU-99)
    And in a turn without an area, with music in two areas, it sets nothing and names them
    And an area Mira does not know is said, with the areas that have media players
    And a name of one media player sets it at once from its volume now; a name of none is said

  @step12
  Scenario: MU-57 A name of a lowered player steps from its volume before
    Given the Onkyo was lowered from 70 %
    When the model calls volume with step 1 and name "Onkyo"
    Then nothing is called now, and when the turn ends the Onkyo is set to 80 %, the other lowered players to their volume before

  @step12
  Scenario: MU-58 One tool for every volume: Home Assistant's volume tools are hidden
    Then HassSetVolume and HassSetVolumeRelative of Home Assistant's server, with or without the domain before the intent, are not listed and a call of one is an unknown tool
    And muting and the tools of other servers stay
    And the description of volume says the tool finds the music's player itself and steps 10 % from the volume before Mira listened; its arguments are step, level, name and area

  @step13
  Scenario: MU-59 The room the user speaks in is the device's own player
    Given the living room with the Music Assistant players "Wohnzimmer" (another Echo), "Dot 2" and "Onkyo"
    And the turn comes from the Dot 2's satellite, whose device matches the player "Dot 2"
    When music_move runs with to "Wohnzimmer" (the area's name, also the other Echo's name)
    Then the music moves to "Dot 2"
    And with to "Onkyo" it moves to the Onkyo, and with to "Küche" to the kitchen's player
    And from a device without a player of its own, to "Wohnzimmer" is taken as before (a name wins over an area)
    And the log line of the move names to as given and that the target is the room the user speaks in

  @step13
  Scenario: MU-60 A target that is not there is none
    Given the player "Show Five" in the kitchen is unavailable, and in the bathroom one of two players is
    When music_move runs with to "Show Five"
    Then nothing moves, transfer_queue is not called
    And the answer says Show Five is not reachable and names the players of the turn's area that are there
    And a log line names the target and its state
    And with to "Bad" the unavailable player is left out and the music moves to the other one
    And a player that Home Assistant does not report counts as not there

  @step13
  Scenario: MU-61 The tool tells the model that the room the user speaks in is the device
    When Mira offers music_move
    Then the description of to says that the room the user speaks in stands for the device the user speaks to

  @step14
  Scenario: MU-62 "Moved" only when the target plays
    Given the music plays in the bedroom
    When music_move moves it to the kitchen
    Then Mira subscribes to the kitchen's player before transfer_queue is called
    And the answer says the music was moved only after a state of the kitchen's player with playing and the source's media_content_id comes
    And that state counts also when it comes before the call's answer
    And the first state of the subscription (the state the player had) does not count, nor a playing state with other media
    And the subscription is closed when the tool answers

  @step14
  Scenario: MU-63 The target does not start
    Given the music plays in the bedroom and the kitchen's player takes the move but does not play
    When the bound of 10 s passes on the test's clock, or the player turns unavailable first
    Then the answer says the move was asked for but the kitchen's player has not started playing
    And a log line names source, target, the last state and the time waited
    And when the turn is cancelled while the tool waits, the wait ends, the subscription is closed and a log line says so
    And a subscription that cannot be opened is the tool's error, and transfer_queue is not called

  @step16
  Scenario: MU-64 music_play replaces Home Assistant's play_media while there are Music Assistant players
    Given an exposed Music Assistant player
    Then music_play is offered, and media_player__play_media of Home Assistant's server, with or without the domain before the name, is not listed and a call of it is an unknown tool
    And without Music Assistant players music_play is not offered and media_player__play_media stays
    And media_player__search_media stays in both cases

  @step16
  Scenario: MU-65 "Spiel SWR3" here plays on the device's own player
    Given the living room with the Music Assistant players "Wohnzimmer" (another Echo, unavailable), "Dot 2" and "Onkyo"
    And the turn comes from the Dot 2's satellite
    When music_play runs with the station's id and without player, or with player "Wohnzimmer"
    Then media_player.play_media is called on "Dot 2"
    And with player "Onkyo" on the Onkyo, with player "Küche" on the kitchen's player

  @step16
  Scenario: MU-66 A player not there is no target
    Given the player "Show Five" is unavailable
    When music_play runs with player "Show Five"
    Then nothing is called, the answer says Show Five is not reachable and names the players of the turn's area that are there
    And a log line names the target and its state

  @step16
  Scenario: MU-67 "Plays" only when the target plays the new media
    When music_play runs for a station on the kitchen's player
    Then Mira subscribes to the player before media_player.play_media is called
    And the answer says it plays only after a later state with playing comes, also before the call's answer (since decision 66, see MU-77)
    And for an album, its first track playing counts
    And the first state of the subscription does not count, and the subscription is closed when the tool answers

  @step16
  Scenario: MU-68 The target does not start
    Given the kitchen's player takes the play but does not play
    When the bound of 10 s passes on the test's clock, or the player turns unavailable first
    Then the answer says the play was asked for but does not start there, and a log line names target, media id, last state and time waited
    And a cancelled turn ends the wait and the subscription with a log line
    And a subscription that cannot be opened, or Home Assistant refusing the play, is the tool's error with a log line

  @step16
  Scenario: MU-69 The model is told
    Then music_play's description and its player's say that "hier" and the room the user speaks in leave player out
    And the section of part 1 names music_play and none of Home Assistant's media tools (since part 10, see MU-80)

  # MU-70 to MU-74 were drafted for a search tool of Mira's own (2026-12-12) and dropped before they were merged; not to be reused.

  @step17
  Scenario: MU-75 "Spiel SWR3" here is one call by name on the device's own player
    Given the living room with "Wohnzimmer" (another Echo, unavailable), "Dot 2" and "Onkyo"
    When music_play runs from the Dot 2's satellite with media "SWR3" and media_type "radio", without player
    Then music_assistant.play_media is called once on "Dot 2" with media_id "SWR3" and media_type "radio"
    And with artist and album given, they go along; without media_type, none is sent

  @step17
  Scenario: MU-76 Home Assistant's search and play are hidden while there are Music Assistant players
    Given an exposed Music Assistant player
    Then media_player__search_media and media_player__play_media of Home Assistant's server, with or without the domain before the name, are not listed and a call of either is an unknown tool
    And without Music Assistant players both stay

  @step17
  Scenario: MU-77 "Plays" by the target's state at the subscription's first state
    Given the Dot 2 stands idle with SWR3's id
    When music_play runs for "SWR3"
    Then the first later state with playing counts, whatever its id
    And a target that played already counts as playing once the call succeeded, without waiting
    And without playing within 10 s the answer says it does not start there

  @step17
  Scenario: MU-78 A name not found
    Given Music Assistant answers "Could not resolve ['Xyzzy'] to playable media item"
    When music_play runs for "Xyzzy"
    Then the tool's error carries Home Assistant's message, and a log line names the target, the name and the type

  @step17
  Scenario: MU-79 The arguments
    Then music_play without media, or with a media_type not one of artist, album, track, playlist, radio, audiobook, podcast, is the tool's error naming them, and nothing is called
    And music_queue and music_more take media, media_type, artist and album the same way, in place of media_content_id

  @step17
  Scenario: MU-80 The model is told
    Then the descriptions of music_play, music_queue and music_more say the item is given by its name and nothing is searched first
    And neither they nor the section of part 1 name media_player__search_media or media_player__play_media

  @step19
  Scenario: MU-81 A stopped player is the source
    Given the kitchen's player stands idle with a podcast episode and no player plays or is paused
    When music_move runs to the bathroom, with from "Küche" and without from
    Then the kitchen's queue goes to the bathroom's player with auto_play, the tool waits for it to play, and the answer says it was stopped there
    And a player idle without an item is no source, and the target itself is none

  @step19
  Scenario: MU-82 Playing and paused come before stopped; several stopped are named
    Given one player paused or playing and another stopped with an item
    When music_move runs
    Then the one paused or playing is moved, without auto_play
    And with two stopped, one of them in the turn's area, the tool names both and nothing moves

  @step19
  Scenario: MU-83 The model is told
    Then music_move's description says that music stopped elsewhere is fetched and goes on where it stopped
    And the descriptions of music_play, music_queue and music_more say a podcast is always podcast, an audiobook always audiobook, named without episode or guest

  @step20
  Scenario: MU-84 part is offered only with Music Assistant's token
    Given music_assistant.token is not set
    Then music_play and music_seek have no part in their schemas and descriptions
    And with the token both have it

  @step20
  Scenario: MU-85 A podcast's episode by its number
    Given the token, and Music Assistant has the show "Gartenfunk" with episode #12
    When music_play runs with media "Gartenfunk", media_type podcast, part "12"
    Then the show is searched, its episodes are searched for "12", and the episode's URI plays through Home Assistant
    And the answer names the episode's title

  @step20
  Scenario: MU-86 Several episodes, none, the newest
    Given the token
    When the search for the part finds three episodes
    Then nothing plays and the tool names their titles for the model to ask
    And with none, the tool says so with the show's name
    And part "newest" takes the first episode without a search

  @step20
  Scenario: MU-87 An audiobook's chapter at the start
    Given the token, and the audiobook has 258 chapters
    When music_play runs with media_type audiobook and part "3"
    Then the book plays, and once it plays the player jumps to the start of chapter 3
    And a chapter beyond the last leaves the book where it stood, and the answer says how many chapters there are

  @step20
  Scenario: MU-88 The next, previous, current or a numbered chapter
    Given an audiobook plays at a place within chapter 2
    When music_seek runs with part next, previous, restart or "5"
    Then it jumps to the start of chapter 3, chapter 1, chapter 2 or chapter 5

  @step20
  Scenario: MU-89 Not an audiobook, or no chapters
    When music_seek runs with part while a song plays, or the audiobook has no chapters
    Then nothing is wound and the tool says why

  @step20
  Scenario: MU-90 The interface fails: as today
    Given the token, and Music Assistant cannot be reached, refuses the token, or the player's device has no address
    When music_play runs with a podcast's part
    Then the show plays by its name through Home Assistant as without part, with no word of its own, and a log line says what failed

  @step20
  Scenario: MU-91 The client of Music Assistant's interface
    Given a fake Music Assistant server
    Then a call connects, sends auth with the token, sends its commands and closes
    And an error_code is the call's error with its details, a refused auth is fatal, a lost connection is tried again twice

  @step20
  Scenario: MU-92 The address is the player's server
    Given the player's device has configuration_url "http://ma.local:8095/#/settings/editplayer/x"
    Then the interface is ws://ma.local:8095/ws

  @step20
  Scenario: MU-93 The token is set on Mira's page
    When the page saves a token for Music Assistant
    Then it goes into the secrets file, mira.yaml gets music_assistant.token as a reference, and the page shows only that it is set

  @step20
  Scenario: MU-94 The model is told
    Then with the token, music_play's part names episodes and chapters, and music_seek's part names next, previous, restart and a number

  @step20
  Scenario: MU-95 The token is tried before it is saved
    When the page saves a token Music Assistant refuses, or Music Assistant cannot be reached, or Home Assistant has no device of a Music Assistant player
    Then nothing is saved and the page says why
    And a token Music Assistant takes is saved

  @step21
  Scenario: MU-96 A device without a player of its own takes the only one in its room
    Given a turn from a device without a Music Assistant player, in an area with exactly one that is there
    When music_play runs without player, or music_move without to
    Then the music plays on, or moves to, that player
    And a second player of the area that is unavailable does not count
    And the log line says it was the only player there in the turn's area

  @step21
  Scenario: MU-97 The device's own player stays "hier"; otherwise Mira asks
    Given the device's own player is unavailable and another player of the area is there
    When music_play runs without player
    Then nothing is played and the tool says the device's own player is not reachable
    And from a device without one, with several there, none there, no player in the area or no area, nothing is played and the tool names the players to ask for
    And of several players of the area only those that are there are named

  @step21
  Scenario: MU-98 The model is told
    Then the descriptions of music_play and music_move say that a device without a player of its own uses the only one in the room

  @step22
  Scenario: MU-99 No music plays: the speaker of the satellite the user speaks to
    Given two satellites in the living room, both idle at 70 %, and no player plays there
    When a turn from the first one calls volume with level 40, or with step -2
    Then only the first one's speaker is set at once, to 40 %, or to 50 %
    And so it is with the living room as area: the room the user speaks in counts as not named
    And the players of the area and the speaker are read in one call
    And the result says that no music plays and names the device the user speaks to with its new volume
    And a log line names the speaker with both volumes and that no music played

  @step22
  Scenario: MU-100 Music that plays goes before the satellite's speaker
    Given an idle satellite in the living room, where another player plays
    When a turn from the satellite calls volume with step 1
    Then the player that plays gets the new volume, lowered or not, and the satellite's speaker is not set

  @step22
  Scenario: MU-101 No satellite's speaker to take: nothing is set
    Given no player plays
    Then volume with another area than the turn's sets nothing and says no music plays there
    And so does a turn without a device, and one whose device has no media player; no other player is set
    And a satellite's speaker without a volume is said to be off or not reachable
    And Home Assistant refusing the speaker's volume is the tool's error naming it, with a log line

  @step22
  Scenario: MU-102 The model is told
    Then the description of volume says in every language that while nothing plays it is the device the user speaks to
