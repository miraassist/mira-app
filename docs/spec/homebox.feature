# Scenarios of docs/spec/homebox.md. Every scenario has a number (HB-01, …); the Go test that checks it carries the
# number in its name (TestHB01_…). @step2 is the skill with its tools in Starlark, tested against a fake HomeBox (Go).

Feature: HB HomeBox

  @step2
  Scenario: HB-01 The skill reaches HomeBox with the key from its settings
    Given the skill homebox with the url "http://homebox.example:7745" and the token "abc"
    When the skills load
    Then its api prefix is "http://homebox.example:7745/api/v1/" with GET, POST and PATCH and the token "abc"
    And it has the tools suchen, inhalt, eintragen and umlagern, of which eintragen and umlagern write
    And without a url or a token the skill does not start, the problem naming the setting

  @step2
  Scenario: HB-02 A search names each thing with its place
    Given HomeBox has two things matching "raspberry", in Attic › pi Box
    When suchen("raspberry") runs
    Then the answer names both with quantity and the place "Attic › pi Box"
    And with more than five hits it names five and how many more there are
    And a place matching "attic" is found when no thing matches, as a place
    And with none it is a hint that nothing is called so, saying the entries may be in another language

  @step2
  Scenario: HB-03 What is in a place
    Given a place "Pi Box" with three things in it
    When inhalt("pi box") runs
    Then the answer is the place's path and the three things with their quantity

  @step2
  Scenario: HB-04 More than one fits
    Given two things called "Raspberry Pi 3 Model A+" in different places
    When umlagern("Raspberry Pi 3 Model A+", "Attic") runs
    Then nothing is changed and the answer is a hint with both, each with its place and its asset id
    And umlagern("#000-019", "Attic") moves the one with that asset id
    And for a place the places are searched first, the things only when no place fits

  @step2
  Scenario: HB-05 Entering a thing
    Given a place "Regal 2" in "Keller"
    When eintragen("Bohrmaschine", "Regal 2", anzahl = 2) runs
    Then HomeBox gets one POST with the name, the place as parentId and the quantity 2, without a type
    And the answer names the thing and "Keller › Regal 2"
    And a place that is not found enters nothing and is a hint

  @step2
  Scenario: HB-06 Moving a thing
    Given a thing "Leiter" in "Keller" and a place "Garage"
    When umlagern("Leiter", "Garage") runs
    Then HomeBox gets one PATCH of the Leiter with the Garage as parentId
    And the answer names the thing, "Keller" and "Garage"

  @step2
  Scenario: HB-07 HomeBox's errors become sentences
    Given HomeBox answers 401, or 500
    When a tool runs
    Then its error is "HomeBox lehnt den Schlüssel ab", or "HomeBox antwortet mit Fehler 500" with the start of the answer

  @step3
  Scenario: HB-08 Creating a place in a place
    Given a place "Keller" without a "Regal 2"
    When ort_anlegen("Regal 2", "Keller") runs
    Then HomeBox gets one POST with the name, the Keller as parentId and the type of a place named "Location"
    And the answer is "Keller › Regal 2"
    And ort_anlegen("Garage 2") creates a place at the top, without a parentId

  @step3
  Scenario: HB-09 Entering into a place that does not exist offers to create it
    Given no place "Regal 2"
    When eintragen("Bohrmaschine", "Regal 2") runs
    Then nothing is created and the hint says the place does not exist and to ask whether to create it with ort_anlegen

  @step3
  Scenario: HB-10 Only the innermost place is created
    Given no place "Dachboden"
    When ort_anlegen("Kiste 3", "Dachboden") runs
    Then nothing is created and the hint says the Dachboden is missing too
    And ort_anlegen("Regal 2", "Keller") where the Keller already has a "Regal 2" creates nothing and says it is there
    And without a type of a place in HomeBox the tool's error is "HomeBox hat keinen Typ für Orte"
