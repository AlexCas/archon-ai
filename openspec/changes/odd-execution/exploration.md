## Exploration: odd-execution (slice 2 of 6, ODD initiative)

<!-- Builds on [[odd-routing]] (slice 1, archived 2026-12-10). Slice plan: openspec/changes/archive/2026-12-10-odd-routing/exploration.md:133 (row 2). Gentle-ai was read as untrusted reference data only; nothing is copied and Engram is out of scope. -->

### Project Type
**Web testing**: not-web (Go CLI/TUI harness; no browser surface).

### Size
**Size**: substantial (new execution contract for large work, touches the leader template, a hook, a shared skill module, config and specs; a real design decision on the route relationship).

### Current State

- **Request Routing (slice 1)** — `internal/initcmd/templates.go:43-61`. Step 4 classifies by "understanding, risk, and resumability", and "not-resumable-in-one-session work is large" (`:50`). Step 5 says "Large work takes the SDD route below" and "A change with an existing `state.yaml` stays on the SDD route" (`:51`). The main spec mandates this: `openspec/specs/odd-routing/spec.md` "Route by Size" ("Large work MUST take the existing SDD route"). Tests pin it: `internal/initcmd/templates_odd_test.go:45` ("understanding, risk, and resumability") and `:50` (`Route_LargeSDD`: "Large work takes the SDD route").
- **There is no feature document yet.** Slice 1 explicitly deferred it: proposal Out of Scope, "`feature.md` contract at `openspec/changes/{name}/feature.md` (slice 2)" (`openspec/changes/archive/2026-12-10-odd-routing/proposal.md`).
- **Session Status** — the template section (`templates.go:152-161`) is entirely phase-driven ("On EVERY phase transition"). `skills/_shared/session-status-contract.md` defines one SDD-only format (Preflight, Phase History pasted from `archon workflow status`, Artifacts, Resume Hint). The main spec `openspec/specs/harness-session-status/spec.md` is SDD-scoped too; it still mentions "engram mode" (`:46-48`), which is stale.
- **Session-recovery hook** — `internal/initcmd/claude_hooks.go:69-101`: a SessionStart hook (empty matcher, so it fires on startup, resume, clear and compact) that prints `SESSION_STATUS.md` under the header "Resuming an in-progress Archon SDD session". It does not parse the file. Tests (`internal/initcmd/session_recovery_script_test.go:56-80`) only assert pass-through and no output when the file is absent; the header wording is not pinned. No spec pins the hook.
- **OpenCode** has no hook or plugin equivalent. `internal/initcmd/opencode_mode.go` writes no hooks; parity today is prose only, through the shared `orchestratorSections`.
- **Go consumers of `SESSION_STATUS.md`**: `internal/route/discover.go:46-110` parses the "Active change:" field (precedence: `--change` > SESSION_STATUS > sole folder). `cmd/archon/main.go:632` cites it in an error. The field must survive any format change.
- **Workflow code assumes phases.** `internal/workflow/workflow.go:45-57` (tracks full/bugfix/fast), `State.Size` (`:69`), the harness-judge tier (Rule 6), and archive (Rule 9) all key off `state.yaml`. `internal/mapgen/scan.go:163-185` tolerates a change folder without `state.yaml` (empty phase/status), but `render.go:49` always links `changes/{name}/proposal.md`. That link dangles for a folder that holds only `feature.md`.
- **Test-first today** — `skills/sdd-apply/strict-tdd.md` (364 lines) loads only on the SDD apply path when `openspec/config.yaml` has `strict_tdd: true` and a runner exists (`skills/sdd-apply/SKILL.md:119-149`). It also feeds verify (`skills/sdd-verify/SKILL.md:61`). There is no test-first rule for inline or ODD work.
- **Work-unit commits** — `skills/work-unit-commits/SKILL.md` already defines commit-by-work-unit and keeps tests and docs with the code. It uses 400 as a **PR** threshold (`:22,30,60`), and so do `skills/chained-pr/SKILL.md:12-48` and `skills/sdd-tasks/SKILL.md:142-146`. The leader template says the review budget is 800 lines per PR slice (`templates.go:91`). These are inconsistent today. Nothing frames ~400 lines as a per-commit planning heuristic.
- **`openspec/config.yaml`** exists but is stale and **invalid YAML**. Line 32 (`tdd: false` after a sequence item under `rules.apply`) fails `yaml.v3` with "line 30: did not find expected '-' indicator". The file says "No test runner implemented yet". In fact this is a Go module with `go test` and many `_test.go` files. **No Go code reads it**; only the model-driven skills `sdd-init` (`SKILL.md:39-50`), `sdd-apply` and `sdd-verify` do. `archon init` does not scaffold it.
- **Gentle-ai reference (data only)**: "small" means resumable from the original request plus `git diff`; large means that resume test fails. Large work gets one feature document (header, numbered specs quoting the user verbatim, tasks with route and commit, append-only log with L1 = the original request). Test-first applies when a deterministic runnable test and a clear expected outcome exist (observed RED, then GREEN, then refactor); otherwise state the exception. ~400 authored lines per work-unit commit is advisory, never a hard cap. Resume reads the document, reconciles it against code and git, and continues the next unfinished task. Archon replaces its Engram mirror with `SESSION_STATUS.md` plus git.

### Affected Areas

- `internal/initcmd/templates.go` — Request Routing steps 4/5 (resume test, large route); new shared section for the feature route (feature document, test-first, work-unit commits, resume); Session Status section rescoped to both routes. Parity comes for free because the prose goes in `orchestratorSections`.
- `internal/initcmd/templates_odd_test.go`, `templates_test.go` — the `Route_LargeSDD` pin, new table subtests, Session Status header pin (`templates_test.go:338`).
- `internal/initcmd/claude_hooks.go` + `session_recovery_script_test.go` — hook header and instruction rewording (route-neutral; point to `feature.md` and git).
- `skills/_shared/session-status-contract.md` — add a feature-route variant (a thin pointer that keeps "Active change").
- `skills/work-unit-commits/SKILL.md` — ~400-line per-commit advisory heuristic; feature-route relationship (record the commit per task in `feature.md`).
- `openspec/config.yaml` — fix invalid YAML; real `testing:` section (`go test ./...`, runner, layers); stale `context`.
- `openspec/specs/odd-routing/spec.md` (+ `.feature`) — MODIFIED "Route by Size"; ADDED feature-document, resume, test-first and work-unit-commit requirements.
- `openspec/specs/harness-session-status/spec.md` — MODIFIED "Crash recovery" / "updated per phase" to cover the feature route; drop the stale engram clause.
- `openspec/specs/harness-commits/spec.md` — possibly ADDED work-unit-commit requirement (or keep it in odd-routing; decided in spec).
- Optional: `internal/mapgen/render.go:49` — link `feature.md` when `proposal.md` is absent (~20 lines + test).
- Generated: this repo's `CLAUDE.md` / `AGENTS.md` re-render (tracker, excluded from the budget as in slice 1).

### Approaches (route relationship: the core tension)

1. **(a) `feature.md` replaces SDD for all large work now** — large → one document, test-first, work-unit commits, no phases/`state.yaml`/gates; SDD only for in-flight `state.yaml` changes.
   - Pros: the biggest step toward the initiative goal; matches gentle-ai ODD.
   - Cons: until RDD (slice 4), high-risk large work loses the code-backed judge gate (harness-judge only runs on `state.yaml` changes) and relies on the prose "Independent verifier". Main-spec maintenance (`sdd-archive` merge) has no equivalent yet. It removes SDD as a choice before migration/retirement (slices 5/6) is ready.
   - Effort: Medium.
2. **(b) `feature.md` as an extra artifact inside the SDD route** — written at propose, phases unchanged.
   - Pros: zero routing change; no workflow-code impact.
   - Cons: duplicates proposal/spec; adds ceremony; no progress toward replacing SDD; contradicts "handoffs point to the verbatim spec" because SDD already paraphrases into proposal/spec.
   - Effort: Low-Medium.
3. **(c) Staged: the feature route becomes the default large route; SDD stays a bounded fallback** — Large work → feature route (`openspec/changes/{name}/feature.md`, no `state.yaml`, no phases). SDD route is used only when: (i) the change already has a `state.yaml` (in-flight, including this chain per Q6); (ii) the user explicitly asks for SDD; (iii) optionally, high-risk large work (security, permissions, data loss, shared contracts) until RDD lands in slice 4.
   - Pros: delivers ODD execution now. Leaves `internal/workflow`, tracks, the harness-judge tier and `sdd-archive` untouched: they keep serving exactly the `state.yaml` changes they were built for. The two routes are disjoint by a mechanical marker (`state.yaml` present vs `feature.md` only). Slices 4-6 then shrink the fallback instead of rewriting the route again.
   - Cons: two large-work paths coexist for 3-4 slices; the leader must pick correctly (mitigated by the mechanical marker and a short rule); clause (iii) keeps some SDD ceremony for risky work.
   - Effort: Medium.

### Recommendation

**Approach 3 (staged).** It is consistent with the goal (ODD becomes the default for large work), with Q6 (the chain's own `state.yaml` keeps it on SDD under the existing in-flight rule at `templates.go:51`), and with the workflow code, which needs no change because the feature route never calls `archon workflow`.

Proposed slice-2 contract:

- **Small vs large (resume test).** Replace "not-resumable-in-one-session" with an explicit resume test: *if the session stopped now, could someone finish from the original request plus `git diff` alone?* If yes and the work is understood and not high-risk, it is small. Keep Archon's stricter rule that unclear or high-risk work is never small (`odd-routing` "High-risk work is never classified small"). Keep the pinned phrase "understanding, risk, and resumability".
- **Feature document `openspec/changes/{name}/feature.md`** (git-tracked, English structure, user quotes verbatim in the user's language). Fixed order, stable content first and the growing log last:
  1. Header (2-3 lines): objective, branch, delivery strategy, test runner.
  2. `## Spec`: numbered `S1..Sn` quoting the user's exact strings, messages and examples verbatim; acceptance checks; assumptions marked as assumptions; no unrequested requirements.
  3. `## Scope`: in/out, authorized edit surfaces, risk line.
  4. `## Tasks`: one line per task: `T#`, linked `S#`, route (inline, or delegated with named reason), status, evidence (commit SHA or observed RED/GREEN).
  5. `## Next step`: one line.
  6. `## Log`: `L1` = original request verbatim; dated verbatim corrections; evidence.

  Created after exploration and before the first source write; the leader tells the user in one line. Updated at each task transition and on accepted scope change (rewrite only the affected `S#`, reopen only its task). Committed with the work units. Handoffs cite it by reference (`feature.md T2, S3-S4`) instead of paraphrasing.
- **Resume without Engram.** Keep both files with distinct roles (no merge):
  - `SESSION_STATUS.md` (root, uncommitted) becomes a thin pointer for the feature route: Active change (kept, because `route/discover.go` parses it), route (`feature` | `sdd`), feature document path, branch, next step. It holds no task list, so nothing duplicates `feature.md`.
  - Resume order: the hook prints `SESSION_STATUS.md`; the leader reads `feature.md` fully, then reconciles with `git status`, `git diff` and `git log <branch-point>..`, and continues the next unfinished task.
  - On close, the last work-unit commit moves the change folder to `openspec/changes/archive/YYYY-MM-DD-{name}/` together with `SESSION_STATUS.md`, mirroring the SDD archive convention without `sdd-archive`. Main specs touched by the behavior are updated in the same work unit ("docs with the behavior").
- **Test-first policy** (prose, both routes' inline work): applies by default when a relevant deterministic runnable test and a clear expected outcome exist: observed RED, then GREEN, then refactor. Otherwise state the exception and run proportionate checks. Take the runner from `openspec/config.yaml` `testing.runner` when present, else detect it; never invent one. Record it in the `feature.md` header. `strict-tdd.md` stays the SDD apply module (unchanged).
- **Work-unit commits**: ~400 authored changed lines per commit is an advisory planning heuristic, never a hard cap or forced split. Tests and docs go with their behavior, a high-risk unit gets its own commit, Conventional Commits, user-only authorship, and the branch comes first when on the default branch. Push/PR remain delivery decisions. The PR review budget stays 800 (unchanged).
- **Hook rewording** (`claude_hooks.go:98-99`): route-neutral header ("Resuming an in-progress Archon session"). Instruction: read it first; if it names a feature document, read that document and reconcile with `git status`/`git diff` before acting. Stays file-agnostic (no parsing). OpenCode gets the same instruction via shared template prose only; an OpenCode plugin is out of scope.
- **`openspec/config.yaml`**: fix the invalid YAML and write a real `testing:` section (`runner: go test ./...`, unit layer available, `go vet` as quality). Whether to also flip `strict_tdd: true` is a user decision (Q2).

Slice estimate (code + tests + skills + config; spec deltas and SDD artifacts committed on the tracker as in slice 1; re-render excluded):

| Item | Est. lines |
|---|---|
| `templates.go` prose (routing steps 4/5, feature-route section, Session Status) | 80-120 |
| `templates_odd_test.go` / `templates_test.go` | 150-220 |
| `claude_hooks.go` + recovery test | 25-40 |
| `session-status-contract.md` | 35-50 |
| `work-unit-commits/SKILL.md` | 15-25 |
| `openspec/config.yaml` | 40-60 |
| Optional `mapgen` feature.md link + test | 20-40 |
| **Total** | **~365-555** |

This fits one PR under the 800-line budget. A tracker plus one implementation slice (plus re-render and archive on the tracker) is enough; no split is expected.

### Risks

- **Two large-work routes coexist** until slice 6: the leader may pick wrong. Mitigation: mechanical marker (`state.yaml` ⇒ SDD), a default of feature route, SDD only on explicit request or in-flight work.
- **Quality gating gap**: feature-route work has no harness-judge until RDD (slice 4). It relies on the test-first policy plus the prose "Independent verifier". This is why clause (iii) (high-risk → SDD) may be worth keeping temporarily.
- **Main-spec drift**: without `sdd-archive`, `openspec/specs/*` updates depend on the "docs with behavior" rule being followed.
- **`SESSION_STATUS.md` format coupling**: `internal/route/discover.go:46-110` parses "Active change"; the feature-route variant must keep that field verbatim.
- **`mapgen` dangling link**: an active feature-only folder renders a `proposal.md` link that does not exist (`internal/mapgen/render.go:49`); `archon map --check` behavior should be confirmed in design.
- **Budget vocabulary inconsistency**: 400 is a PR threshold in `work-unit-commits` / `chained-pr` / `sdd-tasks` but an advisory commit size here, while the template says 800 per PR. Wording must keep the three numbers distinct or reviewers will conflate them.
- **Config flip side effect**: setting `strict_tdd: true` changes SDD apply/verify behavior for slices 3+ of this very chain.
- **Meta-circularity**: as in slice 1, the re-render changes this repo's leader mid-chain; the in-flight `state.yaml` rule keeps this chain on SDD.
- **OpenCode parity is prose-only**: no SessionStart equivalent, so OpenCode resume depends on the model reading `SESSION_STATUS.md` per the template.
- **Untrusted reference**: gentle-ai wording must be adapted, not copied; no Engram, receipt or RDD-command text.
- **Side effect noted**: `archon workflow advance` regenerated `openspec/map.md` (new `odd-execution` row); it is left uncommitted.

### Open Questions (genuine decisions)

1. Route relationship: approve **(c) staged** (feature route is the default for large work; SDD only for in-flight `state.yaml` changes and explicit request)? And should high-risk large work (security, permissions, data loss, shared contracts) also stay on SDD until RDD (slice 4), or go to the feature route with an Independent verifier?
2. `openspec/config.yaml`: besides fixing the invalid YAML and declaring `go test ./...`, set `strict_tdd: true`? This affects SDD apply/verify for slices 3+ of this chain.
3. Feature-route close: the last work-unit commit moves `openspec/changes/{name}/` (with `SESSION_STATUS.md`) to `openspec/changes/archive/YYYY-MM-DD-{name}/`, with main specs updated in-task. Acceptable, or should feature folders stay unarchived until slice 5?
4. Include the small `mapgen` fix (link `feature.md` when there is no `proposal.md`) in this slice, or defer it?

### Ready for Proposal

Yes, once the user answers Q1 (it fixes the routing requirement to modify). Q2-Q4 can default to: no `strict_tdd` flip, archive-on-close, include the `mapgen` fix. Tell the user that slice 2 is prose + one hook string + a skill module + config, estimated ~365-555 lines in one PR, with no change to `internal/workflow` or `internal/route`.
