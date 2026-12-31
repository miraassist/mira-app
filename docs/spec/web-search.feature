Feature: An own SearXNG server as the source of the web search (docs/spec/web-search.md)

  With an address set, web_search asks SearXNG first; Bing and DuckDuckGo stay behind it.

  # --- The search ---------------------------------------------------------------------------------------------

  @step2
  Scenario: SX-01 With an address, SearXNG is asked and Bing is not
    Given the address of a SearXNG server is set
    When the model calls web_search
    Then SearXNG gets one request for JSON with the query and Mira's language as the header Accept-Language
    And the model gets its first five hits with title, address and snippet
    And Bing gets no request

  @step2
  Scenario: SX-02 Without an address everything stays as it is
    Given no address is set
    When the model calls web_search
    Then Bing is asked first

  @step2
  Scenario: SX-03 SearXNG cannot be reached
    Given nothing listens at the address
    When the model calls web_search
    Then the model gets Bing's hits
    And a log line names the address and the error

  @step2
  Scenario: SX-04 SearXNG refuses the request
    Given SearXNG answers 403, 429 or 500
    When the model calls web_search
    Then SearXNG is asked once and the model gets Bing's hits
    And a log line names the address and the status

  @step2
  Scenario: SX-05 The answer is not SearXNG's
    Given the address answers with a web page, or with JSON without a list of results
    When the model calls web_search
    Then the model gets Bing's hits
    And a log line has the start of the answer

  @step2
  Scenario: SX-06 No hits count as no answer
    Given SearXNG answers with no results and names two search engines that did not answer
    When the model calls web_search
    Then the model gets Bing's hits
    And a log line names the two search engines

  @step2
  Scenario: SX-07 One odd hit does not spoil the others
    Given among the hits one has no address, one has a number as its title and one has no snippet
    When the model calls web_search
    Then the first two are left out with a log line
    And the one without a snippet is there

  @step2
  Scenario: SX-08 Pages in the home network stay closed
    Given SearXNG runs in the home network and its first hit is an address in the home network
    When the model calls web_search and then web_page with that address
    Then the search brings the hits
    And neither the page start nor web_page reads that address

  @step2
  Scenario: SX-09 The switch in Home Assistant keeps the address
    Given the address is set
    When the integration switches the web search off and on again
    Then in between there is no web_search
    And afterwards SearXNG is asked again

  @step2
  Scenario: SX-10 A turn broken off asks nobody else
    Given SearXNG has the request and has not answered
    When the turn is broken off
    Then the search ends and Bing gets no request

  @step2
  Scenario: SX-11 No source answers
    Given SearXNG, Bing and DuckDuckGo all fail
    When the model calls web_search
    Then the tool says that it could not look it up and not to guess from memory

  # --- The page -----------------------------------------------------------------------------------------------

  @step3
  Scenario: SX-20 An address that works is saved
    Given a SearXNG server that brings hits
    When its address is entered on the page
    Then mira.yaml has it under searxng
    And the page shows it and that a restart is needed

  @step3
  Scenario: SX-21 SearXNG that gives no JSON is not saved
    Given SearXNG answers the try with 403
    When its address is entered on the page
    Then the page says to add json to the formats in settings.yml
    And mira.yaml is unchanged

  @step3
  Scenario: SX-22 Every other failed try names its reason and saves nothing
    Given an address where nothing answers, one that answers 429, one that is no SearXNG and one without hits
    When each is entered on the page
    Then the page says the reason of each
    And mira.yaml is unchanged

  @step3
  Scenario: SX-23 What is no usable address is refused without a request
    Given "searxng", "ftp://192.168.1.20" and an address with a user name and password
    When each is entered on the page
    Then the page refuses it, no request is sent and mira.yaml is unchanged

  @step3
  Scenario: SX-24 The end of the address is tidied, its path is kept
    Given SearXNG runs under the path /searxng
    When its address is entered with /search or a slash at the end
    Then the address up to /searxng is saved

  @step3
  Scenario: SX-25 Removing the address
    Given the address is set
    When it is removed on the page
    Then searxng is gone from mira.yaml
    And after the restart Bing is asked first
