Feature: Cooking: the recipe from chefkoch's JSON (docs/spec/cooking.md)

  @step1
  Scenario: KO-01 The recipe is read for the portions
    Given a chefkoch recipe for 4 with 250 g Mehl, 3 Eier and 1 Prise Salz
    When rezept reads it for 2 portions
    Then the ingredients are 125 g Mehl, 2 Eier and 1 Prise Salz, said to be scaled
    And the instructions come as chefkoch wrote them, said to be for 4 portions and not scaled
    And the tool belongs to the skill kochen, only reads and counts as web content

  @step1
  Scenario: KO-02 Without portions the recipe's own
    When rezept reads the recipe without portions
    Then the amounts are the recipe's and nothing is said to be scaled

  @step1
  Scenario: KO-03 Another address is refused
    When rezept gets an address that is not a chefkoch recipe
    Then it refuses it naming the address, and chefkoch is not asked

  @step1
  Scenario: KO-04 Portions out of bounds are refused
    When rezept gets -1 or 21 portions
    Then it refuses them naming the bound 1 to 20

  @step1
  Scenario: KO-05 A failed read names the URL and the answer
    Given chefkoch answers 503, a page that is not JSON, or a recipe without ingredients
    Then the error names the URL and what came back, and no recipe is answered
