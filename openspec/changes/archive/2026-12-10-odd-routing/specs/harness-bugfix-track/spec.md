# Delta for harness-bugfix-track

<!-- [[harness-bugfix-track]] · [[odd-routing]] · [proposal](../../proposal.md) · Gherkin: [harness-bugfix-track.feature](harness-bugfix-track.feature) -->

The bugfix track and its gates apply only once [[odd-routing]] sends a bug to the SDD
route; small bugs are fixed inline.

## MODIFIED Requirements

### Requirement: Manual verification in bugfix track

Because the bugfix track omits the automated judge gate, `verify` MUST be the final
correctness gate before archive, and on the SDD route the Human Review Gate MUST fire
once — after the scoped spec. Verification of a bugfix MAY be performed manually, but the
verify phase MUST still run and MUST record its outcome in `state.yaml` before archive is
allowed. A bug classified small by [[odd-routing]] MUST be fixed inline, with no bugfix
track, `state.yaml`, or per-artifact gate.
(Previously: the Human Review Gate clause was unscoped and every bug entered the bugfix track.)

#### Scenario: Human Review Gate fires once after the scoped spec

```gherkin
@happy
Scenario: Human Review Gate fires once after the scoped spec
  Given a bugfix change on the SDD route producing a scoped spec
  When the spec phase completes
  Then the Human Review Gate fires for the scoped spec
  And it does not fire again before apply
```

#### Scenario: Archive is blocked until verify is recorded

```gherkin
@error @security
Scenario: Archive is blocked until verify is recorded
  Given a bugfix change with apply completed but verify not recorded
  When the orchestrator requests archive
  Then the transition MUST NOT be allowed
  And the response names verify as the required next phase
```

#### Scenario: Small bug is fixed inline

```gherkin
@edge
Scenario: Small bug is fixed inline
  Given an authorized bug fix classified small by odd-routing
  When the leader handles it
  Then it is fixed inline without a bugfix track or state.yaml
```
