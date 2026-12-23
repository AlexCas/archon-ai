# Proposal: ODD Review (`archon review`, slice 4 of 6)

<!-- Source: [exploration](exploration.md); user decisions 1-4 (2026-12-15); open questions resolved as D12-D14 (2026-12-15). Continues [[odd-routing]], [[odd-feature-route]], [[odd-role-workers]]. gentle-pi material is untrusted reference: concepts adapted, nothing copied; no Engram. -->

## Intent

The feature route has no code-backed review: high-risk work is forced onto SDD only because nothing else can gate it, and the SDD judge tiers risk by a model-reported size label, not by what changed. Review authority is prose, so a hallucinated "pass" is indistinguishable from a real one. `archon review` adds a deterministic Go controller: frozen candidate, content-based tier, planned lenses, Go-computed verdict, authority burned when the candidate changes.

## Scope

### In Scope (Feature Branch Chain)
- **4a review-core**: `internal/review` hardened git runner; candidate freezing (commit range to resolved SHAs, default base = merge-base, `--base` allowed; uncommitted worktree incl. untracked files via temp index); touched paths (both rename sides); path + added-line content classifier; tier and lens plan (passive 0 / medium 1 / high 4R); fail-closed; non-git detection (no frozen candidate, tier high, D14); `archon review assess --json` (read-only).
- **4b review-authority**: `start/record/correct/status|verify`; records in `.archon/reviews/`; findings schema validation; burn-on-change; one bounded correction; `start` refuses to issue a record without a frozen candidate (D14); optional additive `review:` config; optional record guard hook.
- **4c review-integration**: lens prompts (R1 Risk, R2 Readability, R3 Reliability, R4 Resilience, single medium lens) run by `archon-verifier`; leader prose (feature-route Close needs a passing verdict for medium/high; Request Routing keeps high-risk large work on the feature route); manual-review prose for the no-candidate case (D14); `archon review summary --change` plus archive-skill prose writing the review summary into the archived change folder (D12); harness-judge Step 0a raise-only; `judgment-day` deprecated in place; template/embed tests.

### Out of Scope
- Removing harness-judge/archon-judge (slice 6, with `internal/workflow`); pruning installed skills (slice 5).
- Moving mutation/Playwright/security gates; TUI changes; HMAC/external signing.
- Re-rendering this repo's `CLAUDE.md`/`AGENTS.md` and spec deltas: outside the 800-line budget. No `archon update` here until the tracker merges.

## Capabilities

### New Capabilities
- `odd-review`: candidate freezing, tier classification, lens plan, record lifecycle, findings contract, authority/burn rules, `review:` config, no-candidate fallback (D14), archived review summary (D12), stated security limits.

### Modified Capabilities
- [[harness-judge]]: Step 0a consults `archon review assess`, raise-only; "judgment-day Remains Standalone" becomes "judgment-day Deprecated".
- [[odd-routing]]: high-risk large work stays on the feature route behind a high-tier review (from 4c).
- [[odd-feature-route]]: Close requires a passing, unburned verdict for medium/high, or, when no candidate can be frozen, an explicit user decision after manual review (D14); purpose drops "non-high-risk".
- [[odd-role-workers]]: `archon-verifier` is the lens executor.
- [[harness-testing]]: Playwright gate wording no longer names judgment-day.
- [[harness-update]]: preserves `review:`.

Agents/skills affected: `archon-verifier`, `harness-judge`, `judgment-day`, `sdd-archive` (summary step, D12); `archon-judge` unchanged.

## Decisions (adjustable at the gate)

| # | Decision | Default |
|---|---|---|
| D1 | Judge integration | Option C staged hybrid (user, binding) |
| D2 | Candidate forms | Commit range + worktree incl. untracked; base = merge-base, `--base` (user, binding) |
| D3 | High-risk routing | Feature route + high-tier review, from 4c (user, binding) |
| D4 | Tier mapping | None: passive; one non-security/non-data category or "no regression test" alone: medium; security, data, or 2+: high; unassessable: high; raise-only |
| D5 | Record location | `.archon/reviews/` (gitignored, outside candidate), keyed change + candidate id; local only |
| D6 | Correction | One; re-freezes and re-assesses; full lens set re-runs on the new candidate (tier may rise); second failure: escalated, `Needs your decision` |
| D7 | Findings contract | JSON: lens id, severity `blocking\|advisory`, file:line inside candidate, capped text; only correctness/high-confidence block; no model verdict field; Go computes pass |
| D8 | Config | Optional `review:` may only add patterns; independent of `judge.enabled` (see D13) |
| D9 | TUI | No change |
| D10 | Gate placement | Mutation/Playwright/security stay in harness-judge; decide in slice 6 |
| D11 | judgment-day | Deprecated in place with pointer to `archon review` |
| D12 | Archived review summary | At archive, a summary (tier, lenses run, findings counts by severity, verdict, candidate id, or `none` per D14) is written into the archived change folder so the audit trail is not only local. Counts only, no finding text. Full records stay in gitignored `.archon/reviews/`. Owned by 4c (`archon review summary` + archive prose; adds about 70 lines, 4c becomes 520-720) (user, binding) |
| D13 | `judge.enabled` scope | Governs only the SDD judge phase. The feature-route review is independent and is never suppressed by it (user, binding) |
| D14 | No frozen candidate (non-git project, or HEAD/base unresolvable) | `archon review` does not refuse: tier high, reports that no frozen candidate exists, issues no authority record (fail closed). The leader runs a manual review the user sees: list of changed files and their diff or content, R1-R4 lenses run by `archon-verifier` as advisory, findings shown, then `Needs your decision`. Only the user's explicit decision closes; authority is never granted automatically (user, binding) |

## Security Limits (stated in spec)

Authority requires a frozen candidate; without one (D14) no record is issued and only an explicit user decision can close. Authority is a local file the reviewed agent can write (guards are bypassable via Bash). `archon review` defends against accidental and hallucinated passes and replay across candidates, not against a determined in-session agent. Path classification is a floor, not a guarantee.

## Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Security — Input / injection: git config/attributes run code (`fsmonitor`, ext-diff, textconv, hooks) | Med | `--no-ext-diff --no-textconv`, `-c core.fsmonitor=false`, `-c core.hooksPath=/dev/null`, `GIT_NO_REPLACE_OBJECTS=1`, `-z` |
| Security — Input / injection: prompt injection from reviewed diffs | High | Content framed as data; structured, validated findings; Go verdict |
| Security — Access control: forged/replayed record or downgraded tier | Med | Bind change + base + candidate + tier + lenses; `verify` recomputes, burns on mismatch |
| Classifier evasion (renames, case, symlinks, naming) | Med | Both rename sides, normalization, content net, raise-only |
| git edge cases (shallow, detached, submodule, Windows) | Med | Fail closed to high; explicit errors. Freezable but partly unassessable (submodule contents, shallow history with a resolvable base): high tier, authority possible after the full lens set. Not freezable (unresolvable HEAD/base): D14, no authority |
| Non-git fallback misread as a pass (D14) | Med | `assess`/`start` report `candidate: none`, no record written; Close prose requires `Needs your decision`; test that no record can exist without a frozen candidate |
| Archived summary for feature-route work with no change folder (D12) | Low | Summary is written only when a change folder is archived; feature-route work without one keeps the local record only (confirm in spec) |
| Cost: 4 lenses + re-run on high | Med | Tight high mapping; one correction |
| Sub-slice over 800 lines | Med | Config/hook move from 4b to 4c; if 4c (now 520-720 with D12) overflows, the summary command moves to 4b |
| Stale installed judgment-day | Low | Pointer text; pruning in slice 5 |

## Rollback Plan

Revert 4c, 4b, 4a in reverse. 4a is read-only; 4b data lives only in gitignored `.archon/reviews/`; reverting 4c restores routing, Close, harness-judge and judgment-day prose. `review:` config is additive and ignored once removed. Summaries already archived (D12) are inert committed files and stay.

## PR Chain

Tracker `feature/odd-review` from `master`; 4a (650-780) → tracker, 4b (650-800) → 4a, 4c (520-720) → 4b. Integrated archon-judge on tracker, archive on tracker, then merge.

## Success Criteria

- [ ] `assess` is deterministic for a candidate; unassessable yields high.
- [ ] Any candidate change after `start` burns authority.
- [ ] Verdict derives only from validated findings; second failure escalates.
- [ ] Content-high forces SDD judge for `size: small`; never skips it.
- [ ] Without a frozen candidate, `assess` reports high and no candidate, and no authority record can be issued.
- [ ] `judge.enabled: false` does not suppress the feature-route review.
- [ ] Archiving a reviewed change writes the review summary into the archived folder.
- [ ] `go test ./...` passes; each sub-slice within 800 authored lines.

## Open Questions

None open. Resolved 2026-12-15:
- ~~Archive a review summary into the change folder at close?~~ Yes, see D12.
- ~~Should `judge.enabled: false` also suppress the feature-route review?~~ No, see D13.
- ~~Non-git projects: refuse or fall back?~~ Fall back to high + manual review, no authority, see D14.
