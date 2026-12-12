# Scenarios of docs/spec/decision-models.md. Every scenario has a number (DM-01, …); the Go test that checks it carries
# the number in its name (TestDM01_…). The tags @step2 to @step4 say in which step (decision-models.md, "Steps") it gets
# built.
#
# Groups: DM-0x the kind · DM-1x who may name a decision model · DM-2x asking a decision · DM-3x when it fails ·
# DM-4x the page · DM-5x in Home Assistant

Feature: DM Decision models

  # --- The kind (decision-models.md: The kind in mira.yaml) ---------------------------------------------------

  @step2
  Scenario: DM-01 A model without a kind is a generation model
    Given mira.yaml has a model without kind
    When Mira loads it
    Then the model is a generation model, as every model so far

  @step2
  Scenario: DM-02 A decision model loads with its fields
    Given a model with kind decision, endpoint, model, token, privacy, parallel and fallback
    When Mira loads it
    Then the model is a decision model under its name

  @step2
  Scenario: DM-03 A field a decision model does not take fails loading
    Given a decision model with temperature
    When Mira loads it
    Then loading fails, and the error names the model and the field temperature

  @step2
  Scenario: DM-04 An unknown kind fails loading
    Given a model with kind judge
    When Mira loads it
    Then loading fails, and the error names the model and the kinds generation and decision

  @step2
  Scenario: DM-05 main is never a decision model
    Given main with kind decision
    When Mira loads it
    Then loading fails, and the error says main must be a generation model

  # --- Who may name it (decision-models.md: The kind in mira.yaml) --------------------------------------------

  @step2
  Scenario: DM-10 A conversation that names a decision model does not start
    Given conversation.voice names the decision model jev
    When Mira starts
    Then conversation.voice is a problem in Repairs naming the agent and jev, and Mira starts all the same

  @step2
  Scenario: DM-11 A skill's agent that names a decision model does not start
    Given a skill's YAML agent names the decision model jev
    When the skill loads
    Then the agent is a problem naming the agent and jev

  @step2
  Scenario: DM-12 A decision use takes either kind
    Given a decision use names the decision model jev, and another names the generation model main
    When Mira starts
    Then both start without a problem

  # --- Asking a decision (decision-models.md: The building block) ---------------------------------------------

  @step2
  Scenario: DM-20 A decision model answers the three types in one request
    Given a decision model whose server answers as tried at OpenRouter
    When a decision asks a yes/no, a choice and a score question on a state
    Then one request goes to <endpoint>/systemone with the token, the model, the state and the three questions
    And the answer gives the probability of yes, the chosen option with a probability per option, and the expected level with a probability per level
    And it names the model that answered, the input tokens and the cost

  @step2
  Scenario: DM-21 A state as JSON goes as an object
    Given a decision asked on a state that is a value, not a text
    When the request goes out
    Then state is a JSON object

  @step2
  Scenario: DM-22 A generation model answers a decision with structured JSON
    Given a decision use that names the generation model main
    When it asks a yes/no, a choice and a score question
    Then one chat request goes out with a strict schema built from the questions
    And what the model chose gets probability 1, the rest 0
    And the log line says the decision was answered by a generation model

  @step2
  Scenario: DM-23 A decision waits for a free request of its model
    Given a decision model with parallel 1 that is answering one decision
    When a second decision asks it
    Then the second request goes out only after the first answer

  # --- When it fails (decision-models.md: When it fails) ------------------------------------------------------

  @step2
  Scenario: DM-30 A 5xx is tried again, bounded
    Given a decision model whose server answers 503 twice, then the answer
    When a decision asks it
    Then the third attempt gives the answer, and each further attempt wrote a warning with attempt n of 3

  @step2
  Scenario: DM-31 A 429 with a named wait waits that long
    Given a decision model whose server answers 429 with Retry-After 2, then the answer
    When a decision asks it on a clock the test controls
    Then the second attempt goes out after 2 s on that clock

  @step2
  Scenario: DM-32 A refused key ends at once
    Given a decision model whose server answers 401
    When a decision asks it
    Then there is one attempt, and the caller's error says the key was refused and names the model

  @step2
  Scenario: DM-33 A wrong request ends at once with the server's message
    Given a decision model whose server answers 400 "Model typesafe/jev-9 does not exist"
    When a decision asks it
    Then there is one attempt, and the caller's error carries the message and names the model

  @step2
  Scenario: DM-34 An answer that cannot be read names the question
    Given a decision model whose server answers 200 without an answer to one of the questions
    When a decision asks it
    Then the caller's error says the answer is not readable and names the model, the question and the start of the body

  @step2
  Scenario: DM-35 An answer of another type than asked is not readable
    Given a decision model whose server answers a choice question with a noul answer
    When a decision asks it
    Then the caller's error says the answer is not readable and names the question

  @step2
  Scenario: DM-36 A failed decision model takes its fallback
    Given a decision model with fallback main whose server answers 503 three times
    When a decision asks it
    Then main answers it with structured JSON, and the log names main and that it was a fallback from the decision model

  @step2
  Scenario: DM-37 A local decision use never falls back to a cloud model
    Given a decision use with privacy local, its local decision model failing, its fallback a cloud model
    When it asks a decision
    Then the fallback is skipped, and the caller's error names the local model

  @step2
  Scenario: DM-38 Errors never carry the token
    Given a decision model whose server fails in any way
    When the error and its log lines are written
    Then they name the model, the endpoint and the start of the state, and not the token

  # --- The page (decision-models.md: The page "Modelle") ------------------------------------------------------

  @step3
  Scenario: DM-40 Adding a decision model goes provider, kind, model, properties
    Given the page "Modelle" adding a model with the provider OpenRouter
    When "Art" is set to "Entscheidung"
    Then the model list is asked with output_modalities=decisions, and after a pick only privacy, parallel, fallback, context and timeout are shown
    And saving writes kind decision with the model as picked

  @step3
  Scenario: DM-41 The check asks one small question
    Given a decision model being added
    When the page checks it
    Then one request goes to <endpoint>/systemone with one yes/no question, and a 401 shows the message for a refused key

  @step3
  Scenario: DM-42 Context and price come from the list entry
    Given OpenRouter's list of decision models naming typesafe/jev-1.14 with context_length 262144 and pricing.prompt 0.000000042
    When it is picked
    Then context_tokens is 262144, and "0,042 $ pro Million Eingabe-Token" is shown and not written into mira.yaml

  @step3
  Scenario: DM-43 No price, nothing shown
    Given a server whose list names no price for the model
    When it is picked
    Then no price is shown, and nothing is written for it

  @step3
  Scenario: DM-44 The list shows the kind
    Given a generation model and a decision model in mira.yaml
    When the page lists the models
    Then each shows its kind

  @step3
  Scenario: DM-45 A list that cannot be fetched leaves the text field
    Given the server's list fails
    When "Art" is set to "Entscheidung"
    Then the model is a text field, and the log names the URL and the error

  # --- In Home Assistant (decision-models.md: Mira's decision models in Home Assistant) -----------------------

  @step4
  Scenario: DM-50 The status names the decision models
    Given mira.yaml has main and the decision model jev
    When the integration asks GET /v1/status
    Then ai_task_models lists jev with its model, privacy and the kind decision (the field of generation-tasks.md, decision 4)

  @step4
  Scenario: DM-51 POST /v1/evaluate answers in Home Assistant's form
    Given the decision model jev answering as tried at OpenRouter
    When POST /v1/evaluate asks a noul, a choice and a score question
    Then the answer has noul as a probability, choice with its probabilities, and score with its probabilities as a list by level

  @step4
  Scenario: DM-52 POST /v1/evaluate refuses what it cannot ask
    Given a model main of kind generation, and questions with a choice without criteria
    When POST /v1/evaluate names main, and then jev with those questions
    Then the first is 404 naming main, the second 400 naming the question

  @step4
  Scenario: DM-53 The block's error is a 502 with its message
    Given jev whose server answers 401
    When POST /v1/evaluate asks it
    Then the answer is 502 saying the key was refused, and the service logged it

  @step4
  Scenario: DM-54 Each decision model is an ai_task entity
    Given a status with ai_task_models jev of the kind decision
    When the integration sets up
    Then ai_task.mira_jev exists with the features EVALUATE and SUPPORT_ATTACHMENTS only

  @step4
  Scenario: DM-55 Entities follow the status
    Given the entity ai_task.mira_jev
    When the status no longer names jev, and later names perplexity
    Then ai_task.mira_jev is removed from the registry, and ai_task.mira_perplexity appears

  @step4
  Scenario: DM-56 An older service gives no entities
    Given a status without ai_task_models
    When the integration sets up
    Then there is no ai_task entity and no error

  @step4
  Scenario: DM-57 An error of the service reaches the caller
    Given POST /v1/evaluate answering 502 "key refused"
    When ai_task.evaluate runs on ai_task.mira_jev
    Then Home Assistant raises an error with that message

  @step4
  Scenario: DM-58 ai_task.evaluate on the test HA answers through Mira
    Given the test HA with Mira's entity of a decision model whose server is a fake
    When an automation calls ai_task.evaluate with a noul question
    Then its response has the fake's probability
