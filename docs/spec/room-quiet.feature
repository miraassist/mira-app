# Scenarios of docs/spec/room-quiet.md. Every scenario has a number (RQ-01, …); the Go or pytest test that checks it
# carries the number in its name (TestRQ01_…, test_rq09_…). Rooms and floors are made up.

Feature: RQ Quiet mode per room

  Background:
    Given the rooms Schlafzimmer and Küche, each with a satellite, a motion sensor and a ring

  @step1
  Scenario: RQ-01 Switching a room's quiet mode
    When PUT /v1/rooms/schlafzimmer/quiet_mode comes with enabled true
    Then the key quiet_mode:schlafzimmer is on, the answer and the status's quiet_rooms name the Schlafzimmer
    And after a restart of the service it is still on

  @step1
  Scenario: RQ-02 No announcement in the quiet room, as usual elsewhere
    Given the Schlafzimmer is in quiet mode and a message to the house waits
    When there is motion in the Schlafzimmer, nothing is announced and the message waits
    And when there is motion in the Küche, it is announced there

  @step1
  Scenario: RQ-03 The ring and the afterword
    Given the Schlafzimmer is in quiet mode and a message waits
    Then the Schlafzimmer's ring is dimmed and steady, the Küche's in its style
    And an answer in the Schlafzimmer gets no afterword

  @step1
  Scenario: RQ-04 Urgent and reminders
    Given the Schlafzimmer is in quiet mode
    Then an urgent message is announced there all the same
    And a reminder due there is sent privately, not spoken

  @step1
  Scenario: RQ-05 When the quiet mode ends
    Given the Schlafzimmer was in quiet mode with a message waiting
    When it is switched off
    Then the next motion there announces the message, and the ring returns to its style at the next round

  @step4
  Scenario: RQ-06 A message to the quiet room waits
    Given the Schlafzimmer is in quiet mode
    When a message to the room Schlafzimmer comes
    Then it waits until the quiet mode ends

  @step1
  Scenario: RQ-07 A room that goes away
    Given the Küche is in quiet mode
    When the rooms the integration sends no longer have the Küche
    Then the key quiet_mode:kueche is dropped, with a log line naming the room

  @step1
  Scenario: RQ-08 What fails
    Then a PUT for an area that is no room answers 404 naming it
    And a key that cannot be read on motion announces nothing there and leaves a log line with the room

  @step2
  Scenario: RQ-09 A switch per room, in its area
    Given a service that knows quiet rooms
    Then the integration makes one switch per room, without an entity category
    And puts each into its room's area by the area's id, once; a switch the user moved stays where it is

  @step2
  Scenario: RQ-10 mira.set_quiet reaches only Mira's switches
    Given a floor with the Schlafzimmer's quiet switch and a socket switch
    When mira.set_quiet with quiet true is aimed at the floor
    Then the Schlafzimmer's quiet mode is on and the socket is not touched

  @step2
  Scenario: RQ-11 The switch follows the status
    When the status's quiet_rooms name the Küche
    Then the Küche's switch is on, the others off

  @step2
  Scenario: RQ-12 An older service
    Given the service's version is older than the one with the route
    Then the integration makes no room switches and logs once which version is needed
    And mira.set_quiet on a room's switch fails naming the version
