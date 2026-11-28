Feature: Deadlines and contracts
  docs/spec/deadlines.md

  @step1
  Scenario: DL-01 Three months back from the fifteenth
    When the end is 2027-06-15 and the notice period "3 Monate"
    Then the last day is 2027-03-15

  @step1
  Scenario: DL-02 A month's end stays a month's end
    When the end is 2027-06-30, 2027-05-31 (also in a leap year) or 2027-12-31, counted back by months or a year
    Then the last day is the last day of its month: 2027-03-31, 2027-02-28 (2028-02-29), 2026-12-31

  @step1
  Scenario: DL-03 A day the month does not have counts earlier
    When the end is 2027-05-30 and the notice period "3 Monate"
    Then the last day is 2027-02-27, the earlier reading

  @step1
  Scenario: DL-04 Zum Monatsende counts from the last month's end
    When the end is 2027-06-15, the notice period "3 Monate" zum Monatsende
    Then the last day is 2027-02-28
    And with the end 2027-06-30 it is 2027-03-31

  @step1
  Scenario: DL-05 A month alone is its last day
    When the end is "2027-06" with "1 Monat", or "2027-02" without a notice period
    Then the last day is 2027-05-31, or 2027-02-28

  @step1
  Scenario: DL-06 Weeks, days, no notice period and the last day itself
    When the notice period is "2 Wochen", "30 Tage", "3 months", empty or "-", or the last day is given
    Then the last day is counted in days and weeks, is the end, or is the day given

  @step1
  Scenario: DL-07 Three reminders at nine at most
    When the last day is 2027-03-15 and the lead time is empty, "2 Wochen", "3 Tage", "1 Tag", "0 Tage" or "1 Monat"
    Then the reminders are the first day, the day halfway when it is a day of its own, and the last day, each at 9:00 in Mira's time zone

  @step1
  Scenario: DL-08 A reminder day already past
    Given it is Saturday 28 November 2026, 14:00
    When the last day is 2026-12-05 with a lead time of two weeks
    Then the reminders are tomorrow at 9:00 and the last day
    And at 7:00 the first one is today at 9:00
    And with the last day today, after 9:00, there is none

  @step1
  Scenario: DL-09 What does not fit is refused with its value
    When the last day has passed, both or neither of the end and the last day are given, what is empty or too long, a date, a notice period or a lead time does not read, or a bound is crossed
    Then the refusal names the parameter and its value, the last day and how long ago, the end when it is still to come

  @step1
  Scenario: DL-26 A date without a year is the next to come
    Given it is 28 November 2026
    When the end is "09" (zum Monatsende, one month), "12-31", or the last day "01-31", "11-28" or "02-29"
    Then the last day is 2027-08-31, 2026-12-31, 2027-01-31, 2026-11-28 (today), 2027-02-28
    And the end "01-15" with three months is 15 January 2027, whose last day has passed: Mira says so

  @step1
  Scenario: DL-27 A passed date with a year asks for one without
    When the end is "2026-09" with one month zum Monatsende on 28 November 2026
    Then the refusal names 31 August 2026 and asks to call again without a year, if none was said
    And a date given without a year gets no such hint

  @step2
  Scenario: DL-10 Deadline reminders are scheduled apart and leave with their thread
    Given a thread resting for two days
    When two messages of kind deadline are scheduled for it
    Then both are kept, scheduled apart, each leading to the thread
    And the thread's end withdraws both before they are due

  @step2
  Scenario: DL-11 A resting thread is not shown until its time
    Given Mira's code started a thread of Anna's in her turn, resting for a day
    When Anna speaks again within the day
    Then the thread is not in her turn's context, and thread_plan and thread_cancel do not reach it
    When the day has passed
    Then it is in her turn's context, and thread_plan reaches it

  @step2
  Scenario: DL-12 A resting thread is reached by its message and by thread_take
    Given a resting thread whose message was just said at the satellite
    When the answer comes from that satellite
    Then the turn joins the thread
    And thread_take reaches it by its id

  @step2
  Scenario: DL-13 Ended is told how the thread ended
    When a thread is cancelled, expires, or is done after its plan's box was ticked
    Then Ended gets the thread with the state cancelled, expired or done

  @step3
  Scenario: DL-14 frist_anlegen sets up the to-do, the resting thread and three reminders
    Given it is 28 November 2026, and Anna speaks at the Show in the bedroom
    When frist_anlegen gets "Handyvertrag kündigen", the end 2027-06-15 and "3 Monate"
    Then the to-do "Handyvertrag kündigen" is due 2027-03-15, its description names the end
    And Anna's deadline thread rests until 1 March 2027, 9:00, and expires at the start of 16 March 2027, its plan with the box "erledigt"
    And three reminders of kind deadline wait for 1, 8 and 15 March at 9:00, for the bedroom at the Show, with the days left, the next reminder or the last, and the question
    And the answer names the last day, the list and the reminder days

  @step3
  Scenario: DL-15 Whose it is and where it is said
    When Anna sets it up in her chat
    Then her reminders have no room: they are sent privately
    When an unknown voice sets one up at the Show
    Then the thread is the bedroom's and the reminders are the house's, said in the bedroom
    When a turn has no owner at all
    Then nothing is set up and the answer says Mira does not know whose it is

  @step3
  Scenario: DL-16 The same thing again replaces it
    Given Anna's deadline "Handyvertrag kündigen"
    When frist_anlegen gets " handyvertrag  KÜNDIGEN" with the end "2027-07"
    Then the first thread is cancelled, its to-do taken off and its reminders gone
    And the new one has its own to-do and three reminders, and the answer says it replaced it

  @step3
  Scenario: DL-17 A deadline passed sets up nothing
    When frist_anlegen gets the end 2027-02-15 and "3 Monate" on 28 November 2026
    Then there is no to-do, no thread and no reminder
    And the answer names the last day, 15 November 2026, and the end

  @step3
  Scenario: DL-18 The last day today after nine puts only the to-do
    When frist_anlegen gets the last day 2026-11-28 at 14:00
    Then the to-do is on the list, and there is no thread and no reminder
    And the answer says today is the last day

  @step3
  Scenario: DL-19 A refused to-do sets up nothing else
    Given todo.create asks which list
    When frist_anlegen is called
    Then its question is the answer, and there is no thread and no reminder

  @step3
  Scenario: DL-20 What cannot be kept is said and taken back
    When the deadline thread cannot be started
    Then the answer says the to-do is on the list and why there is no reminder
    When a reminder cannot be kept
    Then the thread is cancelled, its reminders and its to-do go, and the answer says why

  @step3
  Scenario: DL-21 Yes ticks the to-do and ends the reminders
    Given Anna's deadline and its first reminder said at the Show
    When the answer comes from the Show
    Then its context has the plan and the skill's instructions
    When the model ticks the box
    Then five minutes later the thread is done, the to-do is ticked with todo.update_item, and no reminder is left

  @step3
  Scenario: DL-22 No keeps the next reminder, cancelling takes the to-do off, expiry leaves it
    Given Anna's deadlines for the contract and the gym
    When she answers the contract's first reminder with no
    Then its next two reminders still wait
    When she cancels the gym's deadline
    Then its to-do is taken off with todo.remove_item
    When nobody says yes until the contract's last day is over
    Then its thread expires and its to-do stays

  @step3
  Scenario: DL-23 A tick Home Assistant refuses is told to the owner
    Given Home Assistant refuses todo.update_item
    When the deadline thread ends done
    Then Anna gets a message saying Mira could not tick it on her list

  @step3
  Scenario: DL-24 fristen lists the open deadlines with their next reminder
    When there are none
    Then fristen says so
    When Anna has two, resting
    Then fristen names each with its id, its last day and its next reminder
    And after its last reminder one says there is none left

  @step3
  Scenario: DL-25 The skill takes its kind and only Mira's code starts its threads
    Then the skill fristen takes the kind deadline, its target is a plan of the person, its category "Kalender und Alltag"
    And its section Ansage asks "Hast du schon gekündigt?", and its prose names frist_anlegen, fristen, thread_plan, thread_take and thread_cancel
    And thread_start does not start a deadline thread
