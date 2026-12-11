Feature: Bugfix track gates scoped to the SDD route
  The bugfix track and its Human Review Gate apply only once odd-routing sends a
  bug to the SDD route; small bugs are fixed inline.

  @happy
  Scenario: Human Review Gate fires once after the scoped spec
    Given a bugfix change on the SDD route producing a scoped spec
    When the spec phase completes
    Then the Human Review Gate fires for the scoped spec
    And it does not fire again before apply

  @error @security
  Scenario: Archive is blocked until verify is recorded
    Given a bugfix change with apply completed but verify not recorded
    When the orchestrator requests archive
    Then the transition MUST NOT be allowed
    And the response names verify as the required next phase

  @edge
  Scenario: Small bug is fixed inline
    Given an authorized bug fix classified small by odd-routing
    When the leader handles it
    Then it is fixed inline without a bugfix track or state.yaml
