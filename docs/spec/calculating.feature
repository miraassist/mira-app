# Scenarios of docs/spec/calculating.md. Every scenario has a number (RC-01, …); the Go test that checks it carries the
# number in its name (TestRC01_…). @step1 the building block, @step2 the meal plan, @step3 reminder_set, @step4 the
# calculator.

Feature: RC Days and calculating

  @step1
  Scenario: RC-01 Words for days are read in both languages
    Given today is Tuesday 2026-12-01
    Then "heute", "Morgen", "übermorgen", "gestern", "tomorrow" and "day after tomorrow" are 12-01, 12-02, 12-03, 11-30, 12-02 and 12-03

  @step1
  Scenario: RC-02 A day relative to today
    Given today is Tuesday 2026-12-01
    Then "+3" is 2026-12-04 and "-2" is 2026-11-29, also across a month and a year end

  @step1
  Scenario: RC-03 A weekday is the next one from tomorrow on
    Given today is Tuesday 2026-12-01
    Then "Freitag", "fr", "nächsten Freitag" and "Friday" are 2026-12-04
    And "Dienstag" is 2026-12-08

  @step1
  Scenario: RC-04 A day without a year is the next such day
    Given today is Tuesday 2026-12-01
    Then "12-24" is 2026-12-24, "12-01" is 2026-12-01 and "03-03" is 2027-03-03

  @step1
  Scenario: RC-05 A day not understood names the input and the forms
    Then "nächste Woche", "02-30" and "2026-13-01" are errors naming the input and the allowed forms

  @step1
  Scenario: RC-06 A time expression
    Given now is Tuesday 2026-12-01 21:10 in Europe/Berlin
    Then "morgen 07:30" is 2026-12-02 07:30, "+20m" is 21:30 and "+2h" is 23:10
    And "07:30" alone is the next such time, 2026-12-02 07:30; "22:00" alone is 2026-12-01 22:00
    And "heute 07:30" stays 2026-12-01 07:30

  @step1
  Scenario: RC-07 A day across the change to summer time stays a calendar day
    Given now is Saturday 2027-03-27 12:00 in Europe/Berlin
    Then "morgen 12:00" is 2027-03-28 12:00 local time

  @step2
  Scenario: RC-08 The meal plan takes day expressions
    Given today is Tuesday 2026-12-01
    When essensplan_einkauf gets from "morgen" and to "Freitag"
    Then it reads 2026-12-02 to 2026-12-04

  @step3
  Scenario: RC-09 reminder_set takes a time expression
    Given now is Tuesday 2026-12-01 21:10
    When reminder_set gets at "morgen 07:30" or "07:30"
    Then the reminder is at 2026-12-02 07:30
    And at "heute 07:30" is refused as past

  @step4
  Scenario: RC-10 An expression is worked out
    Then calculate with "230 * 17 / 100" answers "230 * 17 / 100 = 39,1"
    And "1,5 + 2,25" answers 3,75

  @step4
  Scenario: RC-11 An expression with a name does not run
    Then calculate with "print(1)" or "x + 1" is an error naming the expression and the allowed signs

  @step4
  Scenario: RC-12 Division by zero is an error naming the expression
    Then calculate with "1 / 0" is an error naming "1 / 0"

  @step4
  Scenario: RC-13 Days between two days
    Given today is Tuesday 2026-12-01
    Then calculate days from "heute" to "12-24" answers 23 days, 3 weeks and 2 days, with both weekdays

  @step4
  Scenario: RC-14 A day some days on, and a weekday
    Given today is Tuesday 2026-12-01
    Then calculate days from "03-03" with add 100 answers 2027-06-11 (Freitag)
    And calculate days from "2027-03-03" alone answers Mittwoch

  @step4
  Scenario: RC-15 Hours and minutes until a time, and a time passed
    Given now is Tuesday 2026-12-01 15:25
    Then calculate days to "18:00" answers 2 hours and 35 minutes
    And calculate days to "morgen 07:30" answers 16 hours and 5 minutes
    And calculate days to "heute 14:15" answers that it has passed by 1 hour and 10 minutes
    And calculate days to "14:15" answers 22 hours and 50 minutes, tomorrow's
    And calculate days with to "18:00" and add 1 is an error
