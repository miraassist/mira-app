# Scenarios of docs/spec/run-job.md. Every scenario has a number (RJ-01, …); the Go or pytest test that checks it
# carries the number in its name (TestRJ01_…, test_rj06_…). Skills and jobs are made up.

Feature: RJ Starting a scheduled job from Home Assistant

  @step1
  Scenario: RJ-01 An automation starts a job
    Given the skill briefing with the job morgens, on at 06:45
    When POST /v1/jobs/briefing/morgens/run comes with a token of the role automation
    Then it answers 202 with started true at once
    And the job runs as at its time, and its result is its message

  @step1
  Scenario: RJ-02 A job that is off runs when started
    Given the job morgens is off
    When it is started from Home Assistant
    Then it runs, and it still does not run at its time

  @step1
  Scenario: RJ-03 Unknown, broken or running
    When an unknown skill or job is started, the answer is 404 naming both
    And a job with an issue answers 400 with the issue's text
    And a job that runs or waits already answers 409 and is not queued twice

  @step1
  Scenario: RJ-04 The right
    Then the roles admin, user and automation hold jobs.run
    And a token of the role voice or integration is refused with 403

  @step1
  Scenario: RJ-05 The route is in the interface's description
    Then the OpenAPI document lists POST /v1/jobs/{skill}/{job}/run with the right jobs.run

  @step2
  Scenario: RJ-06 The action
    When mira.run_job is called with skill briefing and job morgens
    Then the integration calls the route with the caller's context and returns without waiting for the run
    And an error of the service becomes the action's error with its text

  @step2
  Scenario: RJ-07 An older service
    Given the service's version is older than the one with the route
    When mira.run_job is called
    Then the action fails naming the service version needed, and nothing is called

  @step3
  Scenario: RJ-08 The page shows how
    Then the job's form shows the action with the skill's and the job's key to copy
    And beside the switch the text says that a job that is off still runs when started
