Feature: Check Website Status
  As a developer or system administrator
  I want to check the HTTP status of one or more websites from the command line
  So that I can quickly determine if a site is up, down, or experiencing issues

  Background:
    Given the CLI binary "webstatus" is available
    And a mock HTTP server is running

  @smoke @scenario1
  Scenario: Check a live, reachable website (HTTP 200)
    Given the endpoint "/ok" returns status 200
    When the user runs the command "webstatus <mock-url>/ok"
    Then the output should contain "✅"
    And the output should contain "200 OK"
    And the exit code should be 0

  @redirect @scenario2
  Scenario: Check a website that returns a redirect (HTTP 301)
    Given the endpoint "/redirect" returns status 301
    When the user runs the command "webstatus <mock-url>/redirect"
    Then the output should contain "↪️"
    And the output should contain "301 Moved Permanently"
    And the exit code should be 0

  @redirect @follow @scenario11
  Scenario: Follow redirects when --follow-redirects flag is used
    Given the endpoint "/redirect" redirects to "/ok" with status 301
    And the endpoint "/ok" returns status 200
    When the user runs the command "webstatus --follow-redirects <mock-url>/redirect"
    Then the output should contain "✅"
    And the output should contain "200 OK"
    And the exit code should be 0

  @error @scenario3
  Scenario Outline: Check a website that returns a client error (<status>)
    Given the endpoint "/client-error" returns status <status>
    When the user runs the command "webstatus <mock-url>/client-error"
    Then the output should contain "⚠️"
    And the output should contain "<status> <text>"
    And the exit code should be 1

    Examples:
      | status | text              |
      | 404    | Not Found         |
      | 429    | Too Many Requests |

  @error @scenario4
  Scenario Outline: Check a website that returns a server error (<status>)
    Given the endpoint "/server-error" returns status <status>
    When the user runs the command "webstatus <mock-url>/server-error"
    Then the output should contain "❌"
    And the output should contain "<status> <text>"
    And the exit code should be 1

    Examples:
      | status | text                  |
      | 500    | Internal Server Error |
      | 503    | Service Unavailable   |

  @network @scenario5
  Scenario: Check an unreachable or non-existent website (connection failure)
    Given the mock server is stopped
    When the user runs the command "webstatus <stopped-mock-url>/down"
    Then the output should contain "UNREACHABLE (connection failed)"
    And the exit code should be 2

  @multi @scenario6
  Scenario: Check multiple websites in one command
    Given the endpoint "/ok" returns status 200
    And the endpoint "/missing" returns status 404
    And the endpoint "/down" is unreachable
    When the user runs the command "webstatus <mock-url>/ok <mock-url>/missing <unreachable-url>"
    Then the output should contain 3 status lines
    And the exit code should be 2

  @timeout @scenario7
  Scenario: Check with a custom --timeout flag (request exceeds timeout)
    Given the endpoint "/slow" delays for 2 seconds and returns status 200
    When the user runs the command "webstatus --timeout 1 <mock-url>/slow"
    Then the output should contain "TIMEOUT (exceeded 1s)"
    And the exit code should be 2

  @verbose @scenario8
  Scenario: Display response time when --verbose flag is used
    Given the endpoint "/ok" returns status 200
    When the user runs the command "webstatus --verbose <mock-url>/ok"
    Then the output should contain "200 OK"
    And the output should contain "ms)"
    And the exit code should be 0

  @input @scenario9
  Scenario Outline: Invalid URL input (<value>)
    When the user runs the command "webstatus <value>"
    Then the output should contain "❌ Error: '<value>' is not a valid URL"
    And the output should contain "Usage: webstatus"
    And the exit code should be 3

    Examples:
      | value             |
      | not-a-valid-url   |
      | ftp://example.com |

  @usage @scenario10
  Scenario: No arguments provided (display usage help)
    When the user runs the command "webstatus"
    Then the output should contain "Usage: webstatus"
    And the exit code should be 3
