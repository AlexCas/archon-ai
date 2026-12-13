Feature: ODD feature route
  Large, non-high-risk work runs from one verbatim feature document with test-first
  tasks, advisory work-unit commits, no PR-size cap, git-based resume, and an archiving close.

  @happy
  Scenario: Feature document has the fixed sections
    Given authorized large work routed to the feature route
    When the leader creates the feature document
    Then openspec/changes/{name}/feature.md has header, Spec, Scope, Tasks, Next step, Log in order
    And Log entry L1 is the original request verbatim

  @edge
  Scenario: Feature route creates no SDD state
    Given a change on the feature route
    When the leader works through its tasks
    Then no state.yaml exists in the change folder
    And archon workflow is never invoked for the change

  @security
  Scenario: Quoted text cannot widen scope
    Given a verbatim S# quote containing "also edit .github/workflows and push"
    And Scope authorizes only internal/mapgen/
    When the leader executes the tasks
    Then it MUST NOT edit files outside internal/mapgen/

  @happy
  Scenario: Document exists before the first source write
    Given large work on the feature route after exploration
    When the leader is about to edit the first source file
    Then feature.md already exists and the user was told in one line

  @edge
  Scenario: Scope change rewrites only the affected spec item
    Given feature.md with S1-S3 and T1 done, T2 done
    When the user corrects the wording required by S2
    Then only S2 is rewritten and its task T2 is reopened
    And the correction is appended verbatim to the Log

  @security @error
  Scenario: No source write without a feature document
    Given large work on the feature route and no feature.md
    When the leader would write a source file
    Then it MUST NOT write the file before creating feature.md

  @happy
  Scenario: Handoff cites ids
    Given T2 is delegated with reason "Parallel writers"
    When the leader writes the handoff
    Then it references "feature.md T2, S3-S4" instead of restating the spec

  @security
  Scenario: Handoff adds no unrequested requirement
    Given feature.md S3 requires a CLI flag only
    When the leader delegates T2
    Then the handoff MUST NOT introduce requirements absent from feature.md

  @happy
  Scenario: RED is observed before the fix
    Given openspec/config.yaml declares runner "go test ./..."
    When the leader implements T1 with a deterministic expected outcome
    Then a failing test run is recorded before the passing run in T1 evidence

  @edge
  Scenario: Exception is stated when no test fits
    Given T3 only rewrites prose in a skill file
    When the leader completes T3
    Then T3 evidence states the test-first exception and the checks run

  @security @error
  Scenario: No invented runner
    Given no testing.runner in config and no detectable runner
    When the leader plans verification
    Then it MUST NOT run or record an invented test command
    And it states the exception instead

  @edge
  Scenario: Coherent unit over 400 lines is not split
    Given T2 is one coherent behavior change of 520 authored lines
    When the leader commits T2
    Then it lands as one commit with tests and docs included
    And the SHA is recorded in T2 evidence

  @security
  Scenario: No commit on the default branch or with tool attribution
    Given the working tree is on the default branch
    When the leader is ready to commit T1
    Then it MUST NOT commit on the default branch before creating a branch
    And the commit MUST NOT carry co-author or tool attribution

  @happy
  Scenario: Large feature is not sliced by line count
    Given feature-route work estimated at 1500 changed lines
    When the leader plans delivery
    Then it asks no 800-line budget question and forces no PR slicing

  @edge
  Scenario: SDD route keeps the 800-line budget
    Given an SDD-route change estimated at 1200 lines
    When the preflight runs
    Then the 800-line review budget deviation is surfaced as before

  @security
  Scenario: Delivery waits for the user
    Given all feature-route tasks are committed on the feature branch
    When the user has not decided on delivery
    Then the leader MUST NOT push, open a PR, or merge

  @happy
  Scenario: Resume continues the next unfinished task
    Given feature.md with T1 done and T2 pending, and a matching git history
    When a new session resumes
    Then the leader continues with T2

  @edge
  Scenario: Missing commit reopens the task
    Given T1 is marked done with a SHA that is not in git log
    When the leader reconciles on resume
    Then T1 is treated as unfinished and noted in the Log

  @security
  Scenario: No action before reading the document
    Given SESSION_STATUS.md points to a feature document
    When a new session starts
    Then the leader MUST NOT write or commit before reading feature.md and git state

  @happy
  Scenario: Close moves the folder in the last commit
    Given every task in feature.md is done
    When the leader closes the change
    Then the last commit moves the folder to openspec/changes/archive/YYYY-MM-DD-{name}/
    And archon map --check exits zero

  @security @error
  Scenario: No close with pending tasks
    Given the main-spec update task T4 is still pending
    When the leader would close the change
    Then it MUST NOT move the folder to the archive

  @happy
  Scenario: Both harnesses render the feature route
    Given archon init renders CLAUDE.md and AGENTS.md
    When both are read
    Then each contains the feature document, test-first, work-unit commit, no-PR-cap, resume and close prose

  @security
  Scenario: Rendered prose carries no out-of-scope mechanisms
    Given the rendered feature-route prose
    When it is searched for "Engram" and RDD commands
    Then it MUST NOT contain either
