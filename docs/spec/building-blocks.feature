Feature: BB Building blocks (docs/spec/building-blocks.md)

  One overview of Mira's building blocks, generated from the code, the skills and the specs.

  @step1
  Scenario: BB-01 The overview names the blocks with who uses them
    Given specs that name blocks in their section on what they hang on, packages, tools, finishers and skills
    When the overview is generated
    Then each block is listed with the spec that describes it and the specs that hang on it, with the packages, tools, finishers, checks and skills

  @step2
  Scenario: BB-02 A stale overview fails the test
    Given the overview on disk differs from what the generator writes
    When the tests run
    Then the test fails, naming the command that writes it
