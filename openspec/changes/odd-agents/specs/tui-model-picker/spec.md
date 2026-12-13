# Delta for tui-model-picker

<!-- [[tui-model-picker]] · [[odd-role-workers]] · [[model-ref]] · [proposal](../../proposal.md) · Gherkin: [tui-model-picker.feature](tui-model-picker.feature) -->

The Models tab shows the three role rows always, legacy phase rows only when configured, and
never deletes phase entries the user did not touch. The picker, free-form, Esc, cache-warning,
leader-row and sorted-list requirements are unchanged and apply to role rows too. Save-path
worker emission lives in [[odd-role-workers]] (3b). Rows: sub-slice **3c**.

| Requirement | Delta | Sub-slice |
|-------------|-------|-----------|
| Role rows always shown | ADDED | 3c |
| Legacy phase rows only when configured | ADDED | 3c |
| Untouched legacy values are preserved | MODIFIED | 3c |

## ADDED Requirements

### Requirement: Role rows always shown

For every agent the tab MUST render, after the Default row, one row per role in `RoleOrder`
(explorer, writer, verifier), seeded from `cfg.Models.Roles`. Picking or free-forming a role
row MUST set `cfg.Models.Roles[role]` on save; clearing a role row the user edited MUST delete
that role key. The Leader row stays OpenCode-only.

#### Scenario: Three role rows render

```gherkin
Scenario: Three role rows render
  Given a claude project with no models configured
  When the Models tab renders
  Then rows Default, Explorer, Writer, Verifier are shown in that order
  And no Leader row is shown
```

#### Scenario: Picking a role row writes the role

```gherkin
Scenario: Picking a role row writes the role
  Given the Writer row focused
  When the user picks provider "anthropic" and model "claude-sonnet-5" and saves
  Then cfg.Models.Roles["writer"] is that ref
```

#### Scenario: Clearing a role row deletes the role entry

```gherkin
@edge
Scenario: Clearing a role row deletes the role entry
  Given the Verifier row with a value
  When the user free-forms it to empty, confirms, and saves
  Then the verifier key is absent from cfg.Models.Roles
```

#### Scenario: Editing a role row never touches phases

```gherkin
@security @edge
Scenario: Editing a role row never touches phases
  Given models.phases.apply is configured
  When the user edits the Writer row and saves
  Then cfg.Models.Phases["apply"] MUST NOT change
```

### Requirement: Legacy phase rows only when configured

A phase row MUST be shown only when `cfg.Models.Phases` held a non-empty model or base_url for
that phase when the tab loaded; phase rows follow the role rows in `PhaseOrder`. A phase row
shown at load MUST stay shown for the session even if cleared. Hidden phases MUST NOT be
written or deleted on save.

#### Scenario: Configured phases appear as rows

```gherkin
Scenario: Configured phases appear as rows
  Given models.phases.design and models.phases.judge configured
  When the Models tab renders
  Then rows for design and judge appear after the role rows
  And no row appears for any other phase
```

#### Scenario: Phase-free config shows no phase rows

```gherkin
@edge
Scenario: Phase-free config shows no phase rows
  Given models.phases empty
  When the Models tab renders
  Then no phase row is shown
```

#### Scenario: Hidden phase is never written

```gherkin
@security @error
Scenario: Hidden phase is never written
  Given models.phases.spec unset at load
  When the user edits role rows and saves
  Then the save MUST NOT add a models.phases.spec entry
```

## MODIFIED Requirements

### Requirement: Untouched legacy values are preserved

A row the user does not re-pick or edit MUST be written back to config verbatim from its seeded
`ModelRef`, including a legacy bare alias (`Provider==""`). A provider MUST NEVER be guessed for
an untouched value. Clearing deletes only the entry of the row the user cleared; a phase or
role entry the user did not touch MUST NOT be deleted, and a config with no roles saved
without role edits MUST round-trip byte-identical.
(Previously: preservation covered Default, Leader and phase rows; no roles, no
untouched-entry deletion guard.)

#### Scenario: Untouched legacy ModelRef preserved verbatim

```gherkin
Scenario: Untouched legacy ModelRef preserved verbatim
  Given a row seeded from config with a legacy bare alias (Provider empty)
  When the user navigates without re-picking or editing that row and saves
  Then applyToConfig writes that row's ModelRef verbatim (provider stays empty)
```

#### Scenario: Clearing a phase row deletes the phase entry

```gherkin
@edge
Scenario: Clearing a phase row deletes the phase entry
  Given a phase row with a value
  When the user free-forms it to empty, confirms, and saves
  Then the phase key is absent from cfg.Models.Phases
```

#### Scenario: Save without edits is byte-identical

```gherkin
@edge
Scenario: Save without edits is byte-identical
  Given a config.yaml with models.phases and no models.roles
  When the user opens the Models tab and saves without edits
  Then config.yaml is byte-identical and has no "roles" key
```

#### Scenario: Untouched phase entries are never deleted

```gherkin
@security @error
Scenario: Untouched phase entries are never deleted
  Given models.phases set for all nine phases
  When the user edits only the Explorer row and saves
  Then every models.phases entry MUST NOT be deleted or changed
```
