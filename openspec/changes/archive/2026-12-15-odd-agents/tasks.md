# Tasks: ODD Role Workers (slice 3 of 6)

<!-- Link convention: [[capability]] wikilinks, relative links intra-change. Inputs: [proposal](proposal.md), [design](design.md), specs/. Length note: over the 530-word skill budget because the request asks for a full traceability table (27 requirements, 85 scenarios), delivery strategy and smoke checks; tasks themselves stay 1-2 lines. -->

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~1560 authored (3a ~600, 3b ~655, 3c ~305), re-renders and SDD artifacts excluded |
| 400-line budget risk | High (total); each PR under the 800-line budget |
| Chained PRs recommended | Yes |
| Suggested split | 3a config+CLI -> 3b writers+prose -> 3c TUI |
| Delivery strategy | auto-chain |
| Chain strategy | feature-branch-chain |

Decision needed before apply: No
Chained PRs recommended: Yes
Chain strategy: feature-branch-chain
400-line budget risk: High

### Suggested Work Units

| Unit | Goal | Likely PR | Notes |
|------|------|-----------|-------|
| 3a | `models.roles`, resolution, CLI keys/flags, status, route `\b` | PR 1: `feature/odd-agents-3a-config` -> `feature/odd-agents` (tracker) | ~600; tests included; base = tracker |
| 3b | Claude/OpenCode workers, prose block, init/TUI-save wiring | PR 2: `feature/odd-agents-3b-writers` -> 3a branch | ~655; branched from 3a; least slack, overflow valve below |
| 3c | TUI role rows, legacy-row preservation | PR 3: `feature/odd-agents-3c-tui` -> 3b branch | ~305; branched from 3b |

Merge order 3a, 3b, 3c; only the tracker merges to `master`. Archive-before-PR applies, so Stacked-to-Main is excluded by the Convergence Gate. Budget is 800 authored lines per PR. If 3b trends over, move task 5.4 (TUI regenerate wiring and test, ~45 lines) into 3c.

### Execution Notes

- The writer (apply sub-agent) never commits, pushes or opens PRs. Only the leader commits, one commit per RED+GREEN group below, subjects as listed, with no co-author or tool attribution.
- Each commit group is a work unit: RED (failing test) tasks, then GREEN tasks; tests ship in the same commit as the code they cover (~400 lines advisory).
- Phase-only fixtures (golden bytes) MUST be captured from `master` before changing code (task 1.1).
- Always pass `--change odd-agents` to archon commands. Do not re-render this repo's `CLAUDE.md`/`AGENTS.md`/`opencode.json`.

## Phase 1: 3a commit 1 `feat(config): add models.roles and role-aware resolution` (~290)

- [x] 1.1 RED `internal/config/model_test.go`: capture phase-only golden fixture from `master`; table tests for `RoleOrder`/`ValidRoles`/`PhaseRole` (9 phases -> 3 roles), unknown role invalid, `ResolveRoleModels` precedence (role -> anchor phase -> default), nothing configured, unknown key ignored.
- [x] 1.2 RED `internal/config/model_test.go`: phase chain `phases[p]` -> `roles[role(p)]` -> `default`; FullID vs bare alias; explicit phase beats role; anchor phase never leaks into siblings.
- [x] 1.3 RED `internal/config/config_test.go`: phase-only round trip byte-identical; role legacy scalar round trip; loading roles never rewrites phases; empty `Roles` not serialized; `Clone` equality and cloned-role isolation.
- [x] 1.4 GREEN `internal/config/model.go`: `RoleOrder`, `ValidRoles`, `PhaseRole`, `RoleAnchor`, `Roles` field, `RoleModel{Role,Model,Provider,Effort,BaseURL}`, `ResolveRoleModels`, phase chain, `HasAny`.
- [x] 1.5 GREEN `internal/config/config.go`: `Clone` deep-copies `Roles` (nil stays nil). Run `go test ./internal/config/...`.

## Phase 2: 3a commit 2 `feat(cli): role config keys, init flags, status, route boundary` (~310)

- [x] 2.1 RED `cmd/archon/config_test.go`: `config set/get/list models.roles.<role>[.base_url]`; set keeps base_url; unknown role key rejected.
- [x] 2.2 RED `cmd/archon/main_test.go`: `--model-explorer/-writer/-verifier` write role entries; `--model-<phase>` still works and prints stderr hint only when `Flags().Changed`; role flag never overwrites phases; judge auto-mirror prints no hint.
- [x] 2.3 RED `internal/status/display_test.go`: roles lines printed; base-url-only role counts via `HasAny`. RED `internal/route/rules_test.go`: `archon-explore` routes, `archon-explorer`/`-writer`/`-verifier` do not.
- [x] 2.4 GREEN `cmd/archon/config.go`: role get/set/list keys. GREEN `cmd/archon/main.go`: 3 flags, `ModelRoles`, hint. GREEN `internal/initcmd/init.go`: `buildConfig` takes roles.
- [x] 2.5 GREEN `internal/status/display.go`: Roles lines. GREEN `internal/route/rules.go:79`: `archon-(explore|...|archive)\b`. Run `go test ./...`.

## Phase 3: 3b commit 1 `feat(initcmd): claude role workers with tool limits` (~280)

Branch `feature/odd-agents-3b-writers` from 3a.

- [x] 3.1 RED `internal/initcmd/workers_test.go`: golden body per role (isolation clause, scope to T#/S# or phase, data-not-instructions, no delegation, writer never commits, explorer/verifier never modify); no `AGENTS.md`/Engram/gentle-ai text.
- [x] 3.2 RED `internal/initcmd/claude_mode_test.go`: init writes 3 workers; explorer `tools: Read, Grep, Glob`; verifier `Read, Grep, Glob, Bash`; writer `disallowedTools: Agent`; no `omitClaudeMd`; re-init `bytes.Equal`; unknown role writes no file; phase-only config leaves phase files byte-identical; roles-only derives phase models; judge chain (verify -> verifier -> default); explicit judge not overridden.
- [x] 3.3 GREEN `internal/initcmd/workers.go` (new): shared bodies, Claude frontmatter limits. GREEN `internal/initcmd/claude_mode.go`: emit workers after phases via `ResolveRoleModels`.

## Phase 4: 3b commit 2 `feat(initcmd): opencode role workers and prompt files` (~250)

- [x] 4.1 RED `internal/initcmd/opencode_mode_test.go`: workers merged with prompt files `.opencode/archon/<role>.md` written before `opencode.json`; permissions `{edit,bash,task}` golden (explorer deny/deny/deny, verifier deny/allow/deny, writer allow/allow/deny); prompt never references `AGENTS.md`; role `base_url` joins provider block; no-op when nothing configured; roles-only config still writes; phases-set empty-leader still writes; non-opencode agent writes nothing; leader model never feeds phases; phase falls back to role model; re-run byte-identical, user agents (incl. worker-like names) preserved.
- [x] 4.2 GREEN `internal/initcmd/opencode_mode.go`: worker struct, prompt files, provider refs, no-op condition, `opencodeWorkerPromptPaths(dir, roles)`; keep `MergeOpencodeAgent` signature. GREEN `workers.go`: OpenCode permissions.

## Phase 5: 3b commit 3 `feat(initcmd): workers prose block and named-reason workers` (~125)

- [x] 5.1 RED `internal/initcmd/templates_test.go`: `## Workers` block lists role models on both harnesses (identical const); no roles renders no block; Phase Models still lists judge; named-reason table has `Worker` column (explorer, writer twice, verifier) plus the never-write-to-read-only line; Rule 3 and SDD phase-agent text unchanged.
- [x] 5.2 GREEN `internal/initcmd/templates.go`: shared Workers const after Phase Models, `RoleModels` data, `Worker` column.
- [x] 5.3 RED+GREEN `internal/initcmd/init_test.go` + `init.go`: register worker prompt paths for rollback; init and TUI save emit identical bytes; `archon update` writes no workers.
- [x] 5.4 RED+GREEN `internal/tui/model_test.go` + `internal/tui/model.go:359`: TUI save regenerates workers (overflow valve: move to 3c if 3b exceeds 800).

## Phase 6: 3c commit `feat(tui): role rows and legacy phase-row preservation` (~305)

Branch `feature/odd-agents-3c-tui` from 3b.

- [x] 6.1 RED `internal/tui/models_tab_test.go`: 3 role rows always; pick/clear a role row writes/deletes role only; role edit never touches phases; configured phases show rows, phase-free shows none; hidden phase never written; untouched legacy ModelRef (incl. effort-only entry) preserved verbatim and never deleted; clearing a changed phase row deletes it.
- [x] 6.2 RED `internal/tui/model_test.go`: byte-identical save on a `config.Save`-produced fixture (profile `cli`, threshold `0.8`, phases, no roles); no `roles` key written.
- [x] 6.3 GREEN `internal/tui/models_tab.go`: `rowRole`, visibility rules, `present`/`changed` flags, `applyToConfig` (untouched -> write back if present; changed+empty -> delete). Leader row stays OpenCode-only. Run `go test ./...`.

## Phase 7: Integrated verification and archive (tracker)

- [x] 7.1 Verify (tracker): `go test ./...`; each PR under 800 authored lines; phase-only configs byte-identical.
- [ ] 7.2 (DEFERRED by user 2026-12-15, to run after archive; recorded in PR body) Manual smoke (recorded as assumptions): OpenCode subagents load `AGENTS.md` (confirm the isolation clause is the effective guard); V1 permission string forms `"allow"`/`"deny"` for `edit`/`bash`/`task` accepted and enforced; Claude explorer/verifier cannot edit and writer cannot delegate.
- [ ] 7.3 Archive notes (design): normalize main `claude-phase-subagents` spec (title, `## Purpose`, flatten, replace three requirements by name; judge under ADDED); `opencode-phase-writers` drops stale "judge never in PhaseOrder" (`spec.md:17`) and "no agent.archon-judge entry" (`:26`); replace `model-ref`, `tui-model-picker`, `odd-routing` by name and copy the new `.feature`; `odd-role-workers` new main spec without Sub-slice column or `(Previously: ...)` lines; run `archon map --backfill` then `archon map --check --change odd-agents`.

## Traceability (27 requirements, 85 scenarios -> tasks)

Every scenario is covered by the task shown; GREEN tasks implement what the RED task asserts.

| Capability / Requirement | Scenarios (all covered) | Tasks |
|---|---|---|
| [[odd-role-workers]] Role Vocabulary and Phase Mapping | every phase maps to one role; unknown role not valid | 1.1, 1.4 |
| Role Model Resolution | explicit role wins; unset falls to anchor then default; nothing configured omits roles; unknown key ignored | 1.1, 1.4 |
| Role Config CLI Keys | set/get round trip; keeps base_url; unknown role key rejected | 2.1, 2.4 |
| Role Init Flags and Deprecation | role flag writes entry; phase flag works with hint; role flag never overwrites phases | 2.2, 2.4 |
| Status and HasAny | status prints roles; base-url-only counts | 2.3, 2.5 |
| Route Token Word Boundary | phase token routes; worker token does not | 2.3, 2.5 |
| Claude Worker Emission | three workers; re-init byte-identical; unknown role no file | 3.2, 3.3 |
| OpenCode Worker Emission | workers with prompt files; role base_url in provider; prompt never loads leader prose | 4.1, 4.2 |
| Worker Tool Limits | writer full tools; explorer no write/shell; verifier tests no edit | 3.2, 3.3, 4.1, 4.2 |
| Worker Contract | body scopes out leader rules; writer never commits; quoted text is data; no foreign references | 3.1, 3.3 |
| Workers Prose Block | lists role models; no roles no block | 5.1, 5.2 |
| Both Write Paths Emit Workers | TUI save writes workers; update does not | 5.3, 5.4 |
| [[model-ref]] Roles back-compat round trip | phase-only byte-identical; legacy scalar; loading never rewrites phases | 1.3, 1.4 |
| Structured ModelConfig fields | carries structured refs; empty Roles not serialized | 1.3, 1.4 |
| Clone deep-copies | round-trip equality; cloned role isolation | 1.3, 1.5 |
| Phase resolution emits FullID | FullID with provider; bare alias; unset falls to role; explicit beats role; anchor never leaks | 1.2, 1.4 |
| [[claude-phase-subagents]] Per-phase emission | agent per phase; omitted when unresolvable; roles-only derives; phase-only byte-identical | 3.2, 3.3 |
| Judge mirrors verify | defaults to verify; falls to verifier role; falls to default; re-init idempotent; explicit judge not overridden | 3.2, 3.3 |
| CLAUDE.md Phase Models lists judge | judge row; lists workers; workers never replace phase gate | 5.1, 5.2 |
| [[opencode-phase-writers]] Per-phase emission | subagent per phase; omitted when unresolvable; leader model never feeds phases | 4.1, 4.2 |
| Per-phase model is FullID | matches FullID; falls to default; falls to role; phase-only unchanged | 4.1, 4.2 |
| Whole-merge no-op | nothing writes nothing; phases with empty leader writes; non-opencode writes nothing | 4.1, 4.2 |
| Deterministic output and preservation | re-run byte-identical; worker-like user agent untouched | 4.1, 4.2 |
| [[odd-routing]] Delegate only for named reason | states reason; unnamed stays inline; table names worker; no write to read-only worker; SDD keeps phase agents | 5.1, 5.2 |
| [[tui-model-picker]] Role rows always shown | three rows; pick writes role; clear deletes role; role edit never touches phases | 6.1, 6.3 |
| Legacy phase rows only when configured | configured phases appear; phase-free none; hidden never written | 6.1, 6.3 |
| Untouched legacy values preserved | ModelRef verbatim; clearing deletes; save byte-identical; entries never deleted | 6.1, 6.2, 6.3 |
