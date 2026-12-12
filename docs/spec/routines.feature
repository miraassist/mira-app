Feature: RO Routines (docs/spec/routines.md)

  Mira notices what people do again and again and offers once to take it over, as a task that asks first.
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
  Scenario: RO-06 What is declined, a task already, excluded or too rare is no candidate
    Given a declined routine, an action an automation of the house does at that moment, an entity labelled "Mira: nicht überwachen", and an action on 4 days only
    When the night's dossiers are built
    Then none of them is in a dossier

  @step4
  Scenario: RO-07 A turn that repeats a routine may offer it
    Given a voice routine found the night before
    When Anna's turn switches the same light within the routine's moment
    Then the turn's context says the routine and that it may be offered at the end of the answer

  @step4
  Scenario: RO-08 A routine by hand is offered in a message
    Given a routine found in switchings by hand, of Stefan
    When the nightly job ends
    Then an entry to Stefan offers it, with its thread waiting for the answer

  @step4
  Scenario: RO-09 At most one offer a day
    Given an offer made today
    When a second routine could be offered the same day
    Then it waits for the next day

  @step5
  Scenario: RO-10 A yes drafts an asking task, a no is kept, later waits
    Given an open routine offer
    When the user says yes, no or "später"
    Then a yes saves an asking task, a no is kept for good, and "später" offers it again after 14 days

  @step6
  Scenario: RO-11 The asking task asks and acts on a yes
    Given an asking task "living room light off at 22:30"
    When its moment comes
    Then Mira asks at the living room's satellite and switches the light off only on a yes

  @step7
  Scenario: RO-12 An asking task becomes one that acts, except for a device for safety
    Given an asking task for a light and one for the front door's lock
    When the user says "Mach das ab jetzt einfach" for each
    Then the light's task acts without asking and the lock's keeps asking, and Mira says why

  @step2
  Scenario: RO-13 A recorder that keeps less than 3 weeks makes a repair
    Given a recorder whose oldest state change is 10 days old
    When the night's dossiers are built
    Then a repair says the recorder keeps too little and how to raise it, and the dossiers use the 10 days

  @step2
  Scenario: RO-14 At most 20 dossiers a night
    Given 25 candidates
    When the night's dossiers are built
    Then the 20 with the most days are returned and the other 5 wait

  @step3
  Scenario: RO-15 A draft is checked against its dossier
    Given a dossier of the hall light with the front door before it
    When the model's routine_found names the front door as its event, and then a motion sensor that is not in the dossier
    Then the first is kept and the second is refused with the reason
