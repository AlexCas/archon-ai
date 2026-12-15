Feature: ODD named delegation reasons (odd-agents delta)
  Each named reason names the worker that receives the delegation.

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
  Scenario: Rendered table names a worker per reason
    Given archon init renders CLAUDE.md and AGENTS.md
    When the named-reason table is read
    Then Exploration names archon-explorer, Independent verifier names archon-verifier
    And Parallel writers and Context backstop name archon-writer

  @security @error
  Scenario: Write work is never sent to a read-only worker
    Given a task that edits source files
    When the leader delegates it
    Then it MUST NOT delegate it to archon-explorer or archon-verifier

  @edge
  Scenario: SDD phases keep their phase agents
    Given a change with an existing state.yaml
    When the leader runs its next phase
    Then it delegates to "archon-<phase>" as Rule 3 states
