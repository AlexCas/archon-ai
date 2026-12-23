# harness-update Specification

## Purpose

Provide a safe, version-aware `archon update` that refreshes installed skills from the
embedded set and the files archon generates in the project, without discarding user edits
or resetting user config.

## Requirements

### Requirement: Skill refresh preserves user config

`archon update` MUST refresh installed skills from the embedded set. It MUST preserve `models`,
`playwright`, `mutation_testing`, `judge`, `review`, `created_at`, and `agent` in
`.archon/config.yaml`; it MAY update only `harness_version`, `skill_count`, and
`skill_inventory`. An absent `review` section MUST stay absent.

#### Scenario: Update refreshes skills without touching user edits or config

```gherkin
Scenario: Update refreshes skills without touching user edits or config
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

### Requirement: Generated project files are refreshed without discarding edits

The orchestrator file (`CLAUDE.md`/`AGENTS.md`) MUST end with a marker holding the SHA-256
of the content above it. `archon update` MUST refresh that file when the marker matches, and
MUST create it when absent. When the marker is missing or does not match, it MUST keep the
file and say so, unless `--template` is passed; `--template` MUST first save the previous
file under an unused backup name.

For claude projects, update MUST refresh the archon-owned agent files and hook scripts and
merge the hook registration into `settings.json`, preserving user content. For opencode
projects, it MUST refresh the archon-owned worker prompts and MUST only add missing archon
entries to `opencode.json`, never changing existing ones. All of these MUST be planned before
the first write, so invalid JSON fails with nothing written. Copy-mode projects and an
`--agent` override that differs from the configured agent MUST skip this step.
(Previously: update never touched generated project files.)

#### Scenario: Update refreshes a generated orchestrator file

```gherkin
@happy
Scenario: Update refreshes a generated orchestrator file
  Given a project whose "CLAUDE.md" is an unedited render from an older archon
  When the user runs "archon update"
  Then "CLAUDE.md" equals the current render
```

#### Scenario: Update keeps a customized orchestrator file

```gherkin
@edge
Scenario: Update keeps a customized orchestrator file
  Given a project whose "CLAUDE.md" was edited or has no generated marker
  When the user runs "archon update"
  Then "CLAUDE.md" is left unchanged
  And the output says it was kept and names "archon update --template"
```

#### Scenario: Template flag replaces a customized file after a backup

```gherkin
@happy
Scenario: Template flag replaces a customized file after a backup
  Given a project whose "CLAUDE.md" was edited
  When the user runs "archon update --template"
  Then the previous file is saved under an unused "CLAUDE.md.bak" name
  And "CLAUDE.md" is replaced by the current render
```

#### Scenario: Update refreshes Claude agents and hooks

```gherkin
@happy
Scenario: Update refreshes Claude agents and hooks
  Given a claude project with an outdated "archon-judge.md" and a missing hook script
  When the user runs "archon update"
  Then both are written from the current binary
  And user-defined agents and other "settings.json" keys are preserved
```

#### Scenario: Update never changes existing opencode entries

```gherkin
@edge
Scenario: Update never changes existing opencode entries
  Given an opencode project whose "opencode.json" lacks "archon-verifier" and has a hand-edited "archon-apply"
  When the user runs "archon update"
  Then "archon-verifier" is added
  And "archon-apply" is left unchanged
```

#### Scenario: Invalid settings file writes nothing

```gherkin
@error
Scenario: Invalid settings file writes nothing
  Given a claude project whose "settings.json" is not valid JSON
  When the user runs "archon update"
  Then the command fails
  And nothing is written
```

### Requirement: Version-gap classification

`archon update` MUST compute the gap between embedded and installed skills, classifying
each skill as added, changed, or orphaned (installed but no longer embedded). When no
gaps exist and the generated project files are current or kept, it MUST report "already up to date" and write nothing.

#### Scenario: Update classifies the version gap

```gherkin
Scenario: Update classifies the version gap
  Given installed skills differing from the embedded set
  When the user runs "archon update"
  Then each skill is classified as added, changed, or orphaned
  And the classification is reported to the user
```

#### Scenario: Content change with unchanged version is detected

```gherkin
Scenario: Content change with unchanged version is detected
  Given an installed skill whose SKILL.md content differs from the embedded one but the version string is identical
  When the user runs "archon update --check"
  Then the skill is reported as changed
```

#### Scenario: No gaps reports already up to date

```gherkin
@edge
Scenario: No gaps reports already up to date
  Given installed skills matching the embedded set
  When the user runs "archon update"
  Then the command reports "already up to date"
  And nothing is written
```

### Requirement: Dry-run check flag

`archon update --check` MUST report the diff (added, changed, orphaned, and stale generated
project files) and MUST write NOTHING.

#### Scenario: Check reports the diff without writing

```gherkin
Scenario: Check reports the diff without writing
  Given installed skills differing from the embedded set
  When the user runs "archon update --check"
  Then the added, changed, and orphaned skills are reported
  And no files are written
```

### Requirement: Opt-in orphan pruning

`archon update --prune` MUST remove orphaned skills. Without `--prune`, orphaned skills
MUST be reported but kept.

#### Scenario: Prune removes orphaned skills

```gherkin
Scenario: Prune removes orphaned skills
  Given an installed skill that is no longer embedded
  When the user runs "archon update --prune"
  Then the orphaned skill is removed
```

#### Scenario: Orphans are kept without prune

```gherkin
@edge
Scenario: Orphans are kept without prune
  Given an installed skill that is no longer embedded
  When the user runs "archon update"
  Then the orphaned skill is reported
  And the orphaned skill is kept
```

### Requirement: Copy-mode warning and machine-wide scope

When a project's installed skill path is a real directory rather than a symlink
(copy-mode), `archon update` MUST emit a WARNING that the project needs its own update
and MUST NOT auto re-link. The output SHOULD make clear that refreshing the shared
machine-wide skills directory affects all symlinked projects.

#### Scenario: Copy-mode install warns without re-linking

```gherkin
@edge
Scenario: Copy-mode install warns without re-linking
  Given a project whose installed skill path is a real directory, not a symlink
  When the user runs "archon update"
  Then a warning is emitted that the project needs its own update
  And the skill path is not re-linked automatically
```

#### Scenario: Output states machine-wide scope

```gherkin
Scenario: Output states machine-wide scope
  Given a symlinked project
  When the user runs "archon update"
  Then the output makes clear the refresh affects all symlinked projects
```

### Requirement: Update error handling

If `.archon/config.yaml` is missing (e.g. running update before any init), `archon
update` MUST report an actionable error and write nothing.

#### Scenario: Update before init reports an actionable error

```gherkin
@error
Scenario: Update before init reports an actionable error
  Given a project with no ".archon/config.yaml"
  When the user runs "archon update"
  Then an actionable error is reported telling the user to run init first
  And nothing is written
```
