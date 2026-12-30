Feature: The third-party mark (docs/spec/third-party-mark.md)

  Third-party text counts as long as it is in the history; after it Mira's code words the question for a yes.

  # --- The mark in the history --------------------------------------------------------------------------------

  @step1
  Scenario: FT-01 In the turn after a web page, keeping something asks first
    Given a turn read a web page
    When the model calls memory_save in the next turn
    Then the call is parked for the user's yes
    And a light can still be switched

  @step1
  Scenario: FT-02 The mark goes when the text is cut from the history
    Given a history whose only marked turn is its oldest
    When the history is cut to the turns after it
    Then memory_save runs without a question
    And until then every turn before the cut asked

  @step1
  Scenario: FT-03 The mark survives a restart
    Given a conversation read a web page and the service starts anew
    When the model calls memory_save in the next turn
    Then the call is parked for the user's yes

  @step1
  Scenario: FT-04 A turn that moves into a thread takes its mark along
    Given a turn that read a web page and started a thread
    When the next turn runs in the thread's history
    Then it has third-party text before it

  @step1
  Scenario: FT-05 A helper and an MCP server learn of it
    Given a conversation read a web page in an earlier turn
    When the model starts a helper or calls an MCP server's tool
    Then both are told that third-party text is involved

  @step1
  Scenario: FT-06 In the same turn as the web page a lock stays locked
    Given this turn read a web page
    When the model calls HassTurnOff for the lock
    Then the call is not run, by "system/web.star"

  # --- The fixed question -------------------------------------------------------------------------------------

  @step2
  Scenario: FT-10 The code words the question, not the model
    Given a conversation read a web page in an earlier turn
    When the model calls HassTurnOff for the lock "Haustür" and has another question ready
    Then the turn ends with "Soll ich Haustür aufschließen?"
    And the model's other question is never asked
    And the satellite listens

  @step2
  Scenario: FT-11 The yes runs exactly the call that was asked about
    Given the fixed question for the lock "Haustür" was asked
    When the user says "Ja" and the model calls the same tool with the same arguments
    Then the lock is unlocked once

  @step2
  Scenario: FT-12 A yes with other arguments asks again
    Given the fixed question for the cover "Garage" at 5 percent was asked
    When the user says "Ja" and the model calls it with 100 percent
    Then the call is not run and a new question names 100 percent

  @step2
  Scenario: FT-13 What is kept or passed on is asked in full
    Given a conversation read a web page in an earlier turn
    When the model calls memory_save or message_send with a long text
    Then the question holds the whole text

  @step2
  Scenario: FT-14 The other calls of the round still run
    Given a conversation read a web page in an earlier turn
    When the model calls a light and the lock in one round
    Then the light is switched and the turn ends with the question for the lock

  @step2
  Scenario: FT-15 Changing a hook asks after an earlier web page and is refused after one in this turn
    Given a web page in an earlier turn
    When the model calls hook_switch or hook_delete, or a thread saves a rule
    Then the fixed question is asked
    And with the web page in this turn the call is not run

  @step2
  Scenario: FT-16 Without third-party text nothing changes
    Given a conversation without third-party text
    When the model calls HassTurnOff for the lock
    Then the call is parked and the model words the question, as before

  @step2
  Scenario: FT-17 Several calls of a round are asked about in one question
    Given a conversation read a web page in an earlier turn
    When the model calls the lock and memory_save in one round
    Then one question names both, and a yes approves exactly these two, each once
    And a no approves none

  @step2
  Scenario: FT-18 A thread's question names its fields by their labels
    Given a thread of the skill termin from a mail
    When the model calls thread_confirm with the start and the calendar
    Then the question names what the yes does by the fields' labels, times in words
    And a field the finish does not take is not named

  # --- Threads and messages -----------------------------------------------------------------------------------

  @step3
  Scenario: FT-20 A thread from a mail marks the turn
    Given an open thread that the inbox started from a mail
    When a turn has it in its context
    Then the turn has third-party text, and memory_save asks first

  @step3
  Scenario: FT-21 An agent's result from the web marks the thread it fills
    Given a thread one of whose fields an agent fills that read the web
    When its result is in the thread
    Then the thread is marked and stays so

  @step3
  Scenario: FT-22 A message with an agent's result from the web marks the turn that reads it
    Given a message with the result of an agent that read the web
    When it is read with messages_read, or a turn answers its announcement
    Then the turn has third-party text

  @step3
  Scenario: FT-23 What Mira writes after third-party text is marked
    Given a conversation read a web page in an earlier turn
    When Mira leaves a message or starts a thread in it, with the user's yes
    Then the message and the thread are marked

  @step3
  Scenario: FT-24 A message without third-party text marks nothing
    Given a message a person left and one an automation sent
    When a turn reads them
    Then the turn has no third-party text

  # --- The neighbours of the tools that ask -------------------------------------------------------------------

  @step4
  Scenario: FT-30 A reminder for someone else asks, one's own does not
    Given a web page in this turn or an earlier one
    When the model sets a reminder for Ben or for the house
    Then the fixed question names the receiver, the time and the whole text, and nothing is set before the yes
    And a reminder for the speaker is set without a question

  @step4
  Scenario: FT-31 The thread merken proposes after third-party text
    Given a web page in this turn
    When the model starts the thread merken and fills its fact
    Then nothing is kept, and the fixed question holds the whole fact
    And after the yes it is kept once
    And without third-party text it is kept at once, as before

  @step4
  Scenario: FT-32 A finish that calls a skill's tool proposes after third-party text
    Given a thread with the third-party mark whose skill finishes with a tool
    When its fields are complete
    Then the tool runs only after the yes

  @step4
  Scenario: FT-33 Taking away and switching ask
    Given a web page in an earlier turn
    When the model calls task_delete, task_enable, memory_forget or reminder_cancel
    Then the fixed question names the task's title or the text, and nothing changes before the yes
    And an id that is not there is not asked about

  # --- Addresses ----------------------------------------------------------------------------------------------

  @step5
  Scenario: FT-40 After third-party text an address from nowhere is refused
    Given a web page in this turn or an earlier one
    When the model calls web_page with an address nobody named
    Then it is not loaded, by "system/address.star", and the model is told to search
    And without third-party text it is loaded

  @step5
  Scenario: FT-41 An address the user said or a tool returned is loaded
    Given a web page in an earlier turn
    When the model calls web_page with an address of a search hit, or with one the user said
    Then it is loaded
    And with one character more it is refused

  @step5
  Scenario: FT-42 An address does not become known because the model wrote it
    Given a refused address
    When an error, a list or a thread gives it back to the model, and it calls web_page again
    Then it is refused again
    And when a search then finds it, it is loaded

  @step5
  Scenario: FT-43 A server that an opened skill names is allowed
    Given a web page in an earlier turn and a skill that names "https://api.example.org/match/ID"
    When the model calls web_page on that server
    Then it is loaded once the skill is open, and refused before
    And a server whose name only begins the same is refused

  @step5
  Scenario: FT-44 Cards, clips and music follow the same rule
    Given a web page in an earlier turn
    When the model calls display_card, clip_play, music_play or play_media with an address nobody named
    Then the call is refused
    And music_play with a name or a library URI plays

  @step5
  Scenario: FT-45 A device loads nothing from the home network
    Given a page that names "http://192.168.1.50/relay/0?turn=on"
    When the model calls display_card, clip_play or music_play with it, with or without third-party text
    Then the call is refused
    And so is a name that resolves into the home network

  @step5
  Scenario: FT-46 The home network's addresses of the user, a skill and Home Assistant are loaded
    Given the user said an address in the home network, or an opened skill's setting names its server, or it is Home Assistant's
    When the model calls display_card with it
    Then the card is shown

  @step5
  Scenario: FT-47 A thread keeps its known addresses
    Given a turn that wrote a hit's address and a made-up one into a plan
    When the history is gone and a later turn opens each
    Then the hit's address is loaded and the made-up one refused

  @step5
  Scenario: FT-48 A helper follows the same rules
    Given a helper whose task names an address its caller knew and one the caller did not
    When it has read third-party text and opens each
    Then the known one is loaded and the other refused
    And a job that no model started may open what its task names

  @step5
  Scenario: FT-49 What a helper found is known to its caller
    Given a helper that answers in time with a hit's address and a made-up one
    When its caller opens each
    Then the hit's address is loaded and the made-up one refused

  @step5
  Scenario: FT-50 Known addresses are found in the history again
    Given a search in an earlier turn, and a restart
    When the model opens the hit's address
    Then it is loaded
    And an address of a message or a thread that stood in the turn's context is refused

  @step5
  Scenario: FT-51 The bundled skills' addresses pass
    Given a web page in an earlier turn and a bundled skill that is open
    When the model opens an address built from a pattern of its guide
    Then it is loaded
