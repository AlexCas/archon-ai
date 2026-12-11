Feature: Leader wiring no longer mandates archon route
  The generated leader prompt no longer requires running archon route before
  acting; the router stays available as an optional helper.

  @happy
  Scenario: Rendered leader prompt does not mandate archon route
    Given archon init is run with default config
    When the generated CLAUDE.md and AGENTS.md are read
    Then neither contains a rule requiring archon route before delegating a phase
    And the archon route command still resolves phases when invoked directly
