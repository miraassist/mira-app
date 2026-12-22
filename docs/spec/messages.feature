Feature: Messages
  Who sees which open messages (docs/spec/messages.md).

  @step1
  Scenario: MS-01 A private message is never listed at a satellite
    Given a private message to Anna, who is home alone
    When messages_list runs at the kitchen's satellite
    Then the message is not listed
    And in Anna's own chat it is listed

  @step1
  Scenario: MS-02 A person's message is not listed at a satellite while the person is away
    Given a message to Ben, who is away
    When messages_list runs at the kitchen's satellite
    Then it is not listed
    And once Ben is home it is

  @step1
  Scenario: MS-03 A confidential message is listed at a satellite only as the setting allows
    Given a confidential message to Anna, confidential_voice "when_alone", Anna and Ben home
    When messages_list runs at the kitchen's satellite
    Then it is not listed
    And with Anna home alone it is

  @step1
  Scenario: MS-04 A message heard but not done is still listed
    Given a message to the house that was read out
    When messages_list runs at the kitchen's satellite
    Then it is listed as heard

  @step1
  Scenario: MS-05 A person's own chat lists the house's and the person's own
    Given messages to the house, to Anna (private) and to Ben
    When messages_list runs in Anna's chat
    Then the house's and Anna's are listed, Ben's not

  @step1
  Scenario: MS-06 Without a room or a person only the house's are listed
    Given messages to the house and to Anna
    When messages_list runs in an agent's run
    Then only the house's is listed
    And a reminder is not listed

  # Kinds of messages (decided 2026-11-12)

  @step2
  Scenario: MS-07 A message without a kind is refused
    Given a message put without a kind
    Then it is refused with the caller's error and a log line naming the caller and the text's start

  @step2
  Scenario: MS-08 messages_read names each message's kind, skill and thread
    Given a simple message to the house and a postfach message to Anna with its thread
    When Anna asks at a satellite for her messages
    Then messages_read gives both, the second with the kind postfach, the skill postfach and the thread

  @step2
  Scenario: MS-09 A simple message with several entries is worded as one text
    Given Anna's unheard simple message has three entries
    When messages_read runs
    Then the model words them as one text before it is read out, with dates and times as they stand

  @step2
  Scenario: MS-10 Different kinds are named and the user chooses
    Given a postfach message and a voicemail message wait
    When messages_read runs
    Then its instruction says to name what waits and to ask what first

  @step2
  Scenario: MS-11 A message of an ended thread is not read out
    Given a postfach message whose thread has ended
    When messages_read runs
    Then it is marked done and not read out, and a log line names the message and the thread

  @step3
  Scenario: MS-12 The first mail starts its thread and the message
    Given Anna has no unheard postfach message
    When a mail with things to do comes into her inbox
    Then a thread of Anna is started for the mail, and a postfach message to Anna has one entry leading to it

  @step3
  Scenario: MS-13 A further mail while the message is unheard
    Given Anna's postfach message is unheard with one entry
    When a further mail with things to do comes
    Then it gets a thread of its own, and the same message gets a second entry leading to it

  @step3
  Scenario: MS-14 A further mail after the message was heard
    Given Anna's postfach message was heard and its thread is still open
    When a further mail with things to do comes
    Then it gets a thread of its own and a new postfach message with one entry

  @step3
  Scenario: MS-15 A mail's thread expires when inbox.read says
    Given inbox.read gave a mail's plan an expiry at the deadline to answer, tomorrow 12:00
    When that time passes without the thread being taken up
    Then the thread expires, nothing is entered, and its entry leaves the message

  @step4
  Scenario: MS-16 A recording starts the house's thread and message
    Given no voicemail message waits and no answering machine thread is open
    When the answering machine's count of new messages rises
    Then a thread of the house starts with the new recordings in its plan and a voicemail message to the house names it

  @step4
  Scenario: MS-17 A further recording extends them
    Given the voicemail message is unheard
    When another recording comes
    Then the plan gains it, the message gets an entry, and the thread expires 5 days after Mira learned of it; there is
      still one thread and one message

  @step4
  Scenario: MS-18 Heard at the box, the thread ends and the message goes
    Given the voicemail message is unheard
    When the count of new messages goes to 0
    Then the thread ends, its entries leave the message, and the message is done and withdrawn

  @step4
  Scenario: MS-19 The ring shows the kinds of what waits
    Given a voicemail message waits and no other
    Then the ring glows in the answering machine's colour

  @step4
  Scenario: MS-20 The box cannot be read
    Given the box's list cannot be read when a recording comes
    Then no message and no thread are made, the ring still shows the count, and a log line names the error

  @step4
  Scenario: MS-34 New recordings when Mira starts
    Given the box's count of new recordings is 2 when Mira starts watching it
    Then the house's thread and its voicemail message are kept as for a recording that came
    And watching again adds no entry twice

  @step2
  Scenario: MS-21 A further simple text while the message is unheard
    Given Anna's simple message is unheard
    When a task leaves Anna a notice
    Then it is an entry of the same message; there is still one unheard simple message for Anna

  @step2
  Scenario: MS-22 An entry with the same key replaces the one before
    Given Anna's unheard simple message has an entry of the gas task with the key gas
    When the gas task leaves a notice with the key gas again
    Then the entry is replaced, not added

  @step2
  Scenario: MS-23 Two reminders stay two
    Given Anna asked for a reminder at 7:00 and one at 18:00
    Then there are two reminder messages, each announced when it is due

  @step2
  Scenario: MS-24 An urgent message is not added to a simple one
    Given the house's simple message is unheard
    When an urgent message to the house comes
    Then it is a message of its own, announced at once, and the simple one waits as before

  @step2
  Scenario: MS-25 A private message is not added to a simple one
    Given Anna's simple message is unheard
    When a private message for Anna comes
    Then it is a message of its own, sent over Anna's channels and never spoken

  @step2
  Scenario: MS-26 thread_take makes a thread the turn's own
    Given Anna has two open postfach threads, the older for the practice
    When Anna says "erst die Praxis" and the model calls thread_take with the practice's thread
    Then every thread tool in this and the following turns acts on the practice's thread until it ends

  @step2
  Scenario: MS-27 thread_take refuses a thread that is not the asker's
    Given Ben's postfach thread is open
    When thread_take is called with it in Anna's turn
    Then it is refused, and the tool names the threads open for Anna

  @step2
  Scenario: MS-28 When a thread ends, the tool names what is still open
    Given Anna's postfach message has two entries with threads
    When the first thread is done
    Then the tool's answer names the other entry as still open

  @step2
  Scenario: MS-29 The line "Wartet noch" in every turn
    Given Anna has two postfach entries and the house one device entry waiting
    When Anna speaks at a satellite
    Then the turn's context has one line naming what waits, not the threads in full

  @step2
  Scenario: MS-30 An ended thread's entries leave the message
    Given a message whose two entries lead to two threads
    When one thread expires
    Then its entry leaves the message at once; when the other ends too, the message is done and withdrawn

  @step5
  Scenario: MS-31 A found device starts its own thread at the house and an entry
    Given no device message waits
    When Home Assistant finds a device
    Then the code starts a thread of geraet-einbinden at the house for it, with the plan add, room, name, expiring in
      1 day, and a device message to the house has its entry leading to that thread

  @step5
  Scenario: MS-32 A further device gets a thread of its own
    Given the device message is unheard with one entry
    When another device is found
    Then it gets a thread of its own, and the same message gets a second entry leading to it

  @step5
  Scenario: MS-33 After a day the found device is gone
    Given a found device's thread was not taken up
    When its expiry passes
    Then the thread ends, its entry leaves the message, and the message is withdrawn when it was the last

  @step5
  Scenario: MS-35 Taken up, the device's thread moves into the room
    Given a found device's thread at the house
    When a turn in the kitchen adopts the device (device_adopt) or takes up its thread
    Then the thread is the kitchen's, with the turn's satellite, and a log line names the move
    And a thread of the answering machine (bound to the house) taken up in the kitchen stays the house's

  @step5
  Scenario: MS-36 Taking up never shortens
    Given a thread of the house with 1 day left whose type's timeout is 15 minutes
    When a turn takes it up
    Then it still expires in 1 day; a step in it 2 days later would give its type's timeout from then

  @step6
  Scenario: MS-37 A found device's announcement offers to add it
    Given a device message with one found device and its thread
    When it is announced
    Then the model words it with the message's kind, entry and thread and the announce of geraet-einbinden
    And the announcement names the device and offers to add it

  @step6
  Scenario: MS-38 Several found devices are offered all or one by one
    Given a device message with three found devices, each with its thread
    When it is announced
    Then the model gets all three entries with their threads in one request
    And the instruction asks to offer adding them all or the ones the user names

  @step6
  Scenario: MS-39 A single simple entry is worded too
    Given a simple message with one entry
    When it is announced
    Then the model words it and its answer is said

  @step6
  Scenario: MS-40 A failed wording says the sentence of a failed model
    Given a device message waits
    When the model's answer for the announcement is no JSON, or the model does not answer
    Then Mira says the sentence of a failed model at the satellite, and no entry is read out instead
    And the log names the error, the messages and the answer's start
    And the message still waits and is announced at the next occasion

  @step6
  Scenario: MS-41 A failed wording at messages_read is the tool's error
    Given a simple message with two entries waits
    When messages_read cannot have them worded
    Then the tool gives the error, Mira says the sentence of a failed model, and the message still waits

  @step6
  Scenario: MS-42 A skill that takes up a kind without its announce is a problem
    Given the skill geraet-einbinden has no announce
    Then GET /v1/status names the skill's problem with the missing key announce
    And a device message is not announced

  @step6
  Scenario: MS-43 Several kinds with threads: each named, then which first
    Given a postfach message with a mail and a device message with two found devices wait
    When they are announced together
    Then the model is told to name each kind briefly as its instruction says and to ask what to start with

  @step6
  Scenario: MS-44 The afterword is worded by the model
    Given a device message waits in the room
    When an answer in that room gets its afterword
    Then the model words it with the message, its kind, entry and thread and the kind's instruction
    And the message counts as heard
    When the wording fails
    Then the sentence of a failed model is the afterword and the message still waits

  @step7
  Scenario: MS-45 A change of the configuration does not interrupt a reminder being delivered
    Given a reminder is being delivered and waits for its satellite to be quiet
    When the configuration changes and the notifier is restarted
    Then the reminder is delivered as it would have been without the change
    And the new notifier does not deliver it a second time

  @step7
  Scenario: MS-46 The new notifier begins when the old one's step is over
    Given the old notifier is in a step (a minute's round) that speaks
    When the configuration changes
    Then that step ends as it would have
    And the new notifier's first step begins after it

  @step8
  Scenario: MS-47 Every kind's instruction comes in Mira's language
    Given each bundled skill that takes a kind
    When Mira speaks German, English or Italian
    Then the kind's instruction is the skill's announce in that language
    And no skill has a problem for it

  @step9
  Scenario: MS-48 Mira's messages dim at night
    Given quiet hours from 22:30 to 06:30 and a simple message waiting for the house
    When it is 03:00
    Then every ring of a room where it waits is on, dimmed and steady, with no effect
    And at 06:30 the next minute's round switches it to the indicator's style

  @step9
  Scenario: MS-49 An urgent message shows as by day
    Given an urgent message waiting in quiet hours
    Then the rings show it in the indicator's style, as outside quiet hours

  @step9
  Scenario: MS-50 The answering machine waits for the morning
    Given a new recording or a missed call, and no message of Mira waiting, in quiet hours
    Then the rings are off until the quiet hours end, then amber or red

  @step9
  Scenario: MS-51 A ring that cannot dim stays off
    Given a light that refuses the dimmed call in quiet hours
    Then it is switched off and a warning names the light and the error
    And it is shown again in the indicator's style when the quiet hours end

  # Who sees which reminders (decided 2026-12-22)

  @step10
  Scenario: MS-52 An unknown voice at a satellite gets another person's reminder only as the routes allow
    Given reminders for the house and for Anna, Anna away
    When reminder_list runs at the kitchen's satellite without a recognised speaker
    Then the house's is listed, Anna's not
    And once Anna is home hers is listed too, as it would be spoken there

  @step10
  Scenario: MS-53 A recognised speaker gets their own and the house's, the others only named
    Given reminders for the house, for Anna and for Ben, the routes allowing both in the kitchen
    When reminder_list runs at the kitchen's satellite with Anna recognised
    Then the house's and Anna's are listed, and Ben is only named

  @step10
  Scenario: MS-54 A person's own chat lists the house's and the person's own reminders
    Given reminders for the house, for Anna and for Ben
    When reminder_list runs in Anna's chat
    Then the house's and Anna's are listed, Ben's not

  @step10
  Scenario: MS-55 Without a room or a person only the house's reminders are listed
    Given reminders for the house and for Anna
    When reminder_list runs in an agent's run
    Then only the house's is listed

  @step10
  Scenario: MS-56 A reminder the asker may not see cannot be cancelled
    Given a reminder for Anna
    When reminder_cancel runs with its id at the kitchen's satellite with Ben recognised
    Then the answer is "no open reminder with this id" and the reminder stays

  @step10
  Scenario: MS-57 The sender sees and may take back a reminder set for another person
    Given Anna set a reminder for Ben
    When reminder_list runs in Anna's chat
    Then Anna's reminder for Ben is listed, marked "to Ben"
    And reminder_cancel with its id in Anna's chat cancels it

  @step10
  Scenario: MS-58 A message the asker may not see cannot be quitted
    Given an open message for Anna
    When message_ack runs with its id at the kitchen's satellite with Ben recognised
    Then the answer is "no open message with this id" and the message stays open

  @step10
  Scenario: MS-59 The called person may quit the urgent call's message
    Given an urgent message for Anna and Mira's call to her
    When message_ack runs with its id in the call's turn
    Then the message is acked
