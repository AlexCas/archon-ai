# Delta for harness-update

<!-- [[harness-update]] · [[odd-review]] · [proposal](../../proposal.md) · Gherkin: [harness-update.feature](harness-update.feature) -->

Sub-slice 4b (moves to 4c with the config if 4b exceeds 800 lines). `archon update`
preserves the optional `review:` section (D8).

## MODIFIED Requirements

### Requirement: Skill refresh preserves user config and template

`archon update` MUST refresh installed skills from the embedded set. It MUST NOT modify
the orchestrator template (`CLAUDE.md`/`AGENTS.md`). It MUST preserve `models`,
`playwright`, `mutation_testing`, `judge`, `review`, `created_at`, and `agent` in
`.archon/config.yaml`; it MAY update only `harness_version`, `skill_count`, and
`skill_inventory`. An absent `review` section MUST stay absent.
(Previously: `review` was not in the preserved list.)

#### Scenario: Update refreshes skills without touching template or user config

```gherkin
Scenario: Update refreshes skills without touching template or user config
  Given an initialized project with a customized "CLAUDE.md" and user config values
  When the user runs "archon update"
  Then the installed skills are refreshed from the embedded set
  And "CLAUDE.md" is left unchanged
  And "models", "playwright", "mutation_testing", "judge", "review", "created_at", and "agent" are preserved
  And only "harness_version", "skill_count", and "skill_inventory" may change
```

#### Scenario: Update keeps added review patterns

```gherkin
@security @edge
Scenario: Update keeps added review patterns
  Given .archon/config.yaml with review patterns adding "billing/**" to Data
  When the user runs "archon update"
  Then the review section holds the same patterns after the update
  And the system MUST NOT drop or reset any review pattern
```

#### Scenario: Absent review section stays absent

```gherkin
@edge
Scenario: Absent review section stays absent
  Given .archon/config.yaml without a review section
  When the user runs "archon update"
  Then no review section is written
```
