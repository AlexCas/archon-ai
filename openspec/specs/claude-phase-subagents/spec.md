# claude-phase-subagents Specification

<!-- [[claude-phase-subagents]] · [[odd-role-workers]] · [[model-ref]] · Gherkin: [claude-phase-subagents.feature](claude-phase-subagents.feature) -->

## Purpose

`archon-<phase>` agents stay emitted for the SDD route (until slice 5), but their model now
derives through the phase's role (see [[model-ref]]). The Phase Models block adds the workers.
The "Functional agent body" and "judge is a valid configurable phase" requirements are
unchanged. A phase-only config produces byte-identical phase files.

## Requirements

| # | Requirement | Strength |
|---|-------------|----------|
| 1 | Per-phase agent file emission | MUST |
| 2 | Judge model resolution mirrors verify | MUST |
| 3 | CLAUDE.md Phase Models lists judge | MUST |

## Modified Requirements

### Requirement: Per-phase agent file emission

The writer MUST write one file `.claude/agents/archon-<phase>.md` for each phase returned by
`config.ResolvePhaseModels(cfg.Models)` (chain `Phases[phase]`→`Roles[role(phase)]`→`Default`,
omit-when-empty). Because `judge` is part of `config.PhaseOrder`, a resolvable `judge` model
MUST produce `.claude/agents/archon-judge.md`. A phase with no resolvable model MUST NOT
produce a file. With no `roles` configured, every phase file MUST be byte-identical to the
output before roles existed.

#### Scenario: Init writes an agent file per resolvable phase

```gherkin
Scenario: Init writes an agent file per resolvable phase
  Given a claude project with models.default set and models.phases.spec set
  When the user runs "archon init --agent claude"
  Then ".claude/agents/archon-<phase>.md" exists for every phase ResolvePhaseModels returns
  And ".claude/agents/archon-judge.md" is written when judge resolves
```

#### Scenario: A phase with no resolvable model is omitted

```gherkin
@edge
Scenario: A phase with no resolvable model is omitted
  Given a claude project with models.default and all models.phases empty except models.phases.spec
  When the user runs "archon init --agent claude"
  Then ".claude/agents/archon-spec.md" is written
  And no agent file is written for any phase ResolvePhaseModels omits
```

#### Scenario: Roles-only config derives phase models

```gherkin
Scenario: Roles-only config derives phase models
  Given a claude project with only models.roles.writer "anthropic/claude-sonnet-5"
  When the user runs "archon init --agent claude"
  Then ".claude/agents/archon-design.md" frontmatter "model" equals "claude-sonnet-5"
  And no file is written for explore, verify or judge
```

#### Scenario: Phase-only config keeps phase files byte-identical

```gherkin
@security @edge
Scenario: Phase-only config keeps phase files byte-identical
  Given a claude project with models.phases set and no models.roles
  When init writes the claude agents
  Then every archon-<phase>.md MUST NOT differ from the output before roles existed
```

### Requirement: Functional agent body

Each `archon-<phase>.md` body MUST be a functional executor system prompt. For every
phase that HAS an `sdd-<phase>` skill, the body MUST instruct the executor to follow
`skills/sdd-<phase>/SKILL.md` and MUST NOT delegate. For `judge`, which has NO
`sdd-judge` skill, the body MUST instead be a thin wrapper describing a single focused
review: load the native `code-review` skill for the code-quality half (gate failures
scoped to its `correctness`-category findings), check the change's spec and design
compliance directly for the other half, and report one combined verdict back to
`harness-judge`. The judge body MUST NOT reference a non-existent
`skills/sdd-judge/SKILL.md`, MUST NOT invoke `judgment-day`, and MUST NOT carry the
generic "do not delegate; execute yourself" instruction. No body MUST be an empty stub.
(Previously: every body uniformly referenced `skills/sdd-<phase>/SKILL.md` with a "do
not delegate" instruction. Then: the judge body invoked `judgment-day` for a dual
review. Then: the judge body evaluated code quality with ad hoc criteria instead of
delegating to `code-review`.)

#### Scenario: Body points the executor at the phase skill

```gherkin
Scenario: Body points the executor at the phase skill
  Given a claude project with a resolvable model for the design phase
  When init writes the claude agents
  Then ".claude/agents/archon-design.md" body references "skills/sdd-design/SKILL.md"
  And the body is non-empty after the frontmatter
```

#### Scenario: Judge body delegates code quality to code-review

```gherkin
Scenario: Judge body delegates code quality to code-review
  Given a claude project with a resolvable model for the judge phase
  When init writes the claude agents
  Then ".claude/agents/archon-judge.md" body references "code-review"
  And the body references "correctness"
  And the body reports its verdict to "harness-judge"
  And the body does not invoke "judgment-day"
  And the body does not reference "skills/sdd-judge/SKILL.md"
```

### Requirement: Judge model resolution mirrors verify

`judge` MUST be a resolvable phase whose default model mirrors `verify`. The `--model-judge`
init flag MUST set `models.phases.judge`; when the flag is omitted it MUST default to verify's
configured flag value so judge resolves to the same model as verify. When
`models.phases.judge` is unset, `config.ResolvePhaseModels` MUST fall back to
`models.roles.verifier`, then `models.default` (omitting judge only when none yields a model),
identical to every other phase. The resolved judge model MUST appear in frontmatter as the
bare model id (no `<provider>/` prefix), matching the bare-id rule applied to all
`archon-<phase>.md` files.

#### Scenario: Judge defaults to the verify model

```gherkin
Scenario: Judge defaults to the verify model
  Given models.phases.verify resolves to "claude-opus-4-8" and --model-judge is omitted
  When init writes the claude agents
  Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-4-8"
  And the model value contains no "/" provider prefix
```

#### Scenario: Judge falls back to the verifier role

```gherkin
@edge
Scenario: Judge falls back to the verifier role
  Given models.phases.judge is empty and models.roles.verifier is "anthropic/claude-opus-5"
  When init writes the claude agents
  Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-5"
```

#### Scenario: Judge falls back to the default model

```gherkin
@edge
Scenario: Judge falls back to the default model
  Given models.phases.judge and models.roles.verifier are empty and models.default is provider "anthropic" model "claude-opus-4-8"
  When init writes the claude agents
  Then ".claude/agents/archon-judge.md" frontmatter "model" equals "claude-opus-4-8"
```

#### Scenario: Re-init regenerates archon-judge idempotently

```gherkin
@edge
Scenario: Re-init regenerates archon-judge idempotently
  Given a claude project already initialized with archon-judge.md
  When the user runs "archon init --agent claude" again with the same configuration
  Then ".claude/agents/archon-judge.md" is byte-identical to the previous run
```

#### Scenario: Explicit judge phase is never overridden by the role

```gherkin
@security @edge
Scenario: Explicit judge phase is never overridden by the role
  Given models.phases.judge "anthropic/claude-sonnet-5" and models.roles.verifier "anthropic/claude-opus-5"
  When init writes the claude agents
  Then archon-judge.md frontmatter "model" MUST NOT equal "claude-opus-5"
```

### Requirement: CLAUDE.md Phase Models lists judge

The generated `CLAUDE.md` "## Phase Models" block, derived from `config.PhaseOrder`, MUST
include a `judge` line showing the resolved judge model (e.g. `judge → claude-opus-4-8` when
judge mirrors verify). The block MUST keep naming the `archon-<phase>` subagents as the binding
hard gate. When any role resolves, `CLAUDE.md` MUST also render the Workers block defined in
[[odd-role-workers]], listing `archon-explorer`, `archon-writer`, `archon-verifier` with their
resolved models.

#### Scenario: CLAUDE.md Phase Models includes the judge row

```gherkin
Scenario: CLAUDE.md Phase Models includes the judge row
  Given a claude project where judge resolves to "claude-opus-4-8"
  When init writes CLAUDE.md
  Then its "Phase Models" block lists "judge" with model "claude-opus-4-8"
  And the block still names the "archon-<phase>" subagents as the binding
```

#### Scenario: CLAUDE.md lists the workers

```gherkin
Scenario: CLAUDE.md lists the workers
  Given a claude project where every role resolves
  When init writes CLAUDE.md
  Then it lists archon-explorer, archon-writer and archon-verifier with their models
```

#### Scenario: Workers never replace the phase gate

```gherkin
@security @edge
Scenario: Workers never replace the phase gate
  Given a claude project with roles and phases resolved
  When init writes CLAUDE.md
  Then Rule 3 still names "archon-<phase>" as the SDD delegation target
  And it MUST NOT name a worker as an SDD phase target
```
