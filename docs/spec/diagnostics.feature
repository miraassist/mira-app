# Scenarios of docs/spec/diagnostics.md. Every scenario has a number (DG-01, …); the Go test that checks it carries
# the number in its name (TestDG01_…). @step1 is the service, @step2 the page, @step3 the integration.

Feature: DG Diagnostics

  @step1
  Scenario: DG-01 Warnings and errors since the start are kept in a ring
    Given Mira logs 3 warnings, 1 error and 10 info lines
    When the view reads the warnings and errors
    Then it gets the 4 lines, newest first, with their fields
    And beyond 500 lines the oldest go and their number is told

  @step1
  Scenario: DG-02 The file holds versions, the configuration in outline, problems, runs and the log
    Given a running Mira with models, skills, a problem, runs and warnings
    When the file is fetched
    Then it has every part of the spec, and no secret, address or key of the configuration

  @step1
  Scenario: DG-03 Log lines in the file keep only the safe fields and are cleaned
    Given a warning with a person's name in a field "text", an entity id, an IP address, a URL and an e-mail address in its error
    When the file is fetched
    Then the line has the message and the listed fields only
    And its error says <person>, light.<entity>, <address>, <url> and <email> instead

  @step1
  Scenario: DG-04 Runs in the file have no texts
    Given a stored run with input, steps and output
    When the file is fetched
    Then the run is listed with agent, status, times, model and tokens, and none of its texts

  @step1
  Scenario: DG-05 The user's own skills are counted, not named
    Given the shipped skill briefing and an own skill x-recherche are on
    When the file is fetched
    Then briefing is named and the own skills are counted

  @step1
  Scenario: DG-06 A part that cannot be read does not stop the file
    Given the runs cannot be read
    When the file is fetched
    Then the runs say the error and every other part is there

  @step2
  Scenario: DG-07 The tab Diagnose shows the parts and downloads the file
    Given an admin opens the tab Diagnose
    Then it shows Mira's version, the warnings, the scheduled jobs, threads, waiting messages and assessments
    And "Diagnose herunterladen" saves the file

  @step3
  Scenario: DG-08 Home Assistant's diagnostics carry the service's file
    Given the integration and a service with the endpoint
    When the user downloads the diagnostics of Mira in Home Assistant
    Then the file has the integration's version and options cleaned, and the service's file

  @step3
  Scenario: DG-09 An older service is named in the diagnostics
    Given a service that answers 404 for the file
    When the user downloads the diagnostics
    Then the service's part says it is older than 0.45.0

  @step5
  Scenario: DG-10 With a log file every line goes to it too
    Given telemetry.log_file names a file in a folder that does not exist yet
    When the service starts and logs
    Then every line is on standard error and in the file, the same text
    And after a restart the new lines follow the old ones in the file

  @step5
  Scenario: DG-11 A log file that cannot be opened leaves a warning
    Given telemetry.log_file names a file that cannot be written
    When the service starts
    Then it runs and logs to standard error
    And a warning names the file and the error
