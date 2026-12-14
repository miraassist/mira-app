# Scenarios of docs/spec/permissions.md. Every scenario has a number (PM-01, …); the test that checks it carries the
# number in its name (TestPM01_…, test_pm01_…). The tags @step1 … @step11 say in which step it gets built.
#
# Groups: PM-0x rights and roles · PM-1x the signed call · PM-2x who a call is for · PM-3x backwards compatibility ·
# PM-4x companions · PM-5x the inbox · PM-6x stage 3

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
    Then the first has the role partner, the second the role companion and the link to pro
    And the column kind stays, filled, and a token made now writes it too, for an older build on the same database

  @step1
  Scenario: PM-06 Odd rows of the migration
    Given a companion token whose companion has no registration, and a row of an unknown kind
    When the table of tokens is migrated
    Then the first keeps the role companion without a link, the second no role; a log line names each
    And neither may call anything that is a companion's own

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

  @step2
  Scenario: PM-13 The service refusing twice in a row asks to add Mira again
    Given the integration paired with the service
    When the service answers its status call with 401 once, then 500, then 401 again
    Then the first refusal is a log line only, the second raises the repair "add Mira again"
    And the repair goes once the service takes a call again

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

  @step5
  Scenario: PM-32 Once a key is pinned, the token alone is refused
    Given a service with a pinned key
    When a call comes with only the integration's token
    Then it is 401 "this service expects signed calls"

  @step2
  Scenario: PM-33 A new integration works with an old service
    Given a service of the version before step 2
    When the new integration calls with its token and X-Mira-Call
    Then the call is answered as before; the header is not read

  @step10
  Scenario: PM-36 The health is answered without a signature
    Given a service with a pinned key
    When GET /v1/health comes with only the integration's token
    Then it is answered, and one log line per start says the integration reads the health without signing

  @step11
  Scenario: PM-37 The setup dialog signs its calls after the pairing
    Given a pairing that handed over the dialog's public key
    When the dialog waits for the service to start
    Then its calls carry a JWT signed with that key, and a service of stage 2 answers them

  @step2
  Scenario: PM-34 A key that does not read is refused at the pairing
    Given a pairing with a public_key that is no Ed25519 key
    When it comes
    Then it is 400 naming public_key, and nothing is pinned

  @step2
  Scenario: PM-35 A second key on first use is refused
    Given a service with the integration's key pinned
    When a call with another key comes with the integration's token
    Then it is 401 "another key is pinned: pair again", and a log line names the key's id

  # --- Companions (permissions.md: A companion's signed call) -------------------------------------------------

  @step3
  Scenario: PM-40 A companion's key comes with its request and is pinned when allowed
    Given a pairing request of the companion pro with its public key
    When the owner allows it
    Then pro's token and key are kept, and pro's signed calls are answered with the role companion

  @step3
  Scenario: PM-41 A companion paired before pins its key on first use
    Given the companion pro paired before this step, no key pinned
    When its first signed call comes with its token
    Then its key is pinned, and a later call with only its token is 401 "this service expects signed calls"

  @step3
  Scenario: PM-42 A companion's call signed with another key is refused
    Given pro's key pinned
    When a call with pro's token comes signed by another key
    Then it is 401 "another key is pinned for this companion: pair it again", and a log line names pro and the key's id

  # --- The inbox (permissions.md: decision 12) ----------------------------------------------------------------

  @step4
  Scenario: PM-50 An inbox token is made on the page
    Given the section "Zugangs-Tokens" on Mira's page of an admin
    When a token "Paperless" with the role inbox is made
    Then it is shown once, starts with mira_t_, and is listed with the role inbox

  @step4
  Scenario: PM-51 The inbox takes only a token with inbox.deliver
    Given an inbox token and a partner token
    When each sends POST /v1/inbox/paperless
    Then the inbox token's is taken, the partner token's is 403 naming inbox.deliver; a call without such a token is 401

  @step4
  Scenario: PM-52 The old inbox_token makes a repair
    Given mira.yaml with the skill paperless and its inbox_token
    When Mira starts
    Then the inbox is off, the repair says to make a token for Paperless in Mira's access tokens, and a log line says so once
    And a call with the old value is 401

  # --- Stage 3 (permissions.md: Backwards compatibility) ------------------------------------------------------

  @step6
  Scenario: PM-60 The page's user comes from the JWT
    Given a signed page call for ben, who is no admin, with X-Mira-HA-Admin: 1
    When it calls PUT /v1/ui/config
    Then it is 403 naming config.edit: the header is not read

  @step6
  Scenario: PM-61 A page call without a signature is refused
    Given a service at stage 3
    When a page call comes with the integration's token and the old headers only
    Then it is 401 "this service expects signed calls"

  # --- The right at the route and in the description (permissions.md, decisions 20 and 21) --------------------

  @step9
  Scenario: PM-07 A route's right is set at its registration
    Given a route registered with neither Open nor a Right, and one with both
    When the service starts
    Then it stops with an error naming both routes
    And a route registered with a Right is checked against that right, as before

  @step9
  Scenario: PM-08 The description names each operation's right and roles
    Given the route POST /v1/evaluate with the right models.evaluate
    When docs/openapi.yaml is generated
    Then its operation has x-mira-right models.evaluate and x-mira-roles admin, automation, user
    And its description ends with "Right: models.evaluate (roles: admin, automation, user)."
    And an open route such as the pairing has neither, and needs no security

  @step9
  Scenario: PM-09 The signed call is a security scheme of its own
    When docs/openapi.yaml is generated
    Then components.securitySchemes has bearer and signedCall, signedCall an apiKey in the header X-Mira-Call
    And every operation that is not open asks bearer and signedCall together
    And GET /v1/status also lets bearer alone, for a partner token
    And POST /v1/inbox/paperless too, for the inbox token
