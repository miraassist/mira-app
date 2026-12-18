Feature: Languages and countries (docs/spec/i18n.md)

  @step1
  Scenario: LG-01 A translation gives every text of a skill
    Given a skill with a display name, a setting, a job template, a field, an agent, a setup step, an automation and a Starlark tool
    And its SKILL.en.md translates every one of their texts
    When Mira loads the skill
    Then each text in English is the translation's and each text in German the skill's own

  @step1
  Scenario: LG-02 A text the translation leaves out keeps the skill's own
    Given a SKILL.en.md with only the description and a setting's label
    When Mira loads the skill
    Then the setting's description in English is the skill's own

  @step1
  Scenario: LG-03 Placeholders are filled in a translation
    Given a job's task in SKILL.en.md names "{{calendar}}"
    And the setting calendar is "calendar.waste"
    When Mira loads the skill
    Then the English task names "calendar.waste"

  @step1
  Scenario: LG-04 A key the skill does not have is a problem
    Given a SKILL.en.md with a setting "colour" that SKILL.md does not have
    When Mira loads the skill
    Then the skill does not start
    And its problem names SKILL.en.md and settings.colour

  @step1
  Scenario: LG-05 A key that is no text is a problem
    Given a SKILL.en.md that gives a job template a cron
    When Mira loads the skill
    Then the skill does not start
    And its problem names SKILL.en.md and the key

  @step1
  Scenario: LG-06 Fields are named by their name
    Given a target with the fields title and start
    And SKILL.en.md translates target.fields.start
    When Mira loads the skill
    Then the English description of start is the translation's and of title the skill's own

  @step1
  Scenario: LG-07 A Starlark tool's texts come from the translation, its names and types from the docstring
    Given a tools.star whose tool "search" has the argument "query (str)" in its docstring
    And SKILL.en.md gives tools.search a description and args.query a text
    When Mira loads the skill
    Then the tool's English description and the argument's English text are the translation's
    And the argument is still named query with the type string

  @step1
  Scenario: LG-08 An argument the docstring does not have is a problem
    Given SKILL.en.md gives tools.search.args a text for "limit" that the docstring does not name
    When Mira loads the skill
    Then the skill does not start
    And its problem names SKILL.en.md and tools.search.args.limit

  @step2
  Scenario: LG-09 Every bundled skill is complete in English
    Given the skills that come with Mira
    Then every text of each SKILL.md is in its SKILL.en.md

  @step2
  Scenario: LG-10 Every bundled skill and job template has a display name
    Given the skills that come with Mira
    Then each has a display name in SKILL.md and SKILL.en.md
    And each job template has one in both

  @step2
  Scenario: LG-11 Mira knows the categories' names
    Given the seven categories of the bundled skills
    Then Mira has a name for each in German and English

  @step3
  Scenario: LG-12 The page reads the skills in its language
    Given a skill with a SKILL.en.md
    When the page reads the skills with lang en
    Then the skill's display name, description, settings, job templates, fields and setup steps are in English

  @step3
  Scenario: LG-13 The skill's display name is the card's title
    Given the skill abfall with the display name "Müllabfuhr"
    When the page shows the skills in German
    Then the card's title is "Müllabfuhr" and the name abfall stands small beside it

  @step3
  Scenario: LG-14 A job made from a template shows the template's display name
    Given the job abfuhr made from the template's first entry, whose display name is "Waste collection"
    When the page shows the skill in English
    Then the job's title is "Waste collection"

  @step3
  Scenario: LG-15 A job the user named shows that name
    Given a job "abends" the user made from the template abfuhr
    When the page shows the skill
    Then the job's title is "abends"

  @step3
  Scenario: LG-16 A category's heading comes from Mira's list
    Given skills in the category "Haus und Geräte" and in a category "Garten" Mira does not know
    When the page shows the skills in English
    Then the headings are "Home and devices" and "Garten"

  @step3
  Scenario: LG-17 The card names the languages and a partial translation
    Given a skill in German whose SKILL.en.md gives only the description
    When the page shows the skill
    Then its card names German and English and says the English translation is partial

  @step3
  Scenario: LG-18 A language Mira does not speak gives the skill's own texts
    When the page reads the skills with lang fr
    Then every skill's texts are its own

  @step4
  Scenario: LG-19 The fields' descriptions follow the turn
    Given a skill with a target and a SKILL.en.md that translates its fields
    When a turn in English starts a thread of it
    Then the model reads the fields' descriptions in English

  @step4
  Scenario: LG-20 An agent runs in the turn's language
    Given a skill's agent with English instructions in SKILL.en.md
    When a turn in English calls the agent
    Then the agent gets the English instructions

  @step4
  Scenario: LG-21 A Starlark tool is described in the turn's language
    Given a Starlark tool with an English description in SKILL.en.md
    When a turn in English lists the tools
    Then the tool is described in English

  @step4
  Scenario: LG-22 A job runs in the house's language and names it
    Given the house last spoke English
    When the job abfuhr runs
    Then its instruction has the English guide and the English task
    And its rules ask for spoken and details in English

  @step4
  Scenario: LG-23 A job for a person runs in that person's language
    Given a per-person job and Anna last spoke German, Ben English
    When the job runs for both
    Then Anna's run is in German and Ben's in English

  @step5
  Scenario: LG-24 Mira's tool descriptions follow the turn
    Given Mira started while the house last spoke German
    When a turn in English lists the tools
    Then Mira's own tools are described in English

  @step5
  Scenario: LG-25 A tool's result follows the turn
    Given Mira started in German
    When a turn in English calls a tool whose result has a text of Mira's
    Then the text is in English

  @step5
  Scenario: LG-26 Without a turn the house's language holds
    Given the house last spoke English
    When an assessment of a task runs without a turn
    Then Mira's texts for the model are in English

  @step5
  Scenario: LG-27 Staying in one language changes nothing
    Given the house speaks only German
    When two turns follow each other
    Then the tools and the prompt's beginning are the same in both

  @step6
  Scenario: LG-28 A day is given as an identifier
    When a tool gets the day "+1", "2026-12-15" or "mon"
    Then it reads tomorrow, the 15th of December and the next Monday

  @step6
  Scenario: LG-29 A word where an identifier belongs is an error naming the forms
    When a tool gets the day "morgen"
    Then its error names the forms it takes

  @step6
  Scenario: LG-30 A field's yes is an identifier
    Given the alarm's field light and termin-absagen's field all
    Then each takes "yes" by its enum, and the code reads only "yes" as yes
    And "ja" is refused by the thread naming the values

  @step6
  Scenario: LG-31 The yes is read in the turn's language
    Given a critical action waits for a yes
    When a turn in English answers "yes"
    Then the action runs
    And a turn in English answering "ja" does not run it

  @step6
  Scenario: LG-32 Every language Mira speaks has a yes list
    Given the languages Mira speaks
    Then each has a list of words for a plain yes

  @step6
  Scenario: LG-33 The flight script returns identifiers and times
    Given a flight that has landed
    When the skill flug asks for its status
    Then stand is "landed" and the arrival a time "+0 19:49"
    And no German word is in the script's answer
    And its action is one of the identifiers track, status or forget

  @step6
  Scenario: LG-44 An automation's text input is translated
    Given a skill automation whose input message is a sentence in SKILL.md
    And SKILL.en.md translates automations.nachts.inputs.message
    When Mira loads the skill
    Then the automation's English input is the translation's and its other inputs stay
    And a translation of an input that is no text is a problem of the skill

  @step6
  Scenario: LG-45 A skill automation is made with its texts in Mira's language
    Given Mira's language for Home Assistant is English and the skill translates the automation's alias and message
    When Mira makes the skill's automation
    Then its alias and its input message are English

  @step6
  Scenario: LG-34 A watch blueprint names the label by its id
    Given Mira's watch blueprints
    Then none names a label by a name, only by its id

  @step7
  Scenario: LG-35 A skill automation is made in the server language
    Given the server language is English and a skill with an English alias in SKILL.en.md
    When Mira makes the skill's automation
    Then its alias and description are English

  @step7
  Scenario: LG-36 What exists is not rewritten
    Given the skill's automation exists with a German alias
    And the server language is now English
    When Mira starts
    Then the alias stays German

  @step7
  Scenario: LG-37 A problem comes with a title and a text in the server language
    Given the server language is English and a skill misses a required setting
    When the integration reads the status
    Then the problem has an English title and an English text

  @step7
  Scenario: LG-38 The integration shows a problem with a title as it comes
    Given a problem with title and text
    When the integration makes its repair
    Then the repair shows the title and the text and nothing of its own

  @step7
  Scenario: LG-39 A problem without a title keeps today's repair
    Given an older service sends a problem without a title
    When the integration makes its repair
    Then it shows today's repair of that kind

  @step8
  Scenario: LG-40 A skill bound to another country is marked
    Given HA's country is AT and the skill ferien says countries DE
    When the page shows the skill in German
    Then its card says "nur für Deutschland" and it can be switched on

  @step8
  Scenario: LG-41 A skill of the house's country is not marked
    Given HA's country is DE and the skill ferien says countries DE
    Then its card says nothing about a country

  @step8
  Scenario: LG-42 A wrong country code is a problem
    Given a skill says countries "Germany"
    When Mira loads the skill
    Then the skill does not start and its problem names the code

  @step8
  Scenario: LG-43 Without a country no skill is marked
    Given Mira cannot read HA's country
    Then no skill is marked and a log line says so

  @step11
  Scenario: LG-46 Every link into the guide names a key both guides have
    Given the keys the page links to and the chapter of every bundled skill
    Then each is the key of exactly one heading in the German and in the English guide
    And no two headings of a guide share a key

  @step11
  Scenario: LG-47 A skill's chapter is shown with the title of the guide the page shows
    Given the skill kochen with chapter cooking
    When the page asks for the skills in Italian
    Then the skill's chapter is cooking with the title of the English guide's heading
    And a chapter in a skill's translation is left out with a log line, and the skill runs
