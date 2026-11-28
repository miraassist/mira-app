Feature: Going through a list
  docs/spec/list-walk.md

  @step1
  Scenario: LD-01 Start takes the list by its name and writes the plan
    Given the exposed list "Packliste Skiurlaub" with "Socken (5 Paar)", "Hemden" (done) and "Skihose"
    When list_walk starts with the list "packliste skiurlaub"
    Then todo.get_items is called once for todo.packliste_skiurlaub without a status filter
    And the plan has the list's name, its entity and a checkbox per entry, "Hemden" ticked
    And the answer says 2 open, 1 done, next "Socken (5 Paar)"

  @step1
  Scenario: LD-02 An unknown list starts nothing
    Given the exposed lists "Einkauf" and "Packliste Skiurlaub"
    When list_walk starts with the list "Packliste Sommer"
    Then no plan is written
    And the answer names "Einkauf" and "Packliste Skiurlaub"

  @step1
  Scenario: LD-03 Check ticks several entries by their exact names
    Given a running walk of "Packliste Skiurlaub" with "Socken (5 Paar)", "Hemden" and "Skihose" open
    When list_walk checks "Socken (5 Paar)" and "Hemden"
    Then todo.update_item sets both to completed
    And the plan is written from the list read after
    And the answer says 1 open, next "Skihose"

  @step1
  Scenario: LD-04 A name the list does not have is not ticked
    Given a running walk of "Packliste Skiurlaub" with "Socken (5 Paar)" open
    When list_walk checks "Socken"
    Then todo.update_item is not called
    And the answer names "Socken" as not found and lists "Socken (5 Paar)" as open

  @step1
  Scenario: LD-05 The first three and the counts are counted by the tool
    Given a running walk of a list with 7 open entries and 2 done
    When list_walk asks for the status
    Then the answer says 7 open and 2 done and names the first three open entries in the list's order

  @step1
  Scenario: LD-06 Reset sets every done entry back to open and ends the thread
    Given a running walk of "Packliste Skiurlaub" with every entry done
    When list_walk resets the list
    Then todo.update_item sets each done entry to needs_action
    And the thread ends as done

  @step1
  Scenario: LD-07 A list that cannot be read changes nothing
    Given a running walk whose list Home Assistant cannot read
    When list_walk checks "Hemden"
    Then todo.update_item is not called and the plan stays
    And the answer says the list cannot be read now
    And a log line names the list and the error

  @step1
  Scenario: LD-08 One failed change does not stop the others
    Given a running walk of "Packliste Skiurlaub" with "Socken (5 Paar)" and "Hemden" open
    And Home Assistant refuses todo.update_item for "Hemden"
    When list_walk checks "Socken (5 Paar)" and "Hemden"
    Then "Socken (5 Paar)" is done
    And the answer names "Hemden" as not changed
    And a log line names "Hemden" and the error

  @step2
  Scenario: LD-09 The skill is a plan bound to the person
    Given the skill liste-durchgehen
    Then its target is a plan bound to the person, with a timeout of 2 hours
    And its category is "Kalender und Alltag"

  @step2
  Scenario: LD-10 The tool comes with the skill only
    Given the service's tools
    Then list_walk is offered with the skill liste-durchgehen and not without it
