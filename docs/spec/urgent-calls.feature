# Scenarios of docs/spec/urgent-calls.md. Every scenario has a number (UC-01, …); the Go test that checks it carries
# the number in its name (TestUC01_…). @step2 is the service, @step3 the page.

Feature: UC Calls for urgent messages

  @step2
  Scenario: UC-01 Nobody acknowledged an urgent message: Mira calls after 5 minutes
    Given Home Assistant has mira_fritz.call and an urgent message was delivered
    When 5 minutes pass and nobody acknowledged it
    Then Mira calls the first person with the words for it and conversation true

  @step2
  Scenario: UC-02 An acknowledged message is not called
    Given an urgent message delivered and acknowledged within 5 minutes
    When its 5 minutes pass
    Then nobody is called

  @step2
  Scenario: UC-03 The receiver first, then the others by name
    Given an urgent message for Ben, and the persons Anna, Ben and Carl in the phone book
    When nobody answers
    Then Mira calls Ben, then Anna, then Carl

  @step2
  Scenario: UC-04 Answered but not taken care of: the next person after 3 minutes
    Given Anna answers and does not say she takes care of it
    When 3 minutes pass
    Then Ben is called
    And when Ben says he takes care of it, the message is acknowledged and nobody else is called

  @step2
  Scenario: UC-05 The line busy: the same person again
    Given the line answers line_busy for Anna
    Then Anna is called again after 1 minute, at most 3 times, then the next person

  @step2
  Scenario: UC-06 The person's number from the phone book
    Given the person Stefan and the contacts "Stefan Rinke" with a home and a mobile number and "Oma"
    Then Stefan's number is the mobile of "Stefan Rinke"
    And a person without a contact or with two is skipped and is a problem in the status

  @step2
  Scenario: UC-07 A turn from the line knows the call
    Given Mira called Anna for an urgent message and Anna answered
    When a turn comes from the line's device
    Then its extra context names Anna, the message and its id, and says to acknowledge it when she takes care of it

  @step2
  Scenario: UC-08 Without the line nothing is called
    Given Home Assistant has no mira_fritz.call
    When an urgent message stays open for 5 minutes
    Then nothing is called and no problem is shown

  @step3
  Scenario: UC-09 The page shows each person's number for a call
    Given the line and the persons Stefan (a contact with a mobile) and Ben (no contact)
    When an admin opens the persons
    Then Stefan shows "Notruf: Stefan Rinke, Handy" and Ben "Notruf: kein Kontakt im Telefonbuch"
