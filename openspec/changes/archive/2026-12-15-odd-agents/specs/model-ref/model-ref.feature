Feature: ModelRef roles (odd-agents delta)
  ModelConfig gains Roles; phase resolution falls back through the phase's role.

  @happy
  Scenario: Phase-only config round-trips byte-identical
    Given a config.yaml with models.default and models.phases but no models.roles
    When it is loaded and saved again without edits
    Then the saved bytes are identical to the original
    And no "roles" key is written

  @edge
  Scenario: Role legacy scalar round-trips
    Given a config.yaml with models.roles.writer set to the scalar "opus"
    When it is loaded and saved again without edits
    Then models.roles.writer is still the scalar "opus"

  @security @error
  Scenario: Loading roles never rewrites phases
    Given a config.yaml with models.roles and models.phases set
    When it is loaded and saved again without edits
    Then the saver MUST NOT add, change or delete any models.phases entry

  Scenario: ModelConfig carries structured refs
    Given a ModelConfig built in memory
    When a provider-qualified ref is assigned to Default, Leader, a Phases entry and a Roles entry
    Then each field holds a ModelRef preserving its provider and model

  @security @edge
  Scenario: Empty Roles map is not serialized
    Given a ModelConfig with Default set and an empty Roles map
    When it is marshalled to YAML
    Then the output MUST NOT contain a "roles" key

  Scenario: Clone round-trip equality
    Given a config with structured Default, Leader, Phases and Roles entries
    When the config is cloned
    Then the clone equals the original and shares no Phases or Roles map backing

  @security @edge
  Scenario: Editing a cloned role leaves the original intact
    Given a cloned config
    When the clone's models.roles.writer is changed
    Then the original's models.roles.writer MUST NOT change

  Scenario: Resolution emits FullID when provider is present
    Given a phase ref with provider "opencode" and model "deepseek-v4-pro"
    When ResolvePhaseModels runs
    Then that phase's Model equals "opencode/deepseek-v4-pro"

  @edge
  Scenario: Resolution emits the bare alias when no provider
    Given a phase ref with empty provider and model "opus"
    When ResolvePhaseModels runs
    Then that phase's Model equals "opus"

  Scenario: Unset phase falls back to its role
    Given models.phases.spec unset, models.roles.writer "anthropic/claude-sonnet-5" and a different default
    When ResolvePhaseModels runs
    Then spec resolves to "anthropic/claude-sonnet-5"

  @edge
  Scenario: Explicit phase beats its role
    Given models.phases.design "anthropic/claude-opus-5" and models.roles.writer "anthropic/claude-sonnet-5"
    When ResolvePhaseModels runs
    Then design resolves to "anthropic/claude-opus-5"

  @security @edge
  Scenario: Anchor phase never leaks into sibling phases
    Given roles unset, models.phases.apply "x/apply-model" and models.default "x/default-model"
    When ResolvePhaseModels runs
    Then spec resolves to "x/default-model"
    And it MUST NOT resolve to "x/apply-model"
