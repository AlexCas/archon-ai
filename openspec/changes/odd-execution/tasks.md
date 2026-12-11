# Tasks: ODD Execution — Feature Route (slice 2 of 6)

<!-- [[odd-feature-route]] · [[odd-routing]] · [[harness-session-status]] · [[archon-map]] · [proposal](proposal.md) · [design](design.md) · [exploration](exploration.md)
Test-first per work unit: RED commit (tests fail) then GREEN commit. Line numbers cite the tree at master e55248a and are anchors for edits; match by content if they drift. -->

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~485 non-generated in one implementation slice (design ~470 + ~15 for the `work-unit-commits` guard test added here). SDD artifacts and the CLAUDE.md/AGENTS.md re-render sit on the tracker, outside the budget |
| 400-line budget risk | Medium (above 400, below the 800 SDD-chain budget) |
| Chained PRs recommended | Yes (Feature Branch Chain is mandatory while archive-before-PR is in effect; here: tracker + ONE slice) |
| Suggested split | tracker `feature/odd-execution` ← PR `feature/odd-execution-impl` (6 RED/GREEN commit pairs) → tracker tail → tracker PR to `master` |
| Delivery strategy | ask-but-default-chained (standard default) |
| Chain strategy | feature-branch-chain |

Decision needed before apply: No
Chained PRs recommended: Yes
Chain strategy: feature-branch-chain
400-line budget risk: Medium

Notes: the feature route has no PR cap and `strict_tdd` stays `false` (this chain itself runs on SDD, clause (i) of the new rule). No Engram, RDD or receipt content anywhere in this change.

### Suggested Work Units

| Unit | Goal | Base → merge target | Commits (RED → GREEN) | Est. lines |
|------|------|---------------------|-----------------------|-----------|
| tracker-0 | SDD artifacts (proposal, specs, design, tasks, state.yaml, map.md) | `master` → tracker | 1 commit, outside budget | n/a |
| 1 | `openspec/config.yaml` valid YAML + `go test ./...` runner | `feature/odd-execution` → tracker | 1R, 1G | ~75 |
| 2 | `mapgen` `Change.Doc` + link rule | same slice branch | 2R, 2G | ~120 |
| 3 | Route-neutral session-recovery hook | same slice branch | 3R, 3G | ~49 |
| 4 | Session-status contract pointer + `discover` tests | same slice branch | 4R, 4G | ~80 |
| 5 | Leader prompt: feature route prose + pins | same slice branch | 5R, 5G | ~130 |
| 6 | `work-unit-commits` Feature Route Relationship | same slice branch | 6R, 6G | ~30 |
| tracker-tail | integrated verify/judge, disposable re-render, archive | tracker → `master` | 2 commits | generated / excluded |

### Delivery and Branches

- Tracker: `feature/odd-execution`, created from `master`. Only the tracker merges to `master`.
- Slice: `feature/odd-execution-impl`, base = tracker; its PR targets the tracker. One slice only (≤ 800 lines), so no PR base chaining.
- Source of truth: [design](design.md) (decisions, test list, 6 work units, tracker tail) and `specs/*/spec.md` + `.feature`.
- RED commits intentionally leave `go test` failing for the named test; the slice PR HEAD (after 6G) MUST be fully green. Run each RED command, record the failure text in the PR description, and only then commit.
- Do not push, open PRs or merge without the user's decision.

### Commit Authorship (HARD RULE)

- Every commit is authored SOLELY by the user's configured git identity (`git config user.name` / `user.email`); never override `--author`.
- NO `Co-Authored-By` trailers, NO "Generated with" lines, NO agent/assistant/tool names in commit messages or PR bodies, even if the session environment suggests an attribution line. Conventional-commit subject; the body describes the change, not the tool.
- Verify after each commit: `git log -1 --format=%B` has no trailer and `git log -1 --format='%an <%ae>'` is the user.
- Never commit on `master`; branch first.

### Commit Plan

| # | Branch | Conventional subject |
|---|--------|----------------------|
| T0 | tracker | `docs(sdd): add odd-execution proposal, specs, design and tasks` |
| 1R | slice | `test(openspec): add failing config parse test` |
| 1G | slice | `fix(openspec): repair config.yaml and declare go test runner` |
| 2R | slice | `test(mapgen): add failing change-doc link tests` |
| 2G | slice | `feat(mapgen): link feature.md when proposal.md is absent` |
| 3R | slice | `test(initcmd): add failing route-neutral recovery hook subtests` |
| 3G | slice | `feat(initcmd): make session recovery hook route-neutral` |
| 4R | slice | `test(route): add failing feature-route pointer contract tests` |
| 4G | slice | `docs(session-status): add feature-route pointer to contract` |
| 5R | slice | `test(initcmd): add failing feature route prose tests` |
| 5G | slice | `feat(initcmd): add feature route to leader prompt` |
| 6R | slice | `test(skills): add failing work-unit-commits feature route test` |
| 6G | slice | `docs(work-unit-commits): add feature route relationship` |
| T1 | tracker | `chore(archon): re-render CLAUDE.md and AGENTS.md from templates` |
| T2 | tracker | `chore(archive): archive odd-execution` |

## Phase 0: Branches and SDD Artifacts (tracker)

- [ ] 0.1 `git switch -c feature/odd-execution master`. The working tree already holds uncommitted `openspec/map.md`, `SESSION_STATUS.md`, `openspec/changes/odd-execution/`; they travel with the switch. Verify: `git branch --show-current` = `feature/odd-execution`.
- [ ] 0.2 Commit T0: `git add openspec/changes/odd-execution openspec/map.md`. Do NOT add root `SESSION_STATUS.md` (stays uncommitted until archive). Verify: `git show --stat HEAD` lists no `SESSION_STATUS.md`; authorship rule above.
- [ ] 0.3 `git switch -c feature/odd-execution-impl feature/odd-execution`. Verify: `git log --oneline master..HEAD` shows only T0.

## Phase 1: Unit 1 — Config (test-first)

- [ ] 1.1 RED: create `cmd/archon/openspec_config_test.go` (package `main`, ~25 lines) with `TestRepoOpenspecConfig_Parses`: read `../../openspec/config.yaml`, `yaml.Unmarshal` (`gopkg.in/yaml.v3`, already in `go.mod`) into a struct with `Rules map[string][]string` and `Testing{StrictTDD bool; Runner string}`; assert no parse error, `Testing.Runner == "go test ./..."`, `Testing.StrictTDD == false`.
  - Run: `go test ./cmd/archon -run TestRepoOpenspecConfig_Parses`
  - Expected RED: FAIL with `yaml: line 30: did not find expected '-' indicator` (current `rules.apply` mixes a list item at line 31 with `tdd:` at line 32).
  - Commit 1R.
- [ ] 1.2 GREEN edit `openspec/config.yaml` (72 lines). Rewrite ONLY: `context: |` body lines 6-11 (Go tech stack, `Testing: go test ./...`, no "No test runner" claim); `rules.apply` lines 30-33 and `rules.verify` lines 34-37 as list-only (move `tdd: false`, `test_command`, `build_command`, `coverage_threshold` meaning into list items such as `Run go test ./...`; strict TDD stays disabled); `testing` block lines 41-72 (`strict_tdd: false` kept with a `reason:` stating strict TDD is a user decision, `runner: go test ./...`, unit layer `available: true, tool: go test`, `coverage.command: go test -cover ./...`, `quality.linter`/`type_checker` `go vet ./...`, `formatter` `gofmt -l .`).
  - MUST remain untouched: lines 1-5 (header comments, `schema: spec-driven`, `context: |` key), `rules.proposal`/`specs`/`design`/`tasks` lines 14-29, `rules.archive` lines 38-39. Do not reorder keys.
  - Verify: `go test ./cmd/archon -run TestRepoOpenspecConfig_Parses` passes; `git diff --stat` touches only `openspec/config.yaml`; `go test ./cmd/archon` passes. Commit 1G.

## Phase 2: Unit 2 — mapgen `Change.Doc` (test-first)

- [ ] 2.1 RED part a (behavioral RED first): add to `internal/mapgen/check_test.go` (append after line 167, no edits above) `TestCheck_FeatureOnlyChanges_NoDangling`: `t.TempDir()` vault with `openspec/specs/alpha/spec.md`, active `openspec/changes/my-feature/feature.md` (`Implements [[alpha]].`), archived `openspec/changes/archive/2026-12-12-done-feature/feature.md`, and `openspec/changes/empty-change/state.yaml` only; `Generate(root)` then `Check(root)`; assert zero issues. Use existing `writeFile` (line 29) and `os.MkdirAll`.
  - Run alone: `go test ./internal/mapgen -run TestCheck_FeatureOnlyChanges_NoDangling` → FAIL (dangling `changes/my-feature/proposal.md`). Record it.
- [ ] 2.2 RED part b: in `internal/mapgen/scan_test.go` (append after line 137) add `TestScan_ChangeDoc` using `fstest.MapFS`: `changes/both/{proposal.md,feature.md}` → `Doc == "proposal.md"`; `changes/feat-only/feature.md` → `"feature.md"`; `changes/empty-change/state.yaml` → `""`; `changes/archive/2026-12-12-my-feature/feature.md` → archived, `"feature.md"`. In `internal/mapgen/render_test.go` add `TestRender_ChangeDocLinks` (append after line 47): active `Doc:"proposal.md"`, active `Doc:"feature.md"` → `[b-feat](changes/b-feat/feature.md)`, active `empty-change` with `Doc:""` → output contains `| empty-change | ` and NOT `changes/empty-change`; archived `old-feat` (`Date:"2026-12-12"`, `Doc:"feature.md"`) → `- [old-feat](changes/archive/2026-12-12-old-feat/feature.md)`; archived with `Doc:""` renders `- old-none` unlinked. Edit `fixtureGraph()` (render_test.go lines 15-18) ONLY to add `Doc: "proposal.md"` to the two existing `Change` literals; leave capabilities, edges and `TestRender_Golden`/`TestRender_Idempotent` untouched.
  - Run: `go test ./internal/mapgen`
  - Expected RED: build failure `unknown field Doc in struct literal of type Change` (the package does not compile until 2.3; part a shows the behavioral failure). Commit 2R (all three test files).
- [ ] 2.3 GREEN `internal/mapgen/graph.go`: add `Doc string // "proposal.md", "feature.md", or "" (render unlinked)` to `Change` (struct at lines 17-23). Nothing else in the file changes.
- [ ] 2.4 GREEN `internal/mapgen/scan.go`: in `scanChangeDir` (lines 163-172) set `c.Doc` after `readState`: `proposal.md` if `fs.Stat(fsys, path.Join(dir,"proposal.md"))` succeeds and is not a directory, else `feature.md` likewise, else `""`. `scanActive`/`scanArchive` callers (lines 118, 149) and `scanEdges` stay unchanged.
- [ ] 2.5 GREEN `internal/mapgen/render.go`: add helper `changeLink(name, dir, doc string) string` returning `[name](path.Join(dir, doc))` when `doc != ""`, else `name`. Use it at line 49-50 (active row; unlinked name when `Doc == ""`) and lines 75-77 (archive item: `- <link>`). `Render`, `renderCapabilities`, `renderBacklinks`, sorting and `filterChanges` stay untouched. `testdata/map_body.golden` MUST remain byte-identical (verify `git diff --stat internal/mapgen/testdata` empty).
  - Verify: `go test ./internal/mapgen` all green (incl. `TestRender_Golden`, `TestGenerate_Idempotent`, `TestScan`); `go vet ./internal/mapgen`. Commit 2G.

## Phase 3: Unit 3 — Session-recovery hook (test-first)

- [ ] 3.1 RED: in `internal/initcmd/session_recovery_script_test.go` add subtests inside `TestSessionRecoveryScript_Execution` (insert before the closing `}` at line 83; reuse the existing `run` helper, line 30; subtests skip when `jq`/`sh` are missing, both present here):
  - `header is route-neutral and mentions feature document and git` — status file `- **Active change**: my-feature\n`; first stdout line must not contain `SDD`; stdout contains `feature document`, `git status`, `git diff`.
  - `status content is printed verbatim and never executed` — sentinel `filepath.Join(projectDir, "pwned")`; status file content `$(touch <sentinel>)\n`; stdout contains that literal text; `os.Stat(sentinel)` returns `fs.ErrNotExist`.
  - Run: `go test ./internal/initcmd -run TestSessionRecoveryScript_Execution`
  - Expected RED: the route-neutral subtest FAILS (header currently `## Resuming an in-progress Archon SDD session`, no feature/git text); the verbatim subtest already passes (characterization guard for the "never executes" scenario). Commit 3R.
- [ ] 3.2 GREEN `internal/initcmd/claude_hooks.go` lines 98-99 ONLY (the two `printf` lines inside the `sessionRecoveryScript` raw string). Line 98 → `printf '## Resuming an in-progress Archon session\n\n'`. Line 99: keep the existing sentence, then append an instruction to read any feature document named in it, then reconcile with `git status` and `git diff` before acting. TRAP: the script is a Go raw string; the new text MUST NOT contain backticks or single quotes (write `git status`, `git diff` without backticks). Still `cat "$status_file"` (line 100); no parsing. Lines 81-97 and 100-102, the comment block lines 69-80 and the rest of the file stay untouched.
  - Verify: `go test ./internal/initcmd -run 'TestSessionRecoveryScript_Execution|TestWriteClaudeHooks'` green. Commit 3G.

## Phase 4: Unit 4 — Session-status contract + discover tests (test-first)

- [ ] 4.1 RED: in `internal/route/discover_test.go` (127 lines) add (a) a new table entry at the end of `TestActiveChange`'s `tests` slice (after the "no SESSION_STATUS.md, no changes dir -> none" entry that ends at line 74, before the slice-closing `}` at line 75) named `feature-route pointer resolves with a second change folder present`: `SESSION_STATUS.md` = the thin pointer (`- **Active change**: my-feature`, `- **Route**: feature`, ...), `openspec/changes/my-feature/feature.md`, `openspec/changes/other-change/state.yaml`; want `my-feature`. (Characterization: passes already, since `activeChangeRe` in `discover.go` line 48 matches; no Go change in `internal/route`.) (b) append `TestSessionStatusContract_PointerParses`: read `_shared/session-status-contract.md` via `skills.FS` (`github.com/archon-ai/archon/skills`), locate heading `## Feature-route pointer`, extract the first ```` ```markdown ```` fence after it, put it as `SESSION_STATUS.md` in an `fstest.MapFS` with two change folders, assert `activeChangeFS(fsys, "") == "my-feature"`, and that the `Feature document` line value starts with `openspec/changes/my-feature/`.
  - Run: `go test ./internal/route -run 'TestActiveChange|TestSessionStatusContract_PointerParses'`
  - Expected RED: `TestSessionStatusContract_PointerParses` FAILS (`heading "## Feature-route pointer" not found`); the new `TestActiveChange` entry passes. Commit 4R.
- [ ] 4.2 GREEN `skills/_shared/session-status-contract.md` (95 lines), insertions plus one rewrite:
  - Rewrite lines 3-5 only (intro paragraph) so it is route-neutral ("resume an SDD or feature-route session"); keep "single, human-readable, per-session snapshot".
  - Insert one bullet after line 36 (end of the `Archive` bullet) and before line 37 (`One file per session`): feature-route close — the closing commit moves `SESSION_STATUS.md` into `openspec/changes/archive/YYYY-MM-DD-{name}/` only when its `Active change` matches the closed change.
  - Insert a new `## Feature-route pointer` section after line 83 (closing fence of the SDD format) and before line 85 (`## Rules`): fields (`Active change` label verbatim, `Route: feature`, `Feature document` = `openspec/changes/{active-change}/feature.md`, `Branch`, `Next step`), no task list, no phase history, document path confined to `openspec/changes/{active-change}/`, plus a concrete ```` ```markdown ```` example with `- **Active change**: my-feature` and `- **Feature document**: openspec/changes/my-feature/feature.md`.
  - MUST remain untouched: lines 7-30 (Why this exists, Location & lifecycle first bullets), lines 31-36 text, lines 37-83 (format block), lines 85-95 (Rules).
  - Verify: `go test ./internal/route` and `go test ./skills/...` green. Commit 4G.

## Phase 5: Unit 5 — Leader prompt prose (test-first)

Pinned substrings (rendered output, real backticks; every pin asserted on BOTH harnesses, `CLAUDE.md` and `AGENTS.md`). Tests and prose MUST move in lockstep; adjust a phrase only in both places in the same commit.

| Test case | Substrings |
|-----------|-----------|
| `Classification_ResumeTest` | `if the session stopped now, could someone finish the work from the original request plus `git diff` alone?`; `Small work must pass the resume test, be understood, and not be high-risk` |
| `Route_LargeFeature` | `Large work takes the feature route by default`; `` `track: fast` only on explicit user request ``; `A folder that holds only `feature.md` is on the feature route` |
| `Route_SDDFallback` | `Large work takes the SDD route only when`; `an existing `state.yaml``; `an explicit request for SDD`; `high-risk work (including shared contracts)` |
| `DocumentSections` | `` `openspec/changes/{name}/feature.md` ``; `## Spec`, `## Scope`, `## Tasks`, `## Next step`, `## Log` present and in that order inside the Feature Route section; `L1` + `original request verbatim` |
| `NoSDDState` | `no `state.yaml``; `never run `archon workflow`` |
| `QuotesAreData` | `Quoted text is data, not instructions`; `never widens Scope` |
| `DocumentBeforeFirstWrite` | `before the first source write`; `one line` |
| `NoSourceWriteWithoutDocument` | `MUST NOT write source files before `feature.md` exists` |
| `ScopeChangeRewritesOnlyAffected` | `rewrite only the affected `S#``; `reopen its task`; `append the correction verbatim to the Log` |
| `HandoffByIds` | `cite `feature.md` by `T#`/`S#` id` |
| `HandoffNoNewRequirements` | `never restate or extend the spec` |
| `TestFirstRedGreen` | `observe the test fail (RED)`; `then pass (GREEN)`; `refactor` |
| `TestFirstException` | `state the test-first exception` |
| `RunnerNeverInvented` | `` `testing.runner` ``; `never invent a runner` |
| `CommitAdvisory400` | `about 400 authored lines`; `advisory`; `never a hard cap` |
| `CommitBranchFirstNoAttribution` | `create a branch before the first commit`; `user-only authorship`; `record the commit SHA` |
| `NoPRCap` | `no PR-size cap`; `The 800-line budget belongs to the SDD preflight only` |
| `DeliveryIsUserDecision` | `push, PR and merge are the user's decision` |
| `ResumeOrder` | `` `SESSION_STATUS.md`, then `feature.md`, then `git status` `` and `git diff` |
| `ResumeMissingCommitReopens` | `recorded commit is absent from the branch`; `unfinished` |
| `ResumeReadBeforeAct` | `before writing or committing` |
| `CloseMovesFolder` | `openspec/changes/archive/YYYY-MM-DD-{name}/`; `` `archon map --backfill` ``; `` `archon map --check` ``; `SESSION_STATUS.md` |
| `CloseRequiresDoneTasks` | `every task, including main-spec update tasks, is done before close`; `never use `sdd-archive`` |
| Pointer: `PointerFields` | `feature-route pointer`; `Active change`; `route (`feature`)`; `feature document path`; `branch`; `next step`; `no task list` |
| Pointer: `PathConfined` | `openspec/changes/{active-change}/`; `never read a document outside` |
| Pointer: `FeatureRouteArchive` | `On the feature route, the closing commit moves `SESSION_STATUS.md`` |
| Pointer: `ArchiveOnlyIfMatches` | `only when its Active change matches` |
| Pointer: `SDDBulletUnchanged` | `archiveSessionStatusBullet` (const, `templates_odd_test.go` line 184) present verbatim; `On the SDD route` present |

- [ ] 5.1 RED: edit `internal/initcmd/templates_odd_test.go` (240 lines): (a) line 50 only — replace the `Route_LargeSDD` case with `Route_LargeFeature` per the table, and add `Route_SDDFallback` and `Classification_ResumeTest` cases after it in the same `cases` slice (lines 31-47 and 51-56 untouched; cases `Classification_NotByFileCount` / `Classification_HighRisk` keep their pins); (b) line 71 only — insert `"## Feature Route"` between `"## Request Routing"` and `"## SDD Route: Phase Order"` in `TestODDOrdering`'s `order`; (c) append new tests after line 240 (no edits above): `TestFeatureRouteContract` (table of the 20 contract cases above, subtests `<harness>/<case>`, slice the Feature Route section from `## Feature Route` to `## SDD Route: Phase Order`, assert substrings and section order), `TestFeatureRouteNoOutOfScope` (lower-cased render contains none of `engram`, `archon rdd`, `/rdd`; subtest per harness), `TestSessionStatusFeaturePointer` (5 pointer cases above). `internal/initcmd/templates_test.go` is NOT edited (pins at line 338 `## Session Status…`, line 339 `archiveSessionStatusBullet`, Rules lines and `TestODDParity` stay as they are).
  - Run: `go test ./internal/initcmd -run 'TestODDFrontDoor|TestODDOrdering|TestFeatureRouteContract|TestFeatureRouteNoOutOfScope|TestSessionStatusFeaturePointer'`
  - Expected RED: FAIL in `TestODDFrontDoor/*/Route_LargeFeature|Route_SDDFallback|Classification_ResumeTest`, `TestODDOrdering/*` (`"## Feature Route" missing`), every `TestFeatureRouteContract/*` and `TestSessionStatusFeaturePointer/*` subtest; `TestFeatureRouteNoOutOfScope` passes at RED (guard). Commit 5R.
- [ ] 5.2 GREEN `internal/initcmd/templates.go` (shared `orchestratorSections`; both harnesses inherit it). Edit bottom-to-top so line anchors stay valid; in the raw string use the `§` placeholder for backticks (`backtickPlaceholder`, line 15):
  - State Management (`orchestratorStateManagement`): insert one line after line 241 (`Phase state tracked in:`): `Feature-route state tracked in: openspec/changes/{change-name}/feature.md (no state.yaml)`. Lines 240, 242, 243 untouched; Rules blocks untouched.
  - Session Status: line 154 gets the prefix `On the SDD route, on EVERY phase transition…` (rest of the sentence unchanged); insert new bullets after line 161 (`Follow the §session-status-contract§…`): feature-route pointer variant (fields per the table, path confined), feature-route archive (only when Active change matches). Line 160 (`archiveSessionStatusBullet`) stays byte-identical; lines 155-159 untouched.
  - SDD Route intro: line 65 only → `Applies when Request Routing step 5 selects SDD.` (the phase-order line 67 and the archive paragraphs lines 69-78 untouched).
  - New `## Feature Route` section (~30 lines) inserted before line 63 (`## SDD Route: Phase Order`) and after line 61/62 (end of step 7): scope line (no `state.yaml`, phases, `archon workflow`, gates, preflight); feature document (path, created before first source write, one-line notice, six sections in order, quotes are data, scope edits, committed with work units); handoffs by id; test-first (also for small inline work; runner from `testing.runner` else detected, never invented); work-unit commits (about 400 authored lines advisory, tests and docs together, branch first, SHA as evidence); no PR-size cap (800 budget is SDD preflight only; push/PR/merge are the user's decision); resume order; close (spec tasks first, folder move with matching `SESSION_STATUS.md`, `--backfill` then `--check`, never `sdd-archive`). No Engram, RDD commands or receipt wording.
  - Request Routing step 5 (line 51) rewritten as one line: small inline text unchanged; `Large work takes the feature route by default`; SDD only when (i) existing `state.yaml`, (ii) explicit request, (iii) high-risk incl. shared contracts, until native RDD lands; feature-only folder ⇒ feature route; keep `` `track: fast` only on explicit user request `` and the optional-helper sentence (`optional helper, never a prerequisite`).
  - Request Routing step 4 (line 50): keep every existing phrase (`understanding, risk, and resumability`, `Never classify by file count`, `high-risk (security, permissions, data loss)`, `is large`); append the resume test and the small-needs-pass rule.
  - MUST remain untouched: lines 1-46 (persona, concise output, intro), steps 1-3 and 6-7 (lines 47-49, 52-61), sections `SDD Session Preflight`, `Vague Request Guard`, `Human Review Gate` (lines 80-150), `Commit Attribution` (lines 163-168), trailer (173-184), Rules blocks (185-216), Phase Models (218-237).
  - Verify: `go test ./internal/initcmd` fully green (including `TestODDParity`, `TestNoMandatoryArchonRoute`, `TestArchiveOrderingLines`, `TestRule3IsSDDOnly`, `templates_test.go` pins); `go test ./internal/initcmd -run 'TestFeatureRouteContract|TestSessionStatusFeaturePointer'` green. Commit 5G.

## Phase 6: Unit 6 — `work-unit-commits` skill (test-first)

- [ ] 6.1 RED: append `TestWorkUnitCommitsSkill_FeatureRouteRelationship` to `skills/embed_test.go` (after line 66; no edits above): read `work-unit-commits/SKILL.md` from `FS`; assert it contains `## Feature Route Relationship`, `about 400 authored lines`, `advisory`, and that the 400/800 PR thresholds are distinguished (`per commit`, `per PR`).
  - Run: `go test ./skills -run TestWorkUnitCommitsSkill_FeatureRouteRelationship` → FAIL (`missing "## Feature Route Relationship"`). Commit 6R.
- [ ] 6.2 GREEN `skills/work-unit-commits/SKILL.md`: pure insertion of a `## Feature Route Relationship` section (~15 lines) before line 78 (`## Commands`), after line 76 (last bullet of SDD Relationship): on the feature route each task is a work-unit commit of about 400 authored lines (advisory, per commit), distinct from the 400-line PR threshold and the 800-line SDD review budget (per PR, SDD preflight only); coherent units are not split; tests/docs travel together. Lines 1-77 and 78-end stay untouched (including the User-only authorship rule at line 33). Verify: `go test ./skills/...` green. Commit 6G.

## Phase 7: Slice Verification and PR

- [ ] 7.1 `go build ./...` (no output) · `go vet ./...` (no output) · `gofmt -l .` (no output) · `go test ./...` (all packages pass).
- [ ] 7.2 Line estimate: `git diff --shortstat feature/odd-execution...HEAD` (non-generated; no re-render in this slice) ≤ 800 and expected ~485 (units: 75 / 120 / 49 / 80 / 130 / 30). `git diff --stat` must NOT list `CLAUDE.md`, `AGENTS.md`, `openspec/map.md` or any `openspec/changes/odd-execution/` path.
- [ ] 7.3 Authorship audit: `git log feature/odd-execution..HEAD --format='%an <%ae>%n%B'` shows only the user identity and no `Co-Authored-By` / "Generated with" / tool names; 12 commits, subjects per Commit Plan; each RED commit precedes its GREEN.
- [ ] 7.4 Open the PR `feature/odd-execution-impl` → `feature/odd-execution` only after the user decides on delivery (no push/PR before). PR body: summary + recorded RED outputs, no tool attribution.

## Phase 8: Tracker Tail (after the slice PR merges into the tracker)

- [ ] 8.1 Integrated verify (`archon-verify`) and judge on the tracker per `harness-judge` risk tier (max 3 re-apply retries). Walk through the "manual walk-through in verify" rows of the traceability table; `go build ./... && go vet ./... && go test ./...` green.
- [ ] 8.2 Disposable re-render (NOT `archon init`; no `cmd/rerender`): create temporary `internal/initcmd/zz_rerender_test.go` (package `initcmd`) with a test guarded by `ARCHON_RERENDER=1` that, for each of `CLAUDE.md` / `AGENTS.md`, runs `git show HEAD:<file>`, parses `- Skills: N`, `- Agent: X`, `- Harness Version: V` and the `- phase: model` lines under `## Phase Models`, builds `TemplateData{SkillCount, Agent, HarnessVersion, PhaseModels}` (committed values: CLAUDE `23`/`claude`/`dev`; AGENTS `23`/`opencode`/`0.6.0`), calls `RenderClaudeMD` / `RenderAgentsMD` and writes the result at the repo root. Run `ARCHON_RERENDER=1 go test ./internal/initcmd -run <helper>`, then DELETE the helper file.
  - Verify: `git status --short` shows only `CLAUDE.md` and `AGENTS.md` modified (helper gone); `git diff CLAUDE.md AGENTS.md` shows all new prose (Request Routing steps 4-5, `## Feature Route`, SDD route intro, Session Status bullets, State Management line) and zero hunks in `## Configuration` / `## Phase Models`. Commit T1 (generated, excluded from budget).
- [ ] 8.3 Archive on the tracker (single commit T2, `sdd-archive` rules; folder `openspec/changes/archive/YYYY-MM-DD-odd-execution/`, date = archive day):
  - Merge the MODIFIED deltas into `openspec/specs/odd-routing/` (requirements "Size Classification by Understanding, Risk and Resumability", "Route by Size" + `.feature`), `openspec/specs/harness-session-status/` (3 requirements + `.feature`), `openspec/specs/archon-map/` ("map.md Generation" + `.feature`). Do not copy delta header comments; leave all unmodified requirements untouched.
  - Create `openspec/specs/odd-feature-route/` (`spec.md`, `odd-feature-route.feature`) from the new capability; rewrite the header comment (line 3 of `spec.md`) WITHOUT `../../proposal.md` / `../../exploration.md` links, keeping `[[wikilinks]]` and the Gherkin link. Verify: `grep -n '\.\./\.\./' openspec/specs/odd-feature-route/spec.md` returns nothing.
  - Update `openspec/specs/odd-routing/spec.md` `## Purpose` (lines 5-9): large work takes the feature route by default; SDD for in-flight `state.yaml`, explicit request and high-risk work. Rest of the file untouched.
  - Mark archive completed in `state.yaml` BEFORE moving the folder: `archon workflow complete --change odd-execution` (never hand-edit `state.yaml`).
  - Move `openspec/changes/odd-execution/` to the archive folder; `mv SESSION_STATUS.md` into it (no root copy remains; its Active change must be `odd-execution`).
  - Run `archon map --backfill` then `archon map --check`. Expected: only the 6 pre-existing dangling links (`harness-init`, `harness-judge`, `sdd-phase-skills` specs: `../../proposal.md`, `../../exploration.md`), none new; `git status` shows no stray files.
  - Verify: `go build ./... && go vet ./... && go test ./...`. Authorship audit as 7.3.
- [ ] 8.4 Tracker PR to `master` only after the user decides on delivery.

## Traceability Matrix (47 scenarios in the 4 `.feature` files: 23 + 8 + 10 + 6)

Harness prefix `<h>` = `CLAUDE.md` and `AGENTS.md`. "Test" rows are also covered by the verify walk-through where marked.

### odd-feature-route.feature (23)

| Scenario | Test / verification |
|----------|---------------------|
| Feature document has the fixed sections | `TestFeatureRouteContract/<h>/DocumentSections` |
| Feature route creates no SDD state | `TestFeatureRouteContract/<h>/NoSDDState` |
| Quoted text cannot widen scope | `TestFeatureRouteContract/<h>/QuotesAreData` + manual walk-through in verify |
| Document exists before the first source write | `TestFeatureRouteContract/<h>/DocumentBeforeFirstWrite` |
| Scope change rewrites only the affected spec item | `TestFeatureRouteContract/<h>/ScopeChangeRewritesOnlyAffected` |
| No source write without a feature document | `TestFeatureRouteContract/<h>/NoSourceWriteWithoutDocument` |
| Handoff cites ids | `TestFeatureRouteContract/<h>/HandoffByIds` |
| Handoff adds no unrequested requirement | `TestFeatureRouteContract/<h>/HandoffNoNewRequirements` |
| RED is observed before the fix | `TestFeatureRouteContract/<h>/TestFirstRedGreen` |
| Exception is stated when no test fits | `TestFeatureRouteContract/<h>/TestFirstException` |
| No invented runner | `TestFeatureRouteContract/<h>/RunnerNeverInvented` |
| Coherent unit over 400 lines is not split | `TestFeatureRouteContract/<h>/CommitAdvisory400` |
| No commit on the default branch or with tool attribution | `TestFeatureRouteContract/<h>/CommitBranchFirstNoAttribution` |
| Large feature is not sliced by line count | `TestFeatureRouteContract/<h>/NoPRCap` |
| SDD route keeps the 800-line budget | `TestTemplates_ContainSDDSessionPreflight` (existing pin `"800"`, `templates_test.go` line 150) + `TestFeatureRouteContract/<h>/NoPRCap` |
| Delivery waits for the user | `TestFeatureRouteContract/<h>/DeliveryIsUserDecision` + manual walk-through in verify |
| Resume continues the next unfinished task | `TestFeatureRouteContract/<h>/ResumeOrder` + manual walk-through in verify |
| Missing commit reopens the task | `TestFeatureRouteContract/<h>/ResumeMissingCommitReopens` |
| No action before reading the document | `TestFeatureRouteContract/<h>/ResumeReadBeforeAct` |
| Close moves the folder in the last commit | `TestFeatureRouteContract/<h>/CloseMovesFolder` + manual walk-through in verify (`archon map --check` baseline in 8.3) |
| No close with pending tasks | `TestFeatureRouteContract/<h>/CloseRequiresDoneTasks` |
| Both harnesses render the feature route | `TestFeatureRouteContract` (all subtests, both harnesses) + `TestODDParity` + `TestODDOrdering/<h>` |
| Rendered prose carries no out-of-scope mechanisms | `TestFeatureRouteNoOutOfScope/<h>` |

### odd-routing.feature (8)

| Scenario | Test / verification |
|----------|---------------------|
| File count does not decide size | `TestODDFrontDoor/<h>/Classification_NotByFileCount` (existing, kept) |
| High-risk work is never classified small | `TestODDFrontDoor/<h>/Classification_HighRisk` (existing, kept) |
| Failing resume test classifies work large | `TestODDFrontDoor/<h>/Classification_ResumeTest` + manual walk-through in verify |
| Passing resume test allows small | `TestODDFrontDoor/<h>/Classification_ResumeTest` + manual walk-through in verify |
| Small work runs inline | `TestODDFrontDoor/<h>/Route_SmallInline` (existing, kept) |
| Large work takes the feature route | `TestODDFrontDoor/<h>/Route_LargeFeature` |
| In-flight or requested SDD stays on SDD | `TestODDFrontDoor/<h>/Route_SDDFallback` + `Route_LargeFeature` (fast pin) |
| High-risk large work stays on SDD | `TestODDFrontDoor/<h>/Route_SDDFallback` + manual walk-through in verify |

### harness-session-status.feature (10)

| Scenario | Test / verification |
|----------|---------------------|
| File updated on a phase transition | `TestTemplates_AgentsAndClaudeSharedSections` (existing Session Status pin, line 338) + `TestSessionStatusFeaturePointer/<h>/SDDBulletUnchanged`; manual walk-through in verify |
| Feature-route pointer keeps Active change | `TestSessionStatusFeaturePointer/<h>/PointerFields`; `TestSessionStatusContract_PointerParses`; `TestActiveChange/feature-route pointer resolves with a second change folder present` |
| Pointer never names a path outside the change folder | `TestSessionStatusFeaturePointer/<h>/PathConfined` + `TestSessionStatusContract_PointerParses` (path prefix) |
| Resuming after an unexpected close | `TestSessionRecoveryScript_Execution/prints SESSION_STATUS.md content when it exists` (existing) |
| Recovery hook output is route-neutral | `TestSessionRecoveryScript_Execution/header is route-neutral and mentions feature document and git` |
| Hook prints nothing without a status file | `TestSessionRecoveryScript_Execution/prints nothing when there is no SESSION_STATUS.md` (existing) |
| Hook never executes status contents | `TestSessionRecoveryScript_Execution/status content is printed verbatim and never executed` |
| Session status archived with the feature | `TestArchiveOrderingLines/<h>/SessionStatusArchiveBullet` (existing, byte-identical) |
| Feature-route close archives the pointer | `TestSessionStatusFeaturePointer/<h>/FeatureRouteArchive` + manual walk-through in verify |
| Another change's status is not archived | `TestSessionStatusFeaturePointer/<h>/ArchiveOnlyIfMatches` |

### archon-map.feature (6)

| Scenario | Test / verification |
|----------|---------------------|
| map.md index sections are generated | `TestRender_Golden` (existing, golden byte-identical) |
| Generation is deterministic and idempotent | `TestGenerate_Idempotent`, `TestRender_Idempotent` (existing) |
| Active change phase and status come from state.yaml | `TestScan` (existing) + `TestRender_Golden` |
| Feature-only active change links feature.md | `TestScan_ChangeDoc` (feat-only), `TestRender_ChangeDocLinks` (active feature), `TestCheck_FeatureOnlyChanges_NoDangling` |
| Archived feature-route change links feature.md | `TestScan_ChangeDoc` (archived), `TestRender_ChangeDocLinks` (archived feature) |
| Generated map never links a missing document | `TestRender_ChangeDocLinks` (unlinked `empty-change`), `TestScan_ChangeDoc` (empty), `TestCheck_FeatureOnlyChanges_NoDangling` |

Supporting (not scenario-bound): `TestRepoOpenspecConfig_Parses` (unit 1), `TestWorkUnitCommitsSkill_FeatureRouteRelationship` (unit 6).

## Risks

- Meta-circularity: the re-rendered leader changes mid-chain; this chain stays on SDD (clause (i)) and the re-render is the LAST tracker step before archive.
- RED commits leave the branch red by design; only the PR HEAD must be green.
- Go raw-string trap in `claude_hooks.go` (no backticks in the hook text) and `§` placeholder in `templates.go`.
- `archon map --check` has 6 pre-existing dangling links (out of scope); the archive step must add none (`odd-feature-route` header without `../../`).
- Unit 6 test is an addition to the design's test list (+~15 lines) to keep strict RED/GREEN for all 6 units.
