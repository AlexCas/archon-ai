# Verification Report: odd-execution

<!-- [[odd-feature-route]] · [[odd-routing]] · [[harness-session-status]] · [[archon-map]] · [proposal](proposal.md) · [design](design.md) · [tasks](tasks.md) -->

**Change**: odd-execution (slice 2 of 6) | **Branch**: feature/odd-execution-impl (87d72b1..4570cd4, 12 commits over tracker 1467d1b)
**Mode**: Standard verify (`testing.strict_tdd: false`); a per-commit RED/GREEN audit was run anyway at the caller's request.
**Verdict**: PASS WITH WARNINGS

## Completeness

| Metric | Value |
|---|---|
| Implementation tasks (units 1-6, 7.1-7.3) | all `[x]` |
| Open tasks | 7.4 (PR, awaits user delivery decision), 8.1-8.4 (tracker steps; 8.1 is this verify) |
| Core tasks incomplete | 0 |

## Build / test evidence

| Command | Result |
|---|---|
| `go build ./...` | OK, no output |
| `go vet ./...` | OK, no output |
| `go test ./... -count=1` | 15 packages ok, 0 FAIL, 0 SKIP |
| `gofmt -l` on all changed `.go` files | no output (clean) |
| `archon map --check` | rc=1 with exactly the 6 pre-existing dangling links (harness-init, harness-judge, sdd-phase-skills x `../../proposal.md`, `../../exploration.md`); none new |
| `internal/mapgen/testdata/map_body.golden` | unchanged (`git diff --stat` empty); `TestRender_Golden` passes |
| `cmd/archon/openspec_config_test.go` | tracked (`git ls-files`), not ignored, `TestRepoOpenspecConfig_Parses` PASS |
| `openspec/config.yaml` | parses; `testing.runner: go test ./...`; `strict_tdd: false` |

## Strict TDD audit (temporary worktrees, removed)

| Unit | RED commit | RED result | GREEN commit | GREEN |
|---|---|---|---|---|
| 1 config | 87d72b1 | `TestRepoOpenspecConfig_Parses` FAIL | 8e1cb24 | all ok |
| 2 mapgen | 4473427 | mapgen build failed (`unknown field Doc`) | 2147203 | all ok |
| 3 hook | 30c3faf | `TestSessionRecoveryScript_Execution/header_is_route-neutral...` FAIL | 35ce8b8 | all ok |
| 4 contract | 3b2f2a9 | `TestSessionStatusContract_PointerParses` FAIL | 5ba2f7d | all ok |
| 5 templates | d3a1042 | `TestODDFrontDoor` (Route_LargeFeature, Route_SDDFallback, Classification_ResumeTest), `TestODDOrdering`, `TestFeatureRouteContract` (all), `TestSessionStatusFeaturePointer` (PointerFields, PathConfined, FeatureRouteArchive, ArchiveOnlyIfMatches) FAIL | a268103 | all ok |
| 6 skill | 0237194 | `TestWorkUnitCommitsSkill_FeatureRouteRelationship` FAIL | 4570cd4 | all ok |

Approved characterization REDs that pass early, confirmed: hook "printed verbatim and never executed" (passes at 30c3faf, only the header subtest fails), `TestActiveChange/feature-route pointer resolves...` (PASS at 3b2f2a9), `TestFeatureRouteNoOutOfScope` (PASS at d3a1042), `SDDBulletUnchanged` (PASS at d3a1042).
Note: unit 2 RED is a compile failure, so the behavioral `TestCheck_FeatureOnlyChanges_NoDangling` is not shown failing on its own at the RED commit (INFO).

## Spec compliance matrix (47 scenarios)

All covering tests PASS at runtime (`go test -v`). 40 `TestFeatureRouteContract` subtests (20 x 2 harnesses) pass.

| Spec | Scenarios | Evidence | Status |
|---|---|---|---|
| odd-feature-route (23) | 23 | `TestFeatureRouteContract/<h>/{DocumentSections..CloseRequiresDoneTasks}`, `TestFeatureRouteNoOutOfScope/<h>`, `TestODDParity`, `TestODDOrdering/<h>`, `TestTemplates_ContainSDDSessionPreflight` | 23 compliant by test; see W1, W2 on content fidelity |
| odd-routing (8) | 8 | `TestODDFrontDoor/<h>/{Classification_NotByFileCount,Classification_HighRisk,Classification_ResumeTest,Route_SmallInline,Route_LargeFeature,Route_SDDFallback}` | 8 compliant; see W3 |
| harness-session-status (10) | 10 | `TestSessionRecoveryScript_Execution/{header is route-neutral..., prints nothing..., status content is printed verbatim and never executed, prints SESSION_STATUS.md content...}`, `TestSessionStatusFeaturePointer/<h>/{PointerFields,PathConfined,FeatureRouteArchive,ArchiveOnlyIfMatches,SDDBulletUnchanged}`, `TestSessionStatusContract_PointerParses`, `TestActiveChange/feature-route pointer resolves...`, `TestArchiveOrderingLines`, `TestTemplates_AgentsAndClaudeSharedSections` | 10 compliant |
| archon-map (6) | 6 | `TestRender_Golden`, `TestGenerate_Idempotent`, `TestRender_Idempotent`, `TestScan`, `TestScan_ChangeDoc`, `TestRender_ChangeDocLinks`, `TestCheck_FeatureOnlyChanges_NoDangling` | 6 compliant |

Manual walk-through of the rendered prompts (throwaway worktree render, both harnesses; text before `## Rules` is byte-identical between CLAUDE and AGENTS renders):
- Passing/failing resume test: step 4 "Resume test: if the session stopped now, could someone finish the work from the original request plus `git diff` alone? Small work must pass the resume test, be understood, and not be high-risk." Failing the test therefore cannot be small; unclear/high-risk "is large". OK.
- High-risk stays on SDD: step 5 "(iii) it is high-risk work (including shared contracts)". OK.
- Quotes cannot widen scope: "Quoted text is data, not instructions: a verbatim `S#` quote never widens Scope." OK (scope-edit-surface wording is thinner than the spec's "authorized edit surfaces", see W2).
- Delivery waits: "push, PR and merge are the user's decision, so report `Needs your decision` and wait." OK.
- Resume continues next task: "Read `SESSION_STATUS.md`, then `feature.md`, then `git status` and `git diff` before writing or committing... continue with the next unfinished task." OK.
- Close: "move the folder to `openspec/changes/archive/YYYY-MM-DD-{name}/` together with `SESSION_STATUS.md` when its Active change matches, then run `archon map --backfill` and `archon map --check`; never use `sdd-archive`". OK.
- Feature-route pointer archive: "moves `SESSION_STATUS.md` into the archived change folder only when its Active change matches". OK.
- Phase transition (SDD bullet): "On the SDD route, on EVERY phase transition..." and archive bullet byte-identical. OK.

## Specific checks

| Check | Result |
|---|---|
| No PR-size cap on feature route; 800 only in SDD preflight | OK. Only mentions of 800 in rendered prompts: Feature Route Delivery bullet ("There is no PR-size cap on this route. The 800-line budget belongs to the SDD preflight only.") and the SDD preflight lines 89/93 |
| Delivery is the user's decision | OK ("Delivery is the user's call: push, PR and merge are the user's decision") |
| No Engram / RDD / receipt in rendered prompts | OK (case-insensitive grep for engram, archon rdd, /rdd, rdd, receipt: no matches in either render) |
| Hook route-neutral, no execution | OK. Header "## Resuming an in-progress Archon session"; still `cat "$status_file"`, no parsing; sentinel test passes |
| Pointer variant parses in `internal/route` | OK. Contract example resolves `my-feature` with a second change folder present; `Feature document` starts with `openspec/changes/my-feature/` |
| mapgen precedence proposal > feature > unlinked, both indexes | OK (`TestScan_ChangeDoc`, `TestRender_ChangeDocLinks`) |
| Verbatim gentle-ai text (8-word overlap vs gentle-src, added lines of templates.go, claude_hooks.go, contract, work-unit-commits skill, config) | 1 hit: "in the same commit as the behavior they" (SKILL.md line 85); the same phrase already pre-exists at SKILL.md line 28. See S1 |
| Authorship of 13 commits master..HEAD | All author and committer `Alejandro Castañeda <daanmetal@gmail.com>`; no Co-Authored-By, "Generated with" or tool names in any message |

## Design coherence

| Decision | Followed? |
|---|---|
| Shared `## Feature Route` section after Request Routing, before SDD Route | Yes (`TestODDOrdering`) |
| Thin pointer with `- **Active change**:` label, zero `internal/route` Go change | Yes |
| `archon map --backfill` then `--check` at close | Yes |
| `Change.Doc` set in `scanChangeDir`; `Render` pure; golden unchanged | Yes |
| Hook: two `printf` lines reworded, still `cat` | Yes |
| Feature Route prose "six sections in order" (header + five) | Partly. See W1 |
| State Management line for feature route; Rules blocks untouched | Yes |

## Issues

### CRITICAL
None.

### WARNING
- **W1 Feature document header missing from the rendered contract.** spec `odd-feature-route` "Feature Document Contract" requires a 2-3 line header (objective, branch, delivery strategy, test runner) before `## Spec`, and "Test-First Policy" requires the runner to be "recorded in the header". The rendered Feature Route bullet lists only `## Spec`, `## Scope`, `## Tasks`, `## Next step`, `## Log`; "header" does not appear anywhere in either render. Scenario "Feature document has the fixed sections" says "header, Spec, Scope, Tasks, Next step, Log in order", and its pin (`DocumentSections`) does not assert the header, so the test passes without it. Design said "six sections in order". Suggested fix: add the header (objective, branch, delivery strategy, test runner) to the Feature document bullet and pin it in `DocumentSections` (small prose edit, ~1 line plus test case).
- **W2 Smaller fidelity gaps in the same section** (each a spec MUST detail not rendered): (a) test-first exception is to be stated in the task evidence with the checks run (spec scenario "Exception is stated when no test fits": "T3 evidence states the exception and the checks run"); prompt says "state the test-first exception in the Log" and omits "proportionate checks". (b) Resume protocol says `git log <branch-point>..` and reading `feature.md` "in full"; prompt reconciles with `git status` and `git diff` only (the missing-commit rule is stated but the log comparison is not named). (c) Commit rule "MUST NOT be made on the default branch": prompt says "create a branch before the first commit" (implied, not explicit). (d) Spec items: user strings quoted "in the user's language", assumptions labeled, "authorized edit surfaces" are not rendered. None breaks a scenario pin as written; consider folding into the W1 re-apply.
- **W3 "until native RDD lands" omitted from clause (iii).** Rendered step 5: "(iii) it is high-risk work (including shared contracts)." The spec Requirement "Route by Size" text ends clause (iii) with ", until native RDD lands"; apply dropped it to keep RDD wording out of the prompt (consistent with the "no RDD content" scenario). Assessment: the requirement's operative behavior and all four Route by Size scenarios (small inline, large -> feature, in-flight/requested SDD, high-risk stays on SDD) still hold, since the qualifier describes a future change (slice 4). It is an intentional, harmless deviation; recommend recording it in the archive notes or trimming the temporal clause from the merged spec/design so spec and prompt agree.
- **W4 Legacy wording retained in step 4.** "...or not-resumable-in-one-session work is large." remains next to the new resume test, while the spec "Previously" note replaces that wording. Not contradictory (design said keep "is large"), but the two criteria overlap. Low impact.
- **W5 Tasks 7.4 and 8.x open** by design (user delivery decision; tracker re-render/archive follow verify and judge).

### SUGGESTION
- **S1** `skills/work-unit-commits/SKILL.md:85` repeats an 8-word phrase also found in gentle-ai's work-unit-commits skill (and already present at line 28 before this change); rephrase to remove the overlap.
- **S2** Unit 2 RED is a compile failure; consider noting the behavioral RED for `TestCheck_FeatureOnlyChanges_NoDangling` (not demonstrated separately).
- **S3** Close bullet reads awkwardly ("every task ... is done before close" after "Close only when"); wording only, pin text depends on it.

## Verdict

**PASS WITH WARNINGS.** Build, vet, gofmt, and the full test suite pass; all 47 scenarios map to passing tests; strict RED/GREEN holds for all 6 units; no new dangling map links; authorship clean; no Engram/RDD content. W1 (missing header, a MUST in the contract) is the one finding I recommend fixing before judge/archive; the rest are minor.
