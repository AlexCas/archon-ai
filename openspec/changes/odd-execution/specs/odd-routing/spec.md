# Delta for odd-routing

<!-- [[odd-routing]] · [[odd-feature-route]] · [proposal](../../proposal.md) · Gherkin: [odd-routing.feature](odd-routing.feature) -->

Slice 2 makes the [[odd-feature-route]] the default for large work and replaces the
"not-resumable-in-one-session" wording with an explicit resume test. SDD stays a bounded
fallback, selected by a mechanical marker (`state.yaml`).

## MODIFIED Requirements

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

Small work MUST run inline on the leader. Large work MUST take the [[odd-feature-route]]
by default (`openspec/changes/{name}/feature.md`, no `state.yaml`, no phases). Large work
MUST take the existing SDD route (phases, preflight including the 800-line PR review
budget, Vague Request Guard, Human Review Gate) only when: (i) the change already has a
`state.yaml`; (ii) the user explicitly asks for SDD; or (iii) the work is high-risk
(security, permissions, data loss, shared contracts), until native RDD lands. A change
with `state.yaml` MUST stay on SDD; a folder with only `feature.md` is on the feature
route. `archon route` MAY be used as a helper but MUST NOT be required before acting.
`track: fast` MUST be used only on explicit user request.
(Previously: all large work took the SDD route.)

#### Scenario: Small work runs inline

```gherkin
@happy
Scenario: Small work runs inline
  Given authorized work classified small
  When the leader routes it
  Then it is done inline without SDD phases or state.yaml
```

#### Scenario: Large work takes the feature route

```gherkin
@happy
Scenario: Large work takes the feature route
  Given authorized, non-high-risk work classified large with no existing change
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

#### Scenario: High-risk large work stays on SDD

```gherkin
@security @error
Scenario: High-risk large work stays on SDD
  Given authorized large work changing permission handling
  When the leader routes it
  Then it MUST NOT take the feature route
  And the SDD route with its gates applies
```
