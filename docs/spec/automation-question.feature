# Scenarios of docs/spec/automation-question.md. Every scenario has a number (QA-01, …); the Go or pytest test that
# checks it carries the number in its name (TestQA01_…, test_qa10_…). Rooms, persons and texts are made up.

Feature: QA Questions of an automation

  Background:
    Given the rooms Küche and Wohnzimmer
    And the skill frage is switched on

  @step1
  Scenario: QA-01 A question starts a thread and a message that waits
    When an automation asks "Soll der Sauger jetzt los?" with the answers ja and nein, area kueche, for one hour
    Then a thread of frage is open at the place "area:kueche" with that question and those answers, expiring in an hour
    And a message of kind question waits for the receiver "area:kueche" with one entry leading to that thread
    And the caller gets the thread's id as question_id

  @step1
  Scenario: QA-02 An answer in other words is taken to an allowed answer
    Given the question of QA-01 was announced in the Küche
    When the user there says "Lieber nicht, wir kochen gleich."
    Then frage_beantworten is called with the answer nein and that text
    And the thread is done and its entry is gone

  @step1
  Scenario: QA-03 The answer comes to Home Assistant as an event
    When the thread of a question is done with the answer ja and the text "Ja, mach."
    Then mira_answer is fired with its question_id, the answer ja, the text "Ja, mach.", the person when recognised and the area kueche

  @step1
  Scenario: QA-04 An answer that fits none comes as none with the words
    Given a question with the answers ja and nein
    When the user answers "Erst in einer Stunde."
    Then mira_answer carries the answer none and the text "Erst in einer Stunde."

  @step1
  Scenario: QA-05 Nobody answers
    Given a question for one hour that nobody answers
    When the hour has passed
    Then the thread has expired
    And mira_answer carries the answer none and an empty text

  @step1
  Scenario: QA-06 Something else after the announcement leaves the question open
    Given the question was announced in the Küche
    When the user there asks "Wie spät ist es?"
    Then frage_beantworten is not called
    And the question's thread stays open until it is answered or expires

  @step1
  Scenario: QA-07 An answer outside the allowed ones is refused
    Given a question with the answers ja and nein
    When frage_beantworten is called with the answer vielleicht
    Then it is refused naming ja, nein and none
    And the thread stays open

  @step1
  Scenario: QA-08 Wrong fields are refused
    When a question comes without expires_in, or with 11 answers, or with both area and floor, or for a place without a room
    Then it is refused with 400 naming the field and its value
    And no thread is started and no message put

  @step1
  Scenario: QA-09 Home Assistant cannot be told the answer
    Given firing mira_answer fails with a lost connection every time
    When a question is answered
    Then the event is tried again within the bound of Retries
    And on giving up a warning names the question's id, the answer and the error

  @step2
  Scenario: QA-10 mira.ask answers with the id, and the event is fired with it
    When an automation calls mira.ask with a response variable
    Then the response holds question_id
    And when the question's thread ends, the service fires mira_answer with that question_id over its connection

  @step2
  Scenario: QA-11 An older service is refused by the integration
    Given a Mira service older than questions
    When mira.ask is called
    Then it fails saying the Mira service must be updated
    And nothing is sent to the service

  @step2
  Scenario: QA-12 An unquoted yes or no is refused with a hint
    When mira.ask is called with answers: [yes, no] without quotes, which YAML reads as true and false
    Then it fails saying to put the answers in quotes
    And nothing is sent to the service
