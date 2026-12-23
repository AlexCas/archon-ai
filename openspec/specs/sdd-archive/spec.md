# Delta for sdd-archive

## ADDED Requirements

### Requirement: Archive-Triggered Link Rewrite

When `sdd-archive` moves `changes/{c}/` to `changes/archive/YYYY-MM-DD-{c}/`, it MUST
invoke the `archon map` Go step to deterministically rewrite all boundary-crossing
relative links (map→change edges and change→specs edges that shift depth) and regenerate
`map.md`. This MUST happen as part of the same atomic archive operation, before the
move is considered complete.

#### Scenario: Archive operation rewrites boundary links

```gherkin
@happy
Scenario: Archive operation rewrites boundary links
  Given an active change my-feature with relative links into openspec/specs/
  When sdd-archive archives my-feature
  Then archon map is invoked to rewrite boundary-crossing relative links
  And map.md is regenerated to reflect the new archive path
  And archon map --check passes after the operation
```

#### Scenario: Wikilinks survive archive unchanged

```gherkin
@happy
Scenario: Wikilinks survive archive unchanged
  Given a change artifact containing [[harness-workflow]] and [[spec-vault]]
  When sdd-archive archives the change
  Then both wikilinks are byte-identical after the archive move
```

### Requirement: Post-Archive --check Guard

After the archive move and link rewrite, `sdd-archive` MUST run `archon map --check`
to verify no dangling relative links remain. If `--check` exits non-zero, `sdd-archive`
MUST surface the failure to the orchestrator and MUST NOT mark the archive as complete.

#### Scenario: Archive aborts if --check fails

```gherkin
@error
Scenario: Archive aborts if --check fails
  Given an archive operation that produces a dangling relative link
  When archon map --check runs after the move
  Then the command exits non-zero
  And sdd-archive surfaces the failure to the orchestrator
  And the archive is not marked complete
```

### Requirement: Archived Review Summary Step

When `sdd-archive` archives change `{c}`, it MUST run `archon review summary --change {c}`
before the spec merge and the folder move, because both change the reviewed candidate and
would burn a passing verdict. It MUST write that output, unchanged, to `review-summary.md` in
the archived folder `openspec/changes/archive/YYYY-MM-DD-{c}/`. The summary content (counts only; candidate
`none` when none can be frozen; verdict `none` when no review record exists) is defined by [[odd-review]]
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
