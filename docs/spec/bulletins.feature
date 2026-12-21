# Scenarios of docs/spec/bulletins.md. Every scenario has a number (BU-01, …); the test that checks it carries the
# number in its name (TestBU01_…, test_bu15_…). @step1 is the service, @step2 Mira's page (tests/ui,
# Playwright against the test stack), @step3 Mira FRITZ!Box's version, @step4 speaker-id's version.

Feature: BU Bulletins for every Mira installation

  @step1
  Scenario: BU-01 The service reads the bulletins at the start and once a day
    Given a fake website that answers a file of schema 1 with two bulletins
    When the service starts
    Then it reads the file once, with a User-Agent of Mira and its version only
    And it reads it again 24 hours after that read ended on its clock, and not before

  @step1
  Scenario: BU-18 bulletins.url replaces the address
    Given mira.yaml has bulletins.url set to the address of a fake website
    When the service starts
    Then it reads the bulletins from there and not from mira-assist.com
    And a bulletins.url that is no http or https address is named in an error at the start, and nothing is read

  @step1
  Scenario: BU-02 The HA app and a build that is no release read them too
    Given SUPERVISOR_TOKEN is set, or the service's version is dev
    When the service starts
    Then it reads the file
    And a condition on the service's own version does not match in the build dev

  @step1
  Scenario: BU-03 A release bulletin vanishes after the update
    Given a bulletin of kind release with the condition component service below 0.57.0
    When the service runs 0.56.0
    Then the bulletin applies
    And when the service runs 0.57.0 it does not

  @step1
  Scenario: BU-04 from is included, below is not
    Given a bulletin with the condition component integration from 0.50.0 below 0.56.1
    Then it applies to the integration 0.50.0 and 0.56.0
    And not to 0.49.9, 0.56.1, an unknown version or no integration

  @step1
  Scenario: BU-05 Conditions: one of the list, all fields of one
    Given a bulletin with two conditions, component app below 0.57.0 and component fritz below 0.9.0
    Then it applies to the HA app 0.56.0, and to a container 0.56.0 with Mira FRITZ!Box 0.8.0
    And not to a container 0.56.0 without Mira FRITZ!Box

  @step1
  Scenario: BU-06 Models: who uses one, who does not
    Given a bulletin with the condition model gemini-2.5-flash uses true
    And a bulletin with the condition model qwen/qwen4-35b host openrouter.ai uses false
    When mira.yaml has a model entry gemini-2.5-flash and none of qwen/qwen4-35b at openrouter.ai
    Then both apply
    And when an entry qwen/qwen4-35b at openrouter.ai is added the second does not, and one at another host does not change that

  @step1
  Scenario: BU-07 until, the newest first, the page's language
    Given three bulletins published on different days, one with until yesterday
    When an admin asks for the bulletins in Italian
    Then two come, the newest first, each with its it text, or its en text where it has none

  @step1
  Scenario: BU-08 Only admins see them
    When a person who is no admin asks for the bulletins
    Then the list is empty

  @step1
  Scenario: BU-09 Dismissing, per admin, never a security bulletin
    Given an admin dismissed a bulletin of kind model
    Then it no longer comes for that admin, after a restart too, and still comes for another admin
    And dismissing a bulletin of kind security is refused with the reason

  @step1
  Scenario: BU-10 A wrong file keeps the last good list
    Given the service holds the bulletins of a good file
    When the next read gets a 404, more than 256 KiB, JSON that does not parse or schema 2
    Then a log line names the URL and what was wrong, a 404 is not retried, a 503 is tried three times in all
    And the bulletins of the good file still apply

  @step1
  Scenario: BU-11 A wrong bulletin is left out, the rest kept
    Given a file with one good bulletin, one without text.en, one of kind newsletter, one with a component robot and one linking to another host
    When the service reads it
    Then the good one applies, the one without text.en and the newsletter are left out, the robot's condition does not match
    And the one with the foreign link applies without its link
    And a log line names each by its id

  @step2
  Scenario: BU-12 The start page shows the cards
    Given the service answers a security bulletin and a model bulletin with tone good
    When an admin opens the start page
    Then both stand at its top as cards, the security one marked and without a cross, the other with a cross and "More"

  @step2
  Scenario: BU-13 Dismissing on the page
    When the admin clicks the cross of the model bulletin
    Then the page sends its id to dismiss, and the card is gone

  @step3
  Scenario: BU-14 The service keeps Mira FRITZ!Box's version from the status read
    When the integration's status read has the parameter fritz=0.8.0
    Then the component fritz is 0.8.0 for matching
    And a status read without it leaves the component without a version

  @step3
  Scenario: BU-15 The integration sends Mira FRITZ!Box's version
    Given Home Assistant has a config entry of mira_fritz of version 0.8.0
    When the integration reads the status
    Then it sends fritz=0.8.0, and without such an entry no parameter fritz

  @step4
  Scenario: BU-16 The service reads speaker-id's version
    Given speaker_id.url is set and speaker-id answers /api/version with 0.13.0
    When the service reads the bulletins
    Then the component speaker_id is 0.13.0 for matching
    And a speaker-id that answers 404 counts as 0.11.0, and the log says so once
    And a speaker-id that cannot be reached has no version

  @step4
  Scenario: BU-17 speaker-id tells its version from its build
    Given speaker-id runs with SPEAKER_ID_VERSION 0.13.0
    Then /api/version answers 0.13.0 behind the token, and its description to Home Assistant names 0.13.0
    And without SPEAKER_ID_VERSION both say dev
