Feature: KN Getting to know (docs/spec/getting-to-know.md)

  Mira gets to know a person by asking, keeps what she hears, and comes back to it once as a check-in,
  said only after the person's own voice turn. She never speaks into silence.

  @step1
  Scenario: KN-01 A due check-in is said after the person's voice turn
    Given a due check-in for Anna and Anna recognised at a satellite
    When Mira answers Anna's turn and nothing else waits for the room
    Then the answer ends with the check-in, worded with the instruction of "kennenlernen", and the check-in is done

  @step1
  Scenario: KN-02 A check-in waits when other messages are said
    Given a due check-in for Anna and a simple message for the house
    When Mira answers Anna's turn
    Then the afterword says the simple message only, and the check-in still waits

  @step1
  Scenario: KN-03 At most one check-in a day per person
    Given two due check-ins for Anna, one of them said today
    When Mira answers another turn of Anna that day
    Then no check-in is added; the second comes up the next day

  @step1
  Scenario: KN-04 A check-in is never announced, shown, read out or sent
    Given a due check-in for Anna, a room that announces on entry, and Anna with a private channel
    When Anna enters the room, the ring is set, Anna asks for her messages, and the channels are served
    Then none of them names the check-in

  @step1
  Scenario: KN-05 A check-in waits for its person
    Given a due check-in for Anna
    When an unknown speaker or Ben speaks at a satellite
    Then no check-in is added to the answer

  @step2
  Scenario: KN-06 The code sets the time of a check-in
    Given Anna recognised, on Thursday
    When the model keeps a check-in for an event on Saturday
    Then its entry is for Anna, due Sunday at 06:00, expiring Wednesday at the end of the day, keyed by its line

  @step2
  Scenario: KN-07 A check-in is refused for whom it cannot be
    Given an unknown speaker, a quiet person, and a day in the past
    When the model keeps a check-in in each case
    Then the tool refuses and says why, and nothing is kept

  @step3
  Scenario: KN-08 The getting to know is the person's
    Given Anna recognised
    When the skill "kennenlernen" is started
    Then its thread is bound to Anna, without a plan, and the facts it keeps are Anna's

  @step4
  Scenario: KN-09 The getting to know is offered once
    Given Ben recognised by voice for the first time
    When Ben's turn is answered
    Then Ben's row records the offer, and its check-in is due the next morning; no second offer follows

  @step4
  Scenario: KN-10 Quiet withdraws and refuses
    Given Ben with two open check-ins
    When Ben's check-ins are switched quiet
    Then both are withdrawn, a new check-in is refused, and no offer is made

  @step4
  Scenario: KN-11 Quiet can be switched off again
    Given Ben quiet
    When Ben's check-ins are switched on again
    Then a new check-in is kept for Ben

  @step3
  Scenario: KN-12 A target that needs a person refuses an unknown speaker
    Given an unknown speaker at a satellite
    When the thread of "kennenlernen" is to start
    Then the start is refused with what to tell, and nothing is started or kept

  @step5
  Scenario: KN-13 A presumed fact is marked in the turn
    Given Anna's memory with a fact she said and a presumed fact of Mira's that both match her words
    When Anna's turn is built
    Then the presumed fact stands with "(Vermutung)" before it, the other without

  @step5
  Scenario: KN-14 The facts so far stay certain
    Given a database with facts from before
    When Mira starts with the new field
    Then every fact is certain, with its author as before

  @step5
  Scenario: KN-15 A presumption goes through the memory file
    Given a presumed fact of Mira's in Anna's memory
    When the memory is exported and the file imported again
    Then the line carries "#vermutung", and after the import the fact is presumed and Mira's

  @step6
  Scenario: KN-16 The night reads only what it may
    Given Anna with turns of the last day, one of them in a private area, and Ben with learning off
    When the night's days are read
    Then Anna's day has her turns without the private one and without tool calls; Ben is not in it

  @step6
  Scenario: KN-17 The night touches only Mira's own facts
    Given Anna's fact she said and a presumed fact of Mira's
    When the night asks to drop both and to keep six new presumptions and two facts Anna said plainly
    Then dropping Anna's fact and the sixth presumption are refused with their reason; Mira's fact is dropped, five presumptions and both of Anna's facts are kept

  @step6
  Scenario: KN-18 Learning off deletes Mira's presumptions
    Given Anna's memory with her own facts and two presumed facts of Mira's
    When Anna switches learning off
    Then the two presumed facts are deleted, her own stay, and the next night leaves her out

  @step6
  Scenario: KN-19 A presumption confirmed becomes the person's
    Given a presumed fact of Mira's in Anna's memory, and a turn of the day in which Anna said it plainly
    When the night makes it certain naming that turn
    Then the fact is certain with Anna as its author; without a turn of Anna named, it is refused

  @step5
  Scenario: KN-20 The memory's tab shows a presumption as one
    Given Anna's memory with a fact she said and a presumed fact of Mira's
    When the tab Gedächtnis lists Anna's facts
    Then the presumed fact carries the author "Mira" and the mark "Vermutung", the other neither
