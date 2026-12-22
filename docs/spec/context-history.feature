Feature: What a history keeps, and who is speaking
  docs/spec/context-history.md

  @step1
  Scenario: CX-01 The semantic context log names every layer
    Given the log is at debug level
    When a request is built
    Then one record "context" lists the prefix parts as one line each with size and hash, without their text
    And it lists the history by exchange with time, speaker and tools, and layer 7 part by part with where it comes from and whom it is bound to
    And the changing parts of layer 7 are there with their full text

  @step1
  Scenario: CX-02 The semantic context log names a speaker change
    Given the previous exchange of the history was spoken by Anna
    When the next request's speaker is unknown
    Then the record names the speaker decision, Anna as the previous speaker, and "speaker change"
    And at info level no such record is written

  @step2
  Scenario: CX-03 The history keeps only time, speaker and text of a request
    Given a request of Anna with her memory profile, memory hits, a talking point and a thread's block in layer 7
    When the exchange is stored
    Then its user message holds the time, "Anna" as the speaker and the text
    And none of the memory profile, the memory hits, the talking point, the thread's block, the channel line or the device's lines

  @step2
  Scenario: CX-04 Events of an exchange stay in the history
    Given the previous answer was cut off and Home Assistant sent an extra_system_prompt
    When the exchange is stored
    Then its user message keeps the note of the cut-off answer and the extra_system_prompt

  @step3
  Scenario: CX-05 A personal tool's call is the speaker's
    Given Anna speaks in a thread's history and the model calls memory_search and a tool of the thread
    When the exchange is stored
    Then the call of memory_search and its result have Anna as their owner, in a model answer of their own
    And the thread's tool call and its result are shared

  @step3
  Scenario: CX-06 Another speaker does not see Anna's personal calls
    Given a thread's history with Anna's memory_search call and result
    When Martin's request in the thread is built, or an unknown speaker's
    Then its history has the shared messages only
    And Anna's next request has her call and result woven in at their place

  @step3
  Scenario: CX-07 A server names its personal tools
    Given an MCP server's entry with personal naming one of its tools
    Then that tool is personal and the server's other tools are not

  @step3
  Scenario: CX-08 An own history keeps all its messages
    Given Anna's own history with her memory_search call
    When her next request is built
    Then the call is in its history

  @step4
  Scenario: CX-09 speaker-id compares with the previous utterance
    Given speaker-id heard two utterances with voice prints
    When /api/match is asked for the second with previous set to the first's id
    Then each utterance in the answer has its id and previous_similarity
    And without previous, or with an id that is gone, the answer has no previous_similarity

  @step4
  Scenario: CX-10 Mira passes the previous utterance and reads the similarity
    Given a conversation whose previous exchange's utterance had id 7
    When the next request of the conversation is matched
    Then Mira asks /api/match with previous=7 and reads previous_similarity
    And an answer without the new fields is read as before

  @step5
  Scenario: CX-11 The indicators end a kept speaker
    Given Anna's conversation keeps listening and the next utterance is below every threshold
    When previous_similarity says the same voice, then the speaker is Anna
    And when it says another voice, or Martin scores clearly ahead of Anna, then the speaker is unknown
    And with neither, Anna is kept as before
