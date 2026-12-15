Feature: TUI model picker (odd-agents delta)
  Role rows always shown, legacy phase rows only when configured, no silent deletion.

  Scenario: Three role rows render
    Given a claude project with no models configured
    When the Models tab renders
    Then rows Default, Explorer, Writer, Verifier are shown in that order
    And no Leader row is shown

  Scenario: Picking a role row writes the role
    Given the Writer row focused
    When the user picks provider "anthropic" and model "claude-sonnet-5" and saves
    Then cfg.Models.Roles["writer"] is that ref

  @edge
  Scenario: Clearing a role row deletes the role entry
    Given the Verifier row with a value
    When the user free-forms it to empty, confirms, and saves
    Then the verifier key is absent from cfg.Models.Roles

  @security @edge
  Scenario: Editing a role row never touches phases
    Given models.phases.apply is configured
    When the user edits the Writer row and saves
    Then cfg.Models.Phases["apply"] MUST NOT change

  Scenario: Configured phases appear as rows
    Given models.phases.design and models.phases.judge configured
    When the Models tab renders
    Then rows for design and judge appear after the role rows
    And no row appears for any other phase

  @edge
  Scenario: Phase-free config shows no phase rows
    Given models.phases empty
    When the Models tab renders
    Then no phase row is shown

  @security @error
  Scenario: Hidden phase is never written
    Given models.phases.spec unset at load
    When the user edits role rows and saves
    Then the save MUST NOT add a models.phases.spec entry

  Scenario: Untouched legacy ModelRef preserved verbatim
    Given a row seeded from config with a legacy bare alias (Provider empty)
    When the user navigates without re-picking or editing that row and saves
    Then applyToConfig writes that row's ModelRef verbatim (provider stays empty)

  @edge
  Scenario: Clearing a phase row deletes the phase entry
    Given a phase row with a value
    When the user free-forms it to empty, confirms, and saves
    Then the phase key is absent from cfg.Models.Phases

  @edge
  Scenario: Save without edits is byte-identical
    Given a config.yaml with models.phases and no models.roles
    When the user opens the Models tab and saves without edits
    Then config.yaml is byte-identical and has no "roles" key

  @security @error
  Scenario: Untouched phase entries are never deleted
    Given models.phases set for all nine phases
    When the user edits only the Explorer row and saves
    Then every models.phases entry MUST NOT be deleted or changed
