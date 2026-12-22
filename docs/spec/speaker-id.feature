# Scenarios of docs/spec/speaker-id.md. Every scenario has a number (SP-01, …); the Go test that checks it carries the
# number in its name (TestSP01_…). @step3 is the source in Mira's identify; @step8 is tested with unittest in
# services/speaker-id/test_match.py.

Feature: SP Speaker recognition at the satellite

  @step3
  Scenario: SP-01 A recognized voice is the person
    Given several persons at home and a speaker_id service
    And the service has an accepted utterance of anna with the turn's text
    When a turn at a satellite asks who is speaking
    Then it is anna

  @step3
  Scenario: SP-02 An uncertain voice stays anonymous
    Given the service's utterance with the turn's text is uncertain
    When a turn at a satellite asks who is speaking
    Then nobody is, unless the "alone at home" rule names someone

  @step3
  Scenario: SP-03 The voice comes before "alone at home"
    Given ben is alone at home with alone_is_me on
    And the service has an accepted utterance of anna with the turn's text
    When a turn at a satellite asks who is speaking
    Then it is anna

  # SP-04 (the signed-in user comes before the voice) was dropped on 2026-12-15 with step 7, replaced by SP-14.

  @step3
  Scenario: SP-05 A service that is down or slow holds nothing up
    Given a speaker_id service that does not answer within 300 ms
    When a turn at a satellite asks who is speaking
    Then the "alone at home" rule decides, and the turn goes on

  @step3
  Scenario: SP-06 A voice of nobody Home Assistant knows
    Given the service has an accepted utterance of a person id Home Assistant does not have
    When a turn at a satellite asks who is speaking
    Then the voice counts for nothing

  @step3
  Scenario: SP-07 Two satellites heard the same person
    Given the service has two accepted utterances of anna with the turn's text
    When a turn at a satellite asks who is speaking
    Then it is anna

  @step3
  Scenario: SP-08 Two satellites disagree
    Given the service has an accepted utterance of anna and one of ben with the turn's text
    When a turn at a satellite asks who is speaking
    Then nobody is, unless the "alone at home" rule names someone

  @step3
  Scenario: SP-09 The threshold is Mira's, per person too
    Given ben's voice scores 0.62
    When the threshold is 0.7, or 0.6, or 0.8 with voice_threshold 0.6 for ben
    Then he is nobody, ben, ben

  @step3
  Scenario: SP-10 A recognized person is named when it is personal
    Given a turn at a satellite by a person Mira recognized by the voice or the "alone at home" rule
    When the turn is put to the model
    Then the model is told how she knows them, and to name them when it does something personal for them, not in every answer
    And for a person who signed in, it is told neither

  @step6
  Scenario: SP-11 A follow-up keeps the conversation's person
    Given anna's voice started a conversation at a satellite and Mira ended her answer with continue_conversation
    And the next turn comes with the same conversation_id
    When its voice scores below the threshold, or the service finds nothing
    Then it is anna, recognized "im laufenden Gespräch", in her session with her thread
    And what the "alone at home" rule says does not count

  @step6
  Scenario: SP-12 Another recognized voice takes over
    Given a conversation of anna at a satellite, continued with the same conversation_id
    When the next turn's voice names ben above the threshold and the margin
    Then it is ben

  @step6
  Scenario: SP-13 A new request starts over
    Given a conversation of anna at a satellite
    When the next turn comes with a new conversation_id (a new wake word) and the voice names nobody
    Then the order goes on as before: the "alone at home" rule, otherwise anonymous

  @step7
  Scenario: SP-14 A spoken turn with a signed-in user is the voice's
    Given a turn from the HA app or the browser signed in as ben
    And the service has an accepted utterance of anna with the turn's text
    When the turn asks who is speaking
    Then it is anna, recognized by her voice

  @step7
  Scenario: SP-15 A spoken turn the voice does not recognize stays anonymous, though signed in
    Given a turn from the HA app or the browser signed in as ben
    And the service has an uncertain utterance with the turn's text
    When the turn asks who is speaking
    Then it is nobody

  @step7
  Scenario: SP-16 A typed turn is the signed-in user's
    Given a turn from the HA app or the browser signed in as ben
    And the service has no utterance with the turn's text
    When the turn asks who is speaking
    Then it is ben

  @step7
  Scenario: SP-17 A spoken turn too short for a voice print is nobody
    Given a turn from the HA app or the browser signed in as ben
    And the service heard the turn's text without a voice print
    When the turn asks who is speaking
    Then it is nobody, and Mira asked the service for every utterance it heard

  @step8
  Scenario: SP-18 The service keeps every utterance it heard
    Given the service heard one utterance too short for a voice print and one whose recognition failed
    When Mira asks for an utterance of their text with all=1
    Then each is there without a person and with voiceprint false, and without all=1 neither is

  @step9
  Scenario: SP-19 With the switch for measuring, the service keeps each utterance as it came
    Given SPEAKER_RECORD is on
    When the service heard an utterance, recognized or not
    Then its audio is kept as sent, with the transcript and what the service heard beside it, named by its id
    And a file that cannot be written is a warning, and the transcript is not held up

  @step10
  Scenario: SP-20 Voice prints of another model are kept aside, and the voices are enrolled again
    Given speakers.json holds voice prints of another model
    When the service starts
    Then it keeps the file aside, logs a warning naming it, and starts with no voices
