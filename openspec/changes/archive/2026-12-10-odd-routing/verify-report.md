# Verify Report: odd-routing (slice 1: 1a + 1b)

<!-- [[odd-routing]] · [[local-model-router]] · [[harness-workflow]] · [[harness-fast-track]] · [[harness-bugfix-track]] · [tasks](tasks.md) · [design](design.md) -->

**Change**: odd-routing | **Branch**: feature/odd-routing-1b (tip 939f738) | **Mode**: Strict TDD | **Verdict**: PASS WITH WARNINGS

## Completeness
- Tasks 1.1, 2.x, 3.x, 4.x are checked. Open: 1.2 final verification line (the suite now passes, so it is stale), 3.3 re-render grep, Phase 5 (tracker re-render, known pending) and Phase 6 (verify-phase and tracker checks, covered by this report).
- No core implementation task is unchecked.

## Build / test evidence
| Command | Result |
|---|---|
| `go build ./...` | OK |
| `go vet ./...` | OK |
| `go test ./... -count=1` | all 15 packages ok |
| ODD-related tests (`-v`) | 45 subtests/tests, 45 PASS, 0 fail |
| `gofmt -l .` | 12 pre-existing files (tui, mapgen, scaffold, agent). None is touched by this change. |
| gofmt on `.go` files in `master..HEAD` | clean |

## Strict TDD evidence (temporary worktrees, removed afterwards)
| Commit | Role | `go test ./internal/initcmd` |
|---|---|---|
| 7d2a35f | 1a RED | FAIL: TestODDFrontDoor, TestODDOrdering, TestNoMandatoryArchonRoute, TestPublicStatesExact, TestSDDGatesScoped, TestTemplates_AgentsAndClaudeSharedSections (44 failing subtests) |
| 637aee2 | 1a chore (feature cleanup) | still RED, same 44 |
| 004e073 | 1a GREEN | ok, 0 failures |
| 5a3a6a5 | 1b RED | FAIL: TestArchiveOrderingLines, TestTemplates_AgentsAndClaudeSharedSections, TestTemplates_ContainSDDSessionPreflight (11 subtests) |
| 90b3f4a | 1b GREEN | ok |
| cf6197d, 939f738 | docs | ok |

RED before GREEN holds in both slices. TestODDParity passes at the 1a RED commit because both harnesses were already identical. This is expected, and it is a guard test rather than a RED driver.

## Scenario compliance matrix
**odd-routing.feature (14/14 covered by passing tests)**
| Scenario | Test (subtest `<harness>/...`) | Status |
|---|---|---|
| Read-only request never writes | TestODDFrontDoor/Authorization_ReadOnly | COMPLIANT |
| Change request is authorized | .../Authorization_ChangeAllowed | COMPLIANT |
| Destructive action requires a decision | .../Decision_Destructive | COMPLIANT |
| Routine step is not asked | .../Decision_Routine | COMPLIANT |
| File count does not decide size | .../Classification_NotByFileCount | COMPLIANT |
| High-risk never small | .../Classification_HighRisk | COMPLIANT |
| Small work runs inline | .../Route_SmallInline | COMPLIANT |
| Large work takes SDD route | .../Route_LargeSDD | COMPLIANT |
| Delegation states its reason | .../Delegation_Named | COMPLIANT |
| Unnamed delegation stays inline | .../Delegation_Unnamed | COMPLIANT |
| Chat translates public states | .../States_Translation | COMPLIANT |
| Unknown state label not emitted | TestPublicStatesExact | COMPLIANT |
| Both harnesses render ODD front door | .../HarnessRendering, TestODDParity, TestODDOrdering | COMPLIANT |
| Archive-ordering lines survive init | TestArchiveOrderingLines | COMPLIANT |

**local-model-router.feature (delta, 1)**: Rendered prompt does not mandate archon route is covered by TestNoMandatoryArchonRoute (PASS).

**Behavioral-only scenarios (walked against rendered prompts, `RenderClaudeMD` and `RenderAgentsMD` in a throwaway worktree test)**
| Scenario | Rendered prose or source | Result |
|---|---|---|
| harness-workflow: Fast never silently auto-selected | Request Routing step 5: "Use `track: fast` only on explicit user request."; sdd-explore SKILL.md:117-118 "never suggested or auto-selected" | OK |
| Standard default applied silently | Preflight: "fixed standard default applied silently" | OK |
| Large estimate triggers scoped question | Preflight deviation (a) | OK |
| Trivially small suggests single PR | Preflight deviation (b) | OK |
| Inline work skips preflight | "Applies on the SDD route only. Inline (small) work never triggers the preflight." | OK |
| Fast resolved alongside full/bugfix | Engine behavior; internal/workflow tests (TestCheckTransition_FastTrack*, 7 Bugfix/Fast tests PASS) | OK |
| fast-track: small does not suggest fast / unknown defaults to full | sdd-explore SKILL.md:117-123 | OK |
| fast-track: explicit request selects fast | Request Routing step 5 | OK, see W1 |
| HRG fires once after spec (fast and bugfix) | "## Human Review Gate (SDD route)... After EVERY phase that produces an editable artifact (propose, spec, design, tasks)" | OK |
| Inline work has no per-artifact gate | "inline work has no per-artifact gate" | OK |
| bugfix: small bug fixed inline | "Small bugs are fixed inline per Request Routing." | OK |
| bugfix: archive blocked until verify | Unchanged workflow engine (internal/workflow tests PASS) | OK |

## Checks requested
- **Parity**: the text before `## Rules` is identical in both harnesses (diff empty, 175 lines each). The Rules blocks differ only in the Rule 3 model clause ("frontmatter model is the gate" vs "configured model in opencode.json is the gate"). OK.
- **No mandatory `archon route`**: the only mentions are the optional helper in Request Routing step 5 and Rule 2. Deviation (d) is gone from templates.go (`grep "(d)"` finds no hit).
- **Q7**: the single-PR paragraph, the Feature Branch Chain/Stacked paragraph and the Session Status archive bullet are byte-identical to `git show master:CLAUDE.md` in both rendered harnesses. The only difference is the template's backtick placeholder.
- **local-model-router.feature (main)**: 29 -> 28 scenarios. The diff removes only the banner and scenario (11 lines). No orphan tag.
- **Rules**: 10 rules, no Rule 11.
- **Engram/receipt/RDD**: no occurrences in the rendered prompts.
- **gentle-ai**: no 8-word run from Request Routing appears in the clone. Only the short role labels (Exploration, Parallel writers, Context backstop, Independent verifier, `Needs your decision`) appear in both, and they are spec-mandated labels, not copied prose. OK.
- **Authorship**: all 8 commits in master..HEAD are authored and committed by Alejandro Castañeda. No Co-Authored-By, "Generated with" or tool attribution. The only "claude" text match is "generated CLAUDE.md" in a body.

## Design coherence
- Placement, headings, scope lines, in-flight `state.yaml` rule, 10 rules, shared sections, per-harness Rules: all match design.md.
- Design open question: sdd-explore:117 was fixed in 1b (done).
- Meta note: Rule 4 (SESSION_STATUS) and Rules 5-9 are labeled SDD-route-only by the preamble. This matches the design.

## Issues
**CRITICAL**: none.

**WARNING**
- W1: skills/sdd-explore/SKILL.md still carries pre-ODD fast-suggestion prose. Line 104 says the orchestrator "suggests the sized `fast` track at the preflight deviation question". Lines 134-137 describe "`size: small` AND the user confirmed the `fast` suggestion at the preflight deviation question". This contradicts the updated lines 117-123 and the delta specs ("MUST NOT suggest `fast`"). Only lines 117-120 were aligned. Recommend aligning 104 and 134-137 to "user explicitly requested fast" before archive or in a follow-up. Not a spec-scenario failure, because no test pins it.
- W2: tasks.md bookkeeping. Task 1.2's "Verification" line is unchecked, and Phase 5 (tracker re-render) is open as known. The per-slice commit descriptions in tasks.md mention "Verification: git diff CLAUDE.md AGENTS.md shows only Q7 lines". That is wrong, because the re-render will include all ODD prose. Update before executing Phase 5. It is a known open item.
- W3: the traceability-table test names (e.g. TestODDFrontDoor_Authorization_ReadOnly) differ from the actual subtest names (`TestODDFrontDoor/<harness>/Authorization_ReadOnly`). Mapping is by name suffix and unambiguous, but the table is not literal.
- W4: scenario tests are substring-pins on the prose. They prove that the instruction is rendered, not model behavior. This is inherent to the prose-only design, and design.md states it.

**SUGGESTION**
- S1: after the tracker re-render, run `diff` of the repo CLAUDE.md/AGENTS.md against fresh renders and keep SESSION_STATUS/state out of the commit.
- S2: `internal/tui` pins and `tui/model_test.go` substrings still pass. Keep them in the full suite after the re-render.

## Known open item (not a failure)
Tracker re-render of repo-root CLAUDE.md/AGENTS.md (tasks Phase 5) is pending. Its diff will include all ODD prose, not only Q7.

## Verdict: PASS WITH WARNINGS
All build, vet and test commands are green, RED/GREEN ordering is proven per slice, 14/14 odd-routing scenarios plus the router scenario are test-covered, and the behavioral scenarios are walked against the rendered prompts. Only documentation-level warnings remain (W1 is the one worth fixing).

## Re-verify after judge retry 1

Scope: commits 7cd2101 (RED) and 4e61f40 (GREEN) on `feature/odd-routing`.

- **Build/vet/test**: `go build ./...`, `go vet ./...` and `go test -count=1 ./...` are all green (15 packages ok, no failures, uncached).
- **RED**: in a temporary worktree at 7cd2101 (removed afterwards, `git worktree list` is clean), `TestRule3IsSDDOnly` FAILS for CLAUDE.md and AGENTS.md. The message is `rule 3 prescribes non-SDD behavior ... Outside the SDD route, delegate only for a named reason`.
- **GREEN**: at HEAD (4e61f40) `TestRule3IsSDDOnly` passes for both harnesses.
- **Diff of 4e61f40**: only removes the "Outside the SDD route, delegate only for a named reason (see Request Routing)" clause from Rule 3 in `orchestratorRulesClaude` and `orchestratorRulesOpencode`, and aligns design.md:32. No other behavior change.
- **Preamble consistency**: "Rule 1 applies to every request; rules 2-9 apply on the SDD route; rule 10 always applies" is now consistent. Rule 3 is SDD-only in both rendered harnesses, and no rule in 2-9 prescribes non-SDD behavior.
- **Named-reason delegation**: Request Routing step 6 ("Delegate only for a named reason. State the reason in the handoff. When no named reason applies, do NOT delegate. When in doubt, stay inline.") is intact. The test also asserts it is present. The spec scenarios "Delegation states its reason" and "Unnamed delegation stays inline" remain satisfied.
- **Parity**: the diff of the two Rules constants shows only the Rule 3 model-gate clause differing (frontmatter vs opencode.json). This is unchanged.
- **Authorship**: both commits are authored by Alejandro Castañeda. There is no Co-Authored-By, "Generated with" or tool attribution.
- **Carry-over warnings**: W1 (sdd-explore SKILL.md lines 104 and 134-137), W2 (tasks.md bookkeeping / Phase 5 re-render) and W3/W4 remain as in the previous report. No new issues.

**Verdict (re-verify): PASS WITH WARNINGS** (no CRITICAL; the carry-over warnings are documentation-level only).

## Re-verify after judge retry 2

Scope: commits 038cf35 (skills: harness-workflow fast-entry line, sdd-explore Step 3c intro) and 9a2ed7c (design.md File Changes + tasks.md 4.5) on `feature/odd-routing`.

- **Build/vet/test**: `go build ./...`, `go vet ./...` and `go test ./...` are green (15 packages ok, no failures).
- **harness-workflow (038cf35)**: line 28-29 now reads "Entered only when the user explicitly requests it, never suggested or auto-selected". This matches Request Routing step 5 in the rendered leader prompt (`internal/initcmd/templates.go`: "Use `track: fast` only on explicit user request"), the delta spec "Fast Track Selection in Terminal Ordering" (harness-workflow) and the harness-fast-track delta "Suggestion-only entry via sizing classification" (MUST NOT suggest, MUST NOT auto-select, explicit request only). The mechanics sentence "Mechanically, the ONLY way to switch an existing change onto `fast` is `archon workflow complete --change {name} --size small --track fast`" and everything after it is unchanged in the diff (only a line re-wrap).
- **sdd-explore Step 3c (038cf35)**: states size is recorded in `state.yaml`, informs SDD-route decisions such as the judge risk tier, and does not decide inline vs SDD. The risk-tier claim is accurate: `skills/harness-judge/SKILL.md` Step 0a says full + small is skip-eligible, full + substantial/unknown requires judge. The rest of Step 3c (lines 117-126, 138-140) already says fast only on explicit user request and never suggested; consistent.
- **Residual wording**: `grep -rniE "sizing suggestion|deviation question" skills/` returns nothing. The remaining "suggest" mentions of fast (sdd-explore 107, 123, 126) are all negations ("never suggested", "no fast suggestion is made"). No other skill ties fast to a suggestion.
- **Bookkeeping (9a2ed7c)**: design.md File Changes lists the harness-workflow skill; tasks.md 4.5 is checked, with the grep verification above reproduced.
- **Authorship**: both commits are authored and committed by Alejandro Castañeda. No Co-Authored-By, "Generated with" or tool attribution in subject or body.
- **Status of earlier warnings (checked against current files)**:
  - W1: FIXED (0ae6da2). Stale preflight deviation prose is gone from sdd-explore; lines 134-140 now say "Only when the user explicitly requested `track: fast`". Not carried forward.
  - W2: FIXED (d73689f) for tasks bookkeeping. Task 1.2 verification is checked and the Phase 5 re-render description (tasks.md line 53) now says the diff shows all ODD prose plus the Q7 lines. The only open item is the intentional pending tracker re-render check (tasks.md line 117, `[ ]`), which is known and belongs to Phase 5, not a defect.
  - W3: FIXED for the traceability table (d73689f/report table now uses `TestODDFrontDoor/Authorization_ReadOnly` form; the harness-level path segment is omitted but mapping is unambiguous). The W3 text itself remains in this file as history only.
- **New issues**: none.

**Verdict (re-verify): PASS** (no CRITICAL, no WARNING; only the known pending Phase 5 tracker re-render remains as a planned task).
