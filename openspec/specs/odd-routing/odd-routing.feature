Feature: ODD routing front door
  The generated leader prompt authorizes first, asks only for genuine decisions,
  classifies size by understanding/risk/resumability, runs small work inline, sends
  large work down the SDD route, and delegates only for a named reason.

  @happy @security
  Scenario: Read-only request never writes
    Given the user asks "Revisa este PR"
    When the leader handles the request
    Then it answers with findings only
    And it MUST NOT write files, commit, or start an SDD phase

  @happy
  Scenario: Change request is authorized
    Given the user explicitly asks to fix a typo in README.md
    When the leader handles the request
    Then the request is treated as authorizing that change

  @error @security
  Scenario: Destructive action requires a decision
    Given an authorized change that would delete a tracked directory
    When the leader reaches that step
    Then it reports "Needs your decision" and waits
    And it MUST NOT perform the deletion without the user's answer

  @edge
  Scenario: Routine step is not asked
    Given an authorized small edit
    When the leader runs the existing test suite
    Then it does not ask the user for permission to run it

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
  Scenario: Small work runs inline
    Given authorized work classified small
    When the leader routes it
    Then it is done inline without SDD phases or state.yaml

  @happy
  Scenario: Large work takes the SDD route
    Given authorized work classified large
    When the leader routes it
    Then the existing SDD flow and its gates apply
    And fast is not selected unless the user explicitly asked for it

  @happy
  Scenario: Delegation states its reason
    Given the leader needs an independent check of finished work
    When it delegates
    Then the handoff names "Independent verifier" as the reason

  @edge @security
  Scenario: Unnamed delegation stays inline
    Given no named reason applies to a step
    When the leader decides how to run it
    Then it MUST NOT delegate the step

  @happy
  Scenario: Chat translates public states
    Given a Spanish-speaking user and a pending scope decision
    When the leader reports status in chat
    Then it uses the Spanish equivalent of "Needs your decision"

  @error
  Scenario: Unknown state label is not emitted
    Given rendered CLAUDE.md
    When its public states are read
    Then they are exactly Working, Checking, Ready, Needs your decision

  @happy
  Scenario: Both harnesses render the ODD front door
    Given archon init renders CLAUDE.md and AGENTS.md
    When both are read
    Then each contains the authorization, decision, routing, delegation and state prose
    And neither mandates running archon route

  @edge
  Scenario: Archive-ordering lines survive init
    Given archon init is run with default config
    When the rendered CLAUDE.md and AGENTS.md are read
    Then both contain the single-PR and Feature Branch Chain archive-ordering lines
