# harness-fast-track Specification

<!-- [[harness-fast-track]] -->

## Purpose

Abbreviated SDD track for small, well-understood feature work: `track: fast` selects
explore → spec → apply → verify → archive, no judge — sibling to
[[harness-bugfix-track]], but for features, so `spec` stays a full Gherkin spec.
Entry is suggestion-only: `sdd-explore` classifies size and the orchestrator asks one
scoped question; `fast` is never auto-selected silently. Scenarios live in
`harness-fast-track.feature` beside this file.

## Requirements

### Requirement: Track field supports fast

`state.yaml`'s `track` field MUST accept `fast` as a third value, alongside `full` and
`bugfix` (resolution per [[harness-workflow]]). `track: fast` MUST select the fast
sequence below; its `spec` phase MUST produce a full Gherkin spec, never the bugfix
3-section scoped format.

#### Scenario: Explicit fast track is honored

```gherkin
@happy
Scenario: Explicit fast track is honored
  Given a change whose state.yaml has track set to fast
  When the harness resolves the change track
  Then the fast 5-phase sequence applies
  And its spec phase is a full Gherkin spec, not the scoped bugfix format
```

### Requirement: Fast phase sequence

The fast track MUST enforce `explore → spec → apply → verify → archive`. The phases
`propose`, `design`, `tasks`, and `judge` MUST NOT appear and MUST NOT be reachable
within a `track: fast` change. Phases MUST NOT be skipped.

#### Scenario: Fast advances explore to spec

```gherkin
@happy
Scenario: Fast advances explore to spec
  Given a fast change with explore completed
  When the orchestrator requests the spec phase
  Then the transition is allowed
```

#### Scenario: Propose is not reachable in fast track

```gherkin
@error
Scenario: Propose is not reachable in fast track
  Given a fast change with explore completed
  When the orchestrator requests the propose phase
  Then the transition is blocked
  And the response indicates propose is not part of the fast track
```

### Requirement: Judge absent in fast track

The fast track MUST NOT run a judge phase, regardless of `judge.enabled` or
[[harness-judge]]'s computed risk tier — risk-tiering governs the `full` track only.
After `verify` completes, the next and final phase MUST be `archive`.

#### Scenario: Verify transitions straight to archive regardless of tier

```gherkin
@happy
Scenario: Verify transitions straight to archive regardless of tier
  Given a fast change with verify completed
  And a computed risk tier that would require judge on the full track
  When the orchestrator requests the next phase
  Then the allowed next phase is archive
  And no judge phase is required or run
```

### Requirement: Suggestion-only entry via sizing classification

`sdd-explore` MUST classify a change's size as `small`, `substantial`, or `unknown`. The
orchestrator MUST NOT suggest `track: fast` from that classification and MUST NOT
silently auto-select `fast`; `fast` MUST be entered only when the user explicitly requests
it for a change on the SDD route. Absent that request (including on `unknown`), the track
MUST default to `full`. On an explicit request, the orchestrator MUST persist the switch
via `archon workflow complete --change {name} --size small --track fast` (both flags in
the SAME call — `complete` rejects a second call on an already-completed phase, so
`--size` cannot be attached afterward) at the moment `explore` completes — the only CLI
call and the only phase boundary that may change an existing change's track;
`advance --to {phase}`'s `--track` flag bootstraps a brand-new change only and has no
effect once `state.yaml` exists.
(Previously: a `small` classification let the orchestrator suggest `fast` via one scoped preflight deviation question.)

#### Scenario: Small classification does not suggest fast

```gherkin
@error @security
Scenario: Small classification does not suggest fast
  Given sdd-explore classifies the change size as small
  And the user has not requested the fast track
  When the orchestrator prepares the track decision
  Then it MUST NOT suggest or select track fast
```

#### Scenario: Explicit request selects fast

```gherkin
@happy
Scenario: Explicit request selects fast
  Given the user explicitly asks for the fast track on an SDD change
  When explore completes
  Then the orchestrator persists track fast with size small in one complete call
```

#### Scenario: Unknown classification defaults to full

```gherkin
@edge
Scenario: Unknown classification defaults to full
  Given sdd-explore cannot classify the change size (unknown)
  When the orchestrator prepares the track decision
  Then the track defaults to full
  And fast is not suggested
```

### Requirement: Human Review Gate preserved

On the SDD route, the fast track MUST NOT skip the Human Review Gate for phases it
retains. The gate MUST fire once, after `spec`: it is fast's only planning artifact, so it is
the whole plan, whatever `autonomy.sdd_approval` says. Work routed inline by [[odd-routing]] has no fast track and no
per-artifact gate; it asks only for genuine decisions.
(Previously: unscoped; did not distinguish the SDD route from inline work.)

#### Scenario: Human Review Gate fires once after spec

```gherkin
@happy @security
Scenario: Human Review Gate fires once after spec
  Given a fast change on the SDD route producing a full spec
  When the spec phase completes
  Then the Human Review Gate fires for the spec
  And the orchestrator MUST NOT continue to apply before the user answers it
```

#### Scenario: Inline work has no per-artifact gate

```gherkin
@edge
Scenario: Inline work has no per-artifact gate
  Given authorized small work running inline
  When the work produces an edit
  Then no Human Review Gate question is asked for it
```
