# Delta for harness-workflow

<!-- [[harness-workflow]] · [[odd-routing]] · [proposal](../../proposal.md) · Gherkin: [harness-workflow.feature](harness-workflow.feature) -->

The preflight now applies only once [[odd-routing]] has sent work down the SDD route.
Small work runs inline, so the explore `small` -> `track: fast` deviation is dropped and
`fast` is entered only on explicit user request.

## MODIFIED Requirements

### Requirement: Fast Track Selection in Terminal Ordering

`track` MUST additionally accept `fast` as a third value, alongside `full` and
`bugfix`. The `fast` phase sequence and its gates are governed entirely by
[[harness-fast-track]]. `fast` MUST only be entered on the user's explicit request for
the fast track on the SDD route — the orchestrator MUST NOT silently auto-select it and
MUST NOT suggest it from `sdd-explore`'s sizing classification.
(Previously: `fast` was entered via `sdd-explore`'s `small` sizing suggestion plus a confirmed preflight deviation question.)

#### Scenario: Fast track is resolved alongside full and bugfix

```gherkin
@happy
Scenario: Fast track is resolved alongside full and bugfix
  Given a change whose state.yaml has track set to fast
  When harness-workflow builds the transition table
  Then the sequence is governed by harness-fast-track
  And propose, design, tasks, and judge are not reachable
```

#### Scenario: Fast is never silently auto-selected

```gherkin
@error @security
Scenario: Fast is never silently auto-selected
  Given sdd-explore classifies a change's size as small
  And the user has not explicitly requested the fast track
  When the orchestrator prepares the track decision
  Then the orchestrator MUST NOT set or suggest track fast
```

### Requirement: Preflight is a Standard Default Expressed as Prose

The SDD session preflight MUST be a fixed standard default expressed as prose in the
orchestrator files (`CLAUDE.md`/`AGENTS.md`) and their source template — NOT a Go config
struct and NOT a per-session multi-group questionnaire. The preflight MUST apply only
once [[odd-routing]] has routed the work to SDD; inline work MUST NOT trigger it. The
standard default is: Ritmo=interactivo, Artefactos=OpenSpec, PRs=ask-but-default-chained,
Revisión=800 lines. The default path MUST be applied SILENTLY (no preflight ceremony).
The orchestrator MUST surface a scoped one-line decision ONLY on a genuine deviation:
(a) the estimate exceeds the 800-line budget, (b) the change is trivially small (suggest
a single PR), or (c) the user explicitly asks to adjust. An `sdd-explore` `small`
classification MUST NOT be a deviation and MUST NOT trigger a `track: fast` suggestion.
Absent a deviation, no preflight question is asked.
(Previously: applied to every session regardless of route; the prose also carried deviation (d), explore `small` -> suggest `track: fast`.)

#### Scenario: Standard default is applied silently

```gherkin
@happy
Scenario: Standard default is applied silently
  Given a fresh SDD session with no deviation signal
  When the orchestrator begins an SDD phase
  Then the standard preflight default is applied without asking a preflight question
  And no multi-group preflight questionnaire is shown
```

#### Scenario: Large estimate triggers a scoped deviation question

```gherkin
@edge
Scenario: Large estimate triggers a scoped deviation question
  Given a change whose estimate exceeds the 800-line review budget
  When the orchestrator prepares the PR strategy
  Then it surfaces a single scoped question about adjusting the budget or slicing
  And it does not re-run the full preflight ceremony
```

#### Scenario: Trivially small change suggests a single PR

```gherkin
@edge
Scenario: Trivially small change suggests a single PR
  Given a trivially small change well under the review budget
  When the orchestrator prepares the PR strategy
  Then it may suggest a single PR instead of a chain
  And it asks at most one scoped question
```

#### Scenario: Inline work skips the preflight

```gherkin
@edge @security
Scenario: Inline work skips the preflight
  Given odd-routing classified authorized work as small
  When the leader runs it inline
  Then the orchestrator MUST NOT apply the preflight or ask a preflight question
```
