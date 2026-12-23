# Tasks: ODD Review (`archon review`, slice 4 of 6)

<!-- Link convention: [[capability]] wikilinks, relative links intra-change. Inputs: [proposal](proposal.md), [design](design.md) (approved), specs/. Length note: over the 530-word skill budget because the request asks for a full traceability table (30 requirements, 98 scenario blocks), an 11-PR delivery plan with per-commit estimates and an archive checklist; tasks themselves stay 1-2 lines. -->

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~5,680 authored in total: DONE 1,999 measured (4a-1 664, 4a-1b 392, 4a-2 509, 4a-3 434); REMAINING ~3,685 calibrated (4b-1a ~660, 4b-1b ~480, 4b-1c ~420, 4b-2a ~450, 4b-2b ~655, 4c-1 ~670, 4c-2 ~350); spec deltas, SDD artifacts and repo re-renders excluded |
| 400-line budget risk | High (total); every PR is planned at or under 800 even at the calibrated estimate, with work-unit commits at or under ~400 (two commits ~430) |
| Chained PRs recommended | Yes |
| Suggested split | DONE: 4a-1 runner+range freeze -> 4a-1b worktree freeze+diff -> 4a-2 touched paths+classifier -> 4a-3 assess/diff verbs. TODO: 4b-1a store+findings -> 4b-1b verdict+start/record -> 4b-1c CLI start/record/verify/status+base_ref wiring -> 4b-2a correct+restart -> 4b-2b config+guard+content-signal scan -> 4c-1 lens prompts+prompt/summary -> 4c-2 harness prose/skills/pinned tests |
| Delivery strategy | auto-chain |
| Chain strategy | feature-branch-chain |

Decision needed before apply: No (the decisions and assumptions in "Decisions and assumptions" are recorded, not blocking; the #139 gate (task 12.6) is a merge-master-into-tracker step at archive time, #139 is already MERGED into `master`)
Chained PRs recommended: Yes
Chain strategy: feature-branch-chain
400-line budget risk: High

### Suggested Work Units

PRs 1-4 (4a) are MERGED into the tracker `feature/odd-review` (#140-#143). Remaining PRs: 4b-1a is cut from the tracker (which now holds all of 4a) and targets it; every later PR is cut from and targets the previous PR branch (retarget to the tracker if the previous one was already merged into it).

| Unit | Goal | PR (branch -> base) | Est. (authored) | Notes |
|------|------|---------------------|-----------------|-------|
| 4a-1 | Hardened runner, temp-repo helper, range candidate freeze | DONE, PR #140: `feature/odd-review-4a-1` -> `feature/odd-review` | 664 measured (runner+helper 334, range freeze 330) | original 4a-1 measured 951 (over budget); user-approved Option A split it |
| 4a-1b | Worktree candidate freeze, `review.Diff`, remaining assessability reasons, symlinked-parent fix | DONE, PR #141: `feature/odd-review-4a-1b` -> 4a-1 branch | 392 measured | includes the `@security` symlinked-parent fix |
| 4a-2 | Touched paths, classifier, tier, lens plan (path-only) | DONE, PR #142: `feature/odd-review-4a-2` -> 4a-1b branch | 509 measured (touched paths 198, classifier/tier/lens plan 311) | fallback 2 consumed: content-signal scan (4.4, 4.5) moved to 4b-2b |
| 4a-3 | `assess` and `diff` verbs, exit codes, `ValidateChange` | DONE, PR #143: `feature/odd-review-4a-3` -> 4a-2 branch | 434 measured | CLI verbs ran ~2x the estimate (est. ~220) |
| 4b-1a | Record store (layout, atomic write, symlink refusal, gitignore) and findings validation | PR 5: `feature/odd-review-4b-1a` -> `feature/odd-review` (tracker) | ~660 (store ~320, findings ~340) | library only, no CLI; tests `internal/review` |
| 4b-1b | Verdict (`Compute`, burn on change) and lifecycle `Start`/`Record` | PR 6: `feature/odd-review-4b-1b` -> 4b-1a branch | ~480 (verdict ~240, lifecycle ~240) | library only; testable through the Go API |
| 4b-1c | CLI verbs `start`/`record`/`verify`/`status`, help authority limit, `resolveBase(record)` base_ref wiring into `diff` | PR 7: `feature/odd-review-4b-1c` -> 4b-1b branch | ~420 (verbs+wiring ~260, status ~160) | CLI factor 2x; fallback 1 consumed up front (`status` has its own commit) |
| 4b-2a | `Correct`, `correct` verb, `Restart`, `--restart` | PR 8: `feature/odd-review-4b-2a` -> 4b-1c branch | ~450 (correct ~260, restart ~190) | |
| 4b-2b | `review:` config (both packages), update comment, record guard, content-signal scan (tasks 4.4, 4.5) | PR 9: `feature/odd-review-4b-2b` -> 4b-2a branch | ~655 (config ~360, guard ~55, scan ~240) | scan moved here from 4a-2 (fallback 2); `Classify` gains an added-hits input |
| 4c-1 | Lens prompts, `prompt` verb, `summary` + verb | PR 10: `feature/odd-review-4c-1` -> 4b-2b branch | ~670 (lenses ~350, prompt verb + summary ~320) | |
| 4c-2 | Leader prose, harness-judge/judgment-day/sdd-archive/sdd-apply skills, pinned tests | PR 11: `feature/odd-review-4c-2` -> 4c-1 branch | ~350 (leader template ~190, skills ~160) | |

Merge order: 4a-1, 4a-1b, 4a-2, 4a-3 (done), then 4b-1a, 4b-1b, 4b-1c, 4b-2a, 4b-2b, 4c-1, 4c-2, each into its predecessor or the tracker; only the tracker merges to `master`. Archive-before-PR applies, so Stacked-to-Main is excluded by the Convergence Gate. Every PR is independently testable: 4b-1a and 4b-1b through the Go API, 4b-1c onward through the CLI, 4c-2 through text pins.

**Calibration (applied to all remaining work).** Measured against the original estimates: 4a-1 664 (+50%); 4a-2 + 4a-3 943 against ~590 (+60%); CLI verbs ran ~2x (4a-3 434 vs ~220). Factor used: **1.6x** on the original per-commit estimate for library code plus tests, **2.0x** on CLI verb wiring and its tests, **1.6x** on prose/pin work (no evidence it is cheaper). Why: estimates counted production lines and under-counted table-driven tests, golden/fixture text, hardened-runner setup and error paths; the miss was systematic (50-100% low), not noise. The old remaining estimate was ~2,120 (4b-1 ~840, 4b-2 ~690 incl. the scan, 4c ~590); calibrated it is ~3,685, which is why the remaining work is split into 7 PRs up front instead of 3. Worst case at 2.0x across the board: ~4,240 remaining, ~6,240 total.

**Cumulative check** (design vs this plan): design 590 + 740 + 800 + 540 + 590 = 3,260. Plan: 664 + 392 + 509 + 434 + 660 + 480 + 420 + 450 + 655 + 670 + 350 = 5,684 (+~2,420, +74% vs design). Running totals after each PR: 664, 1,056, 1,565, 1,999 (measured), then 2,659, 3,139, 3,559, 4,009, 4,664, 5,334, 5,684 (projected). Re-measure with `git diff --shortstat` after every commit.

**Lesson (binding for apply): measure authored lines after EVERY commit (`git diff --shortstat <base>...HEAD`, excluding `openspec/changes/odd-review/**`, spec deltas and re-renders) and STOP at 700 projected** (measured so far plus the remaining commits at the calibrated estimate), not at 800. Estimates have run 50-100% low on every PR so far; stopping at 700 leaves room for the next commit to overshoot. On STOP, apply the overflow fallbacks below, or ask the user (`Needs your decision`) to re-slice.

**Base_ref wiring (4b-1c).** The design says the record's `base_ref` is wired into `diff` together with `status`. `resolveBase(record)` is shared by `diff`, `status`, `prompt` (stored-literal-ref-no-longer-resolves path); it ships in 4b-1c commit 1 (with `start`/`record`/`verify`, ~80 calibrated lines of the ~260), and `status` (commit 2) reuses it unchanged.

**Overflow fallbacks, in order (remaining after consumption).** CONSUMED: (1) `status` to a later PR (done up front: `status` is its own commit in 4b-1c); (2) content-signal scan out of 4a-2 (done: it now lives in 4b-2b, commit 3). STILL AVAILABLE: (3) drop the MAY guard (tasks 9.4-9.6, ~55 calibrated, 4b-2b commit 2); (4) 4c-1: move `summary` (tasks 10.2, 10.5 and its verb, ~190) to 4c-2 (4c-2 becomes ~540); (5) 4b-2b: if the scan overflows at commit 3, split it into its own PR `feature/odd-review-4b-2c` (~240) between 4b-2b and 4c-1.

### Execution Notes

- The writer (apply sub-agent) never commits, pushes or opens PRs. Only the leader commits, one commit per RED+GREEN group below, subjects as listed, conventional format, **no Co-Authored-By, no tool or agent attribution** in commit messages or PR bodies. Each commit group is a work unit: RED (failing test) tasks first, then GREEN tasks; tests ship in the same commit as the code they cover (~400 lines advisory, none above ~430).
- Tracker `feature/odd-review` is cut from `master` (already checked out; #139 is in `master` but not yet in the tracker, see 12.6). 4a (#140-#143) is merged into it. 4b-1a is cut from the tracker; every later PR branch is cut from the previous PR branch and targets it (retarget to the tracker once the previous PR has merged into it). After EVERY commit measure authored lines and STOP at 700 projected (see the Lesson in the forecast).
- Always pass `--change odd-review` to archon commands (ignore the other unarchived change folders). Do not touch `state.yaml`. Do not re-render this repo's `CLAUDE.md`/`AGENTS.md`/`opencode.json` and do not run `archon update` here until the tracker merges.
- Never touch `internal/workflow`, `skills/../archon-judge` agent bodies or the TUI (verified in task 12.3). `internal/initcmd/workers_test.go`, `claude_mode_test.go:254-290`, `internal/scaffold/extract_test.go` and `claude_hooks_test.go` stay unchanged except the single-handler assertion check (task 9.6).
- `internal/review/gittest` tests `t.Skip` when `git` is absent. Isolated env: `GIT_CONFIG_GLOBAL=<tmp>`, `GIT_CONFIG_NOSYSTEM=1`, `init.defaultBranch=main`, user set, `commit.gpgsign=false`.
- Untouched-file rule for apply: do not edit `feature.md`/`SESSION_STATUS.md` between `start` and `verify` in any smoke run (they are in the candidate).

### Decisions and assumptions (recorded, none blocking)

Decisions (user, 2026-12-15):

1. **`prompt --lens` validates only the fixed set (decided).** `prompt --lens` checks ONLY `M1`, `R1`-`R4` (anything else exits 2, for example `R9`). It does NOT check the record's plan: `prompt` is read-only and needs no state, so `prompt --lens R2` on a medium plan prints text. `record` remains the only plan check (it rejects a lens not planned, exit 8). No spec change and no extra 10.3 row.
2. **odd-routing main spec repair goes via separate PR #139 (decided).** Branch `fix/openspec-restore-lost-requirements` restores the six lost odd-routing requirements (Authorization-First Intake, Ask Only for Genuine Decisions, Size Classification by Understanding, Risk and Resumability, Route by Size, Public States, Harness Parity and Rendered Template Content; the PR's own list is authoritative). This change therefore does NOT restore them in the archive commit. #139 is now MERGED into `master` (state as of this re-plan). The odd-review `odd-routing` delta must MODIFY "Route by Size" (not ADD it) to match the restored main spec (task 12.6). Task 12.6 therefore merges `master` into the tracker and converts the delta ADDED -> MODIFIED; if `gh` shows #139 is no longer merged at archive time: STOP and report `Needs your decision`.
3. **Manual feature-route smoke runs before the tracker PR is opened (decided, not deferrable).** Task 12.5 has explicit steps and expected results; its outcome is recorded in the tracker PR body.

Assumptions:

4. `diff` library (`review.Diff`) lives in 4a-1b (design listed it with `candidate.go` but budgeted it nowhere); the verb shipped in 4a-3.
5. Help text carrying the authority-limit sentence ships in 4b-1c (requirement 18 lists "4b help/status"); the `limits` JSON field shipped in 4a-3.

## Phase 1: 4a-1 (PR #140, DONE) commit 1 `feat(review): hardened git runner and temp-repo helper` (334 measured)

Branch `feature/odd-review-4a-1` from `feature/odd-review`.

- [x] 1.1 RED `internal/review/git_test.go`: env scrub (every inherited `GIT_*` dropped, own keys set, `GIT_CONFIG_NOSYSTEM=1`, `GIT_NO_REPLACE_OBJECTS=1`), argv `-c` overrides, temp hooks dir `0700` removed on exit, `-z` parsing of newline/quote/non-ASCII file names, `--no-ext-diff --no-textconv --no-color` for the diff family.
- [x] 1.2 RED `internal/review/git_test.go`: repo config `diff.external`, `diff.x.textconv`, `filter.x.clean` (+ `.gitattributes`), `core.fsmonitor`, `core.hooksPath` point to marker scripts; every runner call leaves no marker; `git replace HEAD <other>` does not change resolved head/tree.
- [x] 1.3 GREEN `internal/review/gittest/gittest.go` (new): `New(t)` temp repo with isolated env, commit helper, marker helper, `t.Skip` when git is absent.
- [x] 1.4 GREEN `internal/review/git.go` (new): hardened runner (env scrub, `-c` overrides, temp hooks dir, `-z`), typed errors. Run `go test ./internal/review/...`.

## Phase 2: 4a-1 (PR #140, DONE) commit 2 `feat(review): freeze range candidates` (330 measured)

- [x] 2.1 RED `internal/review/candidate_test.go`: range freeze to full SHAs at merge-base; detached HEAD freezes; unborn HEAD, non-git directory, `git` missing on PATH give `none` with reason; default-branch order (`origin/HEAD`, `origin/main`, `origin/master`, `main`, `master`); no default found gives `none` suggesting `--base`.
- [x] 2.2 RED `internal/review/candidate_test.go`: `--base` rejected when empty, starting with `-`, or containing whitespace/control chars (`--output=<tmp>/x` file never created); valid ref resolves via `REF^{commit}`; an invalid user `--base` returns `ErrInvalidBase` (exit 2 later); no API accepts a candidate id; stored `base_ref` re-resolution (`default` or literal) and `stored base_ref <REF> no longer resolves` -> `none`, never default.
- [x] 2.3 RED `internal/review/candidate_test.go`: range id = SHA-256 of `archon-review/v1\n<base>\n<tree>\n` (head not part of it; content or base change changes it); shallow repository is not fully assessable.
- [x] 2.4 GREEN `internal/review/candidate.go` (new): `Candidate`, `Freeze(dir, Options{Base, Stored}) *Result{Candidate, NoneReason, Assessable, Reasons}`, `NoCandidateError`/`ErrNoCandidate`, `ValidateBaseRef`, `ErrInvalidBase`, base resolution, id, shallow reason. Run `go test ./internal/review/...`.

## Phase 2b: 4a-1b (PR #141, DONE) commit `feat(review): freeze worktree candidates and diff` (392 measured)

Branch `feature/odd-review-4a-1b` from `feature/odd-review-4a-1`.

- [x] 2b.1 RED `internal/review/candidate_test.go`: worktree freeze with untracked file in the candidate, real `.git/index` bytes identical before/after, deleted file, exec bit, symlink never followed (`Readlink`), tracked gitlink keeps staged SHA, `.archon/reviews/**` excluded, kind `range` vs `worktree`; committing identical content keeps the id.
- [x] 2b.2 RED `internal/review/candidate_test.go`: fully-assessable reasons for `160000` on either side, binary (`numstat -\t-`), escaping/absolute symlink, untracked nested repo, >2000 touched paths (temporary stand-in for the content-scan caps until 4a-2), post-freeze git error; each lists a reason and never lowers the tier input.
- [x] 2b.3 RED `internal/review/candidate_test.go`: `Diff` returns `DiffDataLabel` + patch via `diff-tree -p -M --no-ext-diff --no-textconv --no-color`, label exactly once and fixed, `.archon/reviews` excluded, forged label inside a patch cannot appear as a first line, no frozen candidate returns the `none` error with stdout empty.
- [x] 2b.4 RED `internal/review/candidate_test.go` (`@security`): a tracked path whose parent directory was replaced by a symlink in the worktree is never followed; content outside the repository is never hashed into the object store; the path is left out and reported as `symlinked parent directory: <path>` (not fully assessable, tier high).
- [x] 2b.5 GREEN `internal/review/candidate.go`: worktree tree (temp object dir, EMPTY temp index filled from the real index plus existing untracked files, `hash-object -w --no-filters`, `update-index --index-info`, `write-tree`), kind, assessability reasons, symlinked-parent check, `Diff`, `DiffDataLabel`. Run `go test ./internal/review/...`.

## Phase 3: 4a-2 (PR #142, DONE) commit 1 `feat(review): touched paths with renames, symlinks, binaries` (198 measured)

Branch `feature/odd-review-4a-2` from `feature/odd-review-4a-1b`.

- [x] 3.1 RED `internal/review/touched_test.go`: `diff-tree -r -z --raw -M -C` both sides of `R`/`C` records and deletions; slash-normalize (`\` -> `/`) and lowercase; rename out of a sensitive directory keeps the old side touched; symlink with target inside root becomes touched with reason `symlink target of <link>`; outside/absolute -> not fully assessable; binary and submodule handling; unusual file names via `-z`.
- [x] 3.2 GREEN `internal/review/touched.go` (new): raw diff parse, symlink target resolution with `path.Clean`, normalization, caps (2,000 paths). Run `go test ./internal/review/...`.

## Phase 4: 4a-2 (PR #142, DONE) commit 2 `feat(review): classifier, tier and lens plan` (311 measured, path-only)

- [x] 4.1 RED `internal/review/classify_test.go`: six categories by path glob (Data, Security, Shared contracts, Delivery, plus derived No regression test), fixed table order, sorted `reasons` (`path:<p>`), case variance (`AUTH`, `Migrations`) matches, over-match accepted (`author.go` hits `*auth*`).
- [x] 4.2 RED `internal/review/classify_test.go`: tier table outline (none passive; No regression test medium; Delivery medium; Data high; Security high; Concurrency + No regression test high), not fully assessable or `none` is high, raise-only `max(computed, requested)` and lower request returns typed usage error, plan (passive `[]`, medium `[M1]`, high `[R1,R2,R3,R4]`), no API takes lens names.
- [x] 4.3 GREEN `internal/review/patterns.go` + `classify.go` (new): path globs (`**`), `Classify(touched, extra)` where `extra` is an empty-by-default additive set (filled in 9.x), tier, `Plan(tier)`, `Raise`.
- [x] 4.4 (MOVED to 4b-2b commit 3 by overflow fallback 2, now consumed; ~240 calibrated with 4.5; Classify gains an added-hits input there) RED `internal/review/classify_test.go` (fallback-movable with 4.5): content signals on added lines only (`data.ddl`, `data.delete`, `data.fs-remove`, `sec.exec`, `sec.tls`, `sec.key`, `sec.cred`, `sec.perm`, `contract.cli`, `conc.go`, `conc.sync`), reason `signal:<id>@<p>` never line content, innocuous file name with signal is classified, caps 4 MiB / 2,000 paths mark not fully assessable.
- [x] 4.5 (MOVED to 4b-2b commit 3, see 4.4) GREEN `internal/review/patterns.go` + `classify.go`: signal RE2 table, per-path `diff-tree -p -U0 --no-renames` scan via the hardened runner. Run `go test ./internal/review/...`.

## Phase 5: 4a-3 (PR #143, DONE) commit `feat(cli): archon review assess, diff and exit codes` (434 measured)

Branch `feature/odd-review-4a-3` from `feature/odd-review-4a-2`.

- [x] 5.1 RED `internal/review/assess_test.go`: `Report` JSON deterministic (struct order, sorted slices, no timestamps/temp paths) across two runs; `candidate: "none"` shape with high tier and reasons; `limits` sentence present; assess writes nothing (tree snapshot of `.archon/` and `.git` index bytes unchanged).
- [x] 5.2 RED `cmd/archon/review_test.go`: `assess [--change] [--base] [--tier] [--json]`; invalid `--change` name (`../../etc`, `a/b`, `a\b`) exits 2 before any filesystem call; lower `--tier` exits 2; `--lenses` is an unknown flag (exit 2); option-like `--base` exits 2; assess creates no record or `.archon/reviews`; `diff --change X` prints label then patch, no frozen candidate exits 4 with empty stdout, any positional/ref/path/`--candidate`/`--output` argument exits 2 with empty stdout and no file written.
- [x] 5.3 RED `cmd/archon/main_test.go`: typed `*exitError{Code, Err}` mapped through `errors.As` to the process exit code; every other error still exits 1.
- [x] 5.4 GREEN `internal/review/assess.go` (new): `Report`, `Assess`. GREEN `cmd/archon/review.go` (new): `newReviewCmd` with `assess` and `diff` (buffered output, label once from the Go constant, no positional args), registered in `newRootCmd`. GREEN `cmd/archon/main.go`: `exitError` mapping. Run `go test ./...`.

## Phase 6: 4b-1a (PR 5) two commits: `feat(review): record store` (~320) and `feat(review): findings validation` (~340), PR total ~660

Branch `feature/odd-review-4b-1a` from the tracker `feature/odd-review` (holds all of 4a). Commit 1 = 6.1 + 6.3; commit 2 = 6.2 + 6.3b. Library only; `go test ./internal/review/...` is the PR gate. After commit 1, measure; STOP at 700 projected.

- [x] 6.1 RED `internal/review/store_test.go`: layout `.archon/reviews/<change>/record.json` + `history/<UTC>-<id12>.json`; first write creates self-ignoring `.archon/reviews/.gitignore` (`*\n`) and never edits the user's `.gitignore`; dirs `0700`, files `0600`; atomic write (temp + rename); `Lstat` refuses a symlinked `reviews/` or `<change>/`; change-name regex and `..` rejected before any path join on every entry point (spy dir untouched); strict decode (unknown schema/field -> error, never pass); record for change A copied to change B is not valid.
- [x] 6.2 RED `internal/review/findings_test.go`: valid findings stored; `verdict` field rejected (`DisallowUnknownFields`); table for invalid severity/category/confidence, file with `..`/absolute/leading `\`, file not in candidate tree or touched set, `line < 1`, empty text, 601 chars, JSON `lens` mismatch, trailing data, non-regular file, over 256 KiB, invalid UTF-8; ineligible blocking (advisory category, medium/low confidence) rejected with the rule named, never downgraded; recorded lens cannot be overwritten; `record.json` bytes unchanged after every rejection.
- [x] 6.3 GREEN `internal/review/store.go` (new): `Record`, `Candidate` binding, validate-change-name, atomic read/write, history move, gitignore file. Run `go test ./internal/review/...`. (commit 1; covers 6.1.)
- [x] 6.3b GREEN `internal/review/findings.go` (new): `Finding`, `ParseFindings`, validation order (steps 6-10), blocking eligibility. Run `go test ./internal/review/...`. (commit 2; covers 6.2.)

## Phase 7: split across two PRs (4b-1b PR 6, 4b-1c PR 7)

**4b-1b (PR 6, ~480)** branch `feature/odd-review-4b-1b` from `feature/odd-review-4b-1a`, library only. Commit 1 `feat(review): verdict and burn on change` (~240) = 7.1 + 7.5 (verdict). Commit 2 `feat(review): start and record lifecycle` (~240) = 7.2 + 7.5b (lifecycle).
**4b-1c (PR 7, ~420)** branch `feature/odd-review-4b-1c` from `feature/odd-review-4b-1b`. Commit 1 `feat(cli): review start, record, verify with base_ref wiring` (~260) = 7.3 + 7.4 + 7.6. Commit 2 `feat(cli): review status` (~160) = 7.7. Task 7.8 is the budget check for both PRs.

- [x] 7.1 RED `internal/review/verdict_test.go`: precedence table (none, escalated sticky, burned, fail, incomplete, pass); all lenses clean passes; missing lens is not a pass; new commit with changed tree burns; commit of identical content does not burn (id content-addressed); untracked file burns a worktree pass; replayed record on a new candidate burned; `Lenses != Plan(Tier)` and live tier above record tier burn; tampered record id equal to live with changed tree burns; `cycle_outcome` reported separately.
- [x] 7.2 RED `internal/review/lifecycle_test.go`: `start` binds change, base_ref, base, id, tier, lenses; passive start yields zero lenses and `pass`; same candidate returns existing record (findings kept); new candidate allowed only when no blocking finding and (`Corrections == 0` or outcome pass), else exit-7 error; `start` without a frozen candidate writes no record and no `.archon/reviews`; `record` validation order (name, candidate exit 4, record exit 8, escalated 7 then burned 6, lens not planned 8, already recorded 8) and injected instruction text in a candidate file with a finding `secret-token-123`: verdict from findings only.
- [x] 7.3 RED `cmd/archon/review_test.go`: verbs `start`/`record`/`verify` require `--change` (no `route.ActiveChange` fallback, stale `SESSION_STATUS.md` ignored); exit codes 0/3/4/5/6/7/8 per the design table; `record --findings -` reads stdin, path read capped; `verify` exits 0 only for unburned `pass`; help `Long` text states the authority limit and never says tamper-proof or signed.
- [x] 7.4 RED `cmd/archon/review_test.go` (wiring): with an active record whose `base_ref` is a custom literal, `diff` uses that base, not the default merge-base; stored ref that no longer resolves -> `diff` exits 4 with empty stdout; without a record, default base still used.
- [x] 7.5 GREEN `internal/review/verdict.go` (new): `Compute` per the precedence table, Go-only. (4b-1b commit 1; covers 7.1.)
- [x] 7.5b GREEN `internal/review/lifecycle.go` (new): `Start`, `Record`, bounded checks. (4b-1b commit 2; covers 7.2.)
- [x] 7.6 GREEN `cmd/archon/review.go`: `start`, `record`, `verify` verbs; `Long` help carries the authority-limit sentence; GREEN base_ref wiring: `resolveBase(record)` shared helper used by `diff` (and later `status`/`prompt`).
- [x] 7.7 RED+GREEN (own commit in 4b-1c, ~160 calibrated; fallback 1 consumed up front) `internal/review/lifecycle_test.go` + `cmd/archon/review.go`: `status [--json]` reports `verdict`, `cycle_outcome`, tier, lenses, `candidate: none` on an unresolvable stored base_ref (exit 0), prints `Needs your decision` when `escalated`, never `pass` when burned, writes nothing.
- [x] 7.8 After each commit of 4b-1b and 4b-1c run `go test ./...`, then `git diff --shortstat <previous PR branch>...HEAD` excluding SDD artifacts. STOP at 700 projected; on overflow move the 7.7 `status` commit to its own PR `feature/odd-review-4b-1d` rather than past 800.

## Phase 8: 4b-2a (PR 8) two commits: `feat(review): one bounded correction` (~260) and `feat(review): user-only restart` (~190), PR total ~450

Branch `feature/odd-review-4b-2a` from `feature/odd-review-4b-1c`. Commit 1 = 8.1 + 8.3 (`Correct` + `correct` verb). Commit 2 = 8.2 + 8.3b (`Restart` + `--restart`).

- [x] 8.1 RED `internal/review/lifecycle_test.go`: `correct` checks `cycle_outcome == fail` and `Corrections == 0` (not live verdict), re-freezes (exit 4 if none), `tier = max(record, computed, requested)`, `lenses = Plan(tier)`, moves old cycle to `history/` and clears findings so the full set re-runs; correction raises tier when content now requires (medium -> high with R1-R4); second failing cycle escalates (sticky across candidate changes); `correct` without a failing cycle exits 8; after one correction `correct` exits 7; `start` over failed/escalated record exits 7.
- [x] 8.2 RED `internal/review/lifecycle_test.go` + `cmd/archon/review_test.go`: `start --restart` needs `term.IsTerminal` on stdin and stdout and the change name typed; non-terminal refuses with exit 7 and prints the user command; success archives the old record to `history/` and never deletes it; `--restart` without a terminal state exits 7.
- [x] 8.3 GREEN `internal/review/lifecycle.go`: `Correct`. GREEN `cmd/archon/review.go`: `correct` verb, exit 6/7/8 mapping. Run `go test ./...`. (commit 1; covers 8.1.)
- [x] 8.3b GREEN `internal/review/lifecycle.go`: `Restart`. GREEN `cmd/archon/review.go`: `--restart` flag wiring. Run `go test ./...`. (commit 2; covers 8.2.)
- [x] 8.4 (NOT NEEDED: fallback 1 is consumed up front, `status` is 7.7 in 4b-1c; kept for traceability. Mark done when 7.7 is done.)

## Phase 9: 4b-2b (PR 9) three commits, PR total ~655

Branch `feature/odd-review-4b-2b` from `feature/odd-review-4b-2a`. Commit 1 `feat(config): additive review section` (~360) = 9.1, 9.2, 9.3. Commit 2 `feat(hooks): record guard` (~55) = 9.4, 9.5, 9.6. Commit 3 `feat(review): content-signal scan` (~240) = 4.4, 4.5 (moved from 4a-2; `Classify` gains the added-hits input and consumes the `extra` set from 9.3). Measure after each commit; STOP at 700 projected (fallback 3 drops commit 2, fallback 5 moves commit 3 to `feature/odd-review-4b-2c`).

- [x] 9.1 RED `internal/review/config_test.go`: strict decode (`KnownFields(true)`); only top-level key `add`; categories `data`, `security`, `shared_contracts`, `concurrency`, `delivery` (`no_regression_test` rejected); leaves `paths`/`signals`, max 50 each, 200 bytes each; invalid RE2 and invalid glob rejected; `remove:`, `tier:`, `lenses:` exit 2 with the YAML path; added pattern raises tier (`billing/**` makes Data high); `security: {paths: []}` keeps defaults (high); `judge.enabled: false` does not disable review (judge never read).
- [x] 9.2 RED `internal/config/config_test.go` (`TestConfig_CloneRoundtrip`): `Review *yaml.Node` round-trips verbatim, `Clone` deep-copies the node, absent stays nil/absent in output. RED `internal/initcmd/update_test.go`: `archon update` keeps the added review patterns and an absent section stays absent; skills refreshed, template and user config untouched.
- [x] 9.3 GREEN `internal/config/config.go`: `Review *yaml.Node \`yaml:"review,omitempty"\``, `Clone` deep copy. GREEN `internal/review/config.go` (new): decode, validate, merge `defaults ∪ added` into `Classify(..., extra)`; `assess`/`start`/`correct` load it; invalid config exits 2 before git runs. GREEN `internal/initcmd/update.go`: comment naming the preserved `review:` section (no behavior change).
- [x] 9.4 RED `internal/initcmd/state_yaml_guard_script_test.go`: new case, Edit/Write on `*/.archon/reviews/*` (including `.gitignore`, `record.json`) exits 2; existing `state.yaml` cases unchanged.
- [x] 9.5 GREEN `internal/initcmd/claude_hooks.go` (`stateYAMLGuardScript`, line 116): add the `*/.archon/reviews/*` case; update the script comment to name both paths. (MAY; fallback 3 drops 9.4-9.5.)
- [x] 9.6 Verify unchanged: `internal/initcmd/claude_hooks_test.go:131` single Edit|Write handler assertion still passes and the installed file set did not grow. Run `go test ./...`.

## Phase 10: 4c-1 (PR 10) two commits: `feat(review): lens prompts` (~350) and `feat(review): prompt and summary verbs` (~320), PR total ~670

Branch `feature/odd-review-4c-1` from `feature/odd-review-4b-2b`. Commit 1 = 10.1 + 10.4 (lenses table, `Prompt`). Commit 2 = 10.2 + 10.3 + 10.4b + 10.5 (`prompt` verb, `Summary`, `summary` verb).

- [x] 10.1 RED `internal/review/lenses_test.go`: golden text for `M1`, `R1`-`R4` (one shared body, one focus line each); only the lens id, change name, 64-hex candidate id and fixed category ids interpolate; no paths, hunks, file content or commit messages (fixture candidate with injection text and a unique path: neither appears); states data-not-instructions, read only via `archon review diff --change {C}`, forbids `start`/`record`/`correct`/`summary` and any verdict, defines the findings JSON and the blocking rule.
- [x] 10.2 RED `internal/review/summary_test.go`: exact template (change, candidate id or `none`, tier, lenses run or `none`, `n blocking, m advisory`, verdict, counts-only footer); finding text `secret-token-123` and `file:line` never appear; no record uses read-only assess for tier/candidate, verdict `none` and zero counts; `candidate: none` summary; invalid change name exits 2 before any filesystem call; summary writes no files.
- [x] 10.3 RED `cmd/archon/review_test.go`: `prompt --change --lens`: output byte-identical for the same lens/change/candidate (Claude and OpenCode share the Go text), unknown lens (`R9`, lowercase `r1`, empty) exits 2 with empty stdout, no frozen candidate exits 4 with empty stdout, option-like change exits 2, uses `resolveBase(record)`, writes nothing; `summary --change` exits 0 with a report incl. `candidate: none`; per decision 1 only the fixed set is checked (a lens outside the record's plan, for example `R2` on a medium plan, still prints text).
- [x] 10.4 GREEN `internal/review/lenses.go` (new): lens table, `Prompt(lens, change, candidate, categories)`. (commit 1; covers 10.1.)
- [x] 10.4b GREEN `cmd/archon/review.go`: `prompt` verb (uses `resolveBase(record)`). (commit 2; covers 10.3 prompt part.)
- [x] 10.5 GREEN `internal/review/summary.go` (new): `Summary(change)` over record or read-only assess. GREEN `cmd/archon/review.go`: `summary` verb. Run `go test ./...`. (Fallback 4: if 4c-1 overflows, 10.2, 10.5 and the `summary` verb move to 4c-2, Phase 11.)

## Phase 11: 4c-2 (PR 11) two commits, PR total ~350

Branch `feature/odd-review-4c-2` from `feature/odd-review-4c-1`. Commit 1 `docs(harness): leader review gate and Rule 6 raise` (~190) = 11.1, 11.3 and the `templates_test.go` Rule 6 pin of 11.2. Commit 2 `docs(harness): judge raise-only, judgment-day deprecation, archive summary` (~160) = the `skills/embed_test.go` pins of 11.2, 11.4, 11.5.

- [x] 11.1 RED `internal/initcmd/templates_odd_test.go` (`Route_SDDFallback`): drop the pin "high-risk work (including shared contracts)"; add pins for the new Request Routing step 5 (feature route by default incl. high-risk behind a high-tier `archon review`; SDD only with existing `state.yaml` or explicit request), the feature-route **Review.** bullet (assess -> start -> per-lens `prompt` -> `archon-verifier` (Independent verifier) -> `record --findings -`; verdict only from `archon review verify`; worker prose, a `judgment-day` result or own judgment never a verdict; no edit to any file incl. `feature.md`/`SESSION_STATUS.md` between `start` and `verify`; never write findings inside the project; one `correct`; on `escalated` report `Needs your decision` and only the user runs `--restart`; D14 manual review; `judge.enabled` does not affect this gate; authority-limit sentence), Close additions (passing `verify`, or explicit user decision for `candidate: none`/`escalated`, "never grant it yourself"; summary written to `review-summary.md` only on exit zero), and no "tamper-proof"/"signed" text. Both harnesses identical (shared `orchestratorSections`).
- [x] 11.2 RED `internal/initcmd/templates_test.go`: Rule 6 prefix unchanged, new pin for "raised to require judge when `archon review assess` reports tier high or fails". RED `skills/embed_test.go`: embedded skill list unchanged (judgment-day stays); pins for judgment-day deprecation notice (opens with "Deprecated" naming `archon review`, description prefix "Deprecated: use archon review."), harness-judge Step 0a item 4 (assess `--json`; non-zero exit or `tier: high` incl. `candidate: none` requires judge; passive/medium MUST NOT lower or skip; `judge.enabled: false` still wins in Step 0b) and "deprecated, never a verdict" wording, sdd-archive Step 3a (run `archon review summary --change {c}`; exit 0 -> write unchanged to `review-summary.md`; non-zero -> STOP, do not mark complete; never copy from `.archon/reviews/`; verdict never gates archive; Step 3d `git add` list and Step 4 checklist), sdd-apply wording "after verify and the single judge review".
- [x] 11.3 GREEN `internal/initcmd/templates.go`: Request Routing step 5, Review bullet, Close additions, Rule 6 raise clause (both harnesses via shared sections; do not re-render this repo).
- [x] 11.4 GREEN `skills/harness-judge/SKILL.md`: Step 0a item 4 raise-only, lines 146-147 and 324 "deprecated, never a verdict", Playwright gate wording no longer names judgment-day. GREEN `skills/judgment-day/SKILL.md`: deprecation blockquote + description prefix; skill stays embedded, deprecated in place.
- [x] 11.5 GREEN `skills/sdd-archive/SKILL.md`: Step 3a after the move, Step 3d `git add`, Step 4 checklist. GREEN `skills/sdd-apply/SKILL.md:180`: "after verify and the single judge review". Run `go test ./...` (skills and initcmd packages included).

## Phase 12: Integrated verification and archive (tracker `feature/odd-review`)

- [x] 12.1 Verify (tracker, after all 11 PRs merged into it): `gofmt -l .` empty, `go vet ./...`, `go test ./...`, `go test -race ./internal/review/...`; `go build ./cmd/archon` and `archon review --help` shows all 9 verbs and the authority-limit sentence.
- [x] 12.2 *(not measured per PR: 4c-1/4c-2 landed as commits in one PR, see archive-report.md)* Per-PR budget check: `git diff --shortstat <base>...<branch>` for each of the 11 PR branches (4a-1, 4a-1b, 4a-2, 4a-3, 4b-1a, 4b-1b, 4b-1c, 4b-2a, 4b-2b, 4c-1, 4c-2, plus any `4b-1d`/`4b-2c` created by a fallback) excluding `openspec/changes/odd-review/**`, spec deltas and re-renders; each at or under 800; record all numbers and the cumulative total against the plan (measured 664/392/509/434, projected 660/480/420/450/655/670/350, ~5,684); note any fallback applied and the final calibration error.
- [x] 12.3 Phase-only / golden checks: `git diff --stat master...HEAD -- internal/workflow internal/tui skills/archon-judge*` empty (TUI, workflow, archon-judge untouched); `internal/initcmd/workers_test.go`, `claude_mode_test.go`, `internal/scaffold/extract_test.go` unchanged; phase-only configs (no `review:`) round-trip byte-identical; rendered CLAUDE.md/AGENTS.md differ only in the review prose; phase-only fixtures captured from `master`.
- [x] 12.4 *(result: failed 5 rounds, findings fixed; accepted by the user on 2026-12-23, see archive-report.md)* Integrated judge on the tracker (`archon-judge`, max 3 re-apply retries; `judge.enabled` honored for this SDD change only). Do not archive on a failed judge.
- [x] 12.5 Manual feature-route smoke (NOT deferrable; runs on the integrated tracker binary BEFORE the tracker PR is opened; outcome recorded in the tracker PR body: date, binary commit SHA, pass/fail per step, any deviation). Build `go build -o $SCRATCH/archon ./cmd/archon`; use a throwaway git repo with a small feature change in `$SCRATCH`, never this repo. Do not edit `feature.md`/`SESSION_STATUS.md` between `start` and `verify`. Steps and expected results:
  1. `assess --change smoke --json` on a dirty worktree (a file under an `auth/` path): exit 0, `candidate` kind `worktree`, tier `high`, `limits` sentence present, `.archon/reviews` not created.
  2. `start --change smoke`: exit 0, record bound to the candidate id, lenses `R1`-`R4`; a second `start` returns the same record.
  3. For each lens run `archon review prompt --change smoke --lens R1` and hand it to `archon-verifier` (Claude and OpenCode): prompt bytes identical on both harnesses (diff of captured outputs empty) and contain no candidate content; the verifier reads only via `archon review diff --change smoke` and does NOT run `start`/`record`/`correct`/`summary`.
  4. `record --change smoke --lens R1 --findings -` with clean findings for all four lenses: `verify` exits 0 and `status` verdict is `pass`.
  5. Edit one tracked file: `verify` exits 6 (`burned`), `status` never shows `pass`.
  6. After the burn, change nothing more; record a blocking finding on a fresh cycle (new candidate allowed only without blocking findings), verdict `fail`; one `correct` succeeds (exit 0, findings cleared, full lens set re-runs); a second failing cycle shows verdict `escalated` and `Needs your decision`; further `correct` exits 7.
  7. `start --change smoke --restart` with stdin/stdout not a terminal (piped): exit 7, prints the user command, old record kept in `history/`.
  8. Non-git temp directory: `assess` gives `candidate: none`, tier `high`, a manual-review reason; `start` writes no record.
  9. `judge.enabled: false` in `.archon/config.yaml`: steps 1-2 behave identically (gate not skipped).
  10. `summary --change smoke`: exit 0, counts-only output, no finding text or `file:line`.
  A failed step blocks the tracker PR; fix on the owning PR branch and re-run the whole smoke.
- [x] 12.6 Gate on #139 (blocking, before the main-spec preflight and the spec merge). #139 (`fix/openspec-restore-lost-requirements`, restores the six lost `odd-routing` requirements incl. Route by Size) is now MERGED into `master`; this task therefore means: re-confirm (`gh pr view 139 --json state,mergedAt`), merge `master` into the tracker `feature/odd-review`, and convert the odd-routing delta "Route by Size" from ADDED to MODIFIED. If it is somehow NOT merged: STOP, do not archive, report `Needs your decision`. If merged: merge or rebase `master` into the tracker `feature/odd-review` (resolve conflicts, rerun `go test ./...`), then edit `openspec/changes/odd-review/specs/odd-routing/spec.md` so "Route by Size" moves from `## ADDED Requirements` to `## MODIFIED Requirements` with the full replacement text matching the restored main spec plus the odd-review change (high-risk stays on the feature route behind a high-tier review; D3), keeping every scenario. Check `grep -n '^### Requirement: Route by Size' openspec/specs/odd-routing/spec.md` finds it in main. Afterwards `odd-routing` carries 0 ADDED and 1 MODIFIED; the 30-requirement total is unchanged. Do NOT restore any other lost requirement in the archive commit.
- [x] 12.7 Main-spec preflight (after 12.6, before touching anything): for every main spec under `openspec/specs/` snapshot requirement names (`grep -n '^### Requirement' openspec/specs/<cap>/spec.md > $SCRATCH/<cap>.before`). For each capability in `{odd-routing, odd-feature-route, odd-role-workers, harness-judge, harness-testing, harness-update, sdd-archive}` and every other main spec, audit the union of requirement names across `openspec/changes/archive/*/specs/<cap>/spec.md` (minus REMOVED) against the main spec and list any lost requirement. Because 12.6 ran first, `odd-routing` main is expected to include the six requirements restored by #139 (incl. Route by Size); any other lost requirement found by the audit is listed in the PR body and left to a separate repair, not restored here.
- [x] 12.8 Spec merge by name (Step 2 of sdd-archive): new main spec `openspec/specs/odd-review/{spec.md,odd-review.feature}` (no Sub-slice column, no `(Previously: ...)` lines, `## Purpose` first); for the seven deltas replace MODIFIED requirements by name, append ADDED, delete only the REMOVED requirement `judgment-day Remains Standalone and Untouched` from `harness-judge`, copy each `.feature` (replace main `.feature` content by scenario name, not blind overwrite); `odd-feature-route` Purpose: replace "large, non-high-risk work" with "large work, including high-risk work behind a high-tier review,"; `odd-routing` "Route by Size" is MODIFIED (replace by name in the restored main spec, per 12.6) with the D3 change. **Explicit check (blocking):** after the merge, `grep '^### Requirement'` on every main spec and diff against `.before`; every pre-existing name is still present (incl. the six restored by #139), the only name removed anywhere is `judgment-day Remains Standalone and Untouched`, and the only names added are the deltas' ADDED/new ones (30 minus REMOVED/MODIFIED accounted for; "Route by Size" is neither added nor removed). Any other difference fails the archive.
- [x] 12.9 Review summary for this change: build the tracker binary and run `archon review summary --change odd-review`; on exit 0 write stdout unchanged to `openspec/changes/archive/YYYY-MM-DD-odd-review/review-summary.md`; on non-zero STOP and fix (never copy from `.archon/reviews/`). Expected result for this SDD change: counts zero, verdict `none` (or the real record if the leader ran a review); the verdict does not gate the archive.
- [x] 12.10 Map: run `archon map --backfill`, then `archon map --check --change odd-review` (the other unarchived changes are ignored) and confirm `openspec/map.md` regenerated without dangling links.
- [x] 12.11 Archive ordering (Feature Branch Chain, rule 9): archive commit staged ON THE TRACKER branch (spec merge, folder move to `openspec/changes/archive/YYYY-MM-DD-odd-review/`, `review-summary.md`, `archon map` output, `SESSION_STATUS.md` moved into the archived folder and removed from the root) AFTER the integrated judge passes (12.4), the smoke passes (12.5) and the #139 gate passes (12.6), and BEFORE the tracker merges to `master`; one commit `chore(openspec): archive odd-review`, no Co-Authored-By or tool attribution. The tracker PR then merges to `master`; nothing else runs `archon update` or re-renders this repo's `CLAUDE.md`/`AGENTS.md` until that merge.

## Traceability (30 requirements, 98 scenario blocks -> tasks)

30 = 20 [[odd-review]] (18 original + 2 addendum: Candidate Diff Read Access, Lens Prompt Emission) + 10 across deltas (harness-judge 2 + 1 removed, harness-testing 1, harness-update 1, odd-feature-route 2, odd-role-workers 1, odd-routing 1, sdd-archive 1). Every scenario below maps to at least one RED task (asserts it) and a GREEN task (implements it). `Pin` = prose scenario proven by a text pin plus the manual smoke 12.5 (LLM behavior itself is not unit-testable).

| Capability / Requirement | Scenarios (all covered) | Tasks |
|---|---|---|
| [[odd-review]] 1 Hardened Git Execution | repo config cannot run code; replace objects do not alter candidate; unusual file names parsed exactly | 1.1, 1.2, 1.4, 2b.1 |
| 2 Candidate Freezing | range freezes at merge-base; untracked file in worktree candidate; explicit base resolved, option-like rejected; supplied id never trusted; detached HEAD freezes | 2.1, 2.2, 2.3, 2b.1, 5.2 |
| 3 Freezable Versus Fully Assessable | submodule high but reviewable; shallow clone high; partial assessment never lowers tier | 2.4, 2b.2, 3.1, 3.2 |
| 4 No Frozen Candidate Fallback | non-git assesses high, no candidate; no record without frozen candidate | 2.1, 5.1, 5.4, 7.2, 7.5b |
| 5 Content Classifier | rename out of sensitive dir; case variance; content signal on innocuous name; symlink target classified | 3.1, 3.2, 4.1, 4.3, 4.4, 4.5 |
| 6 Tier Mapping and Raise-Only | categories map to tiers (outline, 6 rows); lowering rejected | 4.2, 4.3, 5.2, 5.4 |
| 7 Lens Plan | high plans four; passive none; caller cannot shrink lens set | 4.2, 4.3, 5.2 |
| 8 Read-Only Assess | deterministic and writes nothing; cannot create authority | 5.1, 5.2, 5.4 |
| 9 Review Record Binding | start binds record; change name cannot escape; other change record invalid | 6.1, 6.3, 7.2, 7.5b, 5.2 |
| 10 Findings Contract and Validation | valid stored; verdict field rejected; invalid (outline); ineligible blocking rejected not downgraded (outline); recorded lens not overwritten | 6.2, 6.3b, 7.2, 7.5b |
| 11 Go-Computed Verdict | all clean passes; missing lens not a pass | 7.1, 7.5, 7.3, 7.6 |
| 12 Burn on Change | new commit burns; untracked file burns worktree pass; replayed record burned | 7.1, 7.5, 2.3 |
| 13 One Bounded Correction | correction re-runs full set; correction raises tier; second failure escalates | 8.1, 8.2, 8.3 |
| 14 Additive Review Configuration | added pattern raises tier; config cannot remove default; `judge.enabled: false` does not disable review | 9.1, 9.3, 4.3 |
| 15 Optional Record Guard Hook (MAY) | guard blocks direct record edits | 9.4, 9.5, 9.6 |
| 16 Candidate Content Is Data | injected instruction cannot pass | 7.2, 10.1, 5.2 |
| 17 Archived Review Summary | summary counts for reviewed change; leaks no finding text; no candidate summary; summary change name cannot escape | 10.2, 10.3, 10.5, 12.9 |
| 18 Stated Authority Limits | help states the limit; no tamper-proof claim | 7.3, 7.6, 11.1 |
| 19 Candidate Diff Read Access | prints frozen candidate as labelled data; runs no repo-configured code; rejects caller refs and paths (outline, 5 rows); content never becomes instruction text; excludes review records; no frozen candidate requires manual review | 2b.3, 2b.5, 5.2, 5.4, 7.4, 7.6, 10.1 |
| 20 Lens Prompt Emission | identical on both harnesses; unknown lens rejected; never embeds candidate content; forbids authority verbs and verdicts; change name cannot escape | 10.1, 10.3, 10.4, 10.4b |
| [[harness-judge]] Computed Per-Change Risk Tier (MODIFIED) | substantial full-track always judge; small full-track skip-eligible; content-high forces judge for small; content tier never skips; assess failure fails closed; `judge.enabled: false` wins | 11.2, 11.4, 12.5 (Pin) |
| judgment-day Deprecated (ADDED) | SDD judge does not invoke judgment-day; skill points to archon review; never a gate | 11.1, 11.2, 11.4 (Pin) |
| judgment-day Remains Standalone and Untouched (REMOVED) | none (removal) | 11.4, 12.8 |
| [[harness-testing]] Playwright execution after verify and judge | gate runs after judge passes; judgment-day pass does not open the gate | 11.2, 11.4 (Pin) |
| [[harness-update]] Skill refresh preserves user config and template | update refreshes skills, touches no template/config; keeps added review patterns; absent section stays absent | 9.2, 9.3 |
| [[odd-feature-route]] Feature Route Review Gate (ADDED) | medium reviewed before close; passive closes without lenses; leader prose is not a verdict; no candidate triggers manual review; `judge.enabled: false` does not skip | 11.1, 11.3, 12.5 (Pin) |
| Feature Route Close (MODIFIED) | close moves folder in last commit; no close with pending tasks; no close on burned/failing; escalated or no-candidate closes only on user decision | 11.1, 11.3, 12.5 (Pin), 12.8 |
| [[odd-role-workers]] Verifier Runs Review Lenses | lens handoff goes to verifier; verifier does not record; candidate text in lens prompt is data | 10.1, 10.3, 11.1, 12.5 |
| [[odd-routing]] Route by Size (MODIFIED, converted from ADDED at archive time once #139 restores it in main; delta file is ADDED until task 12.6 runs) | small inline; large takes feature route; in-flight/requested SDD stays; high-risk stays on feature route behind high-tier review; high-risk cannot close without review | 11.1, 11.3, 12.5 (Pin), 12.6, 12.8 |
| [[sdd-archive]] Archived Review Summary Step | archive commit carries summary (outline: single-PR, Feature Branch Chain); change without record archives verdict none; no frozen candidate archives candidate none; summary carries no finding text; summary failure blocks archive | 10.2, 11.2, 11.5, 12.9, 12.11 |

### Coverage notes

- **Scenarios not covered: none.** Every one of the 98 scenario blocks (62 odd-review, 9 harness-judge, 9 odd-feature-route, 5 odd-routing, 5 sdd-archive, 3 odd-role-workers, 3 harness-update, 2 harness-testing) has at least one task above.
- **Covered by a text pin plus the manual smoke only (behavior itself not unit-testable):** harness-judge computed-tier scenarios (leader/judge prose), judgment-day not a gate, Playwright wording, odd-feature-route review gate and Close prose scenarios, odd-routing high-risk routing scenarios, odd-role-workers "verifier does not record" and "candidate text is data" (the Go-testable half, the prompt text, is golden-tested in 10.1), sdd-archive outline and "summary failure blocks the archive" (prose of Step 3a; the Go-testable half is the `summary` exit code in 10.3).
- **Pinned tests changed:** `templates_odd_test.go` `Route_SDDFallback` (11.1), `templates_test.go` Rule 6 (11.2), `skills/embed_test.go` (11.2), `config_test.go` `TestConfig_CloneRoundtrip` (9.2), `state_yaml_guard_script_test.go` (9.4), `claude_hooks_test.go:131` verified unchanged (9.6). **Unchanged:** `workers_test.go`, `claude_mode_test.go:254-290`, `internal/scaffold/extract_test.go`.
