Feature: harness-judge content-tier raise and judgment-day deprecation (odd-review delta)
  Step 0a consults archon review assess and may only raise the tier; judgment-day is deprecated in place.

  # Requirement: Computed Per-Change Risk Tier
  @happy
  Scenario: Substantial full-track change always requires judge
    Given a full-track change classified substantial by sdd-explore
    When harness-judge computes the risk tier at Step 0
    Then the tier requires the full single judge

  @edge
  Scenario: Small full-track change computes a skip-eligible tier
    Given a full-track change classified small by sdd-explore
    And archon review assess reports tier passive
    And judge.enabled is not explicitly false
    When harness-judge computes the risk tier at Step 0
    Then the tier is skip-eligible

  @happy
  Scenario: Content-high forces judge for a small change
    Given a full-track change classified small
    And archon review assess reports tier high
    When harness-judge runs Step 0a
    Then the tier requires the full single judge

  @security @error
  Scenario: Content tier never skips judge
    Given a full-track change classified substantial
    And archon review assess reports tier passive
    When harness-judge runs Step 0a
    Then the system MUST NOT skip or lighten the judge

  @security @error
  Scenario: Assess failure fails closed
    Given a full-track change classified small
    And archon review assess exits with an error
    When harness-judge runs Step 0a
    Then the tier MUST NOT be skip-eligible

  @edge
  Scenario: Explicit judge.enabled false still wins
    Given judge.enabled is false and archon review assess reports tier high
    When harness-judge runs Step 0
    Then the archon-judge subagent is not invoked

  # Requirement: judgment-day Deprecated
  @happy
  Scenario: SDD judge does not invoke judgment-day
    Given a full-track change reaching the SDD judge phase
    When harness-judge runs the single focused review
    Then judgment-day is not invoked
    And only the single archon-judge review is performed

  @happy
  Scenario: Deprecated skill points to archon review
    Given the embedded skills/judgment-day/SKILL.md
    When its body is read
    Then it opens with a deprecation notice naming "archon review"

  @security
  Scenario: Deprecated skill is never a gate
    Given a judgment-day run reported "pass"
    When the feature-route Close or the SDD judge checks for a verdict
    Then the system MUST NOT accept the judgment-day result as a review verdict
