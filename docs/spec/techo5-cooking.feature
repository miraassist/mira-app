Feature: The cooking page on a TECHO5 screen (docs/spec/techo5-cooking.md)

  @step2
  Scenario: TK-01 The plan is read for the page
    Given the plan of kochen with a title, "Zutaten für 2 Portionen (Rezept für 4)", three ingredients and eight steps of which two are ticked, one with a note
    And the plan's picture kept by rezept
    Then the page gets the title, servings 2 of 4, the three ingredients, step 3 of 8 with its words, and the picture

  @step2
  Scenario: TK-02 A change of the plan is shown on every device of the area that has the add-on
    Given a thread of kochen in the kitchen, with two devices there that have the add-on action and one in another area
    When its plan changes
    Then cook is sent to the two devices of the kitchen, and to no other

  @step2
  Scenario: TK-03 A device without the add-on is left out for the thread
    Given a device whose cook fails as unavailable
    When the plan changes again
    Then that device is not called again for the thread, and the log says so once
    And display_card at that device still puts up the picture card

  @step2
  Scenario: TK-04 The end is shown
    When the thread ends with every step ticked, or is cancelled
    Then cook_end says "Guten Appetit!", or "Kochen beendet"

  @step2
  Scenario: TK-05 No picture card where the page shows
    Given a device that shows the cooking page
    When display_card is called at it
    Then no card action is called, and the tool says the step is on the cooking page

  @step2
  Scenario: TK-06 Changes waiting are merged
    Given a cook call that has not returned
    When the plan changes twice meanwhile
    Then one more cook follows, with the latest plan

  @step3
  Scenario: TK-07 A tap is a turn whose answer is spoken
    When the add-on fires a tap on Next from the kitchen's Show
    Then a turn runs with the text "weiter" at that device
    And its answer is announced at the Show's satellite, or said as a conversation that listens when the turn keeps listening

  @step3
  Scenario: TK-08 Taps that are not Mira's or not readable are dropped
    When an event of another add-on, one without a device, or one with an unknown action comes
    Then no turn runs, and the unreadable ones are named in the log

  @step3
  Scenario: TK-09 The stepper is the servings said
    When the add-on fires a tap on the servings with value 3
    Then a turn runs with the text "für 3 Portionen"

  @step3
  Scenario: TK-10 A tap on End is the words to stop
    When the add-on fires a tap on End from the kitchen's Show
    Then a turn runs with the text "wir hören auf" at that device

  @step3
  Scenario: TK-11 A ready add-on gets the running cooking again
    Given a thread of kochen in the kitchen shown on the kitchen's Show, and a device there left out because its add-on was not running
    When the add-on of either fires ready
    Then cook is sent to it again with the latest plan, and no turn runs

  @step2
  Scenario: TK-12 rezept keeps the recipe's picture on the plan of kochen
    Given an open thread of kochen linked to the conversation, whose request names no picture
    When rezept reads a chefkoch recipe whose JSON names a picture
    Then the thread's plan keeps the picture's address with crop-960x540, writing the plan anew keeps it, and the page gets it

  @step2
  Scenario: TK-13 rezept without a thread of kochen keeps nothing
    Given no open thread of kochen for the call
    When rezept reads a recipe with a picture
    Then nothing is kept, a line names the recipe's address, and the tool answers as always

  @step2
  Scenario: TK-14 The page shows the title rezept kept
    Given a plan of kochen without a heading, and the title kept by rezept
    Then the page's title is the kept one; without a kept title it is the plan's heading

  @step3
  Scenario: TK-15 After a tap's turn the device gets the running cooking again
    Given a running cooking in the kitchen and a tap on Next at a device there
    When the tap's turn returns, with an answer, with nothing, or with an error, and the plan did not change
    Then cook is sent to that device with the running cooking, before the answer is said

  @step2
  Scenario: TK-16 Whether a device shows the page holds without a cook sent
    Given a running cooking in the kitchen and Mira just started, nothing sent yet
    Then a device of the kitchen with the add-on action shows the page, and display_card puts up no card there
    And a device of another room does not, nor one left out for the cooking, nor any once the cooking ended
    And a read of the running cookings that fails says no, with a line
