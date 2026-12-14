Feature: Scenarios in more than one language
  The rules of docs/spec/evals.md, "Scenarios in more than one language".
  Tested in cmd/testha (unit tests of the runner); a run against the test HA
  is the maintainer's call.

  @step1
  Scenario: EL-01 A text is one string or a map by language
    Given a step whose say is {de: "Sag meinen Zahnarzttermin ab", it: "Annulla l'appuntamento dal dentista"}
    And an answer check contains ["15"]
    When the scenario is played in it
    Then the turn says "Annulla l'appuntamento dal dentista"
    And the answer is checked for "15", the same string in every language

  @step1
  Scenario: EL-02 A scenario without languages is German only
    Given a scenario without languages
    When a run in en chooses its scenarios
    Then the scenario is not played
    And the report names it under "not in this language"

  @step1
  Scenario: EL-03 A missing translation skips the scenario, not the run
    Given a scenario with languages [de, en, it] whose first step's say has no it
    When a run in it loads the scenarios
    Then the scenario is not played, neither passed nor failed
    And the report lists it under "translation incomplete" with the file, steps[0].say and it
    And the other scenarios run
    And a run in en plays it

  @step1
  Scenario: EL-04 Unknown languages and maps where none belongs are refused
    When a scenario names the language fr, or puts a map into a check's day, or the run is started with --lang fr
    Then the run does not start, naming what is wrong and the languages there are

  @step1
  Scenario: EL-05 Every turn and the warmup carry the run's language
    When a run in it sends its warmup and a scenario's turns
    Then every request to /v1/conversation has language "it"
    And the warmup's greeting is "Ciao"

  @step1
  Scenario: EL-06 Days in a sentence are dates of the run's language
    Given a mail text "bis {{+7}}"
    When it is played in en and in it
    Then the date is the one i18n.FormatDate gives for en and for it

  @step1
  Scenario: EL-07 Identifiers are checked alike in every language
    Given a scenario with must [tool:calendar_events, action:calendar.delete] and a result on calendar.familie
    When it is played in de and in it
    Then the same behaviour and the same entity are checked

  @step2
  Scenario: EL-08 The answer's language is told by its common words
    When the answer is "Ho annullato l'appuntamento dal dentista di giovedì alle 15" in a run in it
    Then level 3 finds it
    And "I cancelled the dentist appointment" in a run in it is noted "answer in en, run in it"

  @step2
  Scenario: EL-09 A short answer gets no verdict
    When the answer is "15 Uhr"
    Then level 3 says too short to tell
    And the step is not failed by the language

  @step3
  Scenario: EL-10 A run in another language writes its own report
    When gemini-flash runs in it
    Then evals/results/gemini-flash.it.md and .json are written, their head naming Italian
    And evals/results/gemini-flash.md stays as it was

  @step3
  Scenario: EL-11 The overview has a column per setup and language
    Given reports of gemini-flash in de and it
    Then the table by scenario has the columns gemini-flash and gemini-flash (it)
    And a scenario not in it is "–" in that column

  @step4
  Scenario: EL-12 The first scenarios load in all three languages
    When the 19 scenarios of decision 10 are loaded for de, en and it
    Then every one loads, and none lacks a text of a language
