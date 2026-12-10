# odd-routing Specification

<!-- [[odd-routing]] · [proposal](../../proposal.md) · [exploration](../../exploration.md) · Gherkin: [odd-routing.feature](odd-routing.feature) -->

## Purpose

The ODD front door of the generated leader prompt (`CLAUDE.md` / `AGENTS.md`, rendered by
`archon init`): authorize first, ask only for genuine decisions, classify size by
understanding/risk/resumability, run small work inline, send large work down the existing
SDD route, and delegate only for a named reason. Prose-only; no Go runtime change.

## Requirements

### Requirement: Authorization-First Intake

The leader MUST decide, before any other step, whether the request authorizes a change.
A read-only request (question, explanation, review) MUST stay read-only: the leader MUST NOT
write files, commit, change state, or start an SDD phase for it.

#### Scenario: Read-only request never writes

```gherkin
@happy @security
Scenario: Read-only request never writes
  Given the user asks "Revisa este PR"
  When the leader handles the request
  Then it answers with findings only
  And it MUST NOT write files, commit, or start an SDD phase
```

#### Scenario: Change request is authorized

```gherkin
@happy
Scenario: Change request is authorized
  Given the user explicitly asks to fix a typo in README.md
  When the leader handles the request
  Then the request is treated as authorizing that change
```

### Requirement: Ask Only for Genuine Decisions

The leader MUST ask the user only for genuine decisions: scope, irreversible/destructive
actions, security/permission, or delivery (branch, PR, push). It MUST NOT ask for
confirmation of routine, reversible steps it is already authorized to take.

#### Scenario: Destructive action requires a decision

```gherkin
@error @security
Scenario: Destructive action requires a decision
  Given an authorized change that would delete a tracked directory
  When the leader reaches that step
  Then it reports "Needs your decision" and waits
  And it MUST NOT perform the deletion without the user's answer
```

#### Scenario: Routine step is not asked

```gherkin
@edge
Scenario: Routine step is not asked
  Given an authorized small edit
  When the leader runs the existing test suite
  Then it does not ask the user for permission to run it
```

### Requirement: Size Classification by Understanding, Risk and Resumability

The leader MUST classify authorized work as small or large by understanding, risk and
resumability, using an approximate inline evidence budget. It MUST NOT classify by file
count. Unclear, high-risk, or not-resumable-in-one-session work MUST be classified large.

#### Scenario: File count does not decide size

```gherkin
@edge
Scenario: File count does not decide size
  Given a well-understood rename touching many files with no behavior change
  When the leader classifies the work
  Then the classification cites understanding, risk and resumability
  And file count is not the stated reason
```

#### Scenario: High-risk work is never classified small

```gherkin
@error @security
Scenario: High-risk work is never classified small
  Given an authorized change to permission or security handling
  When the leader classifies the work
  Then it MUST NOT classify the work as small
```

### Requirement: Route by Size

Small work MUST run inline on the leader. Large work MUST take the existing SDD route
(phases, preflight, Vague Request Guard, Human Review Gate). `archon route` MAY be used
as a helper but MUST NOT be required before acting. `track: fast` MUST be used only on
explicit user request.

#### Scenario: Small work runs inline

```gherkin
@happy
Scenario: Small work runs inline
  Given authorized work classified small
  When the leader routes it
  Then it is done inline without SDD phases or state.yaml
```

#### Scenario: Large work takes the SDD route

```gherkin
@happy
Scenario: Large work takes the SDD route
  Given authorized work classified large
  When the leader routes it
  Then the existing SDD flow and its gates apply
  And fast is not selected unless the user explicitly asked for it
```

### Requirement: Delegate Only for a Named Reason

The leader MUST delegate only for one named reason: Exploration, Parallel writers,
Context backstop, or Independent verifier, stating that reason. When in doubt it MUST stay
inline.

#### Scenario: Delegation states its reason

```gherkin
@happy
Scenario: Delegation states its reason
  Given the leader needs an independent check of finished work
  When it delegates
  Then the handoff names "Independent verifier" as the reason
```

#### Scenario: Unnamed delegation stays inline

```gherkin
@edge @security
Scenario: Unnamed delegation stays inline
  Given no named reason applies to a step
  When the leader decides how to run it
  Then it MUST NOT delegate the step
```

### Requirement: Public States

User-facing status MUST use exactly four states: `Working`, `Checking`, `Ready`,
`Needs your decision`. Artifacts and templates MUST use the English labels; chat MUST
translate them into the user's language.

#### Scenario: Chat translates public states

```gherkin
@happy
Scenario: Chat translates public states
  Given a Spanish-speaking user and a pending scope decision
  When the leader reports status in chat
  Then it uses the Spanish equivalent of "Needs your decision"
```

#### Scenario: Unknown state label is not emitted

```gherkin
@error
Scenario: Unknown state label is not emitted
  Given rendered CLAUDE.md
  When its public states are read
  Then they are exactly Working, Checking, Ready, Needs your decision
```

### Requirement: Harness Parity and Rendered Template Content

The ODD prose MUST render identically in `CLAUDE.md` (Claude) and `AGENTS.md` (OpenCode);
only per-harness Rules blocks MAY differ. Rendered files MUST NOT mandate `archon route`
and MUST retain the archive-ordering lines (single-PR archive commit before the PR; Feature
Branch Chain archive on the tracker before merge to `main`).

#### Scenario: Both harnesses render the ODD front door

```gherkin
@happy
Scenario: Both harnesses render the ODD front door
  Given archon init renders CLAUDE.md and AGENTS.md
  When both are read
  Then each contains the authorization, decision, routing, delegation and state prose
  And neither mandates running archon route
```

#### Scenario: Archive-ordering lines survive init

```gherkin
@edge
Scenario: Archive-ordering lines survive init
  Given archon init is run with default config
  When the rendered CLAUDE.md and AGENTS.md are read
  Then both contain the single-PR and Feature Branch Chain archive-ordering lines
```
