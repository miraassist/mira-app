Feature: Compatibility with Home Assistant (docs/spec/ha-compat.md)

  testha compat checks what Mira relies on against the running test Home Assistant.

  @step1
  Scenario: HC-01 A missing tool fails the check and names it
    Given Home Assistant's MCP server serves GetLiveContext and HassTurnOn only
    When the tools are checked
    Then the check fails and names GetDateTime and HassTurnOff

  @step1
  Scenario: HC-02 A missing prompt fails the check
    Given Home Assistant's MCP server serves no prompt
    When the prompt is checked
    Then the check fails with the reason

  @step1
  Scenario: HC-03 A missing action fails the check and names it
    Given Home Assistant has no action assist_satellite.start_conversation
    When the actions are checked
    Then the check fails and names it

  @step1
  Scenario: HC-04 A warning of the integration in Home Assistant's log fails the check
    Given Home Assistant's log has a deprecation warning from custom_components.mira
    When the log is checked
    Then the check fails and shows the line

  @step1
  Scenario: HC-05 A missing command of Matter over Thread fails the check and names it
    Given Home Assistant refuses one of thread/list_datasets, thread/get_dataset_tlv and matter/set_thread
    When the commands of Matter over Thread are checked
    Then the check fails and names the command, and the network's credentials are not shown

  @step1
  Scenario: HC-09 Without a Thread network the check of Matter over Thread is skipped
    Given Home Assistant has no Thread network (the thread integration not set up, or no network known)
    When the commands of Matter over Thread are checked
    Then the check says "skip" with the reason and does not fail

  @step1
  Scenario: HC-10 The weather forecasts are read by weather_forecast
    Given Home Assistant's weather entities (the test HA's Met.no and its demo weathers)
    When weather.get_forecasts is asked for each, per day and hour by hour where offered
    Then Mira's tool weather_forecast reads every answer and writes a line for tomorrow
    And an answer it cannot read fails the check, naming the entity

  @step1
  Scenario: HC-11 A blueprint is refused while in use and deleted after its automation
    Given a probe blueprint outside Mira's folders and an automation made from it
    When the blueprint is deleted, then the automation is deleted and the automations reloaded, then the blueprint again
    Then the first delete is refused as "Blueprint in use" and the second deletes it
    And a Home Assistant that deletes a blueprint in use fails the check
    And the probe is gone afterwards either way

  @step1
  Scenario: HC-12 A user made admin is reported as user_updated
    Given a probe user that is no admin
    When it is made an admin
    Then the event user_updated comes with its user id, config/auth/list shows it as an admin, and the probe user is deleted

  @step1
  Scenario: HC-13 Music Assistant's interface answers as the service relies on
    Given MA_TOKEN and a device of a Music Assistant player that names its server
    Then the library's first show has a newest episode, found again by its title, and the first audiobook with chapters has chapters with a length
    And without the token or such a device the check says skip, and a refused token, a missing episode or a chapter without a length fail it

  @step1
  Scenario: HC-14 Mira's code knows Home Assistant's tools by their real names
    Given the tools Home Assistant's MCP server lists
    When Mira words the question for the tool that switches a lock off, and looks up each script's tool
    Then the question names the lock and what is done, and every script is found
    And a Home Assistant that names them otherwise fails the check
