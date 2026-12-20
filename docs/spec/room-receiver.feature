# Scenarios of docs/spec/room-receiver.md. Every scenario has a number (RE-01, …); the Go or pytest test that checks
# it carries the number in its name (TestRE01_…, test_re15_…). Rooms, floors and texts are made up.

Feature: RE Messages to rooms, floors and labelled areas

  Background:
    Given the rooms Küche and Wohnzimmer on the floor Erdgeschoss, the room Bad on the floor Obergeschoss
    And the area Garten without a satellite
    And the label Wohnung oben on the areas Bad and Gästezimmer, and Gästezimmer has no satellite

  @step1
  Scenario: RE-01 An automation sends to a room
    When mira.send_message sends "Die Waschmaschine ist fertig." with area kueche
    Then a simple message with the receiver "area:kueche" waits
    And on motion in the Küche it is announced, on motion in the Bad it is not

  @step1
  Scenario: RE-02 A floor means the rooms on it
    When a message is sent with floor obergeschoss
    Then its receiver is "floor:obergeschoss"
    And it is announced in the Bad and not in the Küche or the Wohnzimmer

  @step1
  Scenario: RE-03 A label means the rooms of its areas, one message
    Given a message with label wohnung_oben waits, so its receiver is "label:wohnung_oben"
    Then its rooms are the Bad only (the Gästezimmer has no satellite)
    And a message with floor erdgeschoss, announced in the Wohnzimmer, is heard, and the Küche neither announces it nor lights its ring for it

  @step1
  Scenario: RE-04 The same receiver gathers
    Given an unheard simple message for "area:kueche"
    When a second text comes for area kueche
    Then it becomes an entry of the same message
    And a text for floor erdgeschoss becomes a message of its own

  @step1
  Scenario: RE-05 Only in its rooms
    Given a message for "area:kueche" waits
    Then the ring, the screen, the afterword, messages_read, messages_list and "Wartet noch" show it in the Küche
    And in the Bad none of them shows it
    And a person's own chat and a turn without a room do not list it

  @step1
  Scenario: RE-06 No private route
    Given an important message for "area:kueche" nobody heard by the time of notifier.escalate_to_telegram
    Then it is sent over no person's channel and keeps waiting until its expiry
    And an urgent one is announced at once in the Küche, also in quiet hours, and nothing goes out privately and no call is made

  @step1
  Scenario: RE-07 What cannot be a receiver
    When a message is sent with area garten, or with a floor or a label on no room's area, or with a place Home Assistant does not know
    Then it is refused with an error naming the place, and nothing is stored

  @step1
  Scenario: RE-08 One place, not with a person or a confidential message
    When a message is sent with area kueche and floor erdgeschoss, or with area kueche and the receiver anna, or with area kueche and confidentiality confidential
    Then it is refused with an error naming the conflict

  @step1
  Scenario: RE-09 Floors and labels from the registries
    Given the area registry cannot be read at the notifier's start
    Then a warning names the registry and the error, messages to rooms are delivered, messages to floors and labels wait
    And at the next start with a readable registry the floor's message is announced in the Bad
    And a stored receiver text the store does not know is left out with a warning naming the message

  @step1
  Scenario: RE-10 A task's message to a room
    Given a task whose mira.assess names floor obergeschoss
    When its verdict makes a message
    Then the message's receiver is "floor:obergeschoss"

  @step2
  Scenario: RE-11 In conversation to a room
    When the model calls message_send with to "Küche"
    Then the message's receiver is "area:kueche" and the sender the turn's person or room
    And with to "Wohnung oben" the receiver is "label:wohnung_oben"
    And with to "Gartenhaus", which is no person and no place, the tool names the name as unknown

  @step2
  Scenario: RE-12 The order of names
    Given a person and an area both named "Studio", and a floor and a label both named "Oben"
    When the model calls message_send with to "Studio", then with to "Oben"
    Then the receiver is the person, then the floor

  @step2
  Scenario: RE-13 "Sag in der Küche, dass das Essen fertig ist" (eval)
    When the user says it at the satellite in the Wohnzimmer
    Then the model sends to the Küche, not to the house

  @step2
  Scenario: RE-14 A task that tells one floor (eval)
    When the user says "Achte auf die Waschmaschine und sag im Obergeschoss Bescheid, wenn sie fertig ist"
    Then the task's mira.assess names floor obergeschoss

  @step3
  Scenario: RE-15 The integration passes the fields on
    When mira.send_message or mira.assess is called with area, floor or label
    Then the request to the service carries the one id under its field

  @step3
  Scenario: RE-16 An older service
    Given the service's version is older than the one that knows rooms as receivers
    When mira.send_message is called with area
    Then the action fails with an error naming the service version needed, and nothing is sent
