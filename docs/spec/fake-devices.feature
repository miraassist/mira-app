# Testable rules of docs/spec/fake-devices.md. Each scenario has a fixed number (FG-nn) that is never reused; its
# test carries the number in its name (test_FG07_…). The tags @step1 … @step3 say in which step of the spec
# ("Steps") the scenario gets built.
#
# Groups: FG-0x the speaker · FG-1x the satellite

Feature: FG Fake satellites that behave like the real ones

  # --- The speaker -----------------------------------------------------------------------------------------

  @step1
  Scenario: FG-01 Music plays in the background
    When the Fake Show's speaker gets play_media without announce
    Then the speaker is "playing"
    And the satellite stays "idle"

  @step1
  Scenario: FG-02 A playback ends after the media's length
    When the Fake Show's speaker gets play_media with a test file of 2 seconds
    Then the speaker is "playing"
    And after the file's length it is "idle"

  @step1
  Scenario: FG-07 A stream plays until it is stopped
    When the Fake Show's speaker gets play_media with media that has no length
    Then the speaker stays "playing" until it gets media_stop

  @step1
  Scenario: FG-03 Stopping pauses
    Given the Fake Show's speaker plays
    When it gets media_stop
    Then the speaker is "paused"

  @step1
  Scenario: FG-04 A replacing playback reports no change
    Given the Fake Show's speaker plays
    When it gets another play_media
    Then no change of the speaker's state is reported

  @step1
  Scenario: FG-05 An announced playback plays in the foreground
    When the Fake Show's speaker gets play_media with announce and a test file
    Then the speaker is "playing" and the satellite stays "idle"
    And after the file's length the speaker is "idle"

  @step1
  Scenario: FG-06 The title names the next playback once
    Given esphome.fake_show_media_title was called with "Nachricht von Oma"
    When the speaker gets play_media
    Then its media_title is "Nachricht von Oma"
    And when the playback has ended it has no media_title
    And the next play_media has no media_title

  @step1
  Scenario: FG-08 The station names the next playback once
    Given esphome.fake_show_media_station was called with "SWR3"
    When the speaker gets play_media
    Then its media_channel is "SWR3"
    And when the playback has ended it has no media_channel
    And the next play_media has no media_channel

  # --- The satellite ---------------------------------------------------------------------------------------

  @step2
  Scenario: FG-10 A plain announcement ends idle
    When the Fake Show gets assist_satellite.announce
    Then the satellite goes "responding", then "idle"
    And the call returns after "idle"

  @step2
  Scenario: FG-11 Starting a conversation has a short idle before listening
    When the Fake Show gets assist_satellite.start_conversation
    Then the satellite goes "responding", "idle", "listening", in that order

  @step2
  Scenario: FG-12 The wake word lowers music
    Given the Fake Show's speaker plays music
    When a test calls techo5_fake.wake_word for the Fake Show
    Then the satellite is "listening"
    And the speaker lowers the music inside (its log has duck on), its volume_level stays as set, as on the real Show
    And when the satellite is "idle" again, nothing is lowered (duck off) and the music still plays

  @step2
  Scenario: FG-13 The wake word does not lower an announced playback
    Given the Fake Show's speaker plays with announce
    When a test calls techo5_fake.wake_word for the Fake Show
    Then the satellite is "listening"
    And nothing is lowered (no duck) and the speaker's volume is unchanged

  @step2
  Scenario: FG-14 A device without a screen shows nothing
    When the Fake Echo gets notify
    Then it is logged and nothing else changes

  @step4
  Scenario: FG-15 A voice turn reports the states of a voice turn
    When a test calls techo5_fake.say for the Fake Show with "Wie spät ist es?"
    Then the satellite goes "listening", "processing", "responding", "idle", in that order
    And the action answers with the agent's text

  @step4
  Scenario: FG-16 Background music is lowered for the whole voice turn
    Given the Fake Show's speaker plays music
    When a test calls techo5_fake.say for the Fake Show
    Then the speaker lowers the music (duck on) until the satellite is "idle" again, its volume_level unchanged throughout

  @step4
  Scenario: FG-17 A longer text takes longer to speak
    When the Fake Show announces a sentence of 15 characters and then one of 90
    Then the second keeps it "responding" longer than the first

  @step9
  Scenario: FG-18 A question is answered by a voice turn
    When the Fake Show gets assist_satellite.ask_question with the answers "ja" and "nein"
    Then the satellite goes "responding", "idle", "listening", in that order
    When a test calls techo5_fake.say for the Fake Show with "Ja, alles gut"
    Then the action answers with the id "ja"
    And the satellite goes "idle", without "processing"

  @step9
  Scenario: FG-19 A question nobody answers
    When the Fake Show gets assist_satellite.ask_question and nobody speaks
    Then the satellite goes "idle" after the listening time
    And the action fails with "No answer received from the satellite"

  @step10
  Scenario: FG-20 The speaker plays while an answer is spoken
    When a test calls techo5_fake.say for the Fake Show and the answer has text
    Then the satellite goes "responding" and the speaker "playing"
    And when the answer is spoken the speaker goes "idle", then the satellite

  @step10
  Scenario: FG-21 The wake word cuts an answer off
    Given the Fake Show speaks an answer
    When a test calls techo5_fake.wake_word
    Then the speaker goes "idle", then the satellite "listening"
    And techo5_fake.say answers with interrupted true

  @step10
  Scenario: FG-22 An empty answer is not spoken
    When the answer of a voice turn is empty
    Then the satellite does not go "responding" and the speaker does not play

 (testenv/fritz_fake as mira_fritz)

  @step7
  Scenario: FG-30 New recordings raise the count of new messages at once
    When a test adds two recordings with mira_fritz.fake_add
    Then the sensor of new messages goes from 0 to 2 in one change

  @step7
  Scenario: FG-31 The actions answer as Mira FRITZ!Box's
    Given two new recordings
    Then get_messages with new_only lists both with id, name, date, minutes, new, media_content_id and the machine's name
    When mark_heard takes the first
    Then the count is 1 and get_messages with new_only lists only the second
    And get_calls lists no missed call and get_phonebook has no contacts

  @step7
  Scenario: FG-32 The box is emptied for the next scenario
    Given a recording
    When a test calls mira_fritz.fake_reset
    Then get_messages lists nothing and the count is 0

  @step11
  Scenario: FG-33 The test HA has registry entries of another type on purpose
    Given watch_fake is set up
    Then the device registry has a device whose identifier is a number
    And the entity registry has an entity of that device whose unique_id is a number
    And a device whose name is a number comes only on request, and goes again

  # --- A washing machine on a plug --------------------------------------------------------------------------

  @step12
  Scenario: FG-34 The user starts the washing machine and it runs its programme
    Given the plug is on
    When watch_fake.washer_start runs a programme of two steps
    Then the power follows the steps and is 0 W after the last
    And with the plug off watch_fake.washer_start fails and the power stays 0 W

  @step12
  Scenario: FG-35 The plug off holds the run, on again resumes it
    Given a programme runs in its first step
    When the plug is switched off
    Then the power is 0 W at once and stays so past the programme's end
    When the plug is switched on again
    Then the power is the held step's at once and the programme ends after the rest it held

  @step12
  Scenario: FG-36 The plug off or on while nothing runs changes nothing
    Given no programme runs
    When the plug is switched off and on
    Then the power stays 0 W

  @step12
  Scenario: FG-37 Home Assistant starts the loaded programme with the button
    Given the user loaded a programme with watch_fake.washer_load
    When button.fake_waschmaschine_start is pressed
    Then the programme runs
    And pressed without a loaded programme, or with the plug off, the button fails and nothing runs

  @step12
  Scenario: FG-42 A past run of the washing machine in the 5-minute statistics
    When watch_fake.washer_past is called with two steps and 3 hours ago
    Then its rows are on the full 5 minutes, end 3 hours ago, and carry each step's watts as mean, min and max

  # --- A Home Connect and a Miele appliance ---------------------------------------------------------------

  @step13
  Scenario: FG-38 Home Connect starts the picked programme now or after a delay
    Given a programme picked with home_connect.fake_select and remote start allowed
    When home_connect.start_selected_program is called with the device and start_in_relative 60
    Then the power stays 0 W for 60 seconds, then follows the programme
    And with finish_in_relative the programme ends at the finish
    And without a delay it runs at once

  @step13
  Scenario: FG-39 Home Connect refuses as Home Assistant does
    Then without a programme picked the action fails with "No program to start"
    And with remote start not allowed it fails with "Error starting program"
    And with another device id it fails with "not found"
    And nothing runs

  @step13
  Scenario: FG-40 Miele's start button is there only while a programme is picked
    Given no programme picked
    Then the start button is unavailable and a press does nothing and fails not
    When a programme is picked with miele.fake_select
    Then the button is available and a press runs the programme
    And while it runs the button is unavailable again

  @step13
  Scenario: FG-41 Both appliances are devices of their integrations in the Keller
    Then the Fernstart, the start button and the power sensors belong to the devices Fake Trockner and Fake Waschtrockner
    And the entities' integrations are home_connect and miele

  @step14
  Scenario: FG-43 The satellite runs the pipeline its assistant names
    Given a pipeline "Billy" whose agent is conversation.billy
    When the fake Show's select "Assistent" is set to "Billy" and a turn is said, then set to "preferred" and a turn is said
    Then the select has the translation key "pipeline" and the pipelines as options, the first turn goes to
      conversation.billy and the second to the preferred pipeline's agent

  @step15
  Scenario: FG-44 The fake line dials and tells each call's end
    Given the fake Mira FRITZ!Box with a number set to not reached
    When it calls that number, then another that answers, then a third
    Then the first answers dialing and ends at once with not_reached
    And the second keeps the line, the third gets line_busy, and fake_end_call ends the second with its reason

  @step17
  Scenario: FG-45 The fake GitHub answers the reading tools from its seed
    Given the fake GitHub seeded with an issue with a comment, a discussion with a comment and a release
    When a client calls issue_read (get, get_comments), get_discussion, get_discussion_comments and get_latest_release
    Then each answers in GitHub's field names from the seed
    And an issue or discussion it does not have is the tool's error in GitHub's words

  @step17
  Scenario: FG-46 The fake GitHub searches issues and files
    Given the fake GitHub with a seeded issue and a folder for a repository
    When a client calls search_issues and search_code with words and qualifiers, and get_file_contents
    Then it finds what holds every word, filtered by the qualifiers, and a file's text as GitHub's server gives it
    And a path that climbs out of the folder is refused

  @step17
  Scenario: FG-47 The fake GitHub records a comment on an issue and on a discussion
    Given the fake GitHub with a seeded issue and discussion
    When a comment is posted to the issue and, through GraphQL, to the discussion
    Then both are in what was posted, in order, with their bodies
    And an empty body gets 422 and an unknown issue 404, and nothing of them is recorded

  @step17
  Scenario: FG-48 The fake GitHub wants its token
    Given the fake GitHub
    When a request comes without the token or with another
    Then it gets 401 on MCP, the comment and GraphQL, and the fake's own paths need none

  @step17
  Scenario: FG-49 The fake GitHub offers GitHub's tool schemas
    Given the fake GitHub
    When a client lists the tools
    Then it gets the seven reading tools with the names, descriptions and input schemas of GitHub's MCP server v2.3.0

  @step18
  Scenario: FG-50 The offer sensors have the unique ids of the real integrations
    Given the fakes lidl and aldi in a Home Assistant on a Wednesday
    Then Lidl's offers, preview and coupon sensor and Aldi's sensors of Süd and Nord have the unique ids of the real integrations
    And their offers are the fixed ones, Lidl's with the days of that week

  @step18
  Scenario: FG-51 Lidl's days follow the week
    Given the fakes on a Wednesday
    When the next Monday begins
    Then Lidl's offers have the days of the new week
