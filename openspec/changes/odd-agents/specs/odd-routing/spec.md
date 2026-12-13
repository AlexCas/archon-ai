# Delta for odd-routing

<!-- [[odd-routing]] · [[odd-role-workers]] · [[odd-feature-route]] · [proposal](../../proposal.md) · Gherkin: [odd-routing.feature](odd-routing.feature) -->

Each named delegation reason now names the worker that receives it, so ODD delegation lands
on an [[odd-role-workers]] agent instead of an `archon-<phase>` agent. SDD phase delegation
(Rule 3) is unchanged. Sub-slice **3b** (template prose).

| Requirement | Delta | Sub-slice |
|-------------|-------|-----------|
| Delegate Only for a Named Reason | MODIFIED | 3b |

## MODIFIED Requirements

### Requirement: Delegate Only for a Named Reason

The leader MUST delegate only for one named reason: Exploration, Parallel writers, Context
backstop, or Independent verifier, stating that reason. When in doubt it MUST stay inline. Each
reason MUST name its worker in the rendered table: Exploration → `archon-explorer`; Parallel
writers and Context backstop → `archon-writer`; Independent verifier → `archon-verifier`. Outside
the SDD route the leader MUST delegate to that worker and MUST NOT pass a per-call model (the
worker definition is the model gate). On the SDD route, phase delegation to `archon-<phase>`
is unchanged. The leader remains the only agent that commits.
(Previously: the reasons named no worker; delegation target was unspecified.)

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
