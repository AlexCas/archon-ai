# Delta for opencode-phase-writers

<!-- [[opencode-phase-writers]] · [[odd-role-workers]] · [[model-ref]] · [proposal](../../proposal.md) · Gherkin: [opencode-phase-writers.feature](opencode-phase-writers.feature) -->

Role workers join the `opencode.json` merge beside the leader and the `archon-<phase>` agents.
Phase agents keep their fixed shape and `{file:./AGENTS.md}` prompt (unchanged requirement
"Fixed per-phase subagent shape"); their model now derives through the role. This delta also
corrects the stale "judge is never in PhaseOrder" wording: judge is emitted when it resolves.
All requirements: sub-slice **3b**.

| Requirement | Delta | Sub-slice |
|-------------|-------|-----------|
| Per-phase subagent emission | MODIFIED | 3b |
| Per-phase model is the resolved FullID | MODIFIED | 3b |
| Whole-merge no-op condition | MODIFIED | 3b |
| Deterministic output and preservation | MODIFIED | 3b |

## MODIFIED Requirements

### Requirement: Per-phase subagent emission

The writer MUST emit one subagent keyed `archon-<phase>` for each phase returned by
`config.ResolvePhaseModels(cfg.Models)` (chain `Phases[phase]`→`Roles[role(phase)]`→`Default`,
omit-when-empty), including `archon-judge` when judge resolves. A phase with no resolvable
model MUST NOT be written.
(Previously: chain `Phases[phase]`→`Default`, and the text claimed judge was never emitted.)

#### Scenario: Init writes a subagent per resolvable phase

```gherkin
Scenario: Init writes a subagent per resolvable phase
  Given an opencode project with models.default set and models.phases.spec set
  When the user runs "archon init --agent opencode"
  Then "opencode.json" has an "agent.archon-<phase>" for every phase ResolvePhaseModels returns
  And "agent.archon-judge" is written because judge resolves via default
```

#### Scenario: A phase with no resolvable model is omitted

```gherkin
@edge
Scenario: A phase with no resolvable model is omitted
  Given an opencode project with models.leader set but models.default, all models.phases and all models.roles empty
  When the user runs "archon init --agent opencode"
  Then no "agent.archon-<phase>" subagent is written
  And "agent.archon-leader" is written
```

#### Scenario: Leader model never feeds phase agents

```gherkin
@security @edge
Scenario: Leader model never feeds phase agents
  Given only models.leader is set
  When init writes the opencode agents
  Then no archon-<phase> or archon-<role> agent MUST be written with the leader model
```

### Requirement: Per-phase model is the resolved FullID

Each `archon-<phase>` subagent's `model` MUST equal the `PhaseModel.Model` (FullID) that
`ResolvePhaseModels` produces for that phase — identical to the value in the AGENTS.md advisory.
(Previously: same rule; the role fallback scenario is new.)

#### Scenario: Subagent model matches the resolved FullID

```gherkin
Scenario: Subagent model matches the resolved FullID
  Given models.phases.spec is provider "opencode" model "deepseek-v4-pro"
  When init writes the opencode agents
  Then "agent.archon-spec.model" equals "opencode/deepseek-v4-pro"
```

#### Scenario: Phase falls back to default model

```gherkin
@edge
Scenario: Phase falls back to default model
  Given models.phases.tasks and models.roles.writer are empty and models.default is provider "anthropic" model "claude-sonnet-4-6"
  When init writes the opencode agents
  Then "agent.archon-tasks.model" equals "anthropic/claude-sonnet-4-6"
```

#### Scenario: Phase falls back to its role model

```gherkin
@edge
Scenario: Phase falls back to its role model
  Given models.phases.tasks is empty and models.roles.writer is "opencode/deepseek-v4-pro"
  When init writes the opencode agents
  Then "agent.archon-tasks.model" equals "opencode/deepseek-v4-pro"
```

#### Scenario: Phase-only config keeps phase models unchanged

```gherkin
@security @edge
Scenario: Phase-only config keeps phase models unchanged
  Given models.phases set for every phase and no models.roles
  When init writes the opencode agents
  Then no "agent.archon-<phase>.model" MUST differ from the output before roles existed
```

### Requirement: Whole-merge no-op condition

The merge MUST be a no-op (no `opencode.json` or `.opencode/archon/` file created or modified)
when the leader FullID is empty AND `ResolvePhaseModels` and `ResolveRoleModels` both return
nothing, or when the agent is not opencode. Otherwise the leader (when its FullID is non-empty),
all resolvable phase subagents and all resolvable role workers are written.
(Previously: the condition considered only the leader and phases; no role workers.)

#### Scenario: Nothing configured writes nothing

```gherkin
@error
Scenario: Nothing configured writes nothing
  Given an opencode project with empty leader, empty default, all phases and all roles empty
  When the user runs "archon init --agent opencode"
  Then no "opencode.json" or ".opencode/archon/" file is created or modified
```

#### Scenario: Phases set but empty leader still writes subagents

```gherkin
@edge
Scenario: Phases set but empty leader still writes subagents
  Given an opencode project with empty leader and models.default set
  When the user runs "archon init --agent opencode"
  Then "opencode.json" is written with the resolvable phase subagents and role workers
  And no "agent.archon-leader" entry is written
```

#### Scenario: Non-opencode agent never writes opencode files

```gherkin
@security @error
Scenario: Non-opencode agent never writes opencode files
  Given a claude project with every role resolved
  When the user runs "archon init --agent claude"
  Then "opencode.json" and ".opencode/archon/" MUST NOT be created or modified
```

### Requirement: Deterministic output and preservation

The written `opencode.json` and `.opencode/archon/<role>.md` files MUST be deterministic and
idempotent (sorted map keys, fixed struct field order, trailing newline, atomic temp+rename)
and MUST preserve pre-existing top-level keys and user-defined agents; only `archon-leader`,
`archon-<phase>` and `archon-<role>` entries are set. Existing `archon-<phase>` entries for
phases that no longer resolve MUST NOT be deleted.
(Previously: only `archon-leader` and `archon-<phase>` entries were set; no prompt files.)

#### Scenario: Re-run is byte-identical and preserves user agents

```gherkin
@edge
Scenario: Re-run is byte-identical and preserves user agents
  Given an opencode.json with an unrelated user agent and archon agents already written
  When init runs again with the same configuration
  Then the resulting opencode.json and worker prompt files are byte-identical to the previous run
  And the pre-existing user agent and top-level keys are unchanged
```

#### Scenario: User agent with a worker-like name is untouched

```gherkin
@security @edge
Scenario: User agent with a worker-like name is untouched
  Given opencode.json has a user agent "my-explorer"
  When init writes the opencode agents
  Then "agent.my-explorer" MUST NOT be modified or removed
```
