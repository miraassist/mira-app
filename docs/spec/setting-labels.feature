Feature: LB Names for a skill's settings on the page (docs/spec/setting-labels.md)

  A setting's key is for the file; its label is for the page.

  @step1
  Scenario: LB-01 The page gets a setting's label
    Given a skill whose setting "mqtt_host" has the label "MQTT-Broker" and whose job value has a label too
    When the page reads the skill's card, its form and its job templates
    Then each carries the label next to the key

  @step1
  Scenario: LB-03 A setting without a label loads as before
    Given a skill from outside whose settings have no label
    When it loads
    Then it has no problem, and the page gets its keys without a label

  @step2
  Scenario: LB-02 Every bundled skill names its settings
    Given the skills that come with Mira
    Then every setting and every job value has a label
