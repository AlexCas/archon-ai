# Tasks: ODD Routing Front Door (slice 1)

<!-- [[odd-routing]] · [proposal](proposal.md) · [design](design.md) · [exploration](exploration.md)
Tests assert both harnesses (Claude/OpenCode); red-green-refactor TDD ordering; test-first per slice. -->

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~570 (1a: ~450 non-generated; 1b: ~120 non-generated) |
| 400-line budget risk | High |
| Chained PRs recommended | Yes |
| Suggested split | PR 1a → PR 1b → tracker PR (SDD artifacts + re-render + archive) |
| Delivery strategy | force-chained |
| Chain strategy | feature-branch-chain |

Decision needed before apply: No
Chained PRs recommended: Yes
Chain strategy: feature-branch-chain
400-line budget risk: High

**Rationale for High risk:** ODD prose + Rules blocks span ~500 lines; Q7 archive fold adds ~120. SDD artifacts (~1,100 lines per design gate) are committed on tracker branch separately, outside per-slice budgets. Each slice (1a: ~450, 1b: ~120) stays under 800 individually but requires Feature Branch Chain coordination.

### Suggested Work Units

| Unit | Goal | PR Base | PR Merge Target | Notes |
|------|------|---------|-----------------|-------|
| 1a | RED tests + feature cleanup → ODD prose + Rules GREEN | feature/odd-routing (tracker) | feature/odd-routing (tracker) | Tests fail first; feature scenario deletion; prose in templates_odd_test.go; both harnesses |
| 1b | RED test + Q7 archive lines → GREEN; concise-output skill + sdd-explore fix | feature/odd-routing-1a | feature/odd-routing (tracker) | Test-first: TestArchiveOrderingLines RED; fold archive-ordering lines GREEN; update concise-output gate scoping; align sdd-explore line 117 with ODD routing |
| tracker | SDD artifacts commit, re-render CLAUDE.md/AGENTS.md, archive | feature/odd-routing | main | Disposable re-render (see Risks); archive merges tracker into main |

### Commit & Branch Strategy

**Feature Branch Chain:** All work builds on `feature/odd-routing` (tracker branch).

**Commit Authorship (HARD RULE):**
- Commits are authored SOLELY by the user's git account.
- NO Co-Authored-By trailers, NO "Generated with" lines, NO agent/tool attribution in commit messages or PR bodies.
- Use conventional commit format for the subject; keep the body about the change, not the tool.

**Slice 1a commits** (base: `feature/odd-routing`, PR merges to `feature/odd-routing`):
- `feat(odd-routing): add RED tests for ODD requirements (1a)` — `templates_odd_test.go` with 7 test subtests: ODDFrontDoor (subtests per requirement), ODDOrdering, ODDParity, NoMandatoryArchonRoute, PublicStatesExact, SDDGatesScoped. All fail (RED).
- `chore(odd-routing): remove stale leader-wiring scenario (1a)` — delete obsolete "Leader Wiring" banner and scenario from `openspec/specs/local-model-router/local-model-router.feature` (L343–352).
- `feat(odd-routing): add Request Routing section to leader prompt (1a)` — `templates.go` shared `orchestratorSections` with new `## Request Routing` prose; scope existing SDD section headings; update Rules preamble. Both harnesses parity tested. Tests now GREEN (1a).

**Slice 1b commits** (base: `feature/odd-routing-1a`, PR merges to `feature/odd-routing`):
- `feat(odd-routing): add RED test for archive-ordering lines (1b)` — `templates_odd_test.go` adds `TestArchiveOrderingLines` subtest. Fails (RED).
- `feat(odd-routing): fold archive-ordering lines into Session Status (1b)` — `templates.go`: add Q7 verbatim lines to both `orchestratorSections` under `## SDD Route: Phase Order` section and Session Status bullet. Test now GREEN (1b).
- `docs(odd-routing): scope concise-output gate to SDD route (1b)` — `skills/concise-output/SKILL.md`: mark gate-question mentions with `(SDD route)` scope; preserve `Needs your decision` wording.
- `docs(sdd-explore): align fast track guidance with ODD routing (1b)` — `skills/sdd-explore/SKILL.md` line 117: clarify small changes are classified by explore but `track: fast` only on explicit user request; default is inline or standard SDD route.

**Tracker commits** (base: `feature/odd-routing`, after slices 1a and 1b merged):
- `chore(archon): re-render CLAUDE.md and AGENTS.md with archive-ordering lines` — Disposable Go render helper (see Phase 4.4): write a temporary `cmd/rerender/main.go` that invokes `RenderClaudeMD()` and `RenderAgentsMD()` with current templates.go trailing values, writes both files, then delete the helper. Generated files, excluded from review budget. Verification: `git diff CLAUDE.md AGENTS.md` shows all ODD prose (Request Routing, SDD-route scoping, rules) plus the Q7 archive-ordering lines (single-PR and Feature Branch Chain paragraphs).
- `chore(archive): archive odd-routing (slice 1)` — merge spec files from `openspec/changes/odd-routing/specs/` into `openspec/specs/odd-routing/`; move `SESSION_STATUS.md`; update `openspec/map.md`. Final tracker PR merges to main.

---

## Phase 1: RED Tests (Test-First)

- [x] 1.1 Create `internal/initcmd/templates_odd_test.go` with failing tests for ODD requirements (no `templates_odd_test.go` exists yet):
  - [x] 1.1.1 `TestODDFrontDoor` subtest: for each ODD capability (authorization, genuine-decision asking, size classification, inline vs SDD route, named-reason delegation, public states), verify key substring appears in both Claude and OpenCode rendered templates. Each subtest asserts one requirement.
  - [x] 1.1.2 `TestODDOrdering` subtest: verify section order in rendered output is Persona < Request Routing < SDD Route < Rules. Both harnesses.
  - [x] 1.1.3 `TestODDParity` subtest: verify text before `## Rules` heading is byte-identical between Claude and OpenCode renderings.
  - [x] 1.1.4 `TestNoMandatoryArchonRoute` subtest: assert no line contains "Before delegating a phase, run `archon route`" and all `archon route` mentions say "optional" or "helper". Both harnesses. (Replaces deleted `TestArchonRouteInstructionPrecedesDelegateRule`.)
  - [x] 1.1.5 `TestPublicStatesExact` subtest: assert public-state labels are exactly `Working`, `Checking`, `Ready`, `Needs your decision` (no extra labels). Both harnesses.
  - [x] 1.1.6 `TestSDDGatesScoped` subtest: verify `(SDD route)` scope markers appear on Vague Request Guard, Preflight, Human Review Gate headings; no deviation (d) markers present.
  - [x] Verification: `go test ./internal/initcmd -run TestODD` → all subtests FAIL (RED)

- [x] 1.2 Update `internal/initcmd/templates_test.go` test pins if needed to accommodate new template structure:
  - [x] Edit `TestTemplates_ContainSDDSessionPreflight` (lines 116–188): Add "Request Routing" (Q7 archive-ordering pins deferred to slice 1b) to the `required` slice to verify they appear in both harnesses.
  - [x] Edit `TestTemplates_AgentsAndClaudeSharedSections` (lines 355–395): Add "## Request Routing" to the `sharedSections` slice (lines 374–381); verify both AGENTS.md and CLAUDE.md contain it. Session Status archive-bullet assertion deferred to slice 1b.
  - [x] Edit `TestTemplates_FiveRules` (lines 190–252): Update `sharedRules` slice (lines 193–203) to remove the old Rule 2 about mandatory archon route; rewrite as: "1. Run Request Routing first" (new); "2. Check harness-workflow before phase transition; archon route is optional" (modified); preserve Rules 3–10. Verify exactly 10 rules, no Rule 11.
  - [x] Edit `TestTemplates_LeaderPersona` (lines 537–603): Only the "## Phase Order" pin renamed to "## SDD Route: Phase Order"; no other changes to this test — Leader Persona section is unchanged.
  - [x] Delete test `TestTemplates_ArchonRouteInstructionPrecedesDelegateRule` (lines 256–298): It is replaced by `TestNoMandatoryArchonRoute` in Phase 1.1.4.
  - [x] Verification: `go test ./internal/initcmd` → existing tests compile and pass (verified green)

---

## Phase 2: Feature & Specification Cleanup

- [x] 2.1 Delete stale "Leader Wiring" scenario and feature banner from `openspec/specs/local-model-router/local-model-router.feature`:
  - [x] Remove banner comment lines L343–345 that reference "Leader wiring: generated CLAUDE.md includes routing instruction"
  - [x] Remove scenario L348–352: "archon init generates CLAUDE.md with archon route instruction" (the stale scenario that mandates archon route)
  - [x] Keep all other 28 scenarios untouched (verify via `grep "Scenario:" | wc -l` goes 29 → 28)
  - [x] Verify: `git diff openspec/specs/local-model-router/local-model-router.feature` shows only lines 343–352 removed; no other deletions
  - [x] Verification: `grep -c "Scenario:" openspec/specs/local-model-router/local-model-router.feature` = 28

- [x] 2.2 Verify `openspec/changes/odd-routing/specs/odd-routing/odd-routing.feature` contains all 14 happy/edge/error scenarios:
  - [x] All 14 scenarios present (Read-only, Change authorized, Destructive decision, Routine not asked, File count not decides, High-risk work, Small work inline, Large work SDD, Delegation named, Unnamed delegation inline, Chat translates, Unknown state, Both harnesses, Archive-ordering lines)
  - [x] Check tags (@happy, @error, @security, @edge) are consistent with risk classification
  - [x] Verification: `grep -c "Scenario:" openspec/changes/odd-routing/specs/odd-routing/odd-routing.feature` = 14

---

## Phase 3: ODD Prose & Core Rules (RED → GREEN)

- [x] 3.1 Modify `internal/initcmd/templates.go` to add `## Request Routing` section and scope ODD sections:
  - [x] After `## Concise Chat Output`, before `## Phase Order`, insert new `## Request Routing` section with prose on: authorize (read-only never writes), classify by understanding/risk/resumability, route inline vs SDD, delegate for named reason, public states (see [design](design.md) section "Prose Structure")
  - [x] Rename/scope `## Phase Order` to `## SDD Route: Phase Order`; add one-line scope intro
  - [x] Rename/scope existing SDD section headings: `## SDD Session Preflight (SDD route)`, `## Vague Request Guard (SDD route)`, `## Human Review Gate (SDD route)` with one-line scope intro on each
  - [x] Update introductory preamble before Rules to: "Rules 1–10 apply on the SDD route. 1 Run Request Routing first. 2 Check harness-workflow before phase transition; archon route is optional. 3 (per-harness) delegate each phase..."
  - [x] Preserve Human Review Gate gate question verbatim: "¿Quieres ajustar algo en esta fase antes de continuar?"
  - [x] Verification: `go test ./internal/initcmd -run TestODDOrdering` → passes; order is Persona < Request Routing < SDD Route < Rules

- [x] 3.2 Ensure shared `orchestratorSections` contains identical ODD prose across both harnesses:
  - [x] The shared `orchestratorSections` constant (line 17) contains Request Routing section identically in both Claude and OpenCode renderings
  - [x] Per-harness Rules blocks diverge only in Rule 3's model-gate clause (`Claude` / `OpenCode` model references)
  - [x] All ODD prose (authorization, decision, routing, delegation, states) appears in shared sections
  - [x] Remove any references to non-existent `orchestratorSectionsClaude` or `orchestratorSectionsOpencode` constants; use only `orchestratorSections` (shared) and `orchestratorRulesClaude`/`orchestratorRulesOpencode` (per-harness)
  - [x] Verification: `go test ./internal/initcmd -run TestODDParity` → byte-identical text before `## Rules` heading in both harnesses

- [x] 3.3 Verify Rules 1–10 count is preserved and rule numbers are stable:
  - [x] Rule 1: Run Request Routing first (new)
  - [x] Rule 2: Check harness-workflow before phase transition; archon route is optional (modified)
  - [x] Rule 3: Delegate to archon-<phase> (unchanged per-harness)
  - [x] Rules 4–10: existing rules (renumbered from prior 1–9, with archive and commit-auth rules)
  - [ ] Verification (tracker re-render): `grep "^[0-9]\+\. " CLAUDE.md | wc -l` ≈ 10 rules (Rules 1–10, with no Rule 11)

- [x] 3.4 Run all ODD tests to verify prose makes them GREEN:
  - [x] Verification: `go test ./internal/initcmd -run TestODD` → all subtests pass (1.1.1–1.1.6 now GREEN)
  - [x] Verification: `go test ./internal/initcmd -run TestNoMandatoryArchonRoute` → passes (no mandatory "Before delegating..." found)
  - [x] Verification: `go test ./internal/initcmd -run TestPublicStatesExact` → passes (four states only)

---

## Phase 4: Archive Lines & Secondary Updates (Slice 1b, Test-First)

- [x] 4.1 Add test `TestArchiveOrderingLines` to `templates_odd_test.go` (RED test, before prose):
  - [x] Create subtest that verifies rendered CLAUDE.md contains both phrases verbatim from HEAD:
    - "In the single-PR flow the archive commit is staged BEFORE the PR is opened, so archive history travels inside the change's PR."
    - "In the Feature Branch Chain flow the archive commit is staged on the tracker branch after the integrated judge passes and before the tracker merges to `main` (Full rule: `openspec/specs/harness-workflow/spec.md` "Terminal Phase Ordering (Feature Branch Chain)" and the `chained-pr` skill). When archive-before-PR is in effect, pure Stacked-to-Main is unsupported: the orchestrator converges to Feature Branch Chain at `sdd-tasks` strategy selection (full rule: `openspec/specs/harness-workflow/spec.md` "Stacked-to-Main Archive Convergence" and the `chained-pr` skill)."
  - [x] Verify rendered AGENTS.md contains both phrases
  - [x] Verification: `go test ./internal/initcmd -run TestArchiveOrderingLines` → FAILS (RED)

- [x] 4.2 Fold archive-ordering lines (Q7 from design) into `templates.go` under `## SDD Route: Phase Order` and Session Status sections (GREEN):
  - [x] In shared `orchestratorSections`, locate `## SDD Route: Phase Order` section (after phase list line)
  - [x] Add both Q7 verbatim paragraphs from HEAD CLAUDE.md after the phase list and before `## SDD Session Preflight` section
  - [x] Also update Session Status bullet under archive rules to include the Q7 wording: "During `archive`, MOVE `SESSION_STATUS.md` into the archived change folder as part of the staged archive commit, before the PR is opened (single-PR flow) or on the tracker branch before the tracker PR merges to `main` (Feature Branch Chain flow), then remove it from the root."
  - [x] Lines must appear in both Claude and OpenCode renderings (via shared `orchestratorSections`)
  - [x] Verification: `go test ./internal/initcmd -run TestArchiveOrderingLines` → passes (GREEN)

- [x] 4.3 Update `skills/concise-output/SKILL.md` to scope gate language to SDD route:
  - [x] Find gate-question mentions ("Needs your decision", confirm before proceeding) and add scope marker `(SDD route)` or note that gate applies only within SDD flow
  - [x] Preserve the gate question verbatim for SDD route: "¿Quieres ajustar algo en esta fase antes de continuar?"
  - [x] Remove stale "A–E" labeling if present; drop references to non-SDD confirmation patterns
  - [x] Verification: Review diff; gate language clarifies SDD scope; gate question still recognizable

- [x] 4.4 Fix `skills/sdd-explore/SKILL.md` line 117 to align with ODD routing:
  - [x] Current line 117 suggests `track: fast` as default for small changes — update to reflect that after odd-routing, `fast` is NOT auto-suggested for small changes; small changes go inline or to SDD route per Authorization/Classification rules
  - [x] Reword guidance to: small changes are classified by sdd-explore but only use `track: fast` if the user explicitly requests it; default is inline or standard SDD route
  - [x] Verification: Review diff; line 117 now reflects post-ODD behavior
- [x] 4.5 Align `skills/harness-workflow/SKILL.md` and `skills/sdd-explore/SKILL.md` Step 3c with the explicit-request rule (judge retry 2):
  - [x] `harness-workflow`: `fast` entered only when the user explicitly requests it, never suggested or auto-selected
  - [x] `sdd-explore` Step 3c: size recorded in `state.yaml` (informs judge risk tier), does not decide inline vs SDD routing
  - [x] Verification: `grep -rniE "sizing suggestion|deviation question" skills/` returns no match

---

## Phase 5: Tracker Re-Render (Disposable Go Helper)

- [x] 5.1 Create a temporary Go render helper that regenerates both CLAUDE.md and AGENTS.md:
  - [x] Create `cmd/rerender/main.go` (temporary file, will be deleted after)
  - [x] This helper reads current `templates.go` trailer values and invokes `RenderClaudeMD()` and `RenderAgentsMD()` from `internal/initcmd`
  - [x] Writes output directly to `CLAUDE.md` and `AGENTS.md` at repo root
  - [x] After rendering, delete the helper: `rm cmd/rerender/main.go` and `rm -rf cmd/rerender/`
  - [x] Verification: `git status` shows only CLAUDE.md and AGENTS.md modified (no cmd/rerender/ present in final commit)
  - [x] Verification: `git diff CLAUDE.md AGENTS.md` shows all ODD prose (Request Routing, SDD-route scoping, rules) plus the Q7 archive-ordering lines; no unrelated changes

---

## Phase 6: Testing & Verification

- [ ] 6.1 Run full test suite to verify no regressions:
  - [ ] Verification: `go test ./internal/initcmd/...` (all existing tests + new ODD tests pass)

- [ ] 6.2 Verify template syntax and both harnesses render without errors:
  - [ ] Run `RenderClaudeMD()` with sample data; check for missing `{{.}}` templates
  - [ ] Run `RenderAgentsMD()` with sample data; check for missing `{{.}}` templates
  - [ ] Verification: `go test ./internal/initcmd -run TestRender` → all render tests pass

- [ ] 6.3 Verify test-to-scenario traceability:
  - [ ] Test-to-scenario mapping table (all scenarios from odd-routing.feature and other .feature files mapped to test names or manual verification):

| Spec File | Scenario | Test Name / Manual Walk-through | Type |
|-----------|----------|----------------------------------|------|
| odd-routing.feature | Read-only request never writes | TestODDFrontDoor/<harness>/Authorization_ReadOnly | Test |
| odd-routing.feature | Change request is authorized | TestODDFrontDoor/<harness>/Authorization_ChangeAllowed | Test |
| odd-routing.feature | Destructive action requires a decision | TestODDFrontDoor/<harness>/Decision_Destructive | Test |
| odd-routing.feature | Routine step is not asked | TestODDFrontDoor/<harness>/Decision_Routine | Test |
| odd-routing.feature | File count does not decide size | TestODDFrontDoor/<harness>/Classification_NotByFileCount | Test |
| odd-routing.feature | High-risk work is never classified small | TestODDFrontDoor/<harness>/Classification_HighRisk | Test |
| odd-routing.feature | Small work runs inline | TestODDFrontDoor/<harness>/Route_SmallInline | Test |
| odd-routing.feature | Large work takes the SDD route | TestODDFrontDoor/<harness>/Route_LargeSDD | Test |
| odd-routing.feature | Delegation states its reason | TestODDFrontDoor/<harness>/Delegation_Named | Test |
| odd-routing.feature | Unnamed delegation stays inline | TestODDFrontDoor/<harness>/Delegation_Unnamed | Test |
| odd-routing.feature | Chat translates public states | TestODDFrontDoor/<harness>/States_Translation | Test |
| odd-routing.feature | Unknown state label is not emitted | TestPublicStatesExact | Test |
| odd-routing.feature | Both harnesses render the ODD front door | TestODDFrontDoor/<harness>/HarnessRendering | Test |
| odd-routing.feature | Archive-ordering lines survive init | TestArchiveOrderingLines/<harness>/{SinglePR,FeatureBranchChain_StackedConvergence,SessionStatusArchiveBullet} | Test |
| local-model-router.feature | Rendered leader prompt does not mandate archon route | TestNoMandatoryArchonRoute/<harness> | Test |
| harness-workflow.feature | (via spec) | Manual walk-through in verify phase | Behavioral |
| harness-fast-track.feature | (via spec) | Manual walk-through in verify phase | Behavioral |
| harness-bugfix-track.feature | (via spec) | Manual walk-through in verify phase | Behavioral |

- [ ] 6.4 Spot-check edited tests for coverage:
  - [ ] Verify `TestTemplates_ContainSDDSessionPreflight` (edited) still passes with new Session Status Q7 lines
  - [ ] Verify `TestTemplates_AgentsAndClaudeSharedSections` (edited) still passes with new Request Routing section
  - [ ] Verify `TestTemplates_FiveRules` (edited) checks Rule 1 (Request Routing) and Rules 2–10
  - [ ] Verify `TestTemplates_LeaderPersona` (unchanged) still passes
  - [ ] Verification: `go test ./internal/initcmd/templates_test.go -run "TestTemplates_ContainSDD|TestTemplates_AgentsAndClause|TestTemplates_FiveRules|TestTemplates_LeaderPersona"` → all pass

- [ ] 6.5 Manual verification walk-through:
  - [ ] Run `archon init` with default config in a test project; inspect rendered CLAUDE.md
  - [ ] Confirm Request Routing section appears before SDD Route
  - [ ] Confirm no "Before delegating a phase, run `archon route`" mandate
  - [ ] Confirm public states are exactly four labels
  - [ ] Confirm archive-ordering lines (single-PR, Feature Branch Chain) appear in Session Status
  - [ ] Verification: Visual inspection; prose reads correctly; no typos or formatting breaks

---

## Implementation Notes

**Test-First Order per Slice**:
- Slice 1a: RED tests (Phase 1) → Prose implementation (Phase 3) → Tests GREEN
- Slice 1b: RED test (Phase 4.1) → Archive prose (Phase 4.2) → Test GREEN → Skill updates (Phase 4.3–4.4)

**TDD Cycle**:
1. Each phase defines test structure and assertions
2. Prose implementation makes tests pass
3. Secondary features (skills, fixes) with supporting tests
4. Full suite verification

**File Changes Summary**:
- Create: `internal/initcmd/templates_odd_test.go`
- Modify: `internal/initcmd/templates.go` (shared `orchestratorSections`, remove non-existent constant refs)
- Modify: `internal/initcmd/templates_test.go` (pins + delete TestArchonRouteInstructionPrecedesDelegateRule)
- Modify: `openspec/specs/local-model-router/local-model-router.feature` (delete stale lines 343–352)
- Modify: `skills/concise-output/SKILL.md` (scope to SDD route)
- Modify: `skills/sdd-explore/SKILL.md` line 117 (align with ODD, no auto-fast)
- Create (temporary): `cmd/rerender/main.go` (render helper, deleted after use)
- Modify: `CLAUDE.md`, `AGENTS.md` (via re-render helper)

**Slice Breakdown**:
- **1a** (~450 lines): Phases 1–3; RED tests, feature cleanup, ODD prose + Rules GREEN
- **1b** (~120 lines): Phases 4–4.4; RED test, archive lines, concise-output, sdd-explore fix
- **Tracker tail** (Phase 5): Re-render CLAUDE.md/AGENTS.md (generated, excluded from budget), stage SDD artifacts commit, archive

**Verification per Slice**:
- 1a: `go test ./internal/initcmd -run TestODD` → all pass (except TestArchiveOrderingLines); feature cleanup verified (28 scenarios remain)
- 1b: `go test ./internal/initcmd -run TestArchiveOrderingLines` → passes; concise-output skill reviewed; sdd-explore line 117 diff verified
- Tracker: `archon init` renders with archive-ordering lines; re-render includes both harnesses; archive commit staged with SDD artifacts; final tracker PR merges to main

---

## Risks & Mitigations

| Risk | Mitigation |
|------|-----------|
| Test pins conflict with new template sections | Phase 1.2 proactively updates pins before prose; Phase 3.2 verifies parity |
| Feature scenario deletion breaks downstream spec | Phase 2.1 verifies exactly 28 scenarios remain; feature is narrower, safer rollback |
| Archive-ordering lines fail to render in one harness | Phase 4.1 tests both harnesses; Phase 6.2 manual render check |
| sdd-explore line 117 wording causes confusion | Phase 4.4 clarifies that small changes are classified, not auto-fast; link to ODD routing design |
| Existing projects keep old SDD prose after `archon init` | Document "re-run `archon init`" (Q5 out-of-scope; deployment decision) |
| Non-existent constant references break build | Phase 3.2 explicitly removes `orchestratorSectionsClaude`/`orchestratorSectionsOpencode` refs; use only `orchestratorSections` + per-harness Rules |
| Re-render changes this repo's leader mid-chain | Mitigated by disposable helper (Phase 5); in-flight rule; tracker placement is last |

---

## Success Criteria

1. ✅ All RED tests (Phase 1 + Phase 4.1) initially fail; prose makes them GREEN
2. ✅ Rendered templates (both harnesses) contain ODD prose: authorization, decision-only asking, routing, delegation, public states
3. ✅ No line contains "Before delegating a phase, run `archon route`" mandate
4. ✅ Public states are exactly four: `Working`, `Checking`, `Ready`, `Needs your decision`
5. ✅ Archive-ordering lines (single-PR, Feature Branch Chain, Stacked-to-Main convergence) appear verbatim from HEAD in `## SDD Route: Phase Order` section and Session Status archive bullet
6. ✅ local-model-router.feature has 28 scenarios (deleted stale banner + 1 scenario; 29 → 28)
7. ✅ odd-routing.feature has 14 scenarios (all present and mapped to tests)
8. ✅ Slice 1a ≤ 450 lines (non-generated); Slice 1b ≤ 120 lines
9. ✅ All existing tests pass; new ODD tests pass; deleted `TestArchonRouteInstructionPrecedesDelegateRule`
10. ✅ `go test ./internal/initcmd/...` → all pass
11. ✅ Manual verification: `archon init` in test project renders correct prose with archive-ordering lines
12. ✅ No references to non-existent constants; shared sections used correctly per design
13. ✅ Feature Branch Chain branches: tracker `feature/odd-routing`, slice branches `feature/odd-routing-1a` (base `feature/odd-routing`) and `feature/odd-routing-1b` (base `feature/odd-routing-1a`)
14. ✅ Commits carry user authorship only; no tool/agent attribution
