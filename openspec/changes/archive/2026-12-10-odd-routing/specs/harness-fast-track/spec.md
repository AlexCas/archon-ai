# Delta for harness-fast-track

<!-- [[harness-fast-track]] · [[odd-routing]] · [proposal](../../proposal.md) · Gherkin: [harness-fast-track.feature](harness-fast-track.feature) -->

Small work now runs inline via [[odd-routing]], so `fast` is no longer suggested from
sizing; it is entered only on explicit user request on the SDD route. Its gate applies
only on that route.

## MODIFIED Requirements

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
retains. The gate MUST fire after `spec` (fast's only gated artifact phase), exactly as it
would under `full`. Work routed inline by [[odd-routing]] has no fast track and no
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
