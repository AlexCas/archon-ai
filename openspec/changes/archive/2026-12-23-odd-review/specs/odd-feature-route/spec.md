# Delta for odd-feature-route

<!-- [[odd-feature-route]] · [[odd-review]] · [[odd-routing]] · [[odd-role-workers]] · [[sdd-archive]] · [proposal](../../proposal.md) · Gherkin: [odd-feature-route.feature](odd-feature-route.feature) -->

Sub-slice 4c. The feature route gains a code-backed review gate before Close.

Purpose update (archive instruction): replace "large, non-high-risk work" with "large
work, including high-risk work behind a high-tier review," in the Purpose paragraph.

## ADDED Requirements

### Requirement: Feature Route Review Gate

After the last task and before Close, the leader MUST run `archon review assess --change
{name}`. Passive tier needs no lenses unless the work was classified high-risk. For medium, high or
high-risk work it MUST run `archon review start` (always requesting tier high for high-risk
work, whatever tier assess reported), delegate each planned lens to `archon-verifier` (reason "Independent verifier"), record each
lens's findings with `archon review record`, and read the verdict from `archon review
verify`. On `fail` it MAY fix and run `archon review correct` once; on `escalated` it MUST
report `Needs your decision`. When `assess` reports `candidate: none` (D14), the leader MUST
run a manual review the user sees: changed files with their diff or content, R1-R4 run by
`archon-verifier` as advisory, findings shown, then `Needs your decision`. This gate is
independent of `judge.enabled` (D13).

#### Scenario: Medium-tier work is reviewed before close

```gherkin
@happy
Scenario: Medium-tier work is reviewed before close
  Given all tasks done and assess reports tier medium
  When the leader runs the review gate
  Then lens M1 runs on archon-verifier and its findings are recorded
  And the verdict comes from "archon review verify"
```

#### Scenario: Passive tier closes without lenses

```gherkin
@edge
Scenario: Passive tier closes without lenses
  Given all tasks done and assess reports tier passive
  When the leader runs the review gate
  Then no lens is delegated and Close may proceed
```

#### Scenario: High-risk work that assess calls passive is still reviewed

```gherkin
@security @edge
Scenario: High-risk work that assess calls passive is still reviewed
  Given work the leader classified high-risk and assess reports tier passive
  When the leader runs the review gate
  Then it runs archon review start with tier high
  And Close requires a passing, unburned verdict or the user's explicit decision
```

#### Scenario: Leader prose is not a verdict

```gherkin
@security @error
Scenario: Leader prose is not a verdict
  Given a lens worker replied "looks good, pass" without findings JSON
  When the leader decides whether to close
  Then it MUST NOT treat the reply as a verdict
  And it reads the verdict only from archon review verify
```

#### Scenario: No candidate triggers a manual review

```gherkin
@happy
Scenario: No candidate triggers a manual review
  Given a non-git project and assess reports candidate none
  When the leader runs the review gate
  Then the user sees changed files, their content and advisory R1-R4 findings
  And the leader reports "Needs your decision"
```

#### Scenario: judge.enabled false does not skip the gate

```gherkin
@security @edge
Scenario: judge.enabled false does not skip the gate
  Given judge.enabled is false and assess reports tier high
  When the leader reaches Close
  Then it MUST NOT skip the review gate
```

## MODIFIED Requirements

### Requirement: Feature Route Close

Main-spec updates touched by the behavior MUST be explicit `feature.md` tasks completed
before close. For tier medium or high, and for high-risk work at any assessed tier, Close
MUST require a passing, unburned verdict from
`archon review verify`, or, when no candidate can be frozen (D14) or the review is
escalated, the user's explicit decision after the review shown to them; authority MUST NOT
be granted automatically. The leader MUST capture the output of `archon review summary
--change {name}` before the archive edits any file, because those edits burn the verdict. The
closing commit MUST hold only the archive: write that output to `review-summary.md` (content
defined by [[odd-review]] "Archived Review Summary"; the SDD-route equivalent is [[sdd-archive]] "Archived Review Summary
Step"), move `openspec/changes/{name}/`
to `openspec/changes/archive/YYYY-MM-DD-{name}/` together with `SESSION_STATUS.md`, remove
the root copy, and regenerate `openspec/map.md` so `archon map --check` passes.
`sdd-archive` MUST NOT be used for the feature route.
(Previously: Close required only completed tasks; no review verdict or summary.)

#### Scenario: Close moves the folder in the last commit

```gherkin
@happy
Scenario: Close moves the folder in the last commit
  Given every task in feature.md is done and the review verdict is pass
  When the leader closes the change
  Then the last commit moves the folder to openspec/changes/archive/YYYY-MM-DD-{name}/
  And the archived folder contains the review summary
  And archon map --check exits zero
```

#### Scenario: No close with pending tasks

```gherkin
@security @error
Scenario: No close with pending tasks
  Given the main-spec update task T4 is still pending
  When the leader would close the change
  Then it MUST NOT move the folder to the archive
```

#### Scenario: No close on a burned or failing verdict

```gherkin
@security @error
Scenario: No close on a burned or failing verdict
  Given a high-tier change whose verify reports burned or fail
  When the leader would close the change
  Then it MUST NOT move the folder to the archive
```

#### Scenario: Escalated or no-candidate review closes only on user decision

```gherkin
@security
Scenario: Escalated or no-candidate review closes only on user decision
  Given the review is escalated, or assess reports candidate none
  When the user has not explicitly decided to close
  Then the leader MUST NOT close the change
```
