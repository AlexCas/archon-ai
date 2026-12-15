Feature: sdd-archive review summary step
  Archiving an SDD change writes the counts-only review summary into the archived
  change folder as part of the archive commit, before the PR or tracker merge.

  # Requirement: Archived Review Summary Step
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

  @edge
  Scenario: Change without a review record archives with verdict none
    Given an SDD change that never ran archon review
    When sdd-archive archives it
    Then the archived summary reports verdict "none", no lenses run and zero counts
    And the archive completes

  @edge
  Scenario: No frozen candidate archives with candidate none
    Given an SDD change in a project that is not a git repository
    When sdd-archive archives it
    Then the archived summary reports candidate "none" and tier high

  @security
  Scenario: Archived summary carries no finding text or raw records
    Given a review record with a finding whose text contains "secret-token-123" at "internal/auth/x.go:42"
    When sdd-archive archives the change
    Then the archive commit MUST NOT contain "secret-token-123" or "internal/auth/x.go:42"
    And the archive commit MUST NOT contain any file from .archon/reviews/

  @security @error
  Scenario: Summary failure blocks the archive
    Given archon review summary exits non-zero for the change
    When sdd-archive runs the summary step
    Then sdd-archive surfaces the failure to the orchestrator
    And the system MUST NOT mark the archive complete or commit a partial summary
