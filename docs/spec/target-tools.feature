Feature: Target tools
  One tool per target, its parameters the target's fields (docs/spec/target-tools.md).

  @step1
  Scenario: TT-01 A target's tool has exactly its fields
    Given the skill termin with the fields title, start, end, day, day_after, location, description, proposals and calendar
    When its target tool is built
    Then it is named termin, its parameters are exactly those fields as texts, none required, with additionalProperties false

  @step1
  Scenario: TT-02 A field an agent fills is no parameter
    Given the skill recherche whose field message is filled by an agent
    When its target tool is built
    Then message is not among its parameters

  @step1
  Scenario: TT-03 The target tool comes with its skill
    Given a conversation that has not opened the skill termin
    Then its tools have no target tool of termin
    And after skill_open with termin they have it for the rest of the conversation

  @step1
  Scenario: TT-04 The first call starts the thread and fills it
    Given no thread of termin at the turn's place
    When the model calls termin with title Zahnarzt and day 2026-12-10 in the turn "Trag mir Donnerstag den Zahnarzt ein"
    Then a thread of termin is started with that sentence as its request and both fields, and the answer names what is missing

  @step1
  Scenario: TT-05 A later call fills the open thread
    Given an open thread of termin waiting for its calendar
    When the model calls termin's target tool with calendar Familie
    Then the field is checked and filled and the finish runs, as thread_fill did

  @step1
  Scenario: TT-06 A target only Mira's code starts has no target tool
    Given the watch offer, a target only Mira's code starts
    When the skill is opened
    Then no target tool of it is offered

  @step2
  Scenario: TT-07 thread_confirm says only yes
    Given a thread of termin waiting for a yes
    When the model calls thread_confirm with its id
    Then the finish runs, and thread_confirm takes no fields

  @step2
  Scenario: TT-08 A confirm for a thread that is not the asker's is refused
    Given an open thread at another person's place
    When the model calls thread_confirm with its id
    Then nothing runs, the tool's error says no thread runs here and a log line names the thread

  @step2
  Scenario: TT-11 A waiting proposal is filled by its id
    Given two threads of termin waiting from the inbox
    When the model calls termin with the id of the first and calendar Familie, then thread_confirm with that id
    Then only the first thread is filled and finished, and the turn's own thread is untouched

  @step3
  Scenario: TT-09 thread_fill is gone, thread_start starts plan targets only
    Given Mira with the skills termin, wecker and liste-durchgehen switched on
    Then no turn's tools have thread_fill, and thread_start lists only liste-durchgehen's target
    And thread_start with the target termin is refused naming termin's own tool

  @step3
  Scenario: TT-10 No text names a tool that is gone
    Given the skills' texts and Mira's own texts
    Then none of them names thread_fill, and none names thread_start for a field target

  @step3
  Scenario: TT-12 A remote agent's name still finds its skill
    Given the skill hermes whose remote agent is named Hermes
    Then skill_open's list names Hermes beside the skill
