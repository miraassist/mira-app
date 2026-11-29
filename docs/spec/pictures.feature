Feature: Pictures (docs/spec/pictures.md)

  @step1
  Scenario: DP-01 The model is told what draw_picture does
    Then draw_picture is offered with description, title and line, in German and English
    And its description says it shows on the satellite's screen or in the Telegram chat, takes about half a minute,
      comes by itself, wants the description in English, and is used only where a skill says so

  @step1
  Scenario: DP-02 The turn does not wait for the picture
    Given a voice turn at a satellite with a card action
    When the model calls draw_picture
    Then the tool answers before ai_task.generate_image returns
    And when it returns, the card action gets the picture's address (Home Assistant's address and the signed url) with the title and the line

  @step1
  Scenario: DP-03 No place for a picture
    Given a voice turn at a satellite without a card action
    When the model calls draw_picture
    Then the tool answers that there is no place for a picture here
    And ai_task.generate_image is not called

  @step1
  Scenario: DP-04 The preferred image entity is used
    When draw_picture draws
    Then ai_task.generate_image is called with task_name Mira and the description, without entity_id

  @step1
  Scenario: DP-05 No image generator makes a repair
    Given ai_task.generate_image fails with no_entity
    When draw_picture draws
    Then a log line names the error and a repair asks for an image generator in Home Assistant
    And nothing is shown and nothing is tried again

  @step1
  Scenario: DP-06 A failed drawing leaves a trace and is not repeated
    Given ai_task.generate_image fails with home_assistant_error
    When draw_picture draws
    Then a log line names the error and the start of the description
    And ai_task.generate_image was called once

  @step1
  Scenario: DP-07 An older picture does not replace a newer card
    Given two calls of draw_picture for the same satellite
    When the second picture is drawn and shown before the first
    Then the first picture is dropped with a log line
    And on Telegram both pictures are sent

  @step2
  Scenario: DP-08 A picture goes into the Telegram chat
    Given a turn on Telegram from the chat notify.telegram_anna
    When draw_picture draws
    Then telegram_bot.send_photo goes to notify.telegram_anna with the url (Home Assistant's address and the signed url) and the caption as plain text

  @step2
  Scenario: DP-09 A refused photo leaves a trace
    Given telegram_bot.send_photo fails
    When draw_picture has drawn
    Then a log line names the action, the chat and the error, and it is not tried again

  @step3
  Scenario: DP-10 Old pictures are deleted
    When the service starts and every 24 hours after
    Then ai_task.clear_images is called with days 1

  @step4
  Scenario: DP-11 The bedtime story comes with a picture
    Then the skill geschichte calls draw_picture before the story, with a title and a line, and goes on at once
