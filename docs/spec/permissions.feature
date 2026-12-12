# Scenarios of docs/spec/permissions.md. Every scenario has a number (PM-01, …); the test that checks it carries the
# number in its name (TestPM01_…, test_pm01_…). The tags @step1 … @step5 say in which step it gets built.
#
# Groups: PM-0x rights and roles · PM-1x the signed call · PM-2x who a call is for · PM-3x backwards compatibility

Feature: PM Rights and roles

  # --- Rights and roles (permissions.md: The rights, The roles) ----------------------------------------------

  @step1
  Scenario: PM-01 Every route belongs to exactly one right
    Given the service's routes as its description lists them
    When the rights are read
    Then every route but the pairing, a remote agent's push and the description has exactly one right

  @step1
  Scenario: PM-02 A caller may do what any of its roles allows
    Given a named token with the roles partner and inbox
    When it calls GET /v1/status and POST /v1/inbox/paperless and POST /v1/messages
    Then the first two are answered, the third is 403 naming the right messages.send

  @step1
  Scenario: PM-04 A token's kind becomes its roles and its companion
    Given a partner token and the companion token of the companion pro, made before this step
    When the table of tokens is migrated
    Then the first has the role partner, the second the role companion and the link to pro, and no row has a kind

  @step1
  Scenario: PM-05 A companion acts for its own companion only
    Given the companion token of pro
    When it calls PUT /v1/companions/pro and PUT /v1/companions/other
    Then the first is answered, the second is 403

  @step1
  Scenario: PM-03 Named tokens keep their rights
    Given a partner token and a companion token made before this step
    When they call what they could call before
    Then every call is answered as before, and nothing more is allowed

  # --- The signed call (permissions.md: The signed call) -----------------------------------------------------

  @step2
  Scenario: PM-10 A signed call is checked against the pinned key
    Given a service with the integration's public key pinned
    When a call comes with a JWT signed by that key for its method, path and body
    Then it is answered with the roles of its for

  @step2
  Scenario: PM-11 A JWT is good for one call only
    Given a JWT made for POST /v1/generate with a body
    When it comes with another path, another body, after its exp, or a second time
    Then each is 401 saying what failed, without the token or the JWT

  @step2
  Scenario: PM-12 A JWT from another key is refused
    Given a JWT signed by a key that is not pinned
    When it comes with the integration's token
    Then it is 401, and a log line names the route and the key's id

  # --- Who a call is for (permissions.md: The roles; decisions 8 to 10) --------------------------------------

  @step2
  Scenario: PM-20 Admin or not is asked of Home Assistant
    Given Home Assistant's users with an admin anna and a user ben who is no admin
    When signed calls come for anna and for ben
    Then anna's has the role admin, ben's the role user, and ben's PUT /v1/ui/edit/models/x is 403 naming config.edit

  @step2
  Scenario: PM-21 A call without a user is an automation's
    Given a signed call whose for is automation
    When it calls POST /v1/messages and PUT /v1/ui/config
    Then the first is answered, the second is 403 naming config.edit

  @step2
  Scenario: PM-22 A turn at a satellite has the role voice
    Given a signed call for the satellite assist_satellite.kueche
    When it calls POST /v1/conversation and POST /v1/messages
    Then the turn is answered, the message is 403

  @step2
  Scenario: PM-23 An unknown user is refused
    Given a signed call for a user Home Assistant does not list, also after reading its users again
    When it comes
    Then it is 403 saying the user is not known

  # --- Backwards compatibility (permissions.md: Backwards compatibility) --------------------------------------

  @step2
  Scenario: PM-30 Stage 1 takes a call with only the token
    Given a service without a pinned key
    When the integration calls with only its token
    Then the call is answered as today, with the role admin, and one log line per start says the integration does not sign yet

  @step2
  Scenario: PM-31 An integration paired before pins its key on first use
    Given a service without a pinned key
    When the first call with a public key and a JWT comes with the integration's token
    Then the key is pinned, and a later call with another key is refused

  @step4
  Scenario: PM-32 Once a key is pinned, the token alone is refused
    Given a service with a pinned key
    When a call comes with only the integration's token
    Then it is 401 "this service expects signed calls"

  @step2
  Scenario: PM-33 A new integration works with an old service
    Given a service of the version before step 2
    When the new integration calls with its token and X-Mira-Call
    Then the call is answered as before; the header is not read
