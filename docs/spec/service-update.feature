# Scenarios of docs/spec/service-update.md. Every scenario has a number (NV-01, …); the Go or pytest test that checks
# it carries the number in its name (TestNV01_…, test_nv07_…). @step1 is the service, @step2 the integration.

Feature: NV A newer Mira service, shown in Home Assistant

  @step1
  Scenario: NV-01 The service reads the newest release
    Given a fake GitHub that answers the newest release with tag v0.55.0, its name and its page
    When the service starts
    Then it asks GitHub once, with a User-Agent of Mira and its version only
    And its status has latest_version 0.55.0 and latest_release with the title and the URL

  @step1
  Scenario: NV-02 Once a day
    Given the service read the newest release
    When 24 hours pass on its clock
    Then it asks again, and not before

  @step1
  Scenario: NV-03 Not in the HA app, not in a build that is no release
    Given SUPERVISOR_TOKEN is set, or the service's version is dev or main-2b4e5bf
    When the service starts
    Then it asks GitHub nothing, logs why once, and its status has no latest_version
    And runs_as_app is true in the HA app

  @step1
  Scenario: NV-04 GitHub not reached
    Given GitHub answers 503 twice, then the release
    Then the service tries three times, waiting 1 and 2 minutes, with a log line per retry
    And when it gives up, the last known release stays and the next try is in 24 hours

  @step1
  Scenario: NV-05 A wrong answer is fatal
    Given GitHub answers 404, or a body that does not parse, or a tag_name that is no version
    Then the service tries no more, logs the URL and the start of the answer, and keeps the last known release

  @step1
  Scenario: NV-06 A wait GitHub names
    Given GitHub answers 403 with x-ratelimit-reset in 10 minutes
    Then the service waits those 10 minutes before the next try
    And a wait of more than an hour is not waited for: the next try is in 24 hours

  @step2
  Scenario: NV-07 The update entity
    Given the status has version 0.54.0, latest_version 0.55.0 and latest_release
    Then the integration has update.mira_service with installed 0.54.0, latest 0.55.0, the title as release summary and the URL, without an install button

  @step2
  Scenario: NV-08 No entity in the HA app or with an older service
    Given the status has runs_as_app true, or no latest_version at all
    Then the integration makes no update entity

  @step2
  Scenario: NV-09 The newest release does not blink away
    Given the entity shows latest 0.55.0
    When a status comes without latest_version (the service restarted and has not reached GitHub yet)
    Then the entity keeps latest 0.55.0
