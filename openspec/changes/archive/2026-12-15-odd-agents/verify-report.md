## Verification Report

**Change**: odd-agents (slice 3 of 6, tracker branch `feature/odd-agents`, slices 3a/3b/3c merged)
**Version**: N/A
**Mode**: Standard (no Strict TDD runner flagged)

Links: [tasks](tasks.md), [design](design.md), [proposal](proposal.md). Capabilities: [[odd-role-workers]], [[model-ref]], [[claude-phase-subagents]], [[opencode-phase-writers]], [[odd-routing]], [[tui-model-picker]].

### Completeness
| Metric | Value |
|--------|-------|
| Tasks total | 28 (1.1-7.3 incl. 7.1) |
| Tasks complete | 25 (Phases 1-6) |
| Tasks incomplete | 3 (7.1 this verify, 7.2 manual smoke, 7.3 archive) |

7.2 and 7.3 are intentionally pending (not failures). 7.1 is satisfied by this report once the orchestrator ticks it.

### Build & Tests Execution
**Build**: PASS (`go build ./...`, `go vet ./...` clean)

**Tests**: PASS `go test -count=1 ./...` all 15 packages ok; `-v` run: 840 PASS lines, 0 FAIL, 0 SKIP.

**Coverage** (changed packages): config 86.8%, initcmd 83.8%, tui 73.1%, cmd/archon 66.7%. No threshold configured (not available).

### Spec Compliance Matrix
85 scenarios across 6 `.feature` files (counts: model-ref 12, odd-role-workers 33, opencode-phase-writers 12, odd-routing 5, tui-model-picker 11, claude-phase-subagents 12). Matched by scenario meaning to tests (test names do not embed scenario titles).

| Capability | Scenarios | Covering tests | Result |
|---|---|---|---|
| odd-role-workers: vocabulary, mapping, unknown role | Every phase maps; unknown role invalid | `config.TestRoleVocabulary` | COMPLIANT |
| odd-role-workers: resolution | explicit wins; anchor then default; nothing configured; unknown key ignored | `config.TestResolveRoleModels` (table), `TestResolveRoleModels_CarriesFields` | COMPLIANT |
| odd-role-workers: CLI keys | set/get; keeps base_url; unknown key rejected | `cmd/archon.TestConfigCmd_RoleKeys` | COMPLIANT |
| odd-role-workers: init flags | role flag writes; phase flag hint; role never overwrites phases | `TestInitCommand_RoleFlags`, `_NoHintWithoutPhaseFlag`, `_JudgeMirrorPrintsNoHint` | COMPLIANT |
| odd-role-workers: status | prints roles; base-url-only counts | `status.TestDisplay_ModelsRoles`, `config.TestHasAny_Roles` | COMPLIANT |
| odd-role-workers: route boundary | phase token routes; worker token does not | `route.TestMatchExplicitAgent_WordBoundary` | COMPLIANT |
| odd-role-workers: Claude workers | three workers; re-init byte-identical; unknown role no file | `TestWriteClaudeAgents_WritesThreeWorkers`, `_WorkersIdempotent`, `_UnknownRoleWritesNoFile`, `TestRun_ClaudeWorkersBlockAndFiles` | COMPLIANT |
| odd-role-workers: OpenCode workers | prompt files; role base_url in provider; prompt never loads leader prose | `TestMergeOpencodeAgent_WritesWorkersAndPromptFiles`, `_RoleBaseURLJoinsProvider`, `TestWorkerBody_Contract` | COMPLIANT |
| odd-role-workers: tool limits | writer full tools; explorer no write/shell; verifier tests no edit | `TestClaudeWorkerLimits`, `TestOpencodeWorkerPermission`, `TestMergeOpencodeAgent_WorkerPermissionsGolden`, `TestWriteClaudeAgents_WritesThreeWorkers` | COMPLIANT |
| odd-role-workers: worker contract | scopes out leader rules; writer never commits; quoted text is data; no foreign refs | `TestWorkerBody_Contract`, `TestWorkerBody_UnknownRoleEmpty` | COMPLIANT |
| odd-role-workers: prose block | lists models; no roles no block | `TestWorkersBlock_ListsRolesIdenticallyOnBothHarnesses`, `_OmittedWithoutRoles` | COMPLIANT |
| odd-role-workers: both write paths | TUI save writes workers; update does not | `tui.TestSaveConfig_WritesOpencodeWorkersAndBlock`, `initcmd.TestUpdate_DoesNotEmitWorkers` | COMPLIANT |
| model-ref (12) | phase-only byte-identical; legacy scalar; loading never rewrites phases; structured refs; empty Roles not serialized; Clone equality/isolation; FullID/bare alias; role fallback; explicit beats role; anchor no leak | `config.TestPhaseOnlyConfigByteIdentical` (fixture `internal/config/testdata/phase_only.yaml`), `TestRolesRoundTrip`, `TestCloneRoles`, `TestResolvePhaseModels_RoleChain`, `_AnchorNeverLeaks` | COMPLIANT |
| claude-phase-subagents (12) | per-phase files; omitted when unresolvable; roles-only; phase-only identical; judge chain x5; Phase Models judge row; lists workers; workers never replace gate | `TestWriteClaudeAgents_RolesOnlyDerivesPhases`, `_JudgeChain`, `_PhaseFilesUnchangedByWorkers` (exact bytes), `TestWorkersBlock_*`, existing per-phase tests | COMPLIANT |
| opencode-phase-writers (12) | per-phase subagent; omitted; leader never feeds; FullID; default/role fallback; phase-only unchanged; no-op; empty leader; non-opencode; idempotent + user agents; worker-like user agent | `TestMergeOpencodeAgent_*` (WritesSubagentPerResolvablePhase, PhaseModelMatchesResolvedFullID, PhaseFallsBackToDefault, RolesOnlyAndPhaseFallback, LeaderNeverFeedsWorkers, NothingConfiguredWritesNothing, PhasesSetEmptyLeader..., WorkersIdempotentAndPreserveUserAgents), `TestRun_NonOpencodeWritesNoOpencodeJSON` | COMPLIANT (see W1) |
| odd-routing (5) | states reason; unnamed stays inline; table names worker; no write to read-only worker; SDD keeps phase agents | `templates_odd_test.go` (Delegation_Named/Unnamed), `TestNamedReasonTable_NamesWorkers`, `TestWorkersBlock_*` | COMPLIANT (template-text assertions) |
| tui-model-picker (11) | three role rows; pick/clear role; role edit never touches phases; configured phases shown; phase-free none; hidden never written; legacy verbatim; clearing deletes; no-edit save byte-identical; untouched never deleted | `TestModelsTab_*` (ThreeRoleRowsAlwaysShown, RolePickWritesRoleOnly, ClearedRoleDeletesKey, ConfiguredPhasesShowAfterRoles, PhaseFreeConfigShowsNoPhaseRows, HiddenPhaseNeverWrittenOrDeleted, UntouchedLegacyBareAliasPreserved, ClearingChangedPhaseRowDeletes..., AllPhasesSetEditOnlyExplorerKeepsPhases), `tui.TestSaveConfig_NoEditsIsByteIdentical` | COMPLIANT |

**Compliance summary**: 85/85 scenarios have a passing covering test. No UNTESTED or FAILING scenarios.

### @security coverage (security.enabled: true, profile cli)
31 `@security`-tagged scenarios (3 claude-phase-subagents, 4 model-ref, 17 odd-role-workers, 2 odd-routing, 4 opencode-phase-writers, 3 tui-model-picker... counted by tag; all rows mapped above). Each maps to a passing test; none depends on a scanner. Key ones: unknown role key rejected/ignored and unknown role never becomes a file (path-traversal `../evil` asserted in `TestClaudeWorkerLimits`/`TestWorkerBody_UnknownRoleEmpty`), explorer/verifier tool limits, writer never commits, data-not-instructions clause, update emits no workers, hidden/untouched phase never written or deleted. **Unresolved CRITICAL @security gaps: none.**

### Specific checks requested
- **Phase-only configs byte-identical**: PASS. Config round trip uses a fixture captured from master (`internal/config/testdata/phase_only.yaml`); TUI no-edit save asserted byte-identical; Claude phase file compared against exact expected bytes. OpenCode phase-only unchanged relies on pre-existing + new fallback tests (W1).
- **Worker tool limits**: PASS. Claude: explorer `tools: Read, Grep, Glob`; verifier `Read, Grep, Glob, Bash`; writer `disallowedTools: Agent`. OpenCode permission golden (edit/bash/task): explorer deny/deny/deny, verifier deny/allow/deny, writer allow/allow/deny, field order asserted.
- **Authored size per PR (800 budget)**: 3a 568, 3b 779, 3c 365 added Go lines (tests included, SDD artifacts excluded); all under 800. Total 1712 vs ~1560 forecast (3b close to budget).

### Correctness (Static Evidence)
| Requirement | Status | Notes |
|------------|--------|-------|
| Role vocabulary, resolution chain, Clone | Implemented | `internal/config/model.go`, `config.go` |
| CLI keys, flags, hint, status, route `\b` | Implemented | `cmd/archon/{config,main}.go`, `status/display.go`, `route/rules.go` |
| Claude/OpenCode workers, prose block | Implemented | `initcmd/{workers,claude_mode,opencode_mode,templates}.go` |
| TUI role rows, legacy preservation | Implemented | `tui/models_tab.go`, `model.go` |

### Coherence (Design)
| Decision | Followed? | Notes |
|----------|-----------|-------|
| Shared worker bodies, harness-neutral | Yes | one `workerBody`, no AGENTS.md/Engram text |
| Allowlist for read-only roles, denylist Agent for writer | Yes | matches design |
| Prompt files before `opencode.json`; no files on bad JSON | Yes | `TestMergeOpencodeAgent_BadJSONWritesNoPromptFiles` |
| Task 5.4 moved to 3c | Yes | commit d122f8c; TUI regen delivered in 3c |
| Only tracker merges to master | Yes | slice PRs merged into tracker |

### Issues Found
**CRITICAL**: None.

**WARNING**:
- W1. OpenCode "phase-only config keeps phase models unchanged" has no master-captured golden like the config and Claude cases; coverage is indirect (existing per-phase tests plus fallback tests). Consider one exact-bytes golden for a phase-only `opencode.json`.
- W2. odd-routing scenarios are verified by template-text assertions only (prose rules); behavioral enforcement is by the leader model and cannot be unit-tested.
- W3. Task 7.2 manual smoke is pending: OpenCode subagents loading `AGENTS.md`, V1 permission string forms enforced at runtime, Claude explorer/verifier cannot edit and writer cannot delegate. Tool-limit enforcement is verified at config/file level only, not in a live harness.
- W4. `tasks.md` 7.1 remains unchecked until the orchestrator ticks it after this report.

**SUGGESTION**:
- S1. Test names do not carry scenario titles; embedding them (or a mapping comment) would make scenario traceability mechanical.
- S2. `cmd/archon` coverage is 66.7%; role-flag paths are covered but surrounding code is not.

**Pending (intentional)**: 7.2 manual smoke, 7.3 archive (spec normalization, `archon map --backfill`/`--check`).

### Verdict
PASS WITH WARNINGS
Build, vet and all tests pass; 85/85 scenarios and all @security scenarios are covered; warnings are indirect OpenCode phase-only golden and pending manual smoke.
