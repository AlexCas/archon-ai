# odd-routing Specification

<!-- [[odd-routing]] · [[odd-role-workers]] · [[odd-feature-route]] · [[odd-review]] · Gherkin: [odd-routing.feature](odd-routing.feature) -->

## Purpose

The ODD front door of the generated leader prompt (`CLAUDE.md` / `AGENTS.md`, rendered by
`archon init`): authorize first, ask only for genuine decisions, classify size by
understanding/risk/resumability, run small work inline, send large work to the [[odd-feature-route]]
by default with SDD as a bounded fallback, and delegate only for a named reason. Each named reason
names the [[odd-role-workers]] worker that receives it; SDD phase delegation (Rule 3) is unchanged.
Prose-only; no Go runtime change.

## Requirements

### Requirement: Authorization-First Intake

The leader MUST decide, before any other step, whether the request authorizes a change.
A read-only request (question, explanation, review) MUST stay read-only: the leader MUST NOT
write files, commit, change state, or start an SDD phase for it.

#### Scenario: Read-only request never writes

```gherkin
@happy @security
Scenario: Read-only request never writes
  Given the user asks "Revisa este PR"
  When the leader handles the request
  Then it answers with findings only
  And it MUST NOT write files, commit, or start an SDD phase
```

#### Scenario: Change request is authorized

```gherkin
@happy
Scenario: Change request is authorized
  Given the user explicitly asks to fix a typo in README.md
  When the leader handles the request
  Then the request is treated as authorizing that change
```

### Requirement: Ask Only for Genuine Decisions

The leader MUST ask the user only for the decisions listed by "Autonomy Policy" below. It
MUST NOT ask for confirmation of routine, reversible steps it is already authorized to take,
including creating a branch, committing, and delivering as `autonomy.delivery` allows.

#### Scenario: Destructive action requires a decision

```gherkin
@error @security
Scenario: Destructive action requires a decision
  Given an authorized change that would delete a tracked directory
  When the leader reaches that step
  Then it reports "Needs your decision" and waits
  And it MUST NOT perform the deletion without the user's answer
```

#### Scenario: Routine step is not asked

```gherkin
@edge
Scenario: Routine step is not asked
  Given an authorized small edit
  When the leader runs the existing test suite
  Then it does not ask the user for permission to run it
```

### Requirement: Autonomy Policy

Every authorized change MUST run from the request to delivery without asking for permission,
on every route. Only these decisions pause it, and they are always the user's: scope or an
ambiguity that changes the result; merge, release, tag, publish or deploy; deletion outside
the change, rewriting pushed history or any other step that cannot be undone; permissions,
credentials and security settings, including the `autonomy` section; a review that is
`escalated` or has `candidate: none`, or a judge that used its retries; and, on the SDD route,
the approvals set by `autonomy.sdd_approval`, a vague request, a preflight deviation in `phase` mode
and whether an unidentified project is web. So do outgoing commits that hold credentials,
private data or work that is not part of the change: the leader MUST read them before a push,
including what a merge commit introduced.

`autonomy.delivery` in `.archon/config.yaml` MUST be read as `pr` when absent or empty (push the work
branch and open the pull request), `push` (push and stop) or `commit` (stop at local
commits); any other value, a misspelled section name, an unknown key in the section or an unreadable file MUST mean `commit`. No value MAY allow a merge, a push to the
default branch or a force-push. Delivery MUST wait for the tests and the review the route
requires, or for the user's decision to go on without them, and MUST commit only the files of
the change. What the user says in the conversation wins over the config. On every
route, a request to continue earlier work that finds no `SESSION_STATUS.md` and an archive commit
that the remote or a pull request lacks MUST continue at delivery, unless a pull request of the
branch was merged or closed, the default branch holds the archived folder, or the change document
says to keep the work local. Any other request MUST NOT deliver that earlier work, only mention it. The leader MUST end
with one report: what changed, why, how it was tested, what was not, and the pull request.

`archon config set` MUST reject an unsupported value for `autonomy.delivery` and
`autonomy.sdd_approval`; `archon config get` MUST print the value in force; `archon update`
and a repeated `archon init` MUST keep the section as it is, and absent when it is absent. An
unknown key in the section, a top-level key that is a near miss of `autonomy` or starts with it, and one of its
keys, or a near miss of one, at the top level MUST be errors, never ignored. A save from `archon tui` MUST keep the
section that is on disk and MUST NOT replace a file it cannot read. When the push works and the pull
request cannot be opened, the leader MUST report both facts. `archon init`, `archon update`
and `archon tui` MUST announce the automatic delivery and the single plan approval when they bring this policy
to a project, each one only when the user has not chosen its value; `archon update --check` MUST word it
as pending.

#### Scenario: Reviewed work is delivered without asking

```gherkin
@happy
Scenario: Reviewed work is delivered without asking
  Given an authorized change with passing tests and a passing review
  And .archon/config.yaml has no autonomy section
  When the leader reaches delivery
  Then it pushes the work branch and opens one pull request without asking
  And it reports what changed, why and how it was tested
```

#### Scenario: Merge always waits for the user

```gherkin
@security
Scenario: Merge always waits for the user
  Given an open pull request with green checks and any value of autonomy.delivery
  When the user has not asked for the merge
  Then the leader MUST NOT merge it
```

#### Scenario: Unknown delivery value is the most cautious one

```gherkin
@security @edge
Scenario: Unknown delivery value is the most cautious one
  Given .archon/config.yaml sets autonomy.delivery to "merge"
  When the effective delivery mode is read
  Then it is "commit"
```

#### Scenario: Misspelled section is an error

```gherkin
@security @error
Scenario: Misspelled section is an error
  Given .archon/config.yaml writes "Autonomy:" with delivery "commit"
  When archon loads the configuration
  Then it fails and names the misspelled key
```

#### Scenario: Interrupted delivery resumes

```gherkin
@edge
Scenario: Interrupted delivery resumes
  Given a work branch with an archive commit that was never pushed
  When the user asks a new session to continue it and there is no SESSION_STATUS.md
  Then the leader continues at delivery as autonomy.delivery says
```

#### Scenario: Second review failure pauses the work

```gherkin
@error
Scenario: Second review failure pauses the work
  Given a review that failed again after its one correction
  When the leader reads the escalated verdict
  Then it reports "Needs your decision" and does not deliver
```

### Requirement: Size Classification by Understanding, Risk and Resumability

The leader MUST classify authorized work as small or large by understanding, risk and
resumability, using an approximate inline evidence budget and an explicit resume test:
"if the session stopped now, could someone finish the work from the original request plus
`git diff` alone?" Work MAY be classified small only when the resume test passes, the work
is understood, and it is not high-risk. The leader MUST NOT classify by file count.
Unclear, high-risk, or resume-test-failing work MUST be classified large.
(Previously: large was "not-resumable-in-one-session" work, with no explicit resume test.)

#### Scenario: File count does not decide size

```gherkin
@edge
Scenario: File count does not decide size
  Given a well-understood rename touching many files with no behavior change
  When the leader classifies the work
  Then the classification cites understanding, risk and resumability
  And file count is not the stated reason
```

#### Scenario: High-risk work is never classified small

```gherkin
@error @security
Scenario: High-risk work is never classified small
  Given an authorized change to permission or security handling
  When the leader classifies the work
  Then it MUST NOT classify the work as small
```

#### Scenario: Failing resume test classifies work large

```gherkin
@happy
Scenario: Failing resume test classifies work large
  Given understood, low-risk work whose plan could not be finished from the request plus git diff
  When the leader applies the resume test
  Then the work is classified large
```

#### Scenario: Passing resume test allows small

```gherkin
@happy
Scenario: Passing resume test allows small
  Given an understood, low-risk typo fix finishable from the request plus git diff
  When the leader applies the resume test
  Then the work is classified small
```

### Requirement: Route by Size

Small work MUST run inline on the leader, and its commit MUST be its document: the body says
what changed, why, what was tested and what was not. Large work MUST take the [[odd-feature-route]]
by default (`openspec/changes/{name}/feature.md`, no `state.yaml`, no phases), including
high-risk work (security, permissions, data loss, shared contracts), which MUST then pass
a high-tier `archon review` ([[odd-review]]) before Close. Large work MUST take the SDD
route (phases, preflight including the 800-line PR review budget, Vague Request Guard,
Human Review Gate) only when: (i) the change already has a `state.yaml`; or (ii) the user
explicitly asks for SDD. A change with `state.yaml` MUST stay on SDD; a folder with only
`feature.md` is on the feature route. `archon route` MAY be used as a helper but MUST NOT
be required before acting. `track: fast` MUST be used only on explicit user request.

#### Scenario: Small work runs inline

```gherkin
@happy
Scenario: Small work runs inline
  Given authorized work classified small
  When the leader routes it
  Then it is done inline without SDD phases or state.yaml
  And its commit body says what changed, why, what was tested and what was not
```

#### Scenario: Large work takes the feature route

```gherkin
@happy
Scenario: Large work takes the feature route
  Given authorized work classified large with no existing change
  When the leader routes it
  Then it creates openspec/changes/{name}/feature.md and no state.yaml
```

#### Scenario: In-flight or requested SDD stays on SDD

```gherkin
@edge
Scenario: In-flight or requested SDD stays on SDD
  Given large work whose change has a state.yaml, or the user asked for SDD
  When the leader routes it
  Then the existing SDD flow and its gates apply
  And fast is not selected unless the user explicitly asked for it
```

#### Scenario: High-risk large work stays on the feature route behind a high-tier review

```gherkin
@happy
Scenario: High-risk large work stays on the feature route behind a high-tier review
  Given authorized large work changing permission handling and no state.yaml
  When the leader routes it
  Then it takes the feature route
  And Close requires a passing high-tier archon review verdict
```

#### Scenario: High-risk work cannot close without review

```gherkin
@security @error
Scenario: High-risk work cannot close without review
  Given high-risk feature-route work with no passing, unburned high-tier verdict
  When the leader would close the change
  Then it MUST NOT close without a passing verdict or, when no candidate can be frozen, the user's explicit decision
```

### Requirement: Delegate Only for a Named Reason

The leader MUST delegate only for one named reason: Exploration, Parallel writers, Context
backstop, or Independent verifier, stating that reason. When in doubt it MUST stay inline. Each
reason MUST name its worker in the rendered table: Exploration → `archon-explorer`; Parallel
writers and Context backstop → `archon-writer`; Independent verifier → `archon-verifier`. Outside
the SDD route the leader MUST delegate to that worker and MUST NOT pass a per-call model (the
worker definition is the model gate). On the SDD route, phase delegation to `archon-<phase>`
is unchanged. The leader remains the only agent that commits.

#### Scenario: Delegation states its reason

```gherkin
@happy
Scenario: Delegation states its reason
  Given the leader needs an independent check of finished work
  When it delegates
  Then the handoff names "Independent verifier" as the reason
```

#### Scenario: Unnamed delegation stays inline

```gherkin
@edge @security
Scenario: Unnamed delegation stays inline
  Given no named reason applies to a step
  When the leader decides how to run it
  Then it MUST NOT delegate the step
```

#### Scenario: Rendered table names a worker per reason

```gherkin
@happy
Scenario: Rendered table names a worker per reason
  Given archon init renders CLAUDE.md and AGENTS.md
  When the named-reason table is read
  Then Exploration names archon-explorer, Independent verifier names archon-verifier
  And Parallel writers and Context backstop name archon-writer
```

#### Scenario: Write work is never sent to a read-only worker

```gherkin
@security @error
Scenario: Write work is never sent to a read-only worker
  Given a task that edits source files
  When the leader delegates it
  Then it MUST NOT delegate it to archon-explorer or archon-verifier
```

#### Scenario: SDD phases keep their phase agents

```gherkin
@edge
Scenario: SDD phases keep their phase agents
  Given a change with an existing state.yaml
  When the leader runs its next phase
  Then it delegates to "archon-<phase>" as Rule 3 states
```

### Requirement: Public States

User-facing status MUST use exactly four states: `Working`, `Checking`, `Ready`,
`Needs your decision`. Artifacts and templates MUST use the English labels; chat MUST
translate them into the user's language.

#### Scenario: Chat translates public states

```gherkin
@happy
Scenario: Chat translates public states
  Given a Spanish-speaking user and a pending scope decision
  When the leader reports status in chat
  Then it uses the Spanish equivalent of "Needs your decision"
```

#### Scenario: Unknown state label is not emitted

```gherkin
@error
Scenario: Unknown state label is not emitted
  Given rendered CLAUDE.md
  When its public states are read
  Then they are exactly Working, Checking, Ready, Needs your decision
```

### Requirement: Harness Parity and Rendered Template Content

The ODD prose MUST render identically in `CLAUDE.md` (Claude) and `AGENTS.md` (OpenCode);
only per-harness Rules blocks MAY differ. Rendered files MUST NOT mandate `archon route`
and MUST retain the archive-ordering lines (single-PR archive commit before the PR; Feature
Branch Chain archive on the tracker before merge to `main`).

#### Scenario: Both harnesses render the ODD front door

```gherkin
@happy
Scenario: Both harnesses render the ODD front door
  Given archon init renders CLAUDE.md and AGENTS.md
  When both are read
  Then each contains the authorization, decision, routing, delegation and state prose
  And neither mandates running archon route
```

#### Scenario: Archive-ordering lines survive init

```gherkin
@edge
Scenario: Archive-ordering lines survive init
  Given archon init is run with default config
  When the rendered CLAUDE.md and AGENTS.md are read
  Then both contain the single-PR and Feature Branch Chain archive-ordering lines
```
