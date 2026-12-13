Feature: ODD routing front door (slice 2 delta)
  Size is decided by an explicit resume test; large work defaults to the feature route,
  with SDD kept for in-flight state.yaml changes, explicit requests and high-risk work.

  @edge
  Scenario: File count does not decide size
    Given a well-understood rename touching many files with no behavior change
    When the leader classifies the work
    Then the classification cites understanding, risk and resumability
    And file count is not the stated reason

  @error @security
  Scenario: High-risk work is never classified small
    Given an authorized change to permission or security handling
    When the leader classifies the work
    Then it MUST NOT classify the work as small

  @happy
  Scenario: Failing resume test classifies work large
    Given understood, low-risk work whose plan could not be finished from the request plus git diff
    When the leader applies the resume test
    Then the work is classified large

  @happy
  Scenario: Passing resume test allows small
    Given an understood, low-risk typo fix finishable from the request plus git diff
    When the leader applies the resume test
    Then the work is classified small

  @happy
  Scenario: Small work runs inline
    Given authorized work classified small
    When the leader routes it
    Then it is done inline without SDD phases or state.yaml

  @happy
  Scenario: Large work takes the feature route
    Given authorized, non-high-risk work classified large with no existing change
    When the leader routes it
    Then it creates openspec/changes/{name}/feature.md and no state.yaml

  @edge
  Scenario: In-flight or requested SDD stays on SDD
    Given large work whose change has a state.yaml, or the user asked for SDD
    When the leader routes it
    Then the existing SDD flow and its gates apply
    And fast is not selected unless the user explicitly asked for it

  @security @error
  Scenario: High-risk large work stays on SDD
    Given authorized large work changing permission handling
    When the leader routes it
    Then it MUST NOT take the feature route
    And the SDD route with its gates applies
