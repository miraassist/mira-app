Feature: Weather: the forecast from Home Assistant (docs/spec/weather.md)

  @step1
  Scenario: WT-01 A day's forecast with its date and the weather now
    Given an exposed weather entity with a daily forecast in °C and mm
    When weather_forecast is asked for today and tomorrow
    Then each day comes with its weekday and date, marked today or tomorrow
    And its condition in words, low and high, precipitation and its probability
    And a line "Jetzt" with the condition and temperature of the entity's state
    And the tool belongs to the skill wetter and only reads

  @step1
  Scenario: WT-02 Wind only when it is notable, in any unit
    Given gusts of 15 m/s on one day, 8 m/s on another, and 35 mph at an entity in mph
    Then the gusts of 15 m/s and of 35 mph are named, those of 8 m/s are not

  @step1
  Scenario: WT-03 Day and night where there is no daily forecast
    Given an entity that offers only twice_daily and hourly, as the NWS does
    When weather_forecast is asked for a day
    Then it asks Home Assistant for twice_daily
    And the day comes with "tagsüber" and "nachts", each with its condition and temperature

  @step1
  Scenario: WT-04 Hour by hour, grouped, for at most two days
    Given an hourly forecast with rain from 14 to 17 o'clock and clouds before
    When weather_forecast is asked for today hourly
    Then the hours with the same condition come as one line with their span
    And hourly for three days is refused naming the bound of two days

  @step1
  Scenario: WT-05 A day beyond the forecast is said, not guessed
    When weather_forecast is asked for a day after the forecast's last day
    Then it answers that there is no forecast for that day and until which day it reaches

  @step1
  Scenario: WT-06 Which weather
    Given no exposed weather entity
    Then the error says that none is exposed and Home Assistant is not asked for a forecast
    Given two exposed weather entities
    Then without weather the error names both, and with the name of one that one is read

  @step1
  Scenario: WT-07 Days that cannot be read are refused
    When from is "irgendwann" or to lies before from
    Then the error names the input and Home Assistant is not asked

  @step1
  Scenario: WT-08 Home Assistant's errors name the entity and the form
    Given the entity is unavailable, offers no forecast, or Home Assistant refuses the action
    Then the error names the entity, the form asked for and Home Assistant's answer

  @step1
  Scenario: WT-09 An entry that cannot be read is left out with a trace
    Given a forecast with one entry without a readable datetime
    Then the other entries are written and a log line names the entity and the entry's start
    Given an answer that is no JSON of the expected shape
    Then the error names the entity and the start of the answer

  @step5
  Scenario: WT-10 The UV index of a day with its level, only when asked
    Given a daily forecast with a UV index of 5.6 on one day and 2.4 on another, and 0.6 in the entity's state
    When weather_forecast is asked with uv
    Then the days say at most 6 (high) with protection needed, and at most 2 (low) with none needed
    And the line "Jetzt" says 1 (low)
    And without uv no line names the UV index
    And of a day and its night only the day has it

  @step5
  Scenario: WT-11 From when until when protection is needed
    Given an hourly forecast whose UV index is 3 or more from 10 to 17 o'clock
    When weather_forecast is asked hourly with uv
    Then the day has one line with the highest value, its level and the hours from 10 to 17
    And today only the hours still to come count
    And when those are below 3 it says that no protection is needed

  @step5
  Scenario: WT-12 A weather without a UV index says so
    Given a forecast without uv_index
    When weather_forecast is asked with uv, per day or hourly
    Then the day says that the forecast has no UV index, and the rest of the day is written
