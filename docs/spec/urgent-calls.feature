# Scenarios of docs/spec/urgent-calls.md. Every scenario has a number (UC-01, …); the Go test that checks it carries
# the number in its name (TestUC01_…). @step2 is the service, @step3 the page, @step4 the repair, @step5 the event and
# mira.ack_message.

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

  @step4
  Scenario: UC-10 The repair carries its case and its words
    Given Elke has no contact, Anna several, and Ben's contact no number
    Then each problem has source urgent_call, the person, the kind no_contact, several or no_number and its words
    And the text in Mira's language stays for an older integration

  @step4
  Scenario: UC-11 The integration writes the repair in the user's language
    Given a problem urgent_call for Elke of the kind no_contact
    Then the repair is titled "Mira cannot phone Elke for urgent messages" in the user's language, without the service's text

  @step4
  Scenario: UC-12 The repair goes away when it is fixed
    Given the repair for Elke is shown
    When the next status has no problem for Elke
    Then the repair is taken away

  @step4
  Scenario: UC-13 An unknown source is shown neutrally
    Given a problem of a source the integration does not know
    Then the repair is "Mira reports a problem" with the service's text, and a warning names the source

  @step5
  Scenario: UC-14 An urgent message open after 5 minutes fires the event, also without the line
    Given Home Assistant has no mira_fritz.call and an urgent message for Stefan was delivered
    When 5 minutes pass and nobody acknowledged it
    Then the event mira_urgent_unacknowledged is fired once with its id, its text, the receiver stefan and his language
    And nobody is called

  @step5
  Scenario: UC-15 An acknowledged message fires no event
    Given an urgent message delivered and acknowledged within 5 minutes
    When its 5 minutes pass
    Then no event is fired

  @step5
  Scenario: UC-16 With the line, the event and then the calls
    Given Home Assistant has the line and an urgent message was delivered
    When 5 minutes pass and nobody acknowledged it
    Then the event is fired before the first call
    And an event that cannot be fired does not stop the calls

  @step5
  Scenario: UC-17 The event is tried again only on a retryable error
    Given firing the event fails with a lost connection twice
    Then it is fired at the third try
    And a refusal of Home Assistant ends at once with an error in the log naming the message

  @step5
  Scenario: UC-18 mira.ack_message acknowledges the message
    Given an automation calls mira.ack_message with a message's id
    Then the integration asks the service to acknowledge that message

  @step5
  Scenario: UC-19 mira.ack_message with an unknown id fails with its id
    Given the service answers 404 for the id
    Then the action fails with "Mira knows no message with this id", naming the id
