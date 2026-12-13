# Delta for harness-session-status

<!-- [[harness-session-status]] · [[odd-feature-route]] · [[odd-routing]] · [proposal](../../proposal.md) · Gherkin: [harness-session-status.feature](harness-session-status.feature) -->

`SESSION_STATUS.md` now serves both routes: the SDD format is unchanged, the
[[odd-feature-route]] gets a thin pointer that keeps "Active change", recovery is
route-neutral, and the stale engram clause is dropped.

## MODIFIED Requirements

### Requirement: Session status file updated per phase

On the SDD route, on EVERY phase transition the orchestrator MUST write/update
`SESSION_STATUS.md` at the repository root, recording the active change, current phase
and status, preflight choices (including the web/Playwright decision), phase history with
timestamps, key artifact paths, open questions, and the next recommended step. It MUST be
written at both the start (`in_progress`) and the end (`completed`) of each phase, even in
`auto` mode. On the feature route the file MUST be a thin pointer holding only: Active
change (same field label, so `archon route` change discovery still resolves it), route
(`feature`), feature document path, branch, and next step; it MUST NOT hold a task list
or phase history, and MUST be updated when the next step changes. The feature document
path MUST be `openspec/changes/{active-change}/feature.md`. Format follows
`session-status-contract`.
(Previously: SDD-only, phase-driven format.)

#### Scenario: File updated on a phase transition

```gherkin
Scenario: File updated on a phase transition
  Given an active change in the spec phase
  When the orchestrator advances to the design phase
  Then "SESSION_STATUS.md" at the repo root reflects phase "design"
  And it lists the completed phases with timestamps
```

#### Scenario: Feature-route pointer keeps Active change

```gherkin
@happy
Scenario: Feature-route pointer keeps Active change
  Given a feature-route change "my-feature" with next step T2
  When the leader writes "SESSION_STATUS.md"
  Then it names Active change "my-feature", route "feature", the feature document path, branch and next step
  And archon route change discovery resolves "my-feature" from it
```

#### Scenario: Pointer never names a path outside the change folder

```gherkin
@security @error
Scenario: Pointer never names a path outside the change folder
  Given a feature-route pointer whose document path is "../../etc/feature.md"
  When the leader resumes from it
  Then it MUST NOT read a document outside openspec/changes/{active-change}/
```

### Requirement: Crash recovery from root

If the agent is closed unexpectedly, `SESSION_STATUS.md` MUST remain at the repo root.
On the next session the orchestrator MUST read it FIRST to restore context before any
other action. The Claude SessionStart hook MUST print the file under a route-neutral
header (no "SDD" wording) with an instruction to read it first and, when it names a
feature document, to read that document and reconcile with `git status` and `git diff`
before acting. The hook MUST print the contents as-is without parsing, and MUST print
nothing when the file is absent.
(Previously: header and instruction were SDD-specific.)

#### Scenario: Resuming after an unexpected close

```gherkin
Scenario: Resuming after an unexpected close
  Given a "SESSION_STATUS.md" left at the repo root from a previous session
  When a new session starts
  Then the orchestrator reads it before evaluating any phase transition
```

#### Scenario: Recovery hook output is route-neutral

```gherkin
@happy
Scenario: Recovery hook output is route-neutral
  Given a "SESSION_STATUS.md" at the project root
  When the SessionStart hook runs
  Then its header does not contain "SDD"
  And it instructs reading any named feature document and reconciling with git status and git diff
```

#### Scenario: Hook prints nothing without a status file

```gherkin
@edge
Scenario: Hook prints nothing without a status file
  Given no "SESSION_STATUS.md" at the project root
  When the SessionStart hook runs
  Then it exits zero with no output
```

#### Scenario: Hook never executes status contents

```gherkin
@security
Scenario: Hook never executes status contents
  Given a "SESSION_STATUS.md" containing "$(rm -rf ~)"
  When the SessionStart hook runs
  Then it prints the text verbatim
  And it MUST NOT evaluate or execute the file contents
```

### Requirement: Archived with the change

On the SDD route, during `sdd-archive` the file MUST be MOVED into the archived change
folder and removed from the root. On the feature route, the closing work-unit commit MUST
move it into `openspec/changes/archive/YYYY-MM-DD-{name}/` with the change folder and
remove it from the root. A file whose Active change names a different change MUST NOT be
archived into this change.
(Previously: SDD-only; included a stale engram-mode clause, now dropped.)

#### Scenario: Session status archived with the feature

```gherkin
Scenario: Session status archived with the feature
  Given a completed change being archived in openspec mode
  When sdd-archive runs
  Then "SESSION_STATUS.md" is moved into the archived change folder
  And no "SESSION_STATUS.md" remains at the repo root
```

#### Scenario: Feature-route close archives the pointer

```gherkin
@happy
Scenario: Feature-route close archives the pointer
  Given a feature-route change "my-feature" with every task done
  When the closing commit moves the folder to the archive
  Then "SESSION_STATUS.md" is inside the archived folder
  And no "SESSION_STATUS.md" remains at the repo root
```

#### Scenario: Another change's status is not archived

```gherkin
@security @error
Scenario: Another change's status is not archived
  Given "SESSION_STATUS.md" names Active change "other-change"
  When "my-feature" is closed
  Then the file MUST NOT be moved into the "my-feature" archive folder
```
