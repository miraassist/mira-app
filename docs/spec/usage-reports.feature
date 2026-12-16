# Scenarios of docs/spec/usage-reports.md. Every scenario has a number (UR-01, …); the Go test that checks it carries
# the number in its name (TestUR01_…). @step1 is counting and the report, @step2 sending, @step3 the page.

Feature: UR Usage reports

  @step1
  Scenario: UR-01 Nothing is counted before the owner agrees
    Given usage_reports.send is absent
    When a satellite has a turn
    Then usage_counts stays empty and there is no usage id

  @step1
  Scenario: UR-02 Turns are counted by where they come from
    Given usage_reports.send is true
    When a satellite, a companion app, the browser without a device and Telegram each have a turn
    Then the day has turns.satellite, turns.app, turns.browser and turns.telegram at 1 each

  @step1
  Scenario: UR-03 A failed turn and the durations are counted on the turn's local day
    Given usage_reports.send is true and the clock at 23:59:59 local time
    When a turn takes 3 seconds and ends in an error
    Then the day it started has failed 1 and ms.lt4000 1, and the next day has nothing

  @step1
  Scenario: UR-04 The report holds counts, versions and skills, and no names
    Given counts of a day, two shipped skills, one skill from a skill source and two own skills on
    When the report is built
    Then it equals the spec's example report in form
    And the own skills are counted, not named
    And no person's, room's, entity's or device's name or id and no address of the configuration is in it

  @step1
  Scenario: UR-05 Agreeing makes a usage id, withdrawing deletes it
    Given usage_reports.send is absent
    When the owner agrees
    Then usage.id holds 26 characters of base32
    When the owner withdraws and agrees again
    Then usage.id is a new one

  @step2
  Scenario: UR-06 Finished days go out once at the house's moment
    Given counts of yesterday and of today, and the usage id's moment at 03:17
    When the clock reaches 03:17
    Then yesterday's report is sent once, its rows are deleted and usage.last is set
    And today's counts stay

  @step2
  Scenario: UR-07 A lost connection, 429 and 5xx are tried again
    Given Mira Cloud answers 503, then 429 with Retry-After 120, then 204
    When yesterday's report is sent
    Then the second try comes after 1 minute, the third after 120 seconds, and the day is deleted after the 204

  @step2
  Scenario: UR-08 A refused report is dropped with a warning
    Given Mira Cloud answers 400 with a reason
    When yesterday's report is sent
    Then it is not tried again, the day's rows are deleted and the warning names the day, the status and the reason

  @step2
  Scenario: UR-09 Days older than 7 are dropped, waiting days go out after a pause
    Given counts of 9 days ago and of the last 3 days, and the service starts after today's moment
    When it starts
    Then the day 9 days ago is dropped with a log line, and the 3 days are sent at once, oldest first

  @step2
  Scenario: UR-10 Withdrawing forgets the id at Mira Cloud too
    Given usage_reports.send is true with counts and a usage id
    When the owner withdraws and Mira Cloud first answers 503, then 204
    Then counts and id are deleted at once, DELETE is sent for the old id until the 204, and usage.forget is gone

  @step3
  Scenario: UR-11 Admins are asked once on the start page
    Given usage_reports.send is absent
    Then an admin sees the card Nutzungsstatistik and a user who is no admin does not
    When the admin chooses "Nein"
    Then usage_reports.send is false in mira.yaml and the card is gone

  @step3
  Scenario: UR-12 The switch shows what is sent
    Given usage_reports.send is true and today has turns
    When an admin opens "Was gesendet wird" on the tab Diagnose
    Then the page shows the time of the last report and the report as it would go out now

  @step5
  Scenario: UR-13 The integration names its version and Music Assistant's with its status call
    Given the integration's status call names its version 0.42.0 (X-Mira-Integration) and music_assistant 2.7.3
    When the report is built
    Then it says integration 0.42.0 and music_assistant 2.7.3
    And the same parameters from a caller who is not the integration, or a value that is no version, change nothing

  @step5
  Scenario: UR-14 Without the parameters the versions are null
    Given an integration that names no versions
    When the report is built
    Then integration and music_assistant are null

  @step6
  Scenario: UR-15 Every call to Mira Cloud is signed with the house's usage key
    Given the owner agreed
    Then the usage id is derived from the public key of the house's usage key
    And a report carries a JWT in X-Mira-Usage, typ mira-usage+jwt, for its method, path and body, living 5 minutes
    And after withdrawing the DELETE is signed with the old key, which is then gone
