# Scenarios of docs/spec/angebote.md. Every scenario has a number (AN-01, …); the Go test that checks it carries the
# number in its name (TestAN01_…). @step3 is the skill angebote.

Feature: AN Supermarket offers

  @step3
  Scenario: AN-01 This week's matching offers of both markets
    Given Lidl's offers and preview and Aldi Süd's current offers in Home Assistant
    When the tool is asked for "Kaffee" and "Lavazza" this week
    Then it gives per market the offers whose name, brand or category holds a word, with price, the price before and the days
    And it reads only the sensors of this week

  @step3
  Scenario: AN-02 Next week
    Given a Lidl offer starting next Monday and Aldi Süd's sensor of next week
    When the tool is asked for next week
    Then it gives the Lidl offer and the offers of Aldi Süd's next week, and none of this week

  @step3
  Scenario: AN-03 Aldi has not published next week yet
    Given Aldi Süd's sensor of next week has no offers
    When the tool is asked for next week at Aldi
    Then the answer says that Aldi has published no offers for that week yet

  @step3
  Scenario: AN-04 Sensors are found by their unique id
    Given the Lidl and Aldi sensors renamed by the user, and the sensors of Aldi Nord, coupons and recipes
    When the tool is asked
    Then it reads the offer sensors of Lidl and Aldi Süd by their unique id and no other

  @step3
  Scenario: AN-05 A market that cannot be read
    Given Lidl's sensor is unavailable and Aldi Süd's cannot be read from Home Assistant
    When the tool is asked
    Then the answer says per market that it cannot be read, with the reason, and gives no hits for it

  @step3
  Scenario: AN-06 Neither integration set up
    Given Home Assistant has no entity of lidl or aldi
    When the tool is asked
    Then the answer says that neither integration is set up

  @step3
  Scenario: AN-09 Offer sensors not exposed to Assist
    Given Lidl's sensors are not exposed to Assist, and Aldi Süd's of this week is but not that of next week
    When the tool is asked for this week and for next week
    Then Lidl says that its integration is not set up or its sensors are not exposed, and Aldi Süd gives this week's hits
    And for next week Aldi Süd says that the sensor of next week is not exposed
    And no sensor that is not exposed was read

  @step3
  Scenario: AN-07 Wrong arguments are the tool's error
    When the tool is asked without a word, with nine words, for the week "morgen" or the market "rewe"
    Then the tool's error names the value

  @step3
  Scenario: AN-08 At most 15 hits per market, and how many matched
    Given 20 offers at Lidl that match
    When the tool is asked
    Then it gives 15 of them and says that 20 matched
