Feature: Preflight and fast-track entry scoped to the SDD route
  The preflight applies only once odd-routing sends work to SDD, and the fast
  track is entered only on explicit user request.

  @happy
  Scenario: Fast track is resolved alongside full and bugfix
    Given a change whose state.yaml has track set to fast
    When harness-workflow builds the transition table
    Then the sequence is governed by harness-fast-track
    And propose, design, tasks, and judge are not reachable

  @error @security
  Scenario: Fast is never silently auto-selected
    Given sdd-explore classifies a change's size as small
    And the user has not explicitly requested the fast track
    When the orchestrator prepares the track decision
    Then the orchestrator MUST NOT set or suggest track fast

  @happy
  Scenario: Standard default is applied silently
    Given a fresh SDD session with no deviation signal
    When the orchestrator begins an SDD phase
    Then the standard preflight default is applied without asking a preflight question
    And no multi-group preflight questionnaire is shown

  @edge
  Scenario: Large estimate triggers a scoped deviation question
    Given a change whose estimate exceeds the 800-line review budget
    When the orchestrator prepares the PR strategy
    Then it surfaces a single scoped question about adjusting the budget or slicing
    And it does not re-run the full preflight ceremony

  @edge
  Scenario: Trivially small change suggests a single PR
    Given a trivially small change well under the review budget
    When the orchestrator prepares the PR strategy
    Then it may suggest a single PR instead of a chain
    And it asks at most one scoped question

  @edge @security
  Scenario: Inline work skips the preflight
    Given odd-routing classified authorized work as small
    When the leader runs it inline
    Then the orchestrator MUST NOT apply the preflight or ask a preflight question
