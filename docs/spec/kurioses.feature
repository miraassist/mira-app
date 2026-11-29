# Scenarios of docs/spec/kurioses.md. Every scenario has a number (KU-01, …); the Go test that checks it carries the
# number in its name (TestKU01_…). @step2 is the skill and its tool, @step3 the job template, @step4 the briefing,
# @step5 the eval.

Feature: KU Fact of the day

  @step2
  Scenario: KU-01 The fact of the day comes from the same day of the source year
    Given the date 2026-11-29
    When the tool is asked for nummer 1
    Then it reads the archive of November 2025 only
    And gives the first entry dated 29 November 2025

  @step2
  Scenario: KU-02 Every calendar year reads another archive year
    Then 2026 reads 2025, 2027 reads 2024, 2042 reads 2009 and 2043 reads 2025 again

  @step2
  Scenario: KU-03 No fact repeats within a year
    Given a fake archive with two entries a day for 2009 to 2025
    When the tool is asked for nummer 1 on every day of 2027
    Then no two days give the same entry

  @step2
  Scenario: KU-04 More facts of a day come from the years before
    Given the source day has two entries
    When the tool is asked for nummer 3
    Then it gives the first entry of the same day one source year later

  @step2
  Scenario: KU-05 A day without entries passes on to the next year
    Given the date 2028-02-29 and a source year without 29 February
    When the tool is asked for nummer 1
    Then it gives the first entry of 29 February of the next year in the list

  @step2
  Scenario: KU-06 The wikitext is cleaned to plain text
    Given an entry with a piped link, a plain link, italics, soft hyphens, a zero-width no-break space, a non-breaking space and a template
    Then the tool's fakt has the links' shown text, no markup, no template and single spaces
    And artikel names the linked articles and quelle the first one's address

  @step2
  Scenario: KU-07 A broken box is left out with a trace
    Given a box without Text beside good boxes of the same day
    Then the tool gives a good entry
    And the log has a line with the broken box's start

  @step2
  Scenario: KU-08 Wikipedia refusing is the tool's error, without a retry
    Given the fake archive answers 429
    Then the tool's error names the status and the address
    And exactly one request was sent

  @step2
  Scenario: KU-09 Wrong arguments name themselves
    Then nummer 7 is the error "nummer must be between 1 and 6."
    And datum "gestern" is the error naming "gestern"

  @step3
  Scenario: KU-10 The job template makes no first job
    When the skill is switched on
    Then no scheduled job of kurioses is written
    And the template taeglich is offered on the skill's entry

  @step4
  Scenario: KU-11 A job's run gets the tools of the skills it uses
    Given a job template that uses kurioses, and kurioses is switched on
    Then its run is offered kurioses__fakt

  @step4
  Scenario: KU-12 A skill that is switched off is not used
    Given a job template that uses kurioses, and kurioses is switched off
    Then its run is offered no tool of kurioses and runs as before

  @step4
  Scenario: KU-13 The morning briefing uses the fact of the day
    Then the briefing's job morgen uses kurioses and no other job of it does
    And its task says to end with the fact of the day from kurioses__fakt, nummer 1

  @step5
  Scenario: KU-14 The eval on the test HA
    Then on request, "noch einer", the fact of the day and "Woher weißt du das?" are eval scenarios
