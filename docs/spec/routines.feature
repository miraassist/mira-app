Feature: RO Routines (docs/spec/routines.md)

  Mira notices what people do again and again and offers once to take it over, as a task that asks first.

  @step1
  Scenario: RO-01 A switching by voice is noted as a user action
    Given a turn of Anna in the living room
    When the light there is switched off through Mira and the call succeeds
    Then a voice action is noted with the time, the light, "off", Anna and the area

  @step1
  Scenario: RO-02 A switching by hand is noted, one by an automation or by Mira is not
    Given the subscription over the switched entities
    When a light is switched in the dashboard, at its wall switch, by an automation and by Mira
    Then the first two are noted as hand actions and the others are not

  @step1
  Scenario: RO-03 What is excluded or old is not kept
    Given an entity labelled "Mira: nicht überwachen" and user actions older than 6 weeks
    When it is switched and the nightly cleanup runs
    Then nothing is noted for it and the old actions are deleted

  @step2
  Scenario: RO-04 The same action at about the same time becomes a routine
    Given the living room light switched off between 22:20 and 22:45 on 6 days within 3 weeks
    When the nightly job runs
    Then it finds a daily routine "living room light off at about 22:30"

  @step2
  Scenario: RO-05 A time that follows the sun becomes a routine at sunset
    Given the shutters closed within 20 minutes after sunset on 7 days, at clock times 50 minutes apart
    When the nightly job runs
    Then it finds a routine at sunset, not at a clock time

  @step2
  Scenario: RO-06 What is declined, a task already, or too rare is not a routine
    Given a declined routine, an action an automation of the house does at that time, and an action on 4 days only
    When the nightly job runs
    Then none of them is handed to the model

  @step3
  Scenario: RO-07 A turn that repeats a routine may offer it
    Given a voice routine found the night before
    When Anna's turn switches the same light within the routine's time window
    Then the turn's context says the routine and that it may be offered at the end of the answer

  @step3
  Scenario: RO-08 A routine by hand is offered in a message
    Given a routine found in switchings by hand, of Stefan
    When the nightly job ends
    Then an entry to Stefan offers it, with its thread waiting for the answer

  @step3
  Scenario: RO-09 At most one offer a day
    Given an offer made today
    When a second routine could be offered the same day
    Then it waits for the next day

  @step4
  Scenario: RO-10 A yes drafts an asking task, a no is kept, later waits
    Given an open routine offer
    When the user says yes, no or "später"
    Then a yes saves an asking task, a no is kept for good, and "später" offers it again after 14 days

  @step5
  Scenario: RO-11 The asking task asks and acts on a yes
    Given an asking task "living room light off at 22:30"
    When its time comes
    Then Mira asks at the living room's satellite and switches the light off only on a yes

  @step6
  Scenario: RO-12 An asking task becomes one that acts, except for a device for safety
    Given an asking task for a light and one for the front door's lock
    When the user says "Mach das ab jetzt einfach" for each
    Then the light's task acts without asking and the lock's keeps asking, and Mira says why
