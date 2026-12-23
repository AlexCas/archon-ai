Feature: Playwright gate after the judge review (odd-review delta)
  The Playwright gate runs after the single judge review, not after judgment-day.

  # Requirement: Playwright execution after verify and judge
  @happy
  Scenario: Playwright gate runs after the judge review passes
    Given playwright.enabled is true
    And the single archon-judge review has passed for the change
    When the judge phase evaluates gates
    Then the Playwright suite is executed
    And a failing scenario produces a fail verdict that enters the re-apply loop

  @security @edge
  Scenario: judgment-day pass does not open the Playwright gate
    Given playwright.enabled is true and only judgment-day reported pass
    When the judge phase evaluates gates
    Then the system MUST NOT treat the judge review as passed
