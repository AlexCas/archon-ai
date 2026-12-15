# Delta for odd-routing

<!-- [[odd-routing]] · [[odd-feature-route]] · [[odd-review]] · [proposal](../../proposal.md) · Gherkin: [odd-routing.feature](odd-routing.feature) -->

D3: high-risk large work stays on the [[odd-feature-route]] behind a high-tier
`archon review`. Effective from sub-slice 4c; until 4c merges, rendered prose keeps
sending high-risk work to SDD.

Note: "Route by Size" was defined in the odd-execution delta but is absent from the
current main spec (dropped when odd-agents was archived). It is therefore ADDED here, in
full, with the D3 change applied, rather than MODIFIED.

## ADDED Requirements

### Requirement: Route by Size

Small work MUST run inline on the leader. Large work MUST take the [[odd-feature-route]]
by default (`openspec/changes/{name}/feature.md`, no `state.yaml`, no phases), including
high-risk work (security, permissions, data loss, shared contracts), which MUST then pass
a high-tier `archon review` ([[odd-review]]) before Close. Large work MUST take the SDD
route (phases, preflight including the 800-line PR review budget, Vague Request Guard,
Human Review Gate) only when: (i) the change already has a `state.yaml`; or (ii) the user
explicitly asks for SDD. A change with `state.yaml` MUST stay on SDD; a folder with only
`feature.md` is on the feature route. `archon route` MAY be used as a helper but MUST NOT
be required before acting. `track: fast` MUST be used only on explicit user request.
Sub-slice: 4c.
(Previously, in odd-execution: high-risk large work was forced onto the SDD route.)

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
  Then it MUST NOT close without a passing verdict or, under D14, the user's explicit decision
```
