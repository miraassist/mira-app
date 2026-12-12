Feature: KN Getting to know (docs/spec/getting-to-know.md)

  Mira gets to know a person on the side: a talking point now and then, brought up in the person's own
  voice turn when it fits, and what she learns every hour from the learning log. One switch for all of it.
  She never speaks into silence.

  @step4
  Scenario: KN-01 A due talking point stands in its person's voice turn
    Given the property on, a due talking point for Anna and Anna recognised at a satellite
    When Anna's turn is built
    Then the turn's part has its line with its id and how to bring it up

  @step4
  Scenario: KN-03 At most one talking point a day per person
    Given two due talking points for Anna, one of them brought up today
    When another turn of Anna that day is built
    Then no talking point stands in it; the second comes the next day

  @step4
  Scenario: KN-05 A talking point waits for its person
    Given a due talking point for Anna
    When a turn of an unknown speaker or of Ben is built
    Then no talking point stands in it

  @step3
  Scenario: KN-06 The code sets the time of a talking point
    Given a log row of Anna on Thursday
    When the learning run answers a talking point for an event on Saturday
    Then it is Anna's, from Sunday until Tuesday at the end of the day; the same line kept again replaces it

  @step3
  Scenario: KN-07 A talking point is refused when it cannot be
    Given a quiet person, and a day in the past
    When the learning run answers a talking point in each case
    Then each is refused with its reason, and the rest of the answer is written

  @step5
  Scenario: KN-10 Quiet deletes and refuses
    Given Ben with two open talking points
    When Ben's talking points are switched quiet
    Then both are deleted, a new talking point is refused, none stands in his turns, and his turns are still logged

  @step5
  Scenario: KN-11 Quiet can be switched off again
    Given Ben quiet
    When Ben's talking points are switched on again
    Then a new talking point is kept for Ben

  @step2
  Scenario: KN-13 A presumed fact is marked in the turn
    Given Anna's memory with a fact she said and a presumed fact of Mira's that both match her words
    When Anna's turn is built
    Then the presumed fact stands with "(Vermutung)" before it, the other without

  @step2
  Scenario: KN-14 The facts so far stay certain
    Given a database with facts from before
    When Mira starts with the new field
    Then every fact is certain, with its author as before

  @step2
  Scenario: KN-15 A presumption goes through the memory file
    Given a presumed fact of Mira's in Anna's memory
    When the memory is exported and the file imported again
    Then the line carries "#vermutung", and after the import the fact is presumed and Mira's

  @step1
  Scenario: KN-16 The learning log takes only what it may
    Given the property on; turns of Anna, one of them in a private area; a turn of Ben with learning off; a turn of an unknown speaker
    When the turns end
    Then the log has Anna's turns outside the private area, with her words and Mira's answer, source "turn", without tool calls; nothing of Ben or the unknown speaker

  @step3
  Scenario: KN-17 The learning run touches only Mira's own facts
    Given Anna's fact she said, a presumed fact of Mira's, and log rows of Anna
    When the run answers to drop both, six new presumptions and two facts Anna said plainly
    Then dropping Anna's fact and the sixth presumption are refused with their reason; Mira's fact is dropped, five presumptions and both of Anna's facts are kept

  @step5
  Scenario: KN-18 Learning off deletes Mira's presumptions
    Given Anna's memory with her own facts and two presumed facts of Mira's, and log rows of Anna
    When Anna switches learning off
    Then the two presumed facts and her log rows are deleted, her own facts stay, and her next turn is not logged

  @step3
  Scenario: KN-19 A presumption confirmed becomes the person's
    Given a presumed fact of Mira's in Anna's memory, and a log row in which Anna said it plainly
    When the learning run confirms it naming that row
    Then the fact is certain with Anna as its author; without a row of Anna named, it is refused

  @step2
  Scenario: KN-20 The memory's tab shows a presumption as one
    Given Anna's memory with a fact she said and a presumed fact of Mira's
    When the tab Gedächtnis lists Anna's facts
    Then the presumed fact carries the author "Mira" and the mark "Vermutung", the other neither

  @step4
  Scenario: KN-21 Brought up, a talking point is done; left, it stays
    Given a due talking point for Anna in her turn
    When the check after the turn answers raised true, or raised false
    Then with true it is marked brought up and does not come again; with false it stands in her next turn

  @step4
  Scenario: KN-22 Talking points come only in voice turns
    Given a due talking point for Anna
    When Anna writes in her Telegram chat
    Then no talking point stands in that turn

  @step6
  Scenario: KN-23 The tab Gedächtnis shows a person's talking points
    Given two open talking points for Anna
    When the tab Gedächtnis lists Anna's memory
    Then the talking points stand under their own heading, with their line and until when, and each can be deleted

  @step3
  Scenario: KN-24 Talking points go when done or past
    Given a talking point brought up yesterday, one whose time ran out, and one still due
    When the nightly cleanup runs
    Then the first two are deleted, the third stays

  @step1
  Scenario: KN-25 Off, nothing of it runs
    Given the property off
    When a turn of Anna is built and ends
    Then no tool of it is offered, no talking point stands in the turn, and nothing is logged

  @step3
  Scenario: KN-26 Learning runs every hour only when something is new
    Given log rows of Anna and none of Ben at a full hour
    When the hourly job runs
    Then one run for Anna, none for Ben; Anna's rows it read are deleted; with no rows at all, no run

  @step1
  Scenario: KN-27 Switching off deletes the log and the talking points, keeps the presumptions
    Given the property on, log rows, open talking points and a presumed fact of Mira's
    When the property is switched off
    Then the log and the talking points are deleted at once; the presumed fact stays, marked

  @step1
  Scenario: KN-28 Rows a failed run left go after 24 hours
    Given log rows of Anna older than 24 hours, after runs that failed
    When finished rows are pruned (every 10 minutes)
    Then they are deleted with a warning naming how many

  @step3
  Scenario: KN-29 At most one curiosity question a day
    Given a curiosity question of Anna kept today
    When a later run answers another one
    Then it is refused with its reason, the rest of the answer is written

  @step5
  Scenario: KN-30 The tools are offered only while the property is on
    Given the property on, then off
    When a turn of a known person is built
    Then talking_points_quiet and learning_off are offered while on, neither while off

  @step3
  Scenario: KN-31 Switching on gives each person a first curiosity question at once
    Given the property off, Anna with facts and Ben without any
    When the property is switched on
    Then one run per person keeps one curiosity question each, due at once

  @step1
  Scenario: KN-32 The learning is visible on the tab Agenten
    Given waiting log rows and a finished learning run with a refused part
    When the tab Agenten is shown
    Then the waiting rows stand with person, time and source, and the run with what it read, what it answered, and what was refused and why

  @step4
  Scenario: KN-33 A failed check leaves the talking point open
    Given a due talking point for Anna in her turn
    When the check after the turn fails or answers no JSON
    Then a warning names the talking point and the error, and it stands in her next turn

  @step7
  Scenario: KN-34 The row keeps what Mira did in the turn
    Given a turn of Anna in which Mira switched a light and read the weather
    When the turn ends
    Then its row has the switching call with its arguments and not the reading, cut at 500 characters

  @step8
  Scenario: KN-35 How a thread ended goes into the log
    Given a thread of Anna and Ben, and Ben with learning off
    When the thread ends
    Then a row with its summary, source "thread", is in the log for Anna, none for Ben

  @step8
  Scenario: KN-36 The learning run is told what the rows from the house are
    Given rows with what Mira did and a thread's summary
    When the learning run's instruction is built
    Then it shows them as such and says to keep interests, never switching times, and never to say them as an observation
