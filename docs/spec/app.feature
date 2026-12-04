Feature: The service as a Home Assistant app (docs/spec/app.md)

  @step1
  Scenario: AP-01 The app announces itself to the Supervisor
    Given the service runs as an app (SUPERVISOR_TOKEN is set) with server.announce on
    When it starts
    Then it sends the Supervisor the discovery service mira with its host name, the port of server.listen and its instance id

  @step1
  Scenario: AP-02 A Supervisor not reached is tried again, a refusal is not
    Given the Supervisor answers 503 first
    Then the announcement is sent again after a wait and succeeds
    And a 403 ends it at once with a warning naming the Supervisor's answer and the address to type

  @step1
  Scenario: AP-03 Outside an app nothing is sent
    Given SUPERVISOR_TOKEN is not set, or server.announce is off
    Then the service sends no discovery

  @step1
  Scenario: AP-04 The app may send what the service sends
    Then app/config.yaml lists the discovery service the service sends
    And its description names the Mira integration and its link leads to the guide

  @step2
  Scenario: AP-05 A Mira found by the Supervisor is offered under Discovered
    Given the integration is installed and the Supervisor passes on mira with host, port and id
    Then the dialog asks to add Mira at http://host:port and goes on as for a Mira found on the network

  @step2
  Scenario: AP-06 A known Mira keeps her address while it answers
    Given Mira is set up with http://localhost:8787 and answers there
    When the Supervisor passes her on with her host name
    Then the dialog ends as already configured and the address stays

  @step2
  Scenario: AP-07 An announcement without id, host or port ends the dialog
    Given the Supervisor passes on mira without an id, a host or a port
    Then the dialog ends with "update Mira" and a log line names what came
