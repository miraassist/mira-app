# Scenarios of docs/spec/mealie-cooking.md. Every scenario has a number (ML-01, …); the Go test that checks it carries
# the number in its name (TestML01_…); ML-07 and ML-08 are pytest against the test environment. @stepN is the step of
# the spec that builds it.

Feature: ML Cooking with Mealie

  @step1
  Scenario: ML-01 Both skills on in mira.yaml
    Given mira.yaml switches on kochen and kochen-mealie, and kochen-mealie names kochen under excludes
    When the skills load
    Then kochen is loaded and kochen-mealie is not
    And the skills page shows a problem naming both, and a log line says why

  @step1
  Scenario: ML-02 Switching one on while the other is on asks first
    Given kochen is on
    When the owner switches on kochen-mealie on the skills page
    Then the page asks whether kochen is to be switched off
    And on yes mira.yaml has kochen off and kochen-mealie on, written once
    And on no nothing changes

  @step1
  Scenario: ML-03 excludes holds both ways
    Given kochen-mealie is on and names kochen under excludes
    When the owner switches on kochen on the skills page
    Then the page asks whether kochen-mealie is to be switched off

  @step2
  Scenario: ML-04 mira.keep_recipe keeps title and picture on the open thread of the tool's skill
    Given an open thread of a skill with a target and a plan, and a turn in it
    When the skill's Starlark tool calls mira.keep_recipe with a title and a picture
    Then the thread's plan has that title and picture

  @step2
  Scenario: ML-05 mira.keep_recipe without an open thread
    Given no open thread of the tool's skill
    When its Starlark tool calls mira.keep_recipe
    Then nothing is kept, the call ends well, and a log line names title and picture

  @step3
  Scenario: ML-06 The cooking page shows a thread of kochen-mealie
    Given a running thread of kochen-mealie in an area with a device that has Mira's add-on
    When its plan changes
    Then the device gets the cooking page with the title and the picture kept on the plan

  @step5
  Scenario: ML-07 The test environment has Mealie with the seeded recipes
    Given the test environment is up
    When Mealie is searched for "Pfannkuchen" with the test token
    Then it finds Pfannkuchen and Apfelpfannkuchen, and Pfannkuchen has a split and an unsplit ingredient

  @step5
  Scenario: ML-08 Mealie's smaller picture fits the device
    Given Pfannkuchen's picture was uploaded larger than 256 KB
    When min-original.webp is loaded without a token
    Then it is a WebP of at most 256 KB and 1280 by 800 pixels

  @step6
  Scenario: ML-09 suchen gives up to five hits
    Given Mealie has recipes matching "Pfannkuchen"
    When suchen is called with "Pfannkuchen"
    Then it sends one GET with search and perPage 5 and the token
    And it gives gefunden and per hit name, kennung, bewertung, dauer and bild, leaving out what Mealie does not set

  @step6
  Scenario: ML-10 rezept as the recipe is
    Given Pfannkuchen for 4 portions in Mealie
    When rezept is called with its kennung and no portions
    Then it gives the title, 4 portions, Mealie's ingredient lines and the steps with their titles
    And it keeps the title and the picture's address with mira.keep_recipe

  @step6
  Scenario: ML-11 rezept scales the split amounts
    Given Pfannkuchen for 4 portions with 250 g Mehl, 0.5 l Milch and 3 Eier
    When rezept is called for 2 portions
    Then the lines are 125 g Mehl, 0.25 l Milch and 2 Eier (counted, rounded up)
    And the answer says the recipe is for 4 and the amounts are scaled

  @step6
  Scenario: ML-12 An unsplit ingredient is marked when scaled
    Given Pfannkuchen with the unsplit ingredient "1 Prise Salz"
    When rezept is called for 6 portions
    Then the line is "1 Prise Salz (nicht umgerechnet)"
    And called without portions, the line has no mark

  @step6
  Scenario: ML-13 A recipe without portions is not scaled
    Given a recipe without recipeServings
    When rezept is called for 2 portions
    Then it gives the recipe as it is and says it names no portions and is not scaled

  @step6
  Scenario: ML-14 Mealie refuses or cannot be reached
    Given Mealie answers 401, or 500, or cannot be reached
    When suchen or rezept is called
    Then the tool's error names the address and what failed, and a log line is written

  @step6
  Scenario: ML-15 A kennung Mealie does not know
    Given Mealie answers 404 for the kennung
    When rezept is called
    Then the tool's error names the kennung

  @step6
  Scenario: ML-16 A recipe that does not read
    Given Mealie's answer is not JSON, or has no ingredients, or no steps
    When rezept is called
    Then the tool's error says what is missing with the start of the answer

  @step6
  Scenario: ML-18 A target skill with tools in tools.star can be opened before its thread
    Given kochen-mealie, with a target and the tools suchen and rezept in tools.star
    When the skills are sorted for the conversation
    Then kochen-mealie can be opened with skill_open, so suchen is there before a thread starts

  @step7
  Scenario: ML-17 The eval runner switches kochen off for kochen-mealie
    Given a run with a scenario of kochen and one that names kochen-mealie
    When the runner starts the services
    Then the scenario of kochen-mealie runs in a service with kochen off and kochen-mealie on
    And the scenario of kochen runs in one with kochen on
