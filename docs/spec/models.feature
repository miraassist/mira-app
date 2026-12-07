# Scenarios of docs/spec/models.md. Every scenario has a number (MO-01, …); the Go test that checks it carries the
# number in its name (TestMO01_…). The tags @step1 … @step5 say in which step (models.md, "Steps") it gets built.
#
# Groups: MO-0x models · MO-1x agents name their model · MO-2x privacy · MO-3x fallback · MO-4x the integration · MO-5x a failing model

Feature: MO Models

  # --- Models (models.md: The models in mira.yaml) ---------------------------------------------------------

  @step1
  Scenario: MO-01 A model is a named entry
    Given mira.yaml has the models main and smart with endpoint, model, token and privacy
    When Mira loads it
    Then both models exist under their names, the token taken from the environment

  @step1
  Scenario: MO-02 Without main in the file, main comes from the integration
    Given mira.yaml has models but none called main
    When Mira loads it
    Then the other models load, and main has to come from the integration's setup
    And without that Mira waits for the setup and says main is missing

  @step1
  Scenario: MO-69 Whether the file names main is read with its variables put in
    Given mira.yaml names main in a flow mapping with a variable, as models: { main: { token: ${KEY}, … } }
    When Mira loads it
    Then main counts as named in the file, and Mira does not wait for the setup

  @step1
  Scenario: MO-03 A model needs its privacy
    Given a model without privacy
    When Mira loads it
    Then loading fails, and the error names the model and that privacy is local or cloud

  @step1
  Scenario: MO-04 The old llm and routing are refused with what to write instead
    Given mira.yaml still has llm or routing
    When Mira loads it
    Then loading fails, and the error says to write models.main instead of llm, agents.<name>.model instead of routing

  @step1
  Scenario: MO-05 How many requests at once follows privacy unless set
    Given a local model and a cloud model without parallel, and a cloud model with parallel 2
    When requests come in at the same time
    Then the local one takes 1 at a time, the first cloud one 4, the second 2

  @step1
  Scenario: MO-06 Settings a model leaves out come from main
    Given main with max_tokens 1024 and a model smart without max_tokens
    When smart is called
    Then it is called with max_tokens 1024

  @step1
  Scenario: MO-07 Only models that want it are warmed up
    Given main local with warmup_on_start and smart cloud
    When Mira starts
    Then main is warmed for the conversation channels whose agent takes main, smart is not warmed

  @step1
  Scenario: MO-08 Slot pinning per model
    Given main with pin_slots for voice, telegram and background
    When a voice turn runs on main
    Then the request carries the voice slot; a model without pin_slots sends none

  # --- Agents name their model (models.md: Which agent takes which model) ---------------------------------

  @step2
  Scenario: MO-10 An agent without a model takes main
    Given Mira's own agent tasks.assess with no entry under agents
    When it runs
    Then it takes main

  @step2
  Scenario: MO-11 Mira's own agents take the model mira.yaml names
    Given agents.conversation.telegram.model is smart
    When someone writes on Telegram
    Then the turn runs on smart

  @step2
  Scenario: MO-12 Mira's own agents take only model and privacy
    Given an entry for delegate under agents with instructions
    When Mira loads it
    Then the entry is not taken, the problem names the field, and Mira starts

  @step2
  Scenario: MO-13 An unknown model of one of Mira's own agents is a problem
    Given agents.delegate.model names a model that does not exist
    When Mira loads it
    Then the problem names the model, and delegate takes main

  # --- Privacy (models.md: Privacy as a rule) --------------------------------------------------------------

  @step3
  Scenario: MO-20 An agent that must run locally does not start on a cloud model
    Given a YAML agent with privacy local and a model with privacy cloud
    When Mira loads it
    Then it is not started, and the problem names the model and the rule

  @step3
  Scenario: MO-21 A skill that must run locally checks its agents
    Given a mail skill with privacy local and mail.read on a cloud model
    When Mira loads it
    Then the skill is not started, and the problem names mail.read and its model

  @step3
  Scenario: MO-22 A local requirement never falls back to the cloud
    Given an agent with privacy local on a local model whose fallback is a cloud model
    When the local model fails
    Then the cloud model is not called, and the call fails

  # --- Fallback (models.md: Fallback) ----------------------------------------------------------------------

  @step4
  Scenario: MO-30 A failing model passes to its fallback
    Given smart with fallback main
    When smart fails after its retries
    Then the call is made on main, with main's settings
    And the log line names main and that it was a fallback from smart

  @step4
  Scenario: MO-31 A busy model is waited for, not passed by
    Given smart with fallback main and all of smart's requests taken
    When another call for smart comes
    Then it waits for smart

  @step4
  Scenario: MO-32 A circle of fallbacks does not load
    Given smart with fallback lite and lite with fallback smart
    When Mira loads it
    Then loading fails, and the error names the circle

  @step4
  Scenario: MO-33 A chain of fallbacks is followed
    Given smart with fallback lite and lite with fallback main
    When smart and lite fail
    Then the call is made on main

  # --- The integration (models.md: What the integration sets) ----------------------------------------------

  @step1
  Scenario: MO-40 The integration's model becomes main
    Given the integration set a model from a provider
    When Mira starts
    Then main is that model, with privacy cloud, over what mira.yaml says for main

  @step1
  Scenario: MO-41 An own server from the integration is local
    Given the integration set a model on an own server
    When Mira starts
    Then main has privacy local

  # --- A failing model (models.md: When a model fails) -------------------------------------------------------

  @step6
  Scenario: MO-50 A refused key is said in the turn
    Given the model main answers 401
    When the user asks something at a satellite
    Then the turn's answer is "Mein KI-Modell lehnt meinen Schlüssel ab. Das muss auf meiner Seite unter Modelle behoben werden."
    And it is not kept in the session's history

  @step6
  Scenario: MO-51 Gemini's missing key counts as a refused key
    Given the model main answers 400 "Missing or invalid Authorization header"
    When the user asks something
    Then Mira says that her AI model refuses her key

  @step6
  Scenario: MO-52 An unreachable model is said in the turn
    Given the model main does not answer at its address
    When the user asks something
    Then the turn's answer is "Ich erreiche mein KI-Modell gerade nicht."

  @step6
  Scenario: MO-53 Any other failure stays the service's error
    Given the model main answers 500
    When the user asks something
    Then the turn fails as before, and Home Assistant says its fixed sentence

  @step6
  Scenario: MO-54 The failing model is a problem until it answers again
    Given smart answers 401 and falls back to main, which answers
    When the user asks something
    Then main's answer is said, and /v1/status has the problem of source model and name smart
    When smart answers again
    Then the problem is gone

  @step6
  Scenario: MO-55 The integration shows the model's problem as a repair
    Given /v1/status has a problem of source model, name smart
    When the integration polls
    Then the repair "Mira's AI model smart does not answer" is raised with the text
    And it goes when the problem is gone

  @step7
  Scenario: MO-60 The switch "Vorwärmen" writes both warmup settings
    Given a local model on the page "Models"
    When it is saved with "Vorwärmen" on
    Then mira.yaml has warmup_on_start and warmup_on_prefix_change true for it
    And the page shows the switch on
    When it is saved with "Vorwärmen" off
    Then both settings are gone from the model

  @step7
  Scenario: MO-61 The switch shows on when only one of the settings is set
    Given a local model in mira.yaml with only warmup_on_prefix_change true
    When the page reads the models
    Then the switch "Vorwärmen" is on

  @step7
  Scenario: MO-62 A cloud model is not warmed up from the page
    Given a cloud model on the page "Models"
    When it is saved with "Vorwärmen" on
    Then neither warmup setting is written

  @step8
  Scenario: MO-63 A Claude model of 4.7 or later gets no temperature
    Given the model claude-haiku-5-5 with temperature 0.3
    When Mira asks it
    Then the request has no temperature
    And claude-sonnet-4-6, claude-haiku-4-5-20251001 and a Gemini model still get it

  @step9
  Scenario: MO-64 Only warmed local models are asked
    Given a cloud model, a local model without warming and a local model with warmup_on_prefix_change
    Then only the last one is asked GET /models, every 30 seconds of the clock

  @step9
  Scenario: MO-65 Going down is logged once
    Given a warmed local model that answers
    When its server stops answering for three questions
    Then one log line "model not reachable" names the model, the address and the error

  @step9
  Scenario: MO-66 Back again, the prompt is read in as at the start
    Given a warmed local model that was down
    When it answers 200 again
    Then a log line "model reachable again" names how long it was down
    And the warmup of its channels runs once; with warm slots no slot counts as warm and a turn waits for the reading

  @step9
  Scenario: MO-67 A warmup after the return that fails is tried again only for a retryable error
    Given the warmup after the return fails with 503
    Then the next question answered with 200 starts it again
    Given it fails with 400
    Then it is not started again until the model goes down and comes back

  @step9
  Scenario: MO-68 A turn that cannot reach the model sets it down
    Given a warmed local model that is up
    When a turn fails with the cause "not reachable"
    Then the model counts as down and the next question answered with 200 warms it

  @step10
  Scenario: MO-70 Anthropic's own server gets a strict schema it takes
    Given an agent's output schema with an object without additionalProperties, an integer with minimum and maximum
    And a nested object in an array
    When Mira asks a model at api.anthropic.com
    Then json_schema has strict true, every object additionalProperties false, and no minimum or maximum

  @step10
  Scenario: MO-71 Every other server gets the schema unchanged
    Given the same output schema
    When Mira asks a model at another server
    Then json_schema has no strict and the schema is the one given

  @step11
  Scenario: MO-72 reasoning_effort none switches a Claude model's thinking off on Anthropic's own server
    Given a model at api.anthropic.com with reasoning_effort none, and one with low
    When Mira asks them
    Then the first request has thinking type disabled and no reasoning_effort, the second reasoning_effort low and no thinking
    And a model at another server with reasoning_effort none gets reasoning_effort none and no thinking

  @step12
  Scenario: MO-73 A streamed content that is a list gives the text parts as the answer
    Given Mistral streams a thinking chunk, then a list with the closing thinking chunk and the first text chunk, then strings
    When Mira reads the stream
    Then the answer is the text chunk and the strings in order, without the thinking, and is passed on as it comes

  @step12
  Scenario: MO-74 A content that is a list without a stream gives the text parts as the answer
    Given an answer whose message content is a list of a thinking and a text chunk
    When Mira reads it
    Then the answer is the text, and the history keeps only the text

  @step12
  Scenario: MO-75 A part of an unknown type is left out with a log line
    Given a content list with a text part and a part of a type Mira does not know
    When Mira reads it
    Then the answer is the text, and one log line names the unknown type

  @step12
  Scenario: MO-76 An answer that cannot be read is not tried again
    Given a stream event or a body with status 200 that does not read as a chat answer
    When Mira asks the model
    Then she asks once, and the error names the event's start

  @step12
  Scenario: MO-77 An answer that cannot be read says so in the turn and in Repairs
    Given the main model's answer cannot be read
    When a turn asks it
    Then the turn says that the model answers in a form Mira cannot read
    And the model's problem says the server's answer cannot be read, with its start

  @step12
  Scenario: MO-78 reasoning_effort goes to Mistral as the model's setting says
    Given a model at api.mistral.ai with reasoning_effort low, and one without
    When Mira asks them
    Then the first request has reasoning_effort low, the second none at all

  @step13
  Scenario: MO-79 A model without max_tokens may answer with 8192 tokens
    Given main and a second model without max_tokens in mira.yaml, and a third with max_tokens 1024
    When Mira asks them
    Then the first two may answer with 8192 tokens, the third with 1024
    And the setup's probe of a model asks with 8192
