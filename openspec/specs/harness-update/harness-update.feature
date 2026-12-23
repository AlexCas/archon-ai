Feature: Safe version-aware skill update
  archon update refreshes installed skills and generated project files without
  discarding user edits or resetting user config.

  Background:
    Given an initialized project with installed skills

  # Requirement: Skill refresh preserves user config
  Scenario: Update refreshes skills without touching user edits or config
    Given an initialized project with a customized "CLAUDE.md" and user config values
    When the user runs "archon update"
    Then the installed skills are refreshed from the embedded set
    And "CLAUDE.md" is left unchanged
    And "models", "playwright", "mutation_testing", "judge", "review", "created_at", and "agent" are preserved
    And only "harness_version", "skill_count", and "skill_inventory" may change

  @security @edge
  Scenario: Update keeps added review patterns
    Given .archon/config.yaml with review patterns adding "billing/**" to Data
    When the user runs "archon update"
    Then the review section holds the same patterns after the update
    And the system MUST NOT drop or reset any review pattern

  @edge
  Scenario: Absent review section stays absent
    Given .archon/config.yaml without a review section
    When the user runs "archon update"
    Then no review section is written

  @happy
  Scenario: Update refreshes a generated orchestrator file
    Given a project whose "CLAUDE.md" is an unedited render from an older archon
    When the user runs "archon update"
    Then "CLAUDE.md" equals the current render

  @edge
  Scenario: Update keeps a customized orchestrator file
    Given a project whose "CLAUDE.md" was edited or has no generated marker
    When the user runs "archon update"
    Then "CLAUDE.md" is left unchanged
    And the output says it was kept and names "archon update --template"

  @happy
  Scenario: Template flag replaces a customized file after a backup
    Given a project whose "CLAUDE.md" was edited
    When the user runs "archon update --template"
    Then the previous file is saved under an unused "CLAUDE.md.bak" name
    And "CLAUDE.md" is replaced by the current render

  @happy
  Scenario: Update refreshes Claude agents and hooks
    Given a claude project with an outdated "archon-judge.md" and a missing hook script
    When the user runs "archon update"
    Then both are written from the current binary
    And user-defined agents and other "settings.json" keys are preserved

  @edge
  Scenario: Update never changes existing opencode entries
    Given an opencode project whose "opencode.json" lacks "archon-verifier" and has a hand-edited "archon-apply"
    When the user runs "archon update"
    Then "archon-verifier" is added
    And "archon-apply" is left unchanged

  @error
  Scenario: Invalid settings file writes nothing
    Given a claude project whose "settings.json" is not valid JSON
    When the user runs "archon update"
    Then the command fails
    And nothing is written

  @happy
  Scenario: Update classifies the version gap
    Given installed skills differing from the embedded set
    When the user runs "archon update"
    Then each skill is classified as added, changed, or orphaned
    And the classification is reported to the user

  @happy
  Scenario: Content change with unchanged version is detected
    Given an installed skill whose SKILL.md content differs from the embedded one but the version string is identical
    When the user runs "archon update --check"
    Then the skill is reported as changed

  @edge
  Scenario: No gaps reports already up to date
    Given installed skills matching the embedded set
    When the user runs "archon update"
    Then the command reports "already up to date"
    And nothing is written

  @happy
  Scenario: Check reports the diff without writing
    Given installed skills differing from the embedded set
    When the user runs "archon update --check"
    Then the added, changed, and orphaned skills are reported
    And no files are written

  @happy
  Scenario: Prune removes orphaned skills
    Given an installed skill that is no longer embedded
    When the user runs "archon update --prune"
    Then the orphaned skill is removed

  @edge
  Scenario: Orphans are kept without prune
    Given an installed skill that is no longer embedded
    When the user runs "archon update"
    Then the orphaned skill is reported
    And the orphaned skill is kept

  @edge
  Scenario: Copy-mode install warns without re-linking
    Given a project whose installed skill path is a real directory, not a symlink
    When the user runs "archon update"
    Then a warning is emitted that the project needs its own update
    And the skill path is not re-linked automatically

  @happy
  Scenario: Output states machine-wide scope
    Given a symlinked project
    When the user runs "archon update"
    Then the output makes clear the refresh affects all symlinked projects

  @error
  Scenario: Update before init reports an actionable error
    Given a project with no ".archon/config.yaml"
    When the user runs "archon update"
    Then an actionable error is reported telling the user to run init first
    And nothing is written
