Feature: Claude phase subagents (odd-agents delta)
  Phase agents derive their model through roles; CLAUDE.md lists workers.

  Scenario: Init writes an agent file per resolvable phase
    Given a claude project with models.default set and models.phases.spec set
    When the user runs "archon init --agent claude"
    Then ".claude/agents/archon-<phase>.md" exists for every phase ResolvePhaseModels returns
    And ".claude/agents/archon-judge.md" is written when judge resolves

  @edge
  Scenario: A phase with no resolvable model is omitted
    Given a claude project with models.default and all models.phases empty except models.phases.spec
    When the user runs "archon init --agent claude"
    Then ".claude/agents/archon-spec.md" is written
    And no agent file is written for any phase ResolvePhaseModels omits

  Scenario: Roles-only config derives phase models
    Given a claude project with only models.roles.writer "anthropic/claude-sonnet-5"
    When the user runs "archon init --agent claude"
    Then ".claude/agents/archon-design.md" frontmatter "model" equals "claude-sonnet-5"
    And no file is written for explore, verify or judge

  @security @edge
  Scenario: Phase-only config keeps phase files byte-identical
    Given a claude project with models.phases set and no models.roles
    When init writes the claude agents
    Then every archon-<phase>.md MUST NOT differ from the output before roles existed

  Scenario: Judge defaults to the verify model
    Given models.phases.verify resolves to "claude-opus-4-8" and --model-judge is omitted
    When init writes the claude agents
    Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-4-8"
    And the model value contains no "/" provider prefix

  @edge
  Scenario: Judge falls back to the verifier role
    Given models.phases.judge is empty and models.roles.verifier is "anthropic/claude-opus-5"
    When init writes the claude agents
    Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-5"

  @edge
  Scenario: Judge falls back to the default model
    Given models.phases.judge and models.roles.verifier are empty and models.default is provider "anthropic" model "claude-opus-4-8"
    When init writes the claude agents
    Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-4-8"

  @edge
  Scenario: Re-init regenerates archon-judge idempotently
    Given a claude project already initialized with archon-judge.md
    When the user runs "archon init --agent claude" again with the same configuration
    Then ".claude/agents/archon-judge.md" is byte-identical to the previous run

  @security @edge
  Scenario: Explicit judge phase is never overridden by the role
    Given models.phases.judge "anthropic/claude-sonnet-5" and models.roles.verifier "anthropic/claude-opus-5"
    When init writes the claude agents
    Then archon-judge.md frontmatter "model" MUST NOT equal "claude-opus-5"

  Scenario: CLAUDE.md Phase Models includes the judge row
    Given a claude project where judge resolves to "claude-opus-4-8"
    When init writes CLAUDE.md
    Then its "Phase Models" block lists "judge" with model "claude-opus-4-8"
    And the block still names the "archon-<phase>" subagents as the binding

  Scenario: CLAUDE.md lists the workers
    Given a claude project where every role resolves
    When init writes CLAUDE.md
    Then it lists archon-explorer, archon-writer and archon-verifier with their models

  @security @edge
  Scenario: Workers never replace the phase gate
    Given a claude project with roles and phases resolved
    When init writes CLAUDE.md
    Then Rule 3 still names "archon-<phase>" as the SDD delegation target
    And it MUST NOT name a worker as an SDD phase target
