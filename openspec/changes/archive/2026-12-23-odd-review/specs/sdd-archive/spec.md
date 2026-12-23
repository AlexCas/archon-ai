# Delta for sdd-archive

<!-- [[sdd-archive]] · [[odd-review]] · [[odd-feature-route]] · [[harness-workflow]] · [proposal](../../proposal.md) · Gherkin: [sdd-archive.feature](sdd-archive.feature) -->

Sub-slice 4c (D12). The SDD archive step writes the counts-only review summary into the
archived change folder. Existing requirements "Archive-Triggered Link Rewrite" and
"Post-Archive --check Guard" are unchanged.

| # | Requirement | Strength | Sub-slice |
|---|-------------|----------|-----------|
| 1 | Archived Review Summary Step | MUST | 4c (moves to 4b with the summary command if 4c exceeds 800 lines) |

## ADDED Requirements

### Requirement: Archived Review Summary Step

When `sdd-archive` archives change `{c}`, it MUST run `archon review summary --change {c}`
before the spec merge and the folder move, because both change the reviewed candidate and
would burn a passing verdict. It MUST write that output, unchanged, to `review-summary.md` in
the archived folder `openspec/changes/archive/YYYY-MM-DD-{c}/`. The summary content (counts only; candidate
`none` under D14; verdict `none` when no review record exists) is defined by [[odd-review]]
"Archived Review Summary"; this requirement owns only where and when it is written. The
summary MUST be part of the archive commit, staged before the PR is opened (single-PR
flow) or on the tracker branch before the tracker merges to `main` (Feature Branch Chain).
`sdd-archive` MUST NOT copy any file from `.archon/reviews/` into the change folder. The
review verdict MUST NOT gate the SDD archive (the SDD route is gated by judge). If the
summary command exits non-zero, `sdd-archive` MUST surface the failure to the orchestrator
and MUST NOT mark the archive complete.

#### Scenario Outline: Archive commit carries the review summary

```gherkin
@happy
Scenario Outline: Archive commit carries the review summary
  Given change "login-fix" with a passing high-tier review record in the <flow> flow
  When sdd-archive archives "login-fix"
  Then the archive commit adds the summary to openspec/changes/archive/YYYY-MM-DD-login-fix/
  And the commit lands <where>

  Examples:
    | flow                 | where                                          |
    | single-PR            | before the PR is opened                        |
    | Feature Branch Chain | on the tracker branch before it merges to main |
```

#### Scenario: Change without a review record archives with verdict none

```gherkin
@edge
Scenario: Change without a review record archives with verdict none
  Given an SDD change that never ran archon review
  When sdd-archive archives it
  Then the archived summary reports verdict "none", no lenses run and zero counts
  And the archive completes
```

#### Scenario: No frozen candidate archives with candidate none

```gherkin
@edge
Scenario: No frozen candidate archives with candidate none
  Given an SDD change in a project that is not a git repository
  When sdd-archive archives it
  Then the archived summary reports candidate "none" and tier high
```

#### Scenario: Archived summary carries no finding text or raw records

```gherkin
@security
Scenario: Archived summary carries no finding text or raw records
  Given a review record with a finding whose text contains "secret-token-123" at "internal/auth/x.go:42"
  When sdd-archive archives the change
  Then the archive commit MUST NOT contain "secret-token-123" or "internal/auth/x.go:42"
  And the archive commit MUST NOT contain any file from .archon/reviews/
```

#### Scenario: Summary failure blocks the archive

```gherkin
@security @error
Scenario: Summary failure blocks the archive
  Given archon review summary exits non-zero for the change
  When sdd-archive runs the summary step
  Then sdd-archive surfaces the failure to the orchestrator
  And the system MUST NOT mark the archive complete or commit a partial summary
```
