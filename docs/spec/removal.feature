Feature: Removing Mira (docs/spec/removal.md)

  @step1
  Scenario: UN-01 The cleanup deletes Mira's automations, skill scripts and blueprints
    Given Mira's notes hold two automations, a switched-on skill declares a script
    And Home Assistant has the blueprints "mira/device_run.yaml", "mira_skills/s/b.yaml" and "other/x.yaml"
    When the integration calls POST /v1/cleanup
    Then both automations and the script are deleted through the config APIs and their notes are gone
    And automation.reload and script.reload are called after the deletes and before any blueprint is deleted
    And "mira/device_run.yaml" and "mira_skills/s/b.yaml" are deleted, "other/x.yaml" is not
    And the answer counts 2 automations, 1 script and 2 blueprints

  @step1
  Scenario: UN-02 An automation already gone counts as deleted
    Given Mira's notes hold an automation Home Assistant no longer has
    When the cleanup runs
    Then Home Assistant's "Resource not found" counts it as deleted and its note is gone

  @step1
  Scenario: UN-03 A blueprint the user's own automation uses stays and is named
    Given Home Assistant refuses to delete "mira/device_run.yaml" with "Blueprint in use"
    When the cleanup runs
    Then it is not tried again
    And the answer names it under kept, and a log line names it

  @step1
  Scenario: UN-04 A refused delete is named and the rest goes on
    Given Home Assistant refuses to delete one of two automations with 400
    When the cleanup runs
    Then the other is deleted
    And the answer names the refused one under failed with Home Assistant's answer, and its note stays

  @step1
  Scenario: UN-05 A lost connection is tried again
    Given Home Assistant answers the first delete of an automation with 502
    When the cleanup runs
    Then the delete is tried again and the automation counts as deleted

  @step1
  Scenario: UN-06 Without Home Assistant nothing is deleted
    Given Home Assistant is not connected
    When the integration calls POST /v1/cleanup
    Then the answer is 503 with the reason

  @step2
  Scenario: UN-07 Removing the integration asks the service to clean up before it lets go
    Given a paired service
    When the integration's entry is removed
    Then the service is asked to clean up before it is asked to let go
    And the counts are in Home Assistant's log

  @step2
  Scenario: UN-08 A service that cannot be reached is warned about, and removing goes on
    Given the service does not answer, or answers 404
    When the integration's entry is removed
    Then a warning says Mira's automations, scripts and blueprints stay
    And the service is still asked to let go, and the token is kept

  @step2
  Scenario: UN-09 Mira's labels are deleted
    Given Mira's labels exist and one of them was deleted by the user
    When the integration's entry is removed
    Then none of Mira's labels is left
