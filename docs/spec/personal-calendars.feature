# Scenarios of docs/spec/personal-calendars.md. Every scenario has a number (OK-01, …); the test that checks it
# carries the number in its name (TestOK01_…, test_ok10_…). Persons, calendars and lists are made up.

Feature: OK A person's own calendars and lists

  Background:
    Given the persons Anna and Ben
    And the exposed writable calendars "Anna privat", "Anna Arbeit", "Anna & Ben", "Ben" and "Familie"
    And Anna has chosen the calendars "Anna privat", "Anna Arbeit" and "Anna & Ben"
    And Ben has chosen the calendar "Anna & Ben" and no other

  @step1
  Scenario: OK-01 A choice replaces the convention
    Given Anna has chosen calendars
    And an exposed calendar is named "Anna"
    Then Anna's own calendars are "Anna privat", "Anna Arbeit" and "Anna & Ben"
    And the calendar "Anna" belongs to no person

  @step1
  Scenario: OK-02 Without a choice the convention stays
    Given Ben has chosen no calendars
    Then Ben's own calendar is "Ben", named like him

  @step1
  Scenario: OK-03 A calendar chosen by two persons is the own calendar of both
    When Ben adds an appointment to "Anna & Ben"
    Then it is entered in "Anna & Ben"
    And for a third person "Anna & Ben" is another person's calendar and is refused

  @step1
  Scenario: OK-04 Several own calendars and none named: Mira asks among them
    When Anna adds an appointment without naming a calendar
    Then nothing is entered
    And the answer names "Anna privat", "Anna Arbeit" and "Anna & Ben" and asks which

  @step1
  Scenario: OK-05 The memory's default is taken without asking
    Given Anna's memory names "Anna privat" as her calendar
    When Anna adds an appointment and the model passes "Anna privat" as the calendar
    Then it is entered in "Anna privat"

  @step1
  Scenario: OK-06 Another person's chosen calendar is refused
    When Ben adds an appointment to "Anna Arbeit"
    Then nothing is entered
    And the answer names the calendars Ben may use

  @step1
  Scenario: OK-07 A chosen calendar that is not exposed is left out with a trace
    Given "Anna Arbeit" is no longer exposed
    Then Anna's own calendars are "Anna privat" and "Anna & Ben"
    And a log line names Anna and calendar.anna_arbeit
    And the convention does not step in

  @step1
  Scenario: OK-08 The personal briefing gets every own calendar and list
    Given Anna has chosen the to-do lists "Anna" and "Anna Schule"
    When the personal briefing runs for Anna
    Then {{person_calendar}} is "Anna privat, Anna Arbeit, Anna & Ben"
    And {{person_list}} is "Anna, Anna Schule"
    And briefing__tag reads the day's events of each of the three calendars and the due to-dos of both lists

  @step1
  Scenario: OK-09 To-do lists follow the same rules
    Given Anna has chosen the to-do lists "Anna" and "Anna Schule" and has no default in her memory
    When Anna adds a to-do with a due date without naming a list
    Then nothing is entered
    And the answer names "Anna" and "Anna Schule" and asks which

  @step2
  Scenario: OK-10 The integration stores and sends the choice
    When an admin chooses calendar.anna_privat and todo.anna for Anna in the integration's settings
    Then they are stored on Anna's person entity
    And the service receives them as calendars and todo_lists of Anna

  @step2
  Scenario: OK-11 An entry of the wrong domain is refused
    When a form sends "notify.anna" among Anna's calendars
    Then nothing is stored
    And the error names "notify.anna"

  @step2
  Scenario: OK-12 A repair for a chosen calendar that is gone
    Given Anna has chosen calendar.anna_arbeit
    When calendar.anna_arbeit is no longer exposed
    Then a repair names Anna and the calendar
    And when it is exposed again the repair is gone

  @step4
  Scenario: OK-13 Another person's calendar is not read when named
    Given Anna's own calendar "Anna Arbeit" and the calendar "Familie" without an owner
    When calendar_events runs with "Anna Arbeit" for Ben
    Then nothing is read and the answer names "Familie" and Ben's own

  @step4
  Scenario: OK-14 An unknown voice reads only the house's calendars
    Given Anna's own calendar and "Familie"
    When calendar_events runs without a calendar and without a person
    Then only "Familie" is read

  @step4
  Scenario: OK-15 Another person's list can be neither read nor walked
    Given Anna's own list
    When todo_due and list_walk run with its name for Ben
    Then both refuse and no item is checked

  @step4
  Scenario: OK-16 A job's owner reads like its person, "alle" reads everything
    Given Anna's own calendar
    When calendar_events runs in a job with owner anna, with owner alle, and without an owner
    Then it is read for anna and for alle, and left out without an owner

  @step4
  Scenario: OK-17 A person's own calendar in the briefing's setting is left out for the house
    Given the setting kalender naming "Familie" and "Anna Arbeit"
    When the house's briefing runs
    Then only "Familie" is read, with a log line naming "Anna Arbeit"

  @step4
  Scenario: OK-18 The person's settings say that own calendars come by voice only with voice recognition
    When the person's settings are shown
    Then the sentence stands under the calendars and lists

