Feature: RO Routines (docs/spec/routines.md)

  Mira notices what people do again and again and offers once to take it over, as a task she wrote and
  switched off; a yes switches it on.
  Counting is code, judging is the model's.

  @step1
  Scenario: RO-01 A switching by voice is noted as a voice action
    Given a turn of Anna in the living room
    When the light there is switched off through Mira and the call succeeds
    Then a voice action is noted with the time, the light, "off", Anna and the area

  @step2
  Scenario: RO-02 A switching by hand counts, one by an automation or by Mira on her own does not
    Given the logbook with a light switched in the dashboard, at its wall switch, by an automation and by Mira
    When the night's dossiers are built
    Then the first two count as user actions, the automation's not, and Mira's only as her voice action

  @step1
  Scenario: RO-03 Old voice actions go
    Given voice actions older than 6 weeks
    When the nightly cleanup runs
    Then they are deleted

  @step2
  Scenario: RO-04 A candidate's dossier says what its scenes share
    Given the living room light switched off between 22:20 and 22:45 on 6 days within the window
    When the night's dossiers are built
    Then its dossier has the 6 scenes, the time's spread, and what held in every scene

  @step2
  Scenario: RO-05 A dossier shows the sun's offset and what came before
    Given the shutters closed about an hour after sunset on 7 days, and the hall light switched on within 3 minutes after the front door opened on 8 of 9 days
    When the night's dossiers are built
    Then the shutters' dossier gives the offset from sunset with its spread, and the hall light's names the front door before it and how much more often than at other times

  @step2
  Scenario: RO-06 What a task already does, what is excluded or too rare is no candidate
    Given an action an automation of the house does at that moment, an entity labelled "Mira: nicht überwachen", an action on 4 days only, and a declined routine
    When the night's dossiers are built
    Then the first three are in no dossier, and the declined one's dossier names the no

  @step4
  Scenario: RO-08 A routine is offered in a message, with its task written and switched off
    Given a routine of Stefan found by the night
    When the nightly job ends
    Then its task is written by code from the routine's draft and saved switched off as one of Mira's tasks, and an entry to Stefan offers it, leading to its thread

  @step4
  Scenario: RO-09 At most one offer a day
    Given an offer made today
    When the nightly job ends again the same day
    Then no second routine is offered, and the next day one is

  @step5
  Scenario: RO-10 A yes switches the task on, a no deletes it and is kept
    Given two open offers of routines
    When the user says yes to one and no to the other
    Then the first task is switched on and its offer done, the second task deleted and its routine never offered again

  @step2
  Scenario: RO-13 A recorder that keeps less than 3 weeks makes a repair
    Given a recorder set to keep 10 days
    When the integration reads the status and the night's dossiers are built
    Then a repair names the 10 days and how to raise them, and the dossiers use the 10 days

  @step2
  Scenario: RO-14 At most 20 dossiers a night
    Given 25 candidates
    When the night's dossiers are built
    Then the 20 with the most days are returned and the other 5 wait

  @step2
  Scenario: RO-23 The logbook is read day by day
    Given an automation that starts just before the border of two parts and switches a light just after it, and a day that cannot be read
    When the night's dossiers are built
    Then no call spans more than a day and an hour, every entry counts once with its cause, and the unreadable day ends the search with an error naming it and a warning in the log

  @step3
  Scenario: RO-15 A draft is checked against its dossier
    Given a dossier of the hall light with the front door before it
    When the model's routine_found names the front door as its event, and then a motion sensor that is not in the dossier
    Then the first is kept and the second is refused with the reason

  @step5
  Scenario: RO-16 A no holds for the routine, not for the entity; an unanswered offer comes again
    Given a no to "hall light on at 19:00", and an offer of the living room light nobody answered in 12 hours
    When the night finds the hall light on the front door's event, and the living room light again
    Then the dossier names the no, routine_found refuses the hall light at 19:00 but keeps it on the event, and the living room light's switched-off task is deleted and the routine offered again

  @step5
  Scenario: RO-17 The table of routines is cleaned up
    Given a routine without an answer not found for 6 weeks, a declined one as old, and one whose light is gone from Home Assistant
    When the nightly cleanup runs
    Then the first and the third are deleted and the declined one stays

  @step6
  Scenario: RO-18 A cover an automation moves is no candidate
    Given a cover whose "opening" is an automation's and whose "open" 14 seconds later has no cause, on 7 days
    When the night's dossiers are built
    Then the cover is in no dossier, neither with "open" nor with "opening"

  @step6
  Scenario: RO-19 A cover a person moves is one user action with its person, at its start
    Given a cover Stefan closes in the app, whose "closed" 14 seconds later has no cause, on 7 days
    When the night's dossiers are built
    Then one dossier has the action "closed" with Stefan's 7 scenes at the times of "closing", and none has "closing"

  @step6
  Scenario: RO-20 A cover Mira moves counts as hers
    Given a cover closed by Anna's voice through Mira and one closed by a job in the background, each ending after 14 seconds
    When the user actions are read
    Then the first counts once, as Anna's by voice, and the second not at all

  @step6
  Scenario: RO-21 A movement stopped halfway or reversed
    Given a closing cover stopped halfway, a closing cover reversed to open, and an automation's opening a person stops
    When the user actions are read
    Then the first counts as nothing, of the second only the opening counts, and the third stays the automation's

  @step6
  Scenario: RO-22 A cover without a movement before its end counts as by hand
    Given a cover that reports "closed" without "closing" before it and without a cause, on 7 days
    When the night's dossiers are built
    Then it has a dossier with the action "closed"

  @step6
  Scenario: RO-24 Only what the last search found is offered
    Given a routine found last week and not offered, and one found tonight
    When the nightly job ends
    Then only the one of tonight is offered

  @step7
  Scenario: RO-25 A person's move between two positions is a user action
    Given a cover Stefan sets from 80 % to 20 % in the app on 7 days, whose state stays "open"
    When the night's dossiers are built
    Then a dossier has the action "position 20" with Stefan's 7 scenes, and its task sets the position 20

  @step7
  Scenario: RO-26 A move between two positions by an automation or a scheduler is no candidate
    Given a cover an automation sets to 20 % and a scheduler to 100 % every day
    When the night's dossiers are built
    Then the cover is in no dossier

  @step6
  Scenario: RO-27 A satellite's own parts are no candidates
    Given a satellite's screen, the LED ring on a device that hangs off it, and a lamp in the same room, each switched without a cause on 7 days
    When the night's dossiers are built
    Then only the lamp has a dossier, and the logbook was not asked for the other two

  @step6
  Scenario: RO-28 Coming back from unavailable is no action
    Given a light that goes "unavailable" and comes back "on" without a cause on 7 days
    When the night's dossiers are built
    Then the light is in no dossier

  @step6
  Scenario: RO-29 Another integration's schedule counts as an automation
    Given a light a scheduler switches on 7 days and a person on 5 of them, and one an action call without a user switches
    When the night's dossiers are built
    Then neither light is in a dossier

  @step6
  Scenario: RO-30 Only what is exposed to Mira is searched
    Given a light exposed to Assist and a switch that is not
    When the night's dossiers are built
    Then the logbook is asked for the light only, and while it is not known what is exposed the search ends with an error

  @step8
  Scenario: RO-31 A long setting with a young history makes no repair
    Given a recorder set to keep 42 days whose oldest state is 7 days old
    When the integration reads the status and the night's dossiers are built
    Then there is no repair, and the dossiers use the 7 days and say so

  @step8
  Scenario: RO-32 A recorder that deletes nothing makes no repair
    Given a recorder set to keep 5 days with its automatic deletion switched off
    When the integration reads the status
    Then there is no repair

  @step8
  Scenario: RO-33 A recorder without the sun makes no repair
    Given a recorder set to keep 42 days that does not record the sun, and a light switched by hand on 7 days
    When the night's dossiers are built
    Then there is no repair, the light has a dossier whose scenes name no sun, and the log says the sun is not recorded

  @step8
  Scenario: RO-34 A setting that is not known makes no repair
    Given an integration that sends nothing about the recorder, and one that sends a number of days that does not parse
    When the integration reads the status and the night's dossiers are built
    Then there is no repair, the dossiers name no recorder days, and the log says why

  @step8
  Scenario: RO-35 The repair goes when the setting is raised
    Given the repair of a recorder set to keep 10 days
    When the integration's next status read says 42 days
    Then the answer of this read has no repair any more

  @step9
  Scenario: RO-36 The integration tells how long the recorder keeps
    Given Home Assistant's recorder with an include list without the sun, set to keep 42 days
    When the integration reads the status
    Then it sends 42 days, that old states are deleted, and the time of the oldest state

  @step9
  Scenario: RO-37 Recorder values that cannot be read do not stop the status
    Given a Home Assistant whose recorder does not give the values
    When the integration reads the status twice
    Then both reads go out without them, and one warning names what failed
