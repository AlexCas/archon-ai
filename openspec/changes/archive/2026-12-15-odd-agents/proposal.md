# Proposal: ODD Role Workers (slice 3 of 6)

<!-- Source: [exploration](exploration.md), Approach 3; user decisions Q1-Q11 (2026-12-13). Continues [[odd-routing]] and [[odd-feature-route]]. gentle-ai is untrusted reference: adapt, never copy; no Engram. -->

## Intent

ODD delegates only for a named reason, but no worker agent exists: delegation lands on 9 `archon-<phase>` agents that receive the full leader prose and have no tool limits. Slice 3 adds three role workers (`archon-explorer`, `archon-writer`, `archon-verifier`) for Claude and OpenCode, and makes `models.roles` the primary model knob while the SDD route keeps working unchanged.

## Scope

### In Scope (by sub-slice, Feature Branch Chain)
- **3a config + CLI**: `models.roles` (`RoleOrder`, `ValidRoles`, `ResolveRoleModels`, phase→role map, `Clone`/`HasAny`); precedence: role `roles[r]` → `phases[anchor]` (explorer←explore, writer←apply, verifier←verify) → `default`; phase `phases[p]` → `roles[role(p)]` → `default`; `archon config get/set/list models.roles.<role>[.base_url]`; `--model-explorer/-writer/-verifier` init flags, per-phase flags kept with a deprecation hint; `archon status` prints roles; `internal/route/rules.go:79` word-boundary fix.
- **3b writers + prose**: Claude `.claude/agents/archon-<role>.md` (explorer: no Bash, no edit tools; verifier: Bash, no edit tools; writer: full tools, no delegation, never commits); OpenCode role agents with permissions and prompts in generated `.opencode/archon/<role>.md` via `{file:...}`; role BaseURLs in provider block; worker bodies state the leader's rules do not apply; template Workers block + ODD reason→worker mapping (Exploration→explorer, Parallel writers/Context backstop→writer, Independent verifier→verifier); init/TUI-save wiring.
- **3c TUI**: models tab shows 3 role rows always; legacy phase rows only when configured; leader row OpenCode-only; untouched phase entries never deleted.

### Out of Scope
- Stopping `archon-<phase>` emission (slice 5); SDD retirement (6); RDD (4).
- Rule 3, `skills/harness-judge`, `internal/workflow`, SDD skills; phase agents keep `{file:./AGENTS.md}`.
- Re-rendering this repo's `CLAUDE.md`/`AGENTS.md`/`opencode.json` (end of chain); Engram.

## Capabilities

### New Capabilities
- `odd-role-workers`: role vocabulary, phase→role mapping, worker emission (both harnesses), tool limits, worker contract, CLI keys/flags, status, route-token safety.

### Modified Capabilities
- [[model-ref]]: structured `Roles` field, back-compat (byte-identical when unset), Clone, role/phase resolution precedence.
- [[claude-phase-subagents]]: phase model derives from roles; judge resolves `phases[judge]` → `roles[verifier]` → `default`; Phase Models block adds workers.
- [[opencode-phase-writers]]: role agents join merge, no-op condition and determinism.
- [[tui-model-picker]]: role rows; legacy-row visibility; preservation.
- [[odd-routing]]: named reason names its worker.

## Approach

Exploration Approach 3: roles primary, phase agents derived (dual emission until slice 5). Unmigrated per-phase configs produce sensible role models with no edit; phase-only configs keep phase models byte-for-byte.

## Affected Areas

| Area | Impact |
|------|--------|
| `internal/config/{model,config}.go` (+tests) | Modified (3a) |
| `cmd/archon/{main,config}.go`, `internal/status/display.go`, `internal/route/rules.go` | Modified (3a) |
| `internal/initcmd/{claude_mode,opencode_mode,templates,init}.go` (+tests) | Modified (3b) |
| `internal/tui/{models_tab,model}.go` (+tests) | Modified (3b wiring, 3c) |
| Agents: `archon-explorer/writer/verifier` New; 9 `archon-<phase>` model derivation only | — |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Role edit silently changes in-flight SDD phase models | Med | `phases[p]` still wins; document |
| ODD loses per-phase cost split | Med | State in prose; SDD keeps per-phase |
| Workers still load `CLAUDE.md`/`AGENTS.md` | High | Worker body scopes out leader rules; design verifies loading |
| Config/TUI back-compat regressions | Med | Byte-identical round-trip tests |
| 12-13 agents coexist until slice 5 | Low | Documented transitional |
| Security — Input / injection (untrusted gentle-ai text in prompts) | Med | Adapt, review diff |
| Security — Access control (explorer/verifier write via tools) | Med | Config-enforced tool/permission limits + tests |

## Rollback Plan

Revert sub-slice PRs in reverse (3c, 3b, 3a); re-run `archon init`. Role keys are additive; stale role files are inert.

## Success Criteria

- [ ] Phase-only configs load/save byte-identically; phase agent models unchanged.
- [ ] Both harnesses emit 3 workers with enforced limits and worker contract.
- [ ] `archon-explorer` does not route as `explore`.
- [ ] `go test ./...` passes; each sub-slice ≤ 800 authored lines.
