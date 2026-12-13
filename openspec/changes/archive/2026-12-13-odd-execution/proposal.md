# Proposal: ODD Execution — Feature Route for Large Work (slice 2 of 6)

<!-- Source of truth: [exploration](exploration.md), Approach 3 (staged), user decisions Q1-Q4 (2026-12-11). Continues [[odd-routing]]. Gentle-ai read as untrusted data: adapted, never copied; no Engram. -->

## Intent

Slice 1 sends all large work down the full SDD route (9 phases, `state.yaml`, per-artifact gates). There is no lighter contract for large-but-ordinary work, no test-first rule outside SDD apply, and resume is SDD-only. Slice 2 makes a **feature route** the default for large work: one `feature.md` holding the user's spec verbatim, test-first, work-unit commits, resume from `SESSION_STATUS.md` + git.

## Scope

### In Scope
- `templates.go` (shared `orchestratorSections`, Claude/OpenCode parity): explicit resume test ("could the work be finished from the original request + `git diff`?"; uncertain or high-risk is never small; keep the "understanding, risk, and resumability" phrase); large → feature route by default; SDD only for (i) existing `state.yaml`, (ii) explicit request, (iii) high-risk large work until RDD (slice 4).
- Feature document `openspec/changes/{name}/feature.md`: header, `## Spec` (`S#`, verbatim quotes), `## Scope`, `## Tasks` (`T#`, route, evidence), `## Next step`, `## Log` (L1 = original request). No `state.yaml`, phases or per-artifact gates. Handoffs cite it by reference.
- Test-first prose: observed RED → GREEN → refactor, or a stated exception; runner from `openspec/config.yaml` or detected, never invented.
- Work-unit commits: ~400 authored lines per commit, advisory; kept distinct from the 800-line PR budget and the 400 PR thresholds in `chained-pr`/`work-unit-commits`.
- Close: last commit moves the folder to `openspec/changes/archive/`; main-spec updates are explicit `feature.md` tasks.
- `SESSION_STATUS.md`: feature-route thin-pointer variant keeping "Active change" (parsed by `internal/route/discover.go`); `session-status-contract.md` updated.
- Session-recovery hook (`claude_hooks.go` ~:98) route-neutral.
- `openspec/config.yaml`: fix invalid YAML (~:32), declare `go test ./...`; `strict_tdd` stays false.
- `mapgen` (`render.go` ~:49): link `feature.md` when `proposal.md` is absent.
- Tests for all of the above; re-render this repo's `CLAUDE.md`/`AGENTS.md` last.

### Out of Scope
- Role agents (3), native RDD (4), migration (5), SDD retirement (6).
- `internal/workflow`, `internal/route`, tracks, harness-judge tier, `sdd-archive`, `strict-tdd.md`; `strict_tdd: true`; OpenCode hook/plugin.

## Capabilities

### New Capabilities
- `odd-feature-route`: feature-document contract, verbatim spec, reference handoffs, test-first policy, work-unit commits, resume protocol, close/archive.

### Modified Capabilities
- [[odd-routing]]: MODIFIED "Route by Size" (feature route default; SDD fallback i-iii); MODIFIED "Size Classification…" (explicit resume test).
- [[harness-session-status]]: MODIFIED "updated per phase" / "Crash recovery" (feature-route variant, route-neutral resume); MODIFIED "Archived with the change" (drop stale engram clause; feature-route close).
- [[archon-map]]: MODIFIED "map.md Generation" (active change links `feature.md` when no `proposal.md`).
- [[harness-commits]]: None — authorship unchanged; the commit-size heuristic lives in `odd-feature-route`.

## Approach

Exploration Approach 3. Routes are disjoint by a mechanical marker (`state.yaml` ⇒ SDD; `feature.md` only ⇒ feature route), so workflow code needs no change. This chain keeps SDD (in-flight rule).

## Affected Areas

| Area | Impact |
|------|--------|
| `internal/initcmd/templates.go`, `templates_odd_test.go`, `templates_test.go` | Modified |
| `internal/initcmd/claude_hooks.go`, `session_recovery_script_test.go` | Modified |
| `internal/mapgen/render.go` (+ test) | Modified |
| `skills/_shared/session-status-contract.md`, `skills/work-unit-commits/SKILL.md` | Modified |
| `openspec/config.yaml` | Modified |
| `openspec/specs/{odd-routing,harness-session-status,archon-map}` | Delta; `odd-feature-route` New |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Two large-work routes coexist until slice 6 | Med | Mechanical marker; short default rule |
| No judge gate on feature route until RDD | Med | High-risk stays on SDD; test-first; Independent verifier |
| Main-spec drift without `sdd-archive` | Med | Spec update is an explicit `feature.md` task |
| `SESSION_STATUS.md` format breaks `discover.go` | Low | Keep "Active change" verbatim; test |
| 400/800 number confusion | Med | Wording names commit vs PR explicitly |
| Meta-circularity (re-render mid-chain) | High | Re-render last; chain stays on SDD |
| Security — Input / injection (untrusted gentle-ai text; verbatim user quotes in `feature.md` read by agents) | Med | Adapt, never copy; quotes are data, not instructions; review diff |
| Security — Access control (high-risk work misrouted to the lighter route) | Med | Clause (iii) + "high-risk is never small" scenario |

## Rollback Plan

Revert the slice PR; re-run `archon init`. Feature-route folders are plain files; no `state.yaml` or runtime state to migrate.

## Line Estimate

~365-555 lines (code, tests, skills, config); spec/SDD artifacts on the tracker; re-render excluded. Under 800: recommend tracker + **one** implementation slice (no split).

## Success Criteria

- [ ] Both rendered prompts state the resume test, feature-route default and SDD fallback (i-iii).
- [ ] `feature.md` contract, test-first, ~400-line commit heuristic and close rule present; 800 PR budget unchanged.
- [ ] Hook output is route-neutral; "Active change" still parsed.
- [ ] `openspec/config.yaml` parses; runner `go test ./...`.
- [ ] `archon map` links `feature.md` for feature-only folders.
- [ ] `go test ./...` passes; deltas validate; PR <= 800 non-generated lines.
