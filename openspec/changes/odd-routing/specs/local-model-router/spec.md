# Delta for local-model-router

<!-- [[local-model-router]] · [[odd-routing]] · [proposal](../../proposal.md) · Gherkin: [local-model-router.feature](local-model-router.feature) -->

`archon route` stops being a mandatory leader step. The router binary, its precedence
rules, JSON contract and `sdd-router` classifier are unchanged; only the leader wiring
requirement is removed.

## REMOVED Requirements

### Requirement: Leader Wiring (orchestratorRules)

(Reason: [[odd-routing]] replaces the mandatory "run `archon route` before delegating a
phase" rule with authorization-first intake and size-based routing. A keyword router that
turns read-only requests into phases ("Revisa este PR" -> `judge`) must not gate every
request.)
(Migration: Remove the routing rule from `orchestratorRulesClaude` and
`orchestratorRulesOpencode` in `internal/initcmd/templates.go`; update
`templates_test.go` assertions that pin the rule text and its ordering before the
delegation rule. The main `local-model-router.feature` scenario "archon init generates
CLAUDE.md with archon route instruction" becomes stale; it is superseded by this delta's
removal-check scenario (its cleanup is an open question because `.feature` files stay
put outside the spec phase). `archon route`
remains available as an optional helper until the retirement slice.)

Removal check (see `.feature`): "Rendered leader prompt does not mandate archon route".
