# Scenarios of docs/spec/meal-plan.md. Every scenario has a number (EP-01, …); the Go test that checks it carries the
# number in its name (TestEP01_…). @step1 reading and entering, @step2 searching recipes, @step3 the shopping list,
# @step4 the skill and the job template.

Feature: EP Meal plan for the week

  @step1
  Scenario: EP-01 The meal plan calendar is found by its name
    Given the exposed writable calendars "Familie" and "essensplan"
    When essensplan reads the week
    Then it reads "essensplan" only

  @step1
  Scenario: EP-02 Without a meal plan calendar the tool says how to make one
    Given no calendar named "Essensplan"
    When essensplan reads the week
    Then nothing is read
    And the answer names Local Calendar and the name "Essensplan"

  @step1
  Scenario: EP-03 An entry is read with its recipe and portions
    Given an all-day entry "Spaghetti Bolognese" on Monday with "Rezept: https://www.chefkoch.de/rezepte/1/x.html" and "Portionen: 4"
    And an entry "Pizza" on Tuesday made by hand without lines
    When essensplan reads the week
    Then Monday has the dish, 4 portions and the address
    And Tuesday has "Pizza" without a recipe

  @step1
  Scenario: EP-04 Known dishes are counted over the last 12 weeks
    Given "Spaghetti Bolognese" three times and "spaghetti  bolognese" once in the last 12 weeks, and once 13 weeks ago
    When essensplan reads with known
    Then "Spaghetti Bolognese" is known 4 times, with the newest date and the newest entry's recipe

  @step1
  Scenario: EP-05 Entering replaces what a day had
    Given Wednesday has "Pfannkuchen" and Thursday has "Ofengemüse"
    When essensplan_eintragen gets Wednesday without a dish and Thursday "Pfannkuchen"
    Then Wednesday has no entry and Thursday has only "Pfannkuchen"

  @step1
  Scenario: EP-06 A wrong field enters nothing
    When essensplan_eintragen gets a day before today, or 15 days, or 0 portions, or a recipe that is no address
    Then nothing is entered
    And the error names the day and the field

  @step1
  Scenario: EP-07 A day Home Assistant refuses does not stop the others
    Given Home Assistant refuses entering on Tuesday
    When essensplan_eintragen gets Monday to Wednesday
    Then Monday and Wednesday are entered
    And the answer and a log line name Tuesday and Home Assistant's answer

  @step1
  Scenario: EP-08 Entering starts reading the recipes and does not wait for it
    When essensplan_eintragen enters three days with recipes
    Then it answers before the reads have ended
    And three reads have started

  @step2
  Scenario: EP-09 One search per dish, the best rated hit
    Given chefkoch answers "Lachs mit Spinat" with five hits
    When rezepte_suchen gets "Lachs mit Spinat" and "Gemüsecurry"
    Then it makes two searches
    And names for "Lachs mit Spinat" the hit with the best rating, its address, stars and minutes

  @step2
  Scenario: EP-10 A failed search names its dish and the others go on
    Given the search for "Gemüsecurry" answers 500
    When rezepte_suchen gets "Lachs mit Spinat" and "Gemüsecurry"
    Then "Lachs mit Spinat" has its recipe
    And the line for "Gemüsecurry" names the status 500

  @step3
  Scenario: EP-11 Equal ingredients are added up over the week
    Given Monday needs "250 g Hackfleisch" and "1 Zwiebel" and Friday needs "250 g Hackfleisch" and "100 g Zwiebeln"
    When essensplan_einkauf runs for the week
    Then the list gets "500 g Hackfleisch", "1 Zwiebel" and "100 g Zwiebeln"

  @step3
  Scenario: EP-12 Staples and what is open on the list are left out
    Given the recipes need salt, oil, "200 g Feta" and "1 kg Kartoffeln"
    And the list has "Kartoffeln" open and "Feta" ticked
    When essensplan_einkauf runs
    Then the list gets "200 g Feta" only
    And the answer names salt and oil as staples and "Kartoffeln" as already on the list

  @step3
  Scenario: EP-13 The shopping run waits for a read still running
    Given essensplan_eintragen started reading Monday's recipe and the read has not ended
    When essensplan_einkauf runs
    Then it adds nothing before the read has ended
    And does not read Monday's recipe a second time

  @step3
  Scenario: EP-14 A recipe that cannot be read is named and the others are added
    Given Tuesday's recipe page answers 404
    When essensplan_einkauf runs for Monday to Wednesday
    Then Monday's and Wednesday's ingredients are added
    And the answer names Tuesday's dish, and a log line its address and the status

  @step3
  Scenario: EP-15 An agent's answer that does not parse leaves a trace
    Given the agent answers for Monday's recipe with text that is no ingredient list
    When essensplan_einkauf runs
    Then Monday's ingredients are missing
    And a log line names the address and the start of the answer

  @step3
  Scenario: EP-16 The list is rewe's list
    Given rewe's setting liste is "Einkauf"
    When essensplan_einkauf runs
    Then the items go onto "Einkauf"

  @step3
  Scenario: EP-17 A cached read is used for the same recipe and portions only
    Given Monday's recipe was read for 4 portions
    When essensplan_einkauf runs with Monday for 2 portions
    Then the recipe is read again for 2

  @step3
  Scenario: EP-20 A chefkoch recipe is read from its JSON without a model
    Given Monday's recipe is on chefkoch.de, for 4, with "1 Zwiebel(n)", "1 Zehe/n Knoblauch", "500 g Rinderhackfleisch" and "Gemüsebrühe" of the group "Gewürze"
    When essensplan_einkauf runs with Monday for 2 portions
    Then the list gets "1 Zwiebel", "1 Zehe Knoblauch" and "250 g Rinderhackfleisch"
    And Gemüsebrühe is left out as a staple
    And the agent is not called

  @step3
  Scenario: EP-21 A recipe of another site is read by the agent
    Given Monday's recipe is on another site than chefkoch.de
    When essensplan_einkauf runs
    Then the agent essensplan.zutaten reads it

  @step4
  Scenario: EP-18 The job the day before says nothing without something to do
    Given tomorrow has "Pfannkuchen" whose recipe needs nothing the day before
    When the job vorbereitung runs
    Then its result is nothing to report

  @step4
  Scenario: EP-19 The skill tells the model to start kochen with the entry's recipe
    Then the skill's prose says to start kochen with the entry's recipe and portions without a choice

  @step4
  Scenario: EP-22 The job reads a chefkoch recipe's steps from its JSON
    Given tomorrow's recipe is on chefkoch.de with a resting time of 720 minutes and "über Nacht einweichen" in its steps
    When essensplan reads tomorrow with schritte
    Then the answer has the resting time and the steps from chefkoch's JSON
    And a recipe of another site says to read it with web_page
