# model-ref Specification

<!-- [[model-ref]] · [[odd-role-workers]] · Gherkin: [model-ref.feature](model-ref.feature) -->

## Purpose

`ModelConfig` gains a structured `Roles` map (yaml `roles`) as the primary model knob for the
[[odd-role-workers]]. Phase resolution now falls back through the phase's role before
`default`. A config without roles stays byte-identical.

## Requirements

| # | Requirement | Strength |
|---|-------------|----------|
| 1 | Structured ModelConfig fields | MUST |
| 2 | Clone deep-copies structured models | MUST |
| 3 | Phase resolution emits FullID | MUST |
| 4 | Roles back-compat round trip | MUST |

## Added Requirements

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

## Modified Requirements

### Requirement: Structured ModelConfig fields

`ModelConfig` MUST hold `Default ModelRef`, `Leader ModelRef`, `Phases map[string]ModelRef`
and `Roles map[string]ModelRef` (yaml `roles`, omitted when empty), replacing the previous
flat-string fields.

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

### Requirement: ModelRef FullID resolution

`ModelRef{Provider, Model, Effort}` MUST expose `FullID() string`. With a non-empty `Provider`
and a bare `Model`, `FullID()` MUST return `"<provider>/<model>"`. When `Model` already
contains a `/` (already-slashed ids for non-opencode providers), `FullID()` MUST return it
as-is and MUST NOT double-prefix. When `Provider` is empty, `FullID()` MUST return the bare
`Model` with no leading slash (advisory-only state).

#### Scenario: FullID joins provider and bare model

```gherkin
Scenario: FullID joins provider and bare model
  Given a ModelRef with provider "anthropic" and model "claude-sonnet-4-6"
  When FullID() is called
  Then it returns "anthropic/claude-sonnet-4-6"
```

#### Scenario: FullID for opencode bare key

```gherkin
Scenario: FullID for opencode bare key
  Given a ModelRef with provider "opencode" and model "deepseek-v4-pro"
  When FullID() is called
  Then it returns "opencode/deepseek-v4-pro"
```

#### Scenario: FullID never double-prefixes an already-slashed id

```gherkin
@edge
Scenario: FullID never double-prefixes an already-slashed id
  Given a ModelRef with provider "openrouter" and model "xai/grok-4"
  When FullID() is called
  Then it returns "xai/grok-4"
```

#### Scenario: FullID with empty provider returns the bare model

```gherkin
@edge
Scenario: FullID with empty provider returns the bare model
  Given a ModelRef with empty provider and model "opus"
  When FullID() is called
  Then it returns "opus" with no leading slash
```

### Requirement: Back-compat YAML unmarshalling

`ModelRef.UnmarshalYAML` MUST accept a legacy scalar node: `"a/b"` decodes to
`{Provider:"a", Model:"b"}`, and a bare `"x"` decodes to `{Provider:"", Model:"x"}` —
it MUST NOT guess a provider for a bare alias. A mapping node MUST decode the structured
`{provider, model, effort}` form.

#### Scenario: Legacy slashed scalar splits into provider and model

```gherkin
Scenario: Legacy slashed scalar splits into provider and model
  Given a YAML scalar "anthropic/claude-sonnet-4-20250514"
  When it is unmarshalled into a ModelRef
  Then provider is "anthropic" and model is "claude-sonnet-4-20250514"
```

#### Scenario: Legacy bare alias keeps an empty provider

```gherkin
@edge
Scenario: Legacy bare alias keeps an empty provider
  Given a YAML scalar "opus"
  When it is unmarshalled into a ModelRef
  Then provider is empty and model is "opus"
```

#### Scenario: Mapping node decodes the structured form

```gherkin
Scenario: Mapping node decodes the structured form
  Given a YAML mapping with provider "opencode" and model "deepseek-v4-pro"
  When it is unmarshalled into a ModelRef
  Then provider is "opencode", model is "deepseek-v4-pro"
```

### Requirement: Scalar-on-empty YAML marshalling

`ModelRef.MarshalYAML` MUST emit a SCALAR equal to the bare `Model` when `Provider == ""` and
`Effort == ""`, and a mapping otherwise. As a consequence, an existing flat-string
`config.yaml` MUST load and re-save byte-identical until the user re-picks a model.

#### Scenario: Flat-string config round-trips byte-identical

```gherkin
@happy
Scenario: Flat-string config round-trips byte-identical
  Given a config.yaml whose models use legacy flat strings
  When it is loaded and saved again without edits
  Then the saved bytes are identical to the original
```

#### Scenario: Bare alias re-saves as the same scalar

```gherkin
Scenario: Bare alias re-saves as the same scalar
  Given a ModelRef with empty provider, model "opus" and empty effort
  When it is marshalled to YAML
  Then it emits the scalar "opus" not a mapping
```
