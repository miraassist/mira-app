# Scenarios of docs/spec/model-usage.md. Every scenario has a number (TU-01, …); the Go test that checks it carries
# the number in its name (TestTU01_…). @step1 is counting, @step2 the page.

Feature: TU Model usage

  @step1
  Scenario: TU-01 A model call is added to its entry's day
    Given the model entry main with the model gemini-3.5-flash
    When a call through main answers with 1000 input tokens, 800 of them cached, and 50 output tokens
    Then model_usage has for today, main, gemini-3.5-flash: 1 call, 1000 input, 800 cached, 50 output
    And a second such call makes it 2 calls, 2000, 1600 and 100

  @step1
  Scenario: TU-02 An answer without usage is counted as such
    Given a model entry at a server that names no usage
    When a call through it answers
    Then the day has 1 call, 1 without usage and no tokens

  @step1
  Scenario: TU-03 A call that fails and a client made apart count nothing
    Given the model entry main
    When a call through main ends in an error after a failed retry
    And the page's check of a model answers
    Then model_usage stays empty

  @step1
  Scenario: TU-04 A call counts on the local day its answer came
    Given the clock at 23:59:59 local time
    When a call starts and its answer comes 2 seconds later
    Then it is counted on the new day

  @step1
  Scenario: TU-05 Days older than 90 are deleted on the first call of a new day
    Given model_usage with days 91 and 89 days ago
    When the first call of today is counted
    Then the day 91 days ago is gone and the day 89 days ago stays

  @step1
  Scenario: TU-06 A decision model's answer is counted with its tokens
    Given a decision model entry
    When its answer names 431 input and 72 output tokens
    Then its day has 1 call, 431 input and 72 output tokens

  @step1
  Scenario: TU-07 A write that fails leaves a trace and the answer goes on
    Given a database that refuses the write
    When a call through main answers
    Then the caller gets the answer unchanged
    And the log has a warning with main, the model and the lost tokens

  @step2
  Scenario: TU-08 The page's route sums today, yesterday, 7 and 30 days per entry
    Given model_usage with calls of main today, yesterday, 5 and 20 days ago, and of an entry no longer in mira.yaml
    When the page asks GET /v1/ui/model-usage as admin
    Then main has the four ranges, each with its sums
    And the removed entry is there with gone true

  @step2
  Scenario: TU-09 Only an admin reads the model usage
    Given a user of the page without the role admin
    When the user asks GET /v1/ui/model-usage
    Then the answer is 403
