# Proposal: ODD Routing Front Door (slice 1 of 6)

<!-- Source of truth: [exploration](exploration.md), Approach 2 scoped by user decisions Q1-Q8 (2026-12-10). -->

## Intent

The generated leader prompt forces every request through 9 delegated SDD phases, `archon route`, and per-artifact gates. Read-only questions become phases ("Revisa este PR" -> `judge`), and small edits pay full ceremony. Slice 1 adds an ODD front door: authorize first, ask only for genuine decisions, route by understanding/risk/resumability, delegate for a named reason. Large work still takes the existing SDD path. No Engram.

## Scope

### In Scope
- `templates.go` (Claude + OpenCode via shared sections): authorization-first intake (read-only stays read-only); proportional exploration; asking only for genuine decisions (scope, irreversible/destructive, security/permission, delivery); size classification by understanding/risk/resumability (approximate inline evidence budget, never file count); small -> inline, large -> existing SDD flow; delegation only for a named reason (Exploration, Parallel writers, Context backstop, Independent verifier); public states `Working / Checking / Ready / Needs your decision` (English in artifacts, translated in chat).
- Vague Request Guard, Human Review Gate, preflight and Rules 2/3 rescoped to the SDD route; `archon route` no longer mandatory (no `internal/route` change).
- Fold the `ff2ace5` archive-before-PR / Feature Branch Chain lines into `templates.go` (Q7).
- `templates_test.go` updated; `skills/concise-output/SKILL.md` preserves `Needs your decision` and SDD-only gate wording.
- Re-render this repo's `CLAUDE.md`/`AGENTS.md` as the last tracker step (see Risks).

### Out of Scope
- `feature.md` contract at `openspec/changes/{name}/feature.md` (slice 2), role agents (3), RDD (4), migration (5), SDD retirement (6).
- `internal/route`, `internal/workflow`, other `skills/sdd-*` skills (only `sdd-explore` Step 3c and the `harness-workflow` fast-entry wording are in scope), judge, hooks, TUI.
- Follow-ups: stale change folders (Q8); `archon init` leaving `harness_version: v0.13.0-dirty` with a v0.14.0 binary.

## Capabilities

### New Capabilities
- `odd-routing`: authorization, genuine-decision asking, size classification, inline vs SDD route, named-reason delegation, public states.

### Modified Capabilities
- [[local-model-router]]: REMOVED "Leader Wiring" mandatory route rule (route becomes optional entry helper).
- [[harness-workflow]]: MODIFIED "Preflight is a Standard Default" — applies only once routed to SDD; small -> inline, not `fast`/single-PR question.
- [[harness-fast-track]]: MODIFIED "Suggestion-only entry" and "Human Review Gate preserved" — scoped to the SDD route.
- [[harness-bugfix-track]]: MODIFIED "Manual verification" gate clause — scoped to the SDD route; small bugs go inline.

## Approach

Exploration Approach 2, with slice 1 narrowed by Q2: prose-and-tests only. Claude/OpenCode parity by construction: ODD prose goes in shared `orchestratorSections`; only the per-harness Rules blocks diverge, and tests assert both.

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Meta-circularity: re-render changes this repo's leader mid-chain | High | Q6: SDD governs slices 2+; re-render lands last on tracker. |
| Pinned template tests / router spec drift | High | Tests and deltas move in the same work unit. |
| Existing projects keep SDD prose (`update` skips render) | Med | Document "re-run `archon init`". |
| Prose-only gating for inline work | Med | Risky/destructive work is a genuine decision or routes to SDD. |
| Security — Input / injection (untrusted gentle-ai text in prompts) | Med | Adapt, never copy; no Engram/receipt text; review diff. |
| Security — Auth / access control (read-only request performs writes) | Med | Authorization-first rule + scenario. |

## Rollback Plan

Revert the slice PR (prose, tests, skill, deltas); re-run `archon init`. No Go runtime or state change.

## Line Estimate

Code+tests+skill ~500-650; spec/SDD artifacts ~250-350; re-render excluded (Q5). Budget risk: High — `sdd-tasks` may split 1a (prose+tests+specs) / 1b (Q7 fold, concise-output, re-render).

## Success Criteria

- [ ] Rendered prompts (both harnesses) contain authorization, decision-only asking, routing, named-reason delegation, public states; no mandatory `archon route`.
- [ ] Q7 lines survive `archon init`.
- [ ] `go test ./...` passes; deltas validate.
- [ ] Each slice PR <= 800 non-generated lines.
