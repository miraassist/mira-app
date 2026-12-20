# Scenarios of docs/spec/whats-new-speaker.md. Every scenario has a number (WN-01, …); the Go test that checks it
# carries the number in its name (TestWN01_…). Persons, rooms and texts are made up.

Feature: WN "What's new?" for the recognised speaker

  Background:
    Given the persons Anna and Ben, both at home
    And in the Küche wait a message for Ben, one for Anna and one for the house

  @step1
  Scenario: WN-01 The speaker's own first, then the house's
    When Ben, recognised by his voice, asks in the Küche "Was gibt's?"
    Then the reading gives Ben's message first and the house's after it
    And Anna's message is not in it

  @step1
  Scenario: WN-02 The others' are only named
    When Ben, recognised, asks in the Küche "Was gibt's?"
    Then the reading names Anna as a person for whom something waits, without her message
    And the wording is told to end with that sentence

  @step1
  Scenario: WN-03 Only what was read out is heard
    When Ben, recognised, has asked in the Küche "Was gibt's?"
    Then Ben's and the house's messages are delivered
    And Anna's message still waits and the Küche's ring stays lit for it

  @step1
  Scenario: WN-04 Nothing for the speaker, only the hint
    Given only Anna's message waits in the Küche
    When Ben, recognised, asks "Was gibt's?"
    Then the reading has no messages and names Anna

  @step1
  Scenario: WN-05 Without a recognised speaker it stays as today
    When someone not recognised asks in the Küche "Was gibt's?"
    Then all three messages are read out, as before

  @step1
  Scenario: WN-06 "Alone at home" counts as recognised
    Given Ben is alone at home and the satellites are him
    And a message for the house waits in the Küche
    When someone asks there "Was gibt's?"
    Then the house's message is read out, after Ben's own when one waits

  @step1
  Scenario: WN-07 messages_list shows the same choice
    When Ben, recognised, asks in the Küche "Welche Nachrichten sind offen?"
    Then the list holds Ben's and the house's messages
    And names Anna without her message

  @step1
  Scenario: WN-08 A person whose state cannot be read is named, not read out
    Given Anna's person entity cannot be read
    When Ben, recognised, asks in the Küche "Was gibt's?"
    Then Anna's message is not read out and Anna is named, as her message waits in the room
    And when Anna is away, her message is not named

  @step1
  Scenario: WN-09 The afterword splits the same way
    When Ben, recognised, says in the Küche "Mach das Licht an"
    Then the answer's afterword says Ben's and the house's messages and names Anna
    And Anna's message still waits
