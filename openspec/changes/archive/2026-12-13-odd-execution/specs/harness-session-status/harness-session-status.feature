Feature: Session status resume file (slice 2 delta)
  SESSION_STATUS.md serves both routes: SDD format unchanged, a thin feature-route pointer
  that keeps Active change, route-neutral recovery, and archive on either route's close.

  Scenario: File updated on a phase transition
    Given an active change in the spec phase
    When the orchestrator advances to the design phase
    Then "SESSION_STATUS.md" at the repo root reflects phase "design"
    And it lists the completed phases with timestamps

  @happy
  Scenario: Feature-route pointer keeps Active change
    Given a feature-route change "my-feature" with next step T2
    When the leader writes "SESSION_STATUS.md"
    Then it names Active change "my-feature", route "feature", the feature document path, branch and next step
    And archon route change discovery resolves "my-feature" from it

  @security @error
  Scenario: Pointer never names a path outside the change folder
    Given a feature-route pointer whose document path is "../../etc/feature.md"
    When the leader resumes from it
    Then it MUST NOT read a document outside openspec/changes/{active-change}/

  Scenario: Resuming after an unexpected close
    Given a "SESSION_STATUS.md" left at the repo root from a previous session
    When a new session starts
    Then the orchestrator reads it before evaluating any phase transition

  @happy
  Scenario: Recovery hook output is route-neutral
    Given a "SESSION_STATUS.md" at the project root
    When the SessionStart hook runs
    Then its header does not contain "SDD"
    And it instructs reading any named feature document and reconciling with git status and git diff

  @edge
  Scenario: Hook prints nothing without a status file
    Given no "SESSION_STATUS.md" at the project root
    When the SessionStart hook runs
    Then it exits zero with no output

  @security
  Scenario: Hook never executes status contents
    Given a "SESSION_STATUS.md" containing "$(rm -rf ~)"
    When the SessionStart hook runs
    Then it prints the text verbatim
    And it MUST NOT evaluate or execute the file contents

  Scenario: Session status archived with the feature
    Given a completed change being archived in openspec mode
    When sdd-archive runs
    Then "SESSION_STATUS.md" is moved into the archived change folder
    And no "SESSION_STATUS.md" remains at the repo root

  @happy
  Scenario: Feature-route close archives the pointer
    Given a feature-route change "my-feature" with every task done
    When the closing commit moves the folder to the archive
    Then "SESSION_STATUS.md" is inside the archived folder
    And no "SESSION_STATUS.md" remains at the repo root

  @security @error
  Scenario: Another change's status is not archived
    Given "SESSION_STATUS.md" names Active change "other-change"
    When "my-feature" is closed
    Then the file MUST NOT be moved into the "my-feature" archive folder
