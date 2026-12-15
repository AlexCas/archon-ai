Feature: Update preserves review config (odd-review delta)
  archon update keeps the optional review section.

  # Requirement: Skill refresh preserves user config and template
  Scenario: Update refreshes skills without touching template or user config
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
