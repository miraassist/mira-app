Feature: The day's overview in one read (docs/spec/day-overview.md)

  @step1
  Scenario: DO-01 A Starlark tool learns who speaks
    Given a Starlark tool runs in a turn of the known person Anna with the login anna, the calendar "Anna" and the to-do list "Anna"
    Then mira.turn() gives person "Anna", login "anna", calendar "Anna" and list "Anna"
    And in a turn of nobody known, and in a job without a person, all four are ""

  @step1
  Scenario: DO-02 mira.tool calls Mira's tool with the turn's person, area and device
    When a Starlark tool calls mira.tool("calendar_events", …) in Anna's turn at the kitchen's satellite
    Then calendar_events runs with Anna as the person, the kitchen as the area and the satellite's device

  @step2
  Scenario: DO-03 With a known speaker, calendar_events leaves out the other persons' calendars
    Given the calendars "Familie", "Anna", "Elke", "Abfuhrtermine", "Pakete anna" and "Pakete elke", and the persons Anna and Elke
    When Anna asks calendar_events without a calendar
    Then the events of "Familie", "Anna", "Abfuhrtermine" and "Pakete anna" come, not those of "Elke" and "Pakete elke"

  @step2
  Scenario: DO-04 With nobody known, nothing changes
    When calendar_events runs without a known speaker
    Then every shared calendar is read, as before

  @step2
  Scenario: DO-05 Another person's calendar asked for by name is read
    When Anna asks calendar_events for the calendar "Elke"
    Then Elke's events come, as before
    And the description of calendar says that without it the house's calendars and the speaker's own are read, and another person's when the user names it

  @step3
  Scenario: DO-06 briefing__tag reads the day in one call
    Given Anna is known and the setting kalender is "Familie, Abfuhrtermine"
    When the model calls briefing__tag for a day
    Then weather_forecast is called once, calendar_events once each for "Familie", "Abfuhrtermine", "Anna" and "Pakete anna" by name, and todo_due once for the list "Anna", all for that day and with Anna's turn
    And the answer has a part per read, with the tool's answer as it is
    And her own calendar named in the setting is read once

  @step3
  Scenario: DO-07 The day
    Then tag "+1" reads tomorrow, "2026-12-24" that date, empty today, and "morgen" or "irgendwann" is the tool's error naming the value

  @step3
  Scenario: DO-08 Nobody known
    When briefing__tag runs without a known speaker
    Then todo_due is not called, the speaker is not looked for, and with the setting empty calendar_events reads once without a calendar
    And with the setting "Familie" only "Familie" is read

  @step3
  Scenario: DO-09 Empty and failed sources
    Then a source whose read fails is named as not readable with the tool's message, the others come
    And when every read fails, it is the tool's error with the first message

  @step3
  Scenario: DO-10 The model is told
    Then briefing__tag's description says it reads the day's overview in one call and is not for a single question about the calendar or the list
    And the skill's prose for an overview on request calls briefing__tag and keeps the rules on what to leave out

  @step4
  Scenario: DO-11 The personal job reads its person's day
    When the job persoenlich runs for Anna
    Then it runs with Anna as the speaker and briefing__tag reads her calendar and her list
    And the jobs morgen and abend run without a person
