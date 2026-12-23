# Delta for harness-testing

<!-- [[harness-testing]] · [[harness-judge]] · [proposal](../../proposal.md) · Gherkin: [harness-testing.feature](harness-testing.feature) -->

Sub-slice 4c. Wording only: the Playwright gate runs after the single focused judge, not
after `judgment-day` (deprecated, D11). Gate behavior is unchanged.

## MODIFIED Requirements

### Requirement: Playwright execution after verify and judge

When `playwright.enabled` is true, the generated Playwright suite MUST run as a
judge-phase gate, AFTER `sdd-verify` and AFTER the single focused judge review
([[harness-judge]] via `archon-judge`) passes. A failing scenario MUST fail the gate and
feed the auto re-apply loop. When disabled, the gate is skipped. A `judgment-day` result
MUST NOT stand in for the judge review.
(Previously: the gate ran after `judgment-day` passed.)

#### Scenario: Playwright gate runs after the judge review passes

```gherkin
@happy
Scenario: Playwright gate runs after the judge review passes
  Given playwright.enabled is true
  And the single archon-judge review has passed for the change
  When the judge phase evaluates gates
  Then the Playwright suite is executed
  And a failing scenario produces a fail verdict that enters the re-apply loop
```

#### Scenario: judgment-day pass does not open the Playwright gate

```gherkin
@security @edge
Scenario: judgment-day pass does not open the Playwright gate
  Given playwright.enabled is true and only judgment-day reported pass
  When the judge phase evaluates gates
  Then the system MUST NOT treat the judge review as passed
```
