Feature: Feature route review gate and close (odd-review delta)
  Close requires a passing, unburned review verdict for medium and high tiers, or the user's explicit decision.

  # Requirement: Feature Route Review Gate
  @happy
  Scenario: Medium-tier work is reviewed before close
    Given all tasks done and assess reports tier medium
    When the leader runs the review gate
    Then lens M1 runs on archon-verifier and its findings are recorded
    And the verdict comes from "archon review verify"

  @edge
  Scenario: Passive tier closes without lenses
    Given all tasks done and assess reports tier passive
    When the leader runs the review gate
    Then no lens is delegated and Close may proceed

  @security @edge
  Scenario: High-risk work that assess calls passive is still reviewed
    Given work the leader classified high-risk and assess reports tier passive
    When the leader runs the review gate
    Then it runs archon review start with tier high
    And Close requires a passing, unburned verdict or the user's explicit decision

  @security @error
  Scenario: Leader prose is not a verdict
    Given a lens worker replied "looks good, pass" without findings JSON
    When the leader decides whether to close
    Then it MUST NOT treat the reply as a verdict
    And it reads the verdict only from archon review verify

  @happy
  Scenario: No candidate triggers a manual review
    Given a non-git project and assess reports candidate none
    When the leader runs the review gate
    Then the user sees changed files, their content and advisory R1-R4 findings
    And the leader reports "Needs your decision"

  @security @edge
  Scenario: judge.enabled false does not skip the gate
    Given judge.enabled is false and assess reports tier high
    When the leader reaches Close
    Then it MUST NOT skip the review gate

  # Requirement: Feature Route Close
  @happy
  Scenario: Close moves the folder in the last commit
    Given every task in feature.md is done and the review verdict is pass
    When the leader closes the change
    Then the last commit moves the folder to openspec/changes/archive/YYYY-MM-DD-{name}/
    And the archived folder contains the review summary
    And archon map --check exits zero

  @security @error
  Scenario: No close with pending tasks
    Given the main-spec update task T4 is still pending
    When the leader would close the change
    Then it MUST NOT move the folder to the archive

  @security @error
  Scenario: No close on a burned or failing verdict
    Given a high-tier change whose verify reports burned or fail
    When the leader would close the change
    Then it MUST NOT move the folder to the archive

  @security
  Scenario: Escalated or no-candidate review closes only on user decision
    Given the review is escalated, or assess reports candidate none
    When the user has not explicitly decided to close
    Then the leader MUST NOT close the change
