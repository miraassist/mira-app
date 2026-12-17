# Scenarios of docs/spec/subscription-sign-in.md. Every scenario has a number (SG-01, …); the Go test that checks it
# carries the number in its name (TestSG01_…). @step1 Anthropic's token, @step3 the Responses API, @step4 the
# sign-in and renewing, @step5 the page.

Feature: SG Subscription sign-in

  @step1
  Scenario: SG-01 A setup token goes to Anthropic as Bearer with the beta header
    Given a model at api.anthropic.com whose token starts with sk-ant-oat
    When Mira calls it
    Then the request carries Authorization Bearer and anthropic-beta oauth-2025-04-20, and no x-api-key

  @step1
  Scenario: SG-02 An API key goes to Anthropic as before
    Given a model at api.anthropic.com whose token starts with sk-ant-api
    When Mira calls it
    Then the chat call carries Bearer, the question for /models x-api-key besides, and neither an anthropic-beta oauth header

  @step3
  Scenario: SG-03 A chat request goes to the codex endpoint as a Responses request
    Given a model with token subscription, signed in
    When Mira sends system prompt, messages and tools
    Then the fake Responses endpoint gets instructions, input items and function tools, store false and stream true

  @step3
  Scenario: SG-04 Streamed text and tool calls come back as Mira's answer
    Given the fake Responses endpoint streams text and a function call
    When Mira reads the answer
    Then the text is streamed on, the tool call has its name, arguments and call id, and usage is counted

  @step3
  Scenario: SG-05 A tool result goes back as function_call_output
    Given a turn with a tool call and its result
    When Mira asks the model again
    Then the input carries the call and a function_call_output with the same call id

  @step4
  Scenario: SG-06 The sign-in stores the tokens
    Given a model with token subscription and no sign-in
    When the page starts the sign-in and the fake auth server answers the poll after two "not yet"
    Then the code exchange happens once, the tokens are stored sealed, and the state is signed_in

  @step4
  Scenario: SG-07 A sign-in not finished in 15 minutes ends
    Given a sign-in waiting on the test's clock
    When 15 minutes pass without the user signing in
    Then the state is failed, nothing is stored, and a log line names the reason

  @step4
  Scenario: SG-08 A token running out is renewed once for two calls at once
    Given a signed-in model whose access token runs out in 4 minutes
    When two turns call the model at the same time
    Then the fake auth server sees one renewal, both calls carry the new token, and the new refresh token is stored

  @step4
  Scenario: SG-09 A refused renewal signs the model out
    Given a signed-in model whose refresh token the fake auth server refuses with 400
    When the model is called
    Then the row is deleted, the turn fails with the model's failure, /v1/status names "Anmeldung abgelaufen", and a log line names the status

  @step4
  Scenario: SG-10 A renewal that cannot reach OpenAI keeps the tokens
    Given a signed-in model whose access token ran out and an auth server that does not answer
    When the model is called
    Then the turn fails as not reachable and the tokens stay

  @step4
  Scenario: SG-11 token subscription only with the codex endpoint
    Given a mira.yaml with token subscription on another endpoint
    When Mira loads it
    Then the error names the model and says token subscription needs the endpoint https://chatgpt.com/backend-api/codex

  @step5
  Scenario: SG-12 The page signs a model in and saves it
    Given the page "Modelle" adding a model "abo" with the provider OpenAI and the access "Mit ChatGPT-Abo anmelden"
    When the user signs in with the code, picks a model of the list and saves
    Then the model list comes from the subscription without the models OpenAI hides, the check asks the model through the sign-in, mira.yaml has token subscription and no secret is written
    And a model the subscription refuses is not saved, and a log line names the model and OpenAI's answer
    And renaming the model takes the sign-in along, and signing out deletes it
