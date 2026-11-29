# Scenarios of docs/spec/telegram-streaming.md. Every scenario has a number (TG-01, …); the Go or Python test that
# checks it carries the number in its name (TestTG01_…, test_tg01_…). @stepN is the step of the spec that builds it.

Feature: TG Writing on Telegram while the answer is written

  @step2
  Scenario: TG-01 A Telegram turn streams drafts in Telegram's HTML
    Given a turn with channel telegram and stream true
    When the model writes "**Es war einmal** ein Bär. Er war müde." in pieces
    Then the service writes a draft line at the end of each sentence with the text so far as Telegram's HTML
    And the last line carries html as today

  @step2
  Scenario: TG-02 A complete part of a long answer comes as a part line
    Given a Telegram turn whose answer grows past 3,500 characters
    Then a part line carries the first part once the text has grown past its cut
    And the drafts after it carry only the part being written

  @step2
  Scenario: TG-03 A voice stream is unchanged
    Given a turn with channel voice and stream true
    Then the lines are delta, tool_call and tool_result as before, and no draft or part line

  @step3
  Scenario: TG-04 The integration sends drafts one at a time
    Given a Telegram turn whose stream brings three draft lines while the first draft call is on its way
    Then send_message_draft is called twice: the first draft and, when it returned, the newest
    And every call carries the same draft_id, the chat's notify entity of the event's bot and parse_mode html

  @step3
  Scenario: TG-05 The finished answer replaces the draft
    Given a streamed Telegram turn with a part line and a last line with two html parts
    Then the part is sent when its line comes, and at the end only the second part is sent

  @step3
  Scenario: TG-06 A failed draft ends the drafts, not the answer
    Given send_message_draft fails for the first draft
    Then no further draft is sent in this turn, a log line names the chat and the error
    And the finished answer is sent as today

  @step3
  Scenario: TG-07 An older service answers whole
    Given a service that ignores stream for Telegram
    Then the integration sends its answer as today, with no draft

  @step3
  Scenario: TG-08 The service fails after the first draft
    Given a streamed Telegram turn that ends with an error line after a draft
    Then the error text is sent as a message to the chat
