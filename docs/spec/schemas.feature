Feature: Schemas
  Wherever a model answers in a form Mira reads, the schema says exactly what is valid (docs/spec/schemas.md).

  @step1
  Scenario: SH-01 A key the schema does not name is refused
    Given an output schema with additionalProperties false and the keys text and ids
    When the answer has the keys text, ids and extra
    Then the check fails naming extra and the keys allowed

  @step1
  Scenario: SH-02 An answer follows one of the alternatives
    Given an output schema whose items are anyOf two kinds, each with a const kind and its own fields
    When an item has kind appointment and a field of the other kind
    Then the check fails naming the field and the alternative appointment

  @step1
  Scenario: SH-03 Bounds are checked by Mira
    Given an output schema with importance an integer from 0 to 3
    When the answer has importance 5
    Then the check fails naming importance, its bound and the answer's start, also for a model at api.anthropic.com

  @step1
  Scenario: SH-04 A wrong tool argument goes back to the model
    Given a tool whose schema names the key fields with additionalProperties false
    When the model calls it with an unknown key
    Then the tool does not run and its result names the key and the keys allowed

  @step1
  Scenario: SH-05 A keyword the check does not know is named once
    Given an agent's output schema with the keyword pattern
    When the agent is called twice
    Then one log line names the agent and pattern

  @step2
  Scenario: SH-06 The reading's schema has the kinds' own fields
    Given the switched-on skills termin and todo taking the kinds appointment and todo
    When a mail is read
    Then the schema's items are anyOf appointment with title, proposals, description and todo with item, due, description
    And no field is required, and no object in it leaves its keys open

  @step2
  Scenario: SH-07 A field of the wrong type does not get in
    Given a reading whose answer has proposals as a list
    When the answer is checked
    Then the mail could not be read, the log line names proposals and the answer's start, and the mail stays unread

  @step2
  Scenario: SH-08 Without a kind the reading's items stay empty
    Given no switched-on skill takes a kind
    When a mail comes in
    Then it is read as before, with a schema that wants no item, and marked read with nothing to act on

  @step3
  Scenario: SH-09 A draft brings its automation as YAML
    Given the planner answers a draft with title, summary and automation as Home Assistant YAML
    When Mira reads it
    Then the automation is the mapping of that YAML and goes to Home Assistant's check

  @step3
  Scenario: SH-10 YAML that does not parse is a refused draft
    Given the planner's automation is no YAML mapping
    When Mira reads it
    Then the redraft gets the parser's error and the text's start

  @step3
  Scenario: SH-11 A question and an error are forms of their own
    Given the planner answers only a question, or only an error
    Then Mira asks it back, or says what is missing, as before

  @step3
  Scenario: SH-12 A blueprint's inputs are that blueprint's
    Given the blueprints offered in a draft, one with the inputs meter (entity), gap and duration (numbers)
    When the planner chooses that blueprint
    Then the first schema names the blueprints offered without inputs, and a second step fills exactly meter, gap and duration

  @step3
  Scenario: SH-13 Each schema stays within Anthropic's limits for strict
    Given every blueprint offered
    Then the first schema has no optional parameter and each blueprint's fill schema fewer than 24

  @step7
  Scenario: SH-14 An answer with an output schema has room for it
    Given a model with max_tokens 1024
    When an agent with an output schema asks it
    Then the request has max_tokens 4096, and a text answer keeps the model's own

  @step8
  Scenario: SH-15 A structured answer cut at the limit says so
    Given the model's answer ends with the finish reason length
    When the answer is checked
    Then the agent fails saying the answer was cut at the limit of 4096 tokens, with its start

  @step9
  Scenario: SH-16 A list field is a list in the reading and lines in the thread
    Given the target field proposals marked as a list
    When the reading's schema is built and an answer gives two proposals as a list
    Then the schema has proposals as a list of texts
    And the item's proposals are the two, one per line

  @step9
  Scenario: SH-17 The field that makes a kind is required in the reading
    Given the target field item of todo marked as required in a reading
    When the reading's schema is built
    Then the alternative of todo requires item and no other field
    And an answer without item does not follow the schema

  @step10
  Scenario: SH-18 The task draft's forms stand under answer
    Given the planner's schema with every blueprint offered
    Then its root is an object whose only key answer holds the forms draft, question, error and blueprint
    And an answer of the planner inside answer is read as before, and one without it is a refused draft

  @step10
  Scenario: SH-19 Every output schema of Mira's own has an object at its root
    Given each output schema Mira's own code sends to a model
    Then its root has type object and properties, and no anyOf, oneOf, allOf, enum, const or not

  @step11
  Scenario: SH-20 The task draft's schema names its keys in the instruction's order
    Given the planner's schema and a blueprint's fill schema
    Then the draft has title, summary, automation in this order
    And the fill schema title, summary, inputs, the inputs in the blueprint's order

  @step11
  Scenario: SH-21 The reading's schema names the kind before its fields
    Given a kind with the target fields title, proposals, description
    Then summary stands before items, and an item has kind, line, expires, fields, the fields in the target's order

  @step11
  Scenario: SH-22 The schema reaches every server in its order
    Given a schema whose keys are not in alphabetical order, with a bound Anthropic does not take
    When it is sent to Anthropic's own server and to another one
    Then the request has its keys in the schema's order
