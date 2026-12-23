# Delta for harness-judge

<!-- [[harness-judge]] · [proposal](../../proposal.md) · [exploration](../../exploration.md) -->

This delta replaces the dual-adversarial review in the SDD path with a single focused
judge. The `judgment-day` skill is explicitly untouched and remains a standalone opt-in.
The enabled gate, the mutation/playwright gates, the 3-retry re-apply loop, and the
feedback contract are preserved.

A later delta (native-review-delegation) changes what the single judge's code-quality
half checks: instead of ad hoc criteria, `archon-judge` delegates to the native
`code-review` skill and gates only on its `correctness`-category findings.

A further later delta (code-backed-workflow) makes the retry count itself durable:
`harness-judge` calls `archon workflow retry increment|reset` (backed by
`state.yaml`'s new `retry_count` field) instead of tracking the count only in the
orchestrating model's in-conversation reasoning. The cap (3), the accumulated-feedback
behavior, and the `blocked`/`max_retries_exceeded: true` contract on the 4th failure are
unchanged — only where the count lives changes.

The odd-review delta makes [[odd-review]] `archon review assess` a raise-only input to the
risk tier, and deprecates `judgment-day` in place, which replaces the "untouched" note above.

## MODIFIED Requirements

### Requirement: Single Focused Judge in the SDD Path

In the SDD path, the meta-skill MUST run exactly ONE focused review by DELEGATING to the
`archon-judge` subagent (whose frontmatter `model:` is the binding hard gate). The single
judge MUST evaluate spec compliance and design coherence directly, and MUST evaluate code
quality by delegating to the native `code-review` skill (effort `high`, scoped to the
files the change modified) rather than ad hoc criteria. The judge MUST return a single
verdict (`pass`/`fail`) with any issues. `fail` requires a `code-review` finding in the
`correctness` category OR a spec/design compliance gap; `code-review` findings in any
other category (simplification, efficiency, reuse) MUST be surfaced as non-blocking notes
and MUST NOT by themselves fail the gate. The meta-skill MUST NOT run a parallel dual/blind
review, MUST NOT synthesize across two judges, and MUST NOT run any review inline on the
orchestrator's model. The captured verdict drives the rest of the gate.
(Previously: `harness-judge` delegated a DUAL adversarial review — two blind judges plus
synthesis — to `archon-judge`, which invoked `judgment-day`. Then: the single judge
evaluated code quality with ad hoc criteria instead of delegating to `code-review`.)

#### Scenario: Single judge passes

```gherkin
Scenario: Single judge passes
  Given sdd-verify completed successfully for change "my-feature"
  When harness-judge runs
  Then a single focused review is delegated to the archon-judge subagent
  And if the review approves, the verdict is "pass"
  And state.yaml advances to judge phase with status "completed"
```

#### Scenario: Single judge finds issues

```gherkin
Scenario: Single judge finds issues
  Given the archon-judge single review returns one or more issues
  When harness-judge processes the verdict
  Then the verdict is "fail"
  And all issues are collected into structured feedback
```

#### Scenario: Non-correctness findings do not fail the gate

```gherkin
@edge
Scenario: Non-correctness findings do not fail the gate
  Given the delegated code-review run returns only "simplification" and "efficiency" findings
  And archon-judge's own spec/design compliance check finds no gap
  When harness-judge processes the verdict
  Then the verdict is "pass"
  And the non-correctness findings are surfaced as non-blocking notes in the report
```

#### Scenario: Review runs under the pinned judge model, not a dual review

```gherkin
@edge
Scenario: Review runs under the pinned judge model, not a dual review
  Given archon-judge.md frontmatter pins "model" to "claude-opus-4-8"
  When harness-judge delegates the review
  Then the single focused review executes under the archon-judge subagent's pinned model
  And not under the orchestrator's model
  And no second judge or blind-review synthesis is run
```

### Requirement: Computed risk tier gates judge (full track only)

Step 0 MUST read [[harness-judge]]'s computed per-change risk tier to decide whether
the `full`-track judge phase runs, lightens, or is skipped — NOT a static boolean
alone. This tiering applies to the `full` track only: [[harness-fast-track]] and
`[[harness-bugfix-track]]` never run judge, regardless of tier. If `judge.enabled` is
literally `false` in `.archon/config.yaml`, that explicit setting ALWAYS skips judge
regardless of the computed tier — the computed tier only matters when `judge.enabled`
is not explicitly `false`. The mutation-testing gate, the Playwright gate, the maximum
3-retry auto-re-apply loop, and the structured feedback output contract MUST all
behave exactly as before.
(Previously: "Preserved gates and loop under the single judge" — `judge.enabled` was a
flat static boolean with no computed tiering.)

#### Scenario: Explicit judge.enabled false always skips, regardless of tier

```gherkin
@edge
Scenario: Explicit judge.enabled false always skips, regardless of tier
  Given .archon/config.yaml has judge.enabled set to false
  And the computed risk tier would otherwise require judge
  When harness-judge runs Step 0
  Then the archon-judge subagent is not invoked
  And the gate is skipped exactly as before
```

#### Scenario: Low-risk computed tier skips or lightens judge

```gherkin
@edge
Scenario: Low-risk computed tier skips or lightens judge
  Given a full-track change and judge.enabled is not explicitly false
  And the computed risk tier is skip-eligible (low risk)
  When harness-judge runs Step 0
  Then the archon-judge subagent is not invoked, or runs a lightened review
  And archive is reachable without a blocking full review
```

#### Scenario: Re-apply loop and retry cap are unchanged

```gherkin
@edge
Scenario: Re-apply loop and retry cap are unchanged
  Given the single review returns verdict "fail" with structured feedback
  When harness-judge processes the failure
  Then sdd-apply is auto-invoked with the feedback, then sdd-verify, then a re-judge
  And after 3 consecutive failures harness-judge returns "blocked" with max_retries_exceeded true
```

### Requirement: Computed Per-Change Risk Tier

`harness-judge` Step 0 MUST compute the risk tier from the change's `track` and
`sdd-explore`'s size classification (`small`/`substantial`/`unknown`). A `full`-track
change classified `substantial` or `unknown` MUST compute a tier that requires the
full single judge. A `full`-track change classified `small` MAY compute a
skip-eligible tier. Step 0a MUST then run `archon review assess --json` for the change:
content tier `high` (including `candidate: none`) MUST make the tier require the full
single judge; a failed or unavailable assess MUST be treated as `high`. Step 0a MUST only
raise: content tier `passive` or `medium` MUST NOT lower or skip a tier that requires judge.
The computed tier MUST NOT override an explicit `judge.enabled: false`, which always wins
per the requirement above.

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
