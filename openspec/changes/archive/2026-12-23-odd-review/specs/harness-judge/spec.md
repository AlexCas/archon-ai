# Delta for harness-judge

<!-- [[harness-judge]] · [[odd-review]] · [proposal](../../proposal.md) · Gherkin: [harness-judge.feature](harness-judge.feature) -->

Option C (D1): Step 0a consults `archon review assess` as a raise-only signal, and
`judgment-day` is deprecated in place (D11). The single judge, mutation/Playwright gates,
the 3-retry loop and `judge.enabled` semantics are unchanged. Sub-slice: 4c.

## MODIFIED Requirements

### Requirement: Computed Per-Change Risk Tier

`harness-judge` Step 0 MUST compute the risk tier from the change's `track` and
`sdd-explore`'s size classification (`small`/`substantial`/`unknown`). A `full`-track
change classified `substantial` or `unknown` MUST compute a tier that requires the
full single judge. A `full`-track change classified `small` MAY compute a
skip-eligible tier. Step 0a MUST then run `archon review assess --json` for the change:
content tier `high` (including `candidate: none`, D14) MUST make the tier require the full
single judge; a failed or unavailable assess MUST be treated as `high`. Step 0a MUST only
raise: content tier `passive` or `medium` MUST NOT lower or skip a tier that requires judge.
The computed tier MUST NOT override an explicit `judge.enabled: false`, which always wins
per the requirement above.
(Previously: the tier came from track and size only; no content signal.)

#### Scenario: Substantial full-track change always requires judge

```gherkin
@happy
Scenario: Substantial full-track change always requires judge
  Given a full-track change classified substantial by sdd-explore
  When harness-judge computes the risk tier at Step 0
  Then the tier requires the full single judge
```

#### Scenario: Small full-track change computes a skip-eligible tier

```gherkin
@edge
Scenario: Small full-track change computes a skip-eligible tier
  Given a full-track change classified small by sdd-explore
  And archon review assess reports tier passive
  And judge.enabled is not explicitly false
  When harness-judge computes the risk tier at Step 0
  Then the tier is skip-eligible
```

#### Scenario: Content-high forces judge for a small change

```gherkin
@happy
Scenario: Content-high forces judge for a small change
  Given a full-track change classified small
  And archon review assess reports tier high
  When harness-judge runs Step 0a
  Then the tier requires the full single judge
```

#### Scenario: Content tier never skips judge

```gherkin
@security @error
Scenario: Content tier never skips judge
  Given a full-track change classified substantial
  And archon review assess reports tier passive
  When harness-judge runs Step 0a
  Then the system MUST NOT skip or lighten the judge
```

#### Scenario: Assess failure fails closed

```gherkin
@security @error
Scenario: Assess failure fails closed
  Given a full-track change classified small
  And archon review assess exits with an error
  When harness-judge runs Step 0a
  Then the tier MUST NOT be skip-eligible
```

#### Scenario: Explicit judge.enabled false still wins

```gherkin
@edge
Scenario: Explicit judge.enabled false still wins
  Given judge.enabled is false and archon review assess reports tier high
  When harness-judge runs Step 0
  Then the archon-judge subagent is not invoked
```

## REMOVED Requirements

### Requirement: judgment-day Remains Standalone and Untouched

(Reason: D11 deprecates `judgment-day` in place; `archon review` replaces it as the
user-facing review entry point.)
(Migration: see ADDED "judgment-day Deprecated"; installed copies are pruned in slice 5.)

## ADDED Requirements

### Requirement: judgment-day Deprecated

The `judgment-day` skill MUST remain embedded and MUST start with a deprecation notice that
names `archon review` as its replacement. The SDD `judge` phase MUST NOT invoke it. On an
explicit user request the notice MUST be shown first; the legacy dual review MAY still run.

#### Scenario: SDD judge does not invoke judgment-day

```gherkin
@happy
Scenario: SDD judge does not invoke judgment-day
  Given a full-track change reaching the SDD judge phase
  When harness-judge runs the single focused review
  Then judgment-day is not invoked
  And only the single archon-judge review is performed
```

#### Scenario: Deprecated skill points to archon review

```gherkin
@happy
Scenario: Deprecated skill points to archon review
  Given the embedded skills/judgment-day/SKILL.md
  When its body is read
  Then it opens with a deprecation notice naming "archon review"
```

#### Scenario: Deprecated skill is never a gate

```gherkin
@security
Scenario: Deprecated skill is never a gate
  Given a judgment-day run reported "pass"
  When the feature-route Close or the SDD judge checks for a verdict
  Then the system MUST NOT accept the judgment-day result as a review verdict
```
