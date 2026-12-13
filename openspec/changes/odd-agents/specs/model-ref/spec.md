# Delta for model-ref

<!-- [[model-ref]] · [[odd-role-workers]] · [proposal](../../proposal.md) · Gherkin: [model-ref.feature](model-ref.feature) -->

`ModelConfig` gains a structured `Roles` map (yaml `roles`) as the primary model knob for the
[[odd-role-workers]]. Phase resolution now falls back through the phase's role before
`default`. A config without roles stays byte-identical. All requirements: sub-slice **3a**.

| Requirement | Delta | Sub-slice |
|-------------|-------|-----------|
| Structured ModelConfig fields | MODIFIED | 3a |
| Clone deep-copies structured models | MODIFIED | 3a |
| Phase resolution emits FullID | MODIFIED | 3a |
| Roles back-compat round trip | ADDED | 3a |

## ADDED Requirements

### Requirement: Roles back-compat round trip

A config whose `models` has no `roles` key MUST load and re-save byte-identical, and saving
MUST NOT emit a `roles` key while `Roles` is empty. `Roles` entries MUST use the same
scalar/mapping unmarshal and scalar-on-empty marshal rules as other `ModelRef` values.

#### Scenario: Phase-only config round-trips byte-identical

```gherkin
@happy
Scenario: Phase-only config round-trips byte-identical
  Given a config.yaml with models.default and models.phases but no models.roles
  When it is loaded and saved again without edits
  Then the saved bytes are identical to the original
  And no "roles" key is written
```

#### Scenario: Role legacy scalar round-trips

```gherkin
@edge
Scenario: Role legacy scalar round-trips
  Given a config.yaml with models.roles.writer set to the scalar "opus"
  When it is loaded and saved again without edits
  Then models.roles.writer is still the scalar "opus"
```

#### Scenario: Loading roles never rewrites phases

```gherkin
@security @error
Scenario: Loading roles never rewrites phases
  Given a config.yaml with models.roles and models.phases set
  When it is loaded and saved again without edits
  Then the saver MUST NOT add, change or delete any models.phases entry
```

## MODIFIED Requirements

### Requirement: Structured ModelConfig fields

`ModelConfig` MUST hold `Default ModelRef`, `Leader ModelRef`, `Phases map[string]ModelRef`
and `Roles map[string]ModelRef` (yaml `roles`, omitted when empty), replacing the previous
flat-string fields.
(Previously: `ModelConfig` held only Default, Leader and Phases.)

#### Scenario: ModelConfig carries structured refs

```gherkin
Scenario: ModelConfig carries structured refs
  Given a ModelConfig built in memory
  When a provider-qualified ref is assigned to Default, Leader, a Phases entry and a Roles entry
  Then each field holds a ModelRef preserving its provider and model
```

#### Scenario: Empty Roles map is not serialized

```gherkin
@security @edge
Scenario: Empty Roles map is not serialized
  Given a ModelConfig with Default set and an empty Roles map
  When it is marshalled to YAML
  Then the output MUST NOT contain a "roles" key
```

### Requirement: Clone deep-copies structured models

`config.Clone` MUST deep-copy the new `ModelConfig`, including the `Phases` and `Roles`
`map[string]ModelRef` fields, so a clone round-trips equal to the original.
(Previously: only the `Phases` map was deep-copied.)

#### Scenario: Clone round-trip equality

```gherkin
Scenario: Clone round-trip equality
  Given a config with structured Default, Leader, Phases and Roles entries
  When the config is cloned
  Then the clone equals the original and shares no Phases or Roles map backing
```

#### Scenario: Editing a cloned role leaves the original intact

```gherkin
@security @edge
Scenario: Editing a cloned role leaves the original intact
  Given a cloned config
  When the clone's models.roles.writer is changed
  Then the original's models.roles.writer MUST NOT change
```

### Requirement: Phase resolution emits FullID

`ResolvePhaseModels` MUST resolve each phase as `phases[p]` → `roles[role(p)]` → `default`,
where `roles[role(p)]` is the raw role entry (no anchor-phase fallback) and an entry with an
empty `Model` is skipped. It MUST yield `PhaseModel.Model == ref.FullID()` when the resolved
ref has a provider, and the bare alias when it does not. The phase-order iteration and
omit-when-empty logic MUST remain unchanged, so a config without roles resolves exactly as
before. `NormalizeModel` MUST be retained for `Validate` (offline advisory) and MUST NOT be used
in the resolution path.
(Previously: each phase resolved `phases[p]` → `default`.)

#### Scenario: Resolution emits FullID when provider is present

```gherkin
Scenario: Resolution emits FullID when provider is present
  Given a phase ref with provider "opencode" and model "deepseek-v4-pro"
  When ResolvePhaseModels runs
  Then that phase's Model equals "opencode/deepseek-v4-pro"
```

#### Scenario: Resolution emits the bare alias when no provider

```gherkin
@edge
Scenario: Resolution emits the bare alias when no provider
  Given a phase ref with empty provider and model "opus"
  When ResolvePhaseModels runs
  Then that phase's Model equals "opus"
```

#### Scenario: Unset phase falls back to its role

```gherkin
Scenario: Unset phase falls back to its role
  Given models.phases.spec unset, models.roles.writer "anthropic/claude-sonnet-5" and a different default
  When ResolvePhaseModels runs
  Then spec resolves to "anthropic/claude-sonnet-5"
```

#### Scenario: Explicit phase beats its role

```gherkin
@edge
Scenario: Explicit phase beats its role
  Given models.phases.design "anthropic/claude-opus-5" and models.roles.writer "anthropic/claude-sonnet-5"
  When ResolvePhaseModels runs
  Then design resolves to "anthropic/claude-opus-5"
```

#### Scenario: Anchor phase never leaks into sibling phases

```gherkin
@security @edge
Scenario: Anchor phase never leaks into sibling phases
  Given roles unset, models.phases.apply "x/apply-model" and models.default "x/default-model"
  When ResolvePhaseModels runs
  Then spec resolves to "x/default-model"
  And it MUST NOT resolve to "x/apply-model"
```
