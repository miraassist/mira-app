# Scenarios of docs/spec/characters.md. Every scenario has a number (CR-01, …); the Go or Python test that checks it
# carries the number in its name (TestCR01_…, test_cr01_…). @stepN is the step of the spec that builds it.

Feature: CR Characters

  @step1
  Scenario: CR-01 Characters are read from mira.yaml
    Given a config with the characters billy and robo, each with a name and a persona
    When the config is loaded
    Then both are there with their id, name and persona

  @step1
  Scenario: CR-02 A wrong character is refused
    Given a duplicate id, an id with a space or upper-case letters, the id "mira", an empty name, a name Mira or another
    character has, or a persona of 4,001 characters
    When the config is checked
    Then it is refused with the field named

  @step1
  Scenario: CR-03 The page edits the characters in mira.yaml, and it holds at once
    When a character is added, renamed and removed on Mira's page
    Then mira.yaml has the change and nothing else changed, and the running configuration has it without a restart

  @step2
  Scenario: CR-04 A turn of a character speaks with its persona instead of the house's
    Given the house's persona and Billy's
    When a turn comes with character "billy"
    Then layer 1 of its prefix has Mira's own instructions and Billy's persona, not the house's

  @step2
  Scenario: CR-05 A turn without a character is Mira
    When a turn comes without character, from Telegram, or from the conversation API without it
    Then layer 1 has the house's persona

  @step2
  Scenario: CR-06 A character the config does not have is answered as Mira, with a trace
    When a turn comes with character "gone"
    Then it is answered with the house's persona and the log names "gone" and the device

  @step2
  Scenario: CR-07 The status lists the characters
    When the status is read
    Then it has characters with id and name, and no persona

  @step3
  Scenario: CR-08 The integration offers an agent per character
    Given the status lists billy and robo
    When the integration reads it
    Then Home Assistant has the agents Mira, Billy and Robo; after robo is removed, only Mira and Billy

  @step3
  Scenario: CR-09 A character's agent sends its id with each turn
    When Billy's agent handles a turn
    Then the request to the service has character "billy"; Mira's agent sends none

  @step3
  Scenario: CR-10 Older partners keep working
    Given an older service whose status has no characters, and an older integration that sends no character
    Then the integration has only Mira's agent, and the service answers every turn as Mira

  @step4
  Scenario: CR-11 Where a character stands comes from the satellite's pipeline
    Given the living room's satellite on the pipeline "Billy" whose agent is Billy's, the kitchen's on "preferred"
    When Mira reads the selects and the pipeline list
    Then Billy stands in the living room and Mira in the kitchen

  @step4
  Scenario: CR-12 A changed select is the signal
    When the living room's select changes to Mira's pipeline
    Then the pipeline list is read once and the places change, without reading anything else

  # CR-13 (each character's layer 1 names the others) is retired: decision 5 changed, 2026-11-29.

  @step4
  Scenario: CR-14 Speculation takes the satellite's character and is dropped when the turn names another
    Given the living room's satellite stands for Billy
    When a speculative run starts there and the turn arrives with character "billy", and again with none
    Then the first run's rounds are taken, the second's are not, with a log line naming both

  @step5
  Scenario: CR-15 What is said unasked is worded by the satellite's character
    Given a reminder spoken at the living room's satellite, which stands for Billy
    Then notify.compose words it with Billy's persona

  @step5
  Scenario: CR-16 Reading the places fails: worded as Mira, with a trace
    Given the pipeline list cannot be read
    Then an announcement is worded as Mira and the log has the error

  @step1
  Scenario: CR-17 A character's model must be one of the models
    Given billy with model "lite" and robo with model "gone", where models has main and lite
    When the config is checked
    Then robo's model is refused with the field named, billy's is taken

  @step2
  Scenario: CR-18 A turn of a character runs with its model
    Given billy with model "lite" and robo without a model
    When a turn of each comes
    Then billy's rounds go to lite and robo's to main

  @step4
  Scenario: CR-19 Speculation runs with the model of the satellite's character
    Given the living room's satellite stands for billy, whose model is lite
    When a speculative run starts there
    Then its rounds go to lite

  @step1
  Scenario: CR-20 Mira is a character of her own: her persona and her voice agent's model
    When Mira's persona and model are saved on the page
    Then mira.yaml has prompt.persona and agents' conversation.voice model, the running configuration has both at once
    And a model that models does not have is refused, and saving no model removes the line and empty parents only

  @step3
  Scenario: CR-21 The integration's options edit every character, Mira first
    Given Mira and Billy
    When the options' menu "Characters" is opened and Billy's persona is changed
    Then it shows a section for Mira (persona, model) and one for Billy (name, persona, model), and the service has the change

  @step9
  Scenario: CR-22 The code names no one
    When layer 1 is built for Mira and for a character, in German and English, and the tasks' judge asks its model
    Then none of them says "Du bist Mira" or "You are Mira", and the rules to act are there

  @step9
  Scenario: CR-23 An empty persona is the starting text
    Given prompt.persona empty
    When a turn is built and the page and the options read the persona
    Then layer 1 has "Du bist Mira, die Sprachassistentin dieses Haushalts." and the section persona carries it as its default

  @step9
  Scenario: CR-24 A new character starts with its template and a paragraph on the others
    Given Mira standing in the kitchen and the bathroom, and Martha standing nowhere
    When the starting text for "Billy" with the template "kumpel" is asked for
    Then it begins with the template naming Billy, then "Außer dir gibt es noch Mira (Bad, Küche) und Martha (an keinem Satelliten)" and the sentence on what they all know

  @step9
  Scenario: CR-25 Without others or without a template
    When the starting text is asked for without other characters, and with no template
    Then the paragraph names only Mira, and without a template the text is the paragraph alone

  @step10
  Scenario: CR-26 The switch is read from mira.yaml, on when absent
    Given billy with device_control false and robo without it
    When the config is loaded
    Then billy does not control the house and robo does

  @step10
  Scenario: CR-27 A character without device control gets nothing of Home Assistant's house
    Given billy without device control
    When a turn of billy is built while Home Assistant's description of the house is there, and again while it is missing
    Then its request has none of Home Assistant's tools, no house and no music section, Mira's own tools are there, and it is not refused
    And a call of one of Home Assistant's tools is an unknown tool, while Mira's turn has them all

  @step10
  Scenario: CR-28 The integration's options switch it
    When Billy's "Haus steuern" is switched off in the options' menu "Characters"
    Then the service gets billy with device_control false; switched on again, without the field

  @step11
  Scenario: CR-29 A character names its Telegram bot
    Given the character lisa with telegram_bot the config entry of the bot "Lisa"
    Then the config is accepted and the status lists lisa with that telegram_bot
    And a second character with the same telegram_bot is refused with the field named

  @step11
  Scenario: CR-30 The page offers Home Assistant's Telegram bots
    Given Home Assistant has the Telegram bots "Mira" and "Lisa" (config entries of telegram_bot)
    When the tab "Characters" opens
    Then a character's Telegram bot is chosen from "Mira" and "Lisa" by title, or none, and the entry's id is written

  @step11
  Scenario: CR-31 A bot Home Assistant does not have is logged
    Given the character lisa with a telegram_bot that is no config entry of telegram_bot in Home Assistant
    When the service starts, or the config changes
    Then a log line names lisa and the bot

  @step12
  Scenario: CR-32 A message to a character's bot is that character's turn
    Given the person anna has her chat with Mira's bot among her channels
    And Lisa's bot (set at lisa) allows the same chat id
    When anna writes to Lisa's bot
    Then the turn goes with character lisa, person anna and the conversation Lisa's bot's notify entity for the chat
    And the reply goes through that notify entity

  @step12
  Scenario: CR-33 Two bots with the same chat id do not overwrite each other
    Given anna's chat id is allowed in Mira's bot and Lisa's bot
    When anna writes to Mira's bot and then to Lisa's bot
    Then the first turn has no character and Mira's bot's notify entity, the second lisa and Lisa's bot's

  @step12
  Scenario: CR-34 A chat not allowed in the event's bot runs no turn
    Given a telegram_text event from Lisa's bot for a chat id it has no subentry for
    Then no turn is sent and a log line names the bot and the chat
