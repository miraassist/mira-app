# Scenarios of docs/spec/generation-tasks.md. Every scenario has a number (GT-01, …); the test that checks it carries
# the number in its name (TestGT01_…, test_gt01_…). The tags @step1 … @step4 say in which step it gets built.
#
# Groups: GT-0x the status · GT-1x POST /v1/generate · GT-2x the integration · GT-3x end to end

Feature: GT Generation tasks in Home Assistant

  # --- The status (generation-tasks.md: The service, 1) ------------------------------------------------------

  @step1
  Scenario: GT-01 The status names every model with its kind
    Given mira.yaml has main, smart and the decision model jev
    When the integration asks GET /v1/status
    Then ai_task_models lists jev as decision, main and smart as generation, each with its model and privacy, sorted by name
    And decision_models is not sent

  # --- POST /v1/generate (generation-tasks.md: The service, 2) -----------------------------------------------

  @step1
  Scenario: GT-10 A task without a structure gives the model's text
    Given the generation model smart
    When POST /v1/generate asks smart with instructions and no structure
    Then one isolated run ha.generate without tools goes to smart with the fixed system message and the instructions
    And the answer's data is the model's text

  @step1
  Scenario: GT-11 A task with a structure gives the checked JSON
    Given the generation model smart answering {"title": "Tor offen"}
    When POST /v1/generate asks smart with a structure that requires title
    Then the model's request carries the structure as its response format
    And the answer's data is {"title": "Tor offen"}

  @step1
  Scenario: GT-12 What cannot be asked is refused
    Given the decision model jev
    When POST /v1/generate names jev, names a model that does not exist, and sends empty instructions
    Then the first two are 404 naming the model, the third 400, and no model is asked

  @step1
  Scenario: GT-13 A failed model is a 502 with its cause first
    Given smart whose server refuses the key and that has no fallback
    When POST /v1/generate asks smart
    Then the answer is 502 beginning "the model refuses Mira's key", and the run's log line names smart

  @step1
  Scenario: GT-14 An answer that does not follow the structure is a 502
    Given smart answering text that is no JSON to a task with a structure
    When POST /v1/generate asks smart
    Then the answer is 502 beginning "the answer does not follow the structure", with the start of the answer

  # --- The integration (generation-tasks.md: The integration) ------------------------------------------------

  @step2
  Scenario: GT-20 Each model is an entity with the features of its kind
    Given a status with ai_task_models smart (generation) and jev (decision)
    When the integration sets up
    Then ai_task.mira_smart has GENERATE_DATA only, and ai_task.mira_jev EVALUATE and SUPPORT_ATTACHMENTS

  @step2
  Scenario: GT-21 Home Assistant's structure goes as a JSON schema
    Given a generate_data task with a structure of a required text field title
    When it runs on ai_task.mira_smart
    Then POST /v1/generate carries a JSON schema with the property title required, and data comes back as the service gave it

  @step2
  Scenario: GT-22 A task with attachments is refused by Home Assistant
    Given a generate_data task with a picture
    When it runs on ai_task.mira_smart
    Then Home Assistant refuses it before the entity is called, and nothing is sent to Mira

  @step2
  Scenario: GT-23 An error of the service reaches the caller
    Given POST /v1/generate answering 502 "the model refuses Mira's key: …"
    When ai_task.generate_data runs on ai_task.mira_smart
    Then Home Assistant raises an error with that message

  # --- End to end (generation-tasks.md: Steps 3 and 4) -------------------------------------------------------

  @step4
  Scenario: GT-30 ai_task.generate_data on the test HA answers through Mira
    Given the test HA with ai_task.mira_fake_generation, whose server is the fake
    When an automation calls ai_task.generate_data, once without and once with a structure
    Then the responses carry the fake's answers, and the fake got the instructions from Mira
