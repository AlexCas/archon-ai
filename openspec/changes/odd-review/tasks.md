# Tasks: ODD Review (`archon review`, slice 4 of 6)

<!-- Link convention: [[capability]] wikilinks, relative links intra-change. Inputs: [proposal](proposal.md), [design](design.md) (approved), specs/. Length note: over the 530-word skill budget because the request asks for a full traceability table (30 requirements, 98 scenario blocks), a 5-PR delivery plan with per-commit estimates and an archive checklist; tasks themselves stay 1-2 lines. -->

## Review Workload Forecast

| Field | Value |
|-------|-------|
| Estimated changed lines | ~3,760 authored (4a-1 ~664, 4a-1b ~390, 4a-2 ~590, 4b-1 ~840, 4b-2 ~690, 4c ~590); spec deltas, SDD artifacts and repo re-renders excluded |
| 400-line budget risk | High (total); each PR at or under the 800-line budget, 4b-1 needs its fallback (see below) |
| Chained PRs recommended | Yes |
| Suggested split | 4a-1 runner+range freeze -> 4a-1b worktree freeze+diff -> 4a-2 classify+CLI -> 4b-1 records+verdict -> 4b-2 correction+config+guard -> 4c lenses+summary+prose |
| Delivery strategy | auto-chain |
| Chain strategy | feature-branch-chain |

Decision needed before apply: No (the decisions and assumptions in "Decisions and assumptions" are recorded, not blocking; the #139 merge is a gate only at archive time, task 12.6)
Chained PRs recommended: Yes
Chain strategy: feature-branch-chain
400-line budget risk: High

### Suggested Work Units

| Unit | Goal | PR (branch -> base) | Est. (authored) | Notes |
|------|------|---------------------|-----------------|-------|
| 4a-1 | Hardened runner, temp-repo helper, range candidate freeze | PR 1: `feature/odd-review-4a-1` -> `feature/odd-review` (tracker, cut from `master`) | ~664 (measured) | the original 4a-1 measured 951 authored lines (over budget); user-approved Option A split it in two |
| 4a-1b | Worktree candidate freeze (temp object dir + temp index), `review.Diff`, remaining assessability reasons, symlinked-parent fix | PR 2: `feature/odd-review-4a-1b` -> 4a-1 branch | ~390 (measured) | includes the `@security` fix: a tracked path under a symlinked parent directory is never read (reason, not assessable) |
| 4a-2 | Touched paths, classifier, tier, lens plan, `assess` and `diff` verbs, exit codes | PR 3: `feature/odd-review-4a2-assess` -> 4a-1b branch | ~590 | fallback 2 applied: content-signal scan moved to 4b-2; assess tiers on paths only (a floor) |
| 4b-1 | Record store, findings validation, verdict, `start`/`record`/`status`/`verify`, base_ref wiring into `diff` | PR 4: `feature/odd-review-4b1-records` -> 4a-2 branch | ~840 with wiring, ~760 after fallback 1 | over budget unless `status` moves (see below) |
| 4b-2 | `correct`, `--restart`, `review:` config, update comment, guard | PR 5: `feature/odd-review-4b2-correction` -> 4b-1 branch | ~690 (~770 if `status` moves in); includes the content-signal scan from 4a-2 | |
| 4c | Lens prompts, `prompt`/`summary` verbs, leader prose, 4 skills, pinned tests | PR 6: `feature/odd-review-4c-integration` -> 4b-2 branch | ~590 | |

Merge order 4a-1, 4a-1b, 4a-2, 4b-1, 4b-2, 4c, each into its predecessor; only the tracker merges to `master`. Archive-before-PR applies, so Stacked-to-Main is excluded by the Convergence Gate.

**Cumulative check** (design vs this plan): design 590 + 740 + 800 + 540 + 590 = 3,260. Plan: 664 + 390 + 740 + 840 + 540 + 590 = 3,764, or 3,764 with `status` moved (the lines only change PR). The +~500 vs design is the measured freeze (1,054 vs 590: hardened runner tests, worktree freeze with empty-index construction, one-by-one hashing of awkward names, `review.Diff`, and the symlinked-parent fix) plus +40 for the `base_ref` wiring (4b-1). Running totals after each PR: 664, 1,054, 1,794, 2,634, 3,174, 3,764. The design's own calibration (odd-agents 0-20% over) puts the worst case near 3,900; re-measure with `git diff --shortstat` after every commit.

**4b-1 wiring effect.** The design says 4b-1 "wires the record's `base_ref` into `diff`" with `status`. That is ~25 code lines (`resolveBase(record)` shared by `diff`, `status`, `prompt`; a stored-literal-ref-no-longer-resolves path) plus ~15 test lines, so 4b-1 goes from ~800 to ~840, which breaks the 800 budget. **Fallback (pre-agreed, plan it up front):** if the running total after commit 2 of 4b-1 exceeds 800, move `status` (cmd + tests, ~80, tasks 7.7-7.8) to 4b-2 (4b-2 becomes ~620). The wiring stays in 4b-1 because `diff` already exists and the `Burned`/base scenarios depend on it; `resolveBase` is shared so `status` reuses it unchanged when it lands.

**Overflow fallbacks, in order (from the design):** (1) 4b-1: move `status` to 4b-2; (2) 4a-2: move the content-signal scan (tasks 4.4-4.5, ~150) into 4b-2, assess keeps path-only tiering for one PR; (3) drop the MAY guard (task 9.5-9.6, ~30); (4) 4c: `summary` (tasks 10.5-10.6) moves to 4b-2.

### Execution Notes

- The writer (apply sub-agent) never commits, pushes or opens PRs. Only the leader commits, one commit per RED+GREEN group below, subjects as listed, conventional format, **no Co-Authored-By, no tool or agent attribution** in commit messages or PR bodies. Each commit group is a work unit: RED (failing test) tasks first, then GREEN tasks; tests ship in the same commit as the code they cover (~400 lines advisory, none above ~430).
- Tracker `feature/odd-review` is cut from `master` (already checked out). Each PR branch is cut from the previous PR branch and targets it.
- Always pass `--change odd-review` to archon commands (ignore the other unarchived change folders). Do not touch `state.yaml`. Do not re-render this repo's `CLAUDE.md`/`AGENTS.md`/`opencode.json` and do not run `archon update` here until the tracker merges.
- Never touch `internal/workflow`, `skills/../archon-judge` agent bodies or the TUI (verified in task 12.3). `internal/initcmd/workers_test.go`, `claude_mode_test.go:254-290`, `internal/scaffold/extract_test.go` and `claude_hooks_test.go` stay unchanged except the single-handler assertion check (task 9.6).
- `internal/review/gittest` tests `t.Skip` when `git` is absent. Isolated env: `GIT_CONFIG_GLOBAL=<tmp>`, `GIT_CONFIG_NOSYSTEM=1`, `init.defaultBranch=main`, user set, `commit.gpgsign=false`.
- Untouched-file rule for apply: do not edit `feature.md`/`SESSION_STATUS.md` between `start` and `verify` in any smoke run (they are in the candidate).

### Decisions and assumptions (recorded, none blocking)

Decisions (user, 2026-12-15):

1. **`prompt --lens` validates only the fixed set (decided).** `prompt --lens` checks ONLY `M1`, `R1`-`R4` (anything else exits 2, for example `R9`). It does NOT check the record's plan: `prompt` is read-only and needs no state, so `prompt --lens R2` on a medium plan prints text. `record` remains the only plan check (it rejects a lens not planned, exit 8). No spec change and no extra 10.3 row.
2. **odd-routing main spec repair goes via separate PR #139 (decided).** Branch `fix/openspec-restore-lost-requirements` restores the six lost odd-routing requirements (Authorization-First Intake, Ask Only for Genuine Decisions, Size Classification by Understanding, Risk and Resumability, Route by Size, Public States, Harness Parity and Rendered Template Content; the PR's own list is authoritative). This change therefore does NOT restore them in the archive commit. Once #139 is in `master`, the odd-review `odd-routing` delta must MODIFY "Route by Size" (not ADD it) to match the restored main spec (task 12.6). If #139 is not merged by archive time: STOP and report `Needs your decision`.
3. **Manual feature-route smoke runs before the tracker PR is opened (decided, not deferrable).** Task 12.5 has explicit steps and expected results; its outcome is recorded in the tracker PR body.

Assumptions:

4. `diff` library (`review.Diff`) lives in 4a-1b (design listed it with `candidate.go` but budgeted it nowhere); the verb stays in 4a-2.
5. Help text carrying the authority-limit sentence ships in 4b-1 (requirement 18 lists "4b help/status"); the `limits` JSON field ships in 4a-2.

## Phase 1: 4a-1 commit 1 `feat(review): hardened git runner and temp-repo helper` (~260)

Branch `feature/odd-review-4a-1` from `feature/odd-review`.

- [x] 1.1 RED `internal/review/git_test.go`: env scrub (every inherited `GIT_*` dropped, own keys set, `GIT_CONFIG_NOSYSTEM=1`, `GIT_NO_REPLACE_OBJECTS=1`), argv `-c` overrides, temp hooks dir `0700` removed on exit, `-z` parsing of newline/quote/non-ASCII file names, `--no-ext-diff --no-textconv --no-color` for the diff family.
- [x] 1.2 RED `internal/review/git_test.go`: repo config `diff.external`, `diff.x.textconv`, `filter.x.clean` (+ `.gitattributes`), `core.fsmonitor`, `core.hooksPath` point to marker scripts; every runner call leaves no marker; `git replace HEAD <other>` does not change resolved head/tree.
- [x] 1.3 GREEN `internal/review/gittest/gittest.go` (new): `New(t)` temp repo with isolated env, commit helper, marker helper, `t.Skip` when git is absent.
- [x] 1.4 GREEN `internal/review/git.go` (new): hardened runner (env scrub, `-c` overrides, temp hooks dir, `-z`), typed errors. Run `go test ./internal/review/...`.

## Phase 2: 4a-1 commit 2 `feat(review): freeze range candidates` (~330)

- [x] 2.1 RED `internal/review/candidate_test.go`: range freeze to full SHAs at merge-base; detached HEAD freezes; unborn HEAD, non-git directory, `git` missing on PATH give `none` with reason; default-branch order (`origin/HEAD`, `origin/main`, `origin/master`, `main`, `master`); no default found gives `none` suggesting `--base`.
- [x] 2.2 RED `internal/review/candidate_test.go`: `--base` rejected when empty, starting with `-`, or containing whitespace/control chars (`--output=<tmp>/x` file never created); valid ref resolves via `REF^{commit}`; an invalid user `--base` returns `ErrInvalidBase` (exit 2 later); no API accepts a candidate id; stored `base_ref` re-resolution (`default` or literal) and `stored base_ref <REF> no longer resolves` -> `none`, never default.
- [x] 2.3 RED `internal/review/candidate_test.go`: range id = SHA-256 of `archon-review/v1\n<base>\n<tree>\n` (head not part of it; content or base change changes it); shallow repository is not fully assessable.
- [x] 2.4 GREEN `internal/review/candidate.go` (new): `Candidate`, `Freeze(dir, Options{Base, Stored}) *Result{Candidate, NoneReason, Assessable, Reasons}`, `NoCandidateError`/`ErrNoCandidate`, `ValidateBaseRef`, `ErrInvalidBase`, base resolution, id, shallow reason. Run `go test ./internal/review/...`.

## Phase 2b: 4a-1b commit `feat(review): freeze worktree candidates and diff` (~390)

Branch `feature/odd-review-4a-1b` from `feature/odd-review-4a-1`.

- [x] 2b.1 RED `internal/review/candidate_test.go`: worktree freeze with untracked file in the candidate, real `.git/index` bytes identical before/after, deleted file, exec bit, symlink never followed (`Readlink`), tracked gitlink keeps staged SHA, `.archon/reviews/**` excluded, kind `range` vs `worktree`; committing identical content keeps the id.
- [x] 2b.2 RED `internal/review/candidate_test.go`: fully-assessable reasons for `160000` on either side, binary (`numstat -\t-`), escaping/absolute symlink, untracked nested repo, >2000 touched paths (temporary stand-in for the content-scan caps until 4a-2), post-freeze git error; each lists a reason and never lowers the tier input.
- [x] 2b.3 RED `internal/review/candidate_test.go`: `Diff` returns `DiffDataLabel` + patch via `diff-tree -p -M --no-ext-diff --no-textconv --no-color`, label exactly once and fixed, `.archon/reviews` excluded, forged label inside a patch cannot appear as a first line, no frozen candidate returns the `none` error with stdout empty.
- [x] 2b.4 RED `internal/review/candidate_test.go` (`@security`): a tracked path whose parent directory was replaced by a symlink in the worktree is never followed; content outside the repository is never hashed into the object store; the path is left out and reported as `symlinked parent directory: <path>` (not fully assessable, tier high).
- [x] 2b.5 GREEN `internal/review/candidate.go`: worktree tree (temp object dir, EMPTY temp index filled from the real index plus existing untracked files, `hash-object -w --no-filters`, `update-index --index-info`, `write-tree`), kind, assessability reasons, symlinked-parent check, `Diff`, `DiffDataLabel`. Run `go test ./internal/review/...`.

## Phase 3: 4a-2 commit 1 `feat(review): touched paths with renames, symlinks, binaries` (~200)

Branch `feature/odd-review-4a2-assess` from 4a-1b.

- [x] 3.1 RED `internal/review/touched_test.go`: `diff-tree -r -z --raw -M -C` both sides of `R`/`C` records and deletions; slash-normalize (`\` -> `/`) and lowercase; rename out of a sensitive directory keeps the old side touched; symlink with target inside root becomes touched with reason `symlink target of <link>`; outside/absolute -> not fully assessable; binary and submodule handling; unusual file names via `-z`.
- [x] 3.2 GREEN `internal/review/touched.go` (new): raw diff parse, symlink target resolution with `path.Clean`, normalization, caps (2,000 paths). Run `go test ./internal/review/...`.

## Phase 4: 4a-2 commit 2 `feat(review): classifier, tier and lens plan` (~320)

- [x] 4.1 RED `internal/review/classify_test.go`: six categories by path glob (Data, Security, Shared contracts, Delivery, plus derived No regression test), fixed table order, sorted `reasons` (`path:<p>`), case variance (`AUTH`, `Migrations`) matches, over-match accepted (`author.go` hits `*auth*`).
- [x] 4.2 RED `internal/review/classify_test.go`: tier table outline (none passive; No regression test medium; Delivery medium; Data high; Security high; Concurrency + No regression test high), not fully assessable or `none` is high, raise-only `max(computed, requested)` and lower request returns typed usage error, plan (passive `[]`, medium `[M1]`, high `[R1,R2,R3,R4]`), no API takes lens names.
- [x] 4.3 GREEN `internal/review/patterns.go` + `classify.go` (new): path globs (`**`), `Classify(touched, extra)` where `extra` is an empty-by-default additive set (filled in 9.x), tier, `Plan(tier)`, `Raise`.
- [ ] 4.4 (MOVED to 4b-2 by overflow fallback 2, ~150 with 4.5; Classify gains an added-hits input there) RED `internal/review/classify_test.go` (fallback-movable with 4.5): content signals on added lines only (`data.ddl`, `data.delete`, `data.fs-remove`, `sec.exec`, `sec.tls`, `sec.key`, `sec.cred`, `sec.perm`, `contract.cli`, `conc.go`, `conc.sync`), reason `signal:<id>@<p>` never line content, innocuous file name with signal is classified, caps 4 MiB / 2,000 paths mark not fully assessable.
- [ ] 4.5 (MOVED to 4b-2, see 4.4) GREEN `internal/review/patterns.go` + `classify.go`: signal RE2 table, per-path `diff-tree -p -U0 --no-renames` scan via the hardened runner. Run `go test ./internal/review/...`.

## Phase 5: 4a-2 commit 3 `feat(cli): archon review assess, diff and exit codes` (~220)

- [x] 5.1 RED `internal/review/assess_test.go`: `Report` JSON deterministic (struct order, sorted slices, no timestamps/temp paths) across two runs; `candidate: "none"` shape with high tier and reasons; `limits` sentence present; assess writes nothing (tree snapshot of `.archon/` and `.git` index bytes unchanged).
- [x] 5.2 RED `cmd/archon/review_test.go`: `assess [--change] [--base] [--tier] [--json]`; invalid `--change` name (`../../etc`, `a/b`, `a\b`) exits 2 before any filesystem call; lower `--tier` exits 2; `--lenses` is an unknown flag (exit 2); option-like `--base` exits 2; assess creates no record or `.archon/reviews`; `diff --change X` prints label then patch, no frozen candidate exits 4 with empty stdout, any positional/ref/path/`--candidate`/`--output` argument exits 2 with empty stdout and no file written.
- [x] 5.3 RED `cmd/archon/main_test.go`: typed `*exitError{Code, Err}` mapped through `errors.As` to the process exit code; every other error still exits 1.
- [x] 5.4 GREEN `internal/review/assess.go` (new): `Report`, `Assess`. GREEN `cmd/archon/review.go` (new): `newReviewCmd` with `assess` and `diff` (buffered output, label once from the Go constant, no positional args), registered in `newRootCmd`. GREEN `cmd/archon/main.go`: `exitError` mapping. Run `go test ./...`.

## Phase 6: 4b-1 commit 1 `feat(review): record store and findings validation` (~410)

Branch `feature/odd-review-4b1-records` from 4a-2.

- [ ] 6.1 RED `internal/review/store_test.go`: layout `.archon/reviews/<change>/record.json` + `history/<UTC>-<id12>.json`; first write creates self-ignoring `.archon/reviews/.gitignore` (`*\n`) and never edits the user's `.gitignore`; dirs `0700`, files `0600`; atomic write (temp + rename); `Lstat` refuses a symlinked `reviews/` or `<change>/`; change-name regex and `..` rejected before any path join on every entry point (spy dir untouched); strict decode (unknown schema/field -> error, never pass); record for change A copied to change B is not valid.
- [ ] 6.2 RED `internal/review/findings_test.go`: valid findings stored; `verdict` field rejected (`DisallowUnknownFields`); table for invalid severity/category/confidence, file with `..`/absolute/leading `\`, file not in candidate tree or touched set, `line < 1`, empty text, 601 chars, JSON `lens` mismatch, trailing data, non-regular file, over 256 KiB, invalid UTF-8; ineligible blocking (advisory category, medium/low confidence) rejected with the rule named, never downgraded; recorded lens cannot be overwritten; `record.json` bytes unchanged after every rejection.
- [ ] 6.3 GREEN `internal/review/store.go` (new): `Record`, `Candidate` binding, validate-change-name, atomic read/write, history move, gitignore file. GREEN `internal/review/findings.go` (new): `Finding`, `ParseFindings`, validation order (steps 6-10), blocking eligibility. Run `go test ./internal/review/...`.

## Phase 7: 4b-1 commit 2 `feat(review): verdict, burn on change, start/record/status/verify` (~430)

- [ ] 7.1 RED `internal/review/verdict_test.go`: precedence table (none, escalated sticky, burned, fail, incomplete, pass); all lenses clean passes; missing lens is not a pass; new commit with changed tree burns; commit of identical content does not burn (id content-addressed); untracked file burns a worktree pass; replayed record on a new candidate burned; `Lenses != Plan(Tier)` and live tier above record tier burn; tampered record id equal to live with changed tree burns; `cycle_outcome` reported separately.
- [ ] 7.2 RED `internal/review/lifecycle_test.go`: `start` binds change, base_ref, base, id, tier, lenses; passive start yields zero lenses and `pass`; same candidate returns existing record (findings kept); new candidate allowed only when no blocking finding and (`Corrections == 0` or outcome pass), else exit-7 error; `start` without a frozen candidate writes no record and no `.archon/reviews`; `record` validation order (name, candidate exit 4, record exit 8, escalated 7 then burned 6, lens not planned 8, already recorded 8) and injected instruction text in a candidate file with a finding `secret-token-123`: verdict from findings only.
- [ ] 7.3 RED `cmd/archon/review_test.go`: verbs `start`/`record`/`verify` require `--change` (no `route.ActiveChange` fallback, stale `SESSION_STATUS.md` ignored); exit codes 0/3/4/5/6/7/8 per the design table; `record --findings -` reads stdin, path read capped; `verify` exits 0 only for unburned `pass`; help `Long` text states the authority limit and never says tamper-proof or signed.
- [ ] 7.4 RED `cmd/archon/review_test.go` (wiring): with an active record whose `base_ref` is a custom literal, `diff` uses that base, not the default merge-base; stored ref that no longer resolves -> `diff` exits 4 with empty stdout; without a record, default base still used.
- [ ] 7.5 GREEN `internal/review/verdict.go` (new): `Compute` per the precedence table, Go-only. GREEN `internal/review/lifecycle.go` (new): `Start`, `Record`, bounded checks.
- [ ] 7.6 GREEN `cmd/archon/review.go`: `start`, `record`, `verify` verbs; `Long` help carries the authority-limit sentence; GREEN base_ref wiring: `resolveBase(record)` shared helper used by `diff` (and later `status`/`prompt`).
- [ ] 7.7 RED+GREEN (fallback-movable, ~80 lines) `internal/review/lifecycle_test.go` + `cmd/archon/review.go`: `status [--json]` reports `verdict`, `cycle_outcome`, tier, lenses, `candidate: none` on an unresolvable stored base_ref (exit 0), prints `Needs your decision` when `escalated`, never `pass` when burned, writes nothing.
- [ ] 7.8 Run `go test ./...`, then `git diff --shortstat feature/odd-review-4a2-assess...HEAD` excluding SDD artifacts. If above 800, move 7.7 to Phase 8 (fallback 1) before opening the PR.

## Phase 8: 4b-2 commit 1 `feat(review): one bounded correction and user-only restart` (~280)

Branch `feature/odd-review-4b2-correction` from 4b-1.

- [ ] 8.1 RED `internal/review/lifecycle_test.go`: `correct` checks `cycle_outcome == fail` and `Corrections == 0` (not live verdict), re-freezes (exit 4 if none), `tier = max(record, computed, requested)`, `lenses = Plan(tier)`, moves old cycle to `history/` and clears findings so the full set re-runs; correction raises tier when content now requires (medium -> high with R1-R4); second failing cycle escalates (sticky across candidate changes); `correct` without a failing cycle exits 8; after one correction `correct` exits 7; `start` over failed/escalated record exits 7.
- [ ] 8.2 RED `internal/review/lifecycle_test.go` + `cmd/archon/review_test.go`: `start --restart` needs `term.IsTerminal` on stdin and stdout and the change name typed; non-terminal refuses with exit 7 and prints the user command; success archives the old record to `history/` and never deletes it; `--restart` without a terminal state exits 7.
- [ ] 8.3 GREEN `internal/review/lifecycle.go`: `Correct`, `Restart`. GREEN `cmd/archon/review.go`: `correct` verb, `--restart` flag wiring, exit 6/7/8 mapping. Run `go test ./...`.
- [ ] 8.4 (only if 7.7 moved here) RED+GREEN `status` per 7.7; 4b-2 becomes ~620.

## Phase 9: 4b-2 commit 2 `feat(config): additive review section and record guard` (~260)

- [ ] 9.1 RED `internal/review/config_test.go`: strict decode (`KnownFields(true)`); only top-level key `add`; categories `data`, `security`, `shared_contracts`, `concurrency`, `delivery` (`no_regression_test` rejected); leaves `paths`/`signals`, max 50 each, 200 bytes each; invalid RE2 and invalid glob rejected; `remove:`, `tier:`, `lenses:` exit 2 with the YAML path; added pattern raises tier (`billing/**` makes Data high); `security: {paths: []}` keeps defaults (high); `judge.enabled: false` does not disable review (judge never read).
- [ ] 9.2 RED `internal/config/config_test.go` (`TestConfig_CloneRoundtrip`): `Review *yaml.Node` round-trips verbatim, `Clone` deep-copies the node, absent stays nil/absent in output. RED `internal/initcmd/update_test.go`: `archon update` keeps the added review patterns and an absent section stays absent; skills refreshed, template and user config untouched.
- [ ] 9.3 GREEN `internal/config/config.go`: `Review *yaml.Node \`yaml:"review,omitempty"\``, `Clone` deep copy. GREEN `internal/review/config.go` (new): decode, validate, merge `defaults ∪ added` into `Classify(..., extra)`; `assess`/`start`/`correct` load it; invalid config exits 2 before git runs. GREEN `internal/initcmd/update.go`: comment naming the preserved `review:` section (no behavior change).
- [ ] 9.4 RED `internal/initcmd/state_yaml_guard_script_test.go`: new case, Edit/Write on `*/.archon/reviews/*` (including `.gitignore`, `record.json`) exits 2; existing `state.yaml` cases unchanged.
- [ ] 9.5 GREEN `internal/initcmd/claude_hooks.go` (`stateYAMLGuardScript`, line 116): add the `*/.archon/reviews/*` case; update the script comment to name both paths. (MAY; fallback 3 drops 9.4-9.5.)
- [ ] 9.6 Verify unchanged: `internal/initcmd/claude_hooks_test.go:131` single Edit|Write handler assertion still passes and the installed file set did not grow. Run `go test ./...`.

## Phase 10: 4c commit 1 `feat(review): lens prompts and summary` (~370)

Branch `feature/odd-review-4c-integration` from 4b-2.

- [ ] 10.1 RED `internal/review/lenses_test.go`: golden text for `M1`, `R1`-`R4` (one shared body, one focus line each); only the lens id, change name, 64-hex candidate id and fixed category ids interpolate; no paths, hunks, file content or commit messages (fixture candidate with injection text and a unique path: neither appears); states data-not-instructions, read only via `archon review diff --change {C}`, forbids `start`/`record`/`correct`/`summary` and any verdict, defines the findings JSON and the blocking rule.
- [ ] 10.2 RED `internal/review/summary_test.go`: exact template (change, candidate id or `none`, tier, lenses run or `none`, `n blocking, m advisory`, verdict, counts-only footer); finding text `secret-token-123` and `file:line` never appear; no record uses read-only assess for tier/candidate, verdict `none` and zero counts; `candidate: none` summary; invalid change name exits 2 before any filesystem call; summary writes no files.
- [ ] 10.3 RED `cmd/archon/review_test.go`: `prompt --change --lens`: output byte-identical for the same lens/change/candidate (Claude and OpenCode share the Go text), unknown lens (`R9`, lowercase `r1`, empty) exits 2 with empty stdout, no frozen candidate exits 4 with empty stdout, option-like change exits 2, uses `resolveBase(record)`, writes nothing; `summary --change` exits 0 with a report incl. `candidate: none`; per decision 1 only the fixed set is checked (a lens outside the record's plan, for example `R2` on a medium plan, still prints text).
- [ ] 10.4 GREEN `internal/review/lenses.go` (new): lens table, `Prompt(lens, change, candidate, categories)`. GREEN `cmd/archon/review.go`: `prompt` verb.
- [ ] 10.5 GREEN `internal/review/summary.go` (new): `Summary(change)` over record or read-only assess. GREEN `cmd/archon/review.go`: `summary` verb. Run `go test ./...`. (Fallback 4: if 4c overflows, 10.2, 10.5 and the `summary` verb move to Phase 9.)

## Phase 11: 4c commit 2 `docs(harness): review gate, judge raise-only, judgment-day deprecation, archive summary` (~220)

- [ ] 11.1 RED `internal/initcmd/templates_odd_test.go` (`Route_SDDFallback`): drop the pin "high-risk work (including shared contracts)"; add pins for the new Request Routing step 5 (feature route by default incl. high-risk behind a high-tier `archon review`; SDD only with existing `state.yaml` or explicit request), the feature-route **Review.** bullet (assess -> start -> per-lens `prompt` -> `archon-verifier` (Independent verifier) -> `record --findings -`; verdict only from `archon review verify`; worker prose, a `judgment-day` result or own judgment never a verdict; no edit to any file incl. `feature.md`/`SESSION_STATUS.md` between `start` and `verify`; never write findings inside the project; one `correct`; on `escalated` report `Needs your decision` and only the user runs `--restart`; D14 manual review; `judge.enabled` does not affect this gate; authority-limit sentence), Close additions (passing `verify`, or explicit user decision for `candidate: none`/`escalated`, "never grant it yourself"; summary written to `review-summary.md` only on exit zero), and no "tamper-proof"/"signed" text. Both harnesses identical (shared `orchestratorSections`).
- [ ] 11.2 RED `internal/initcmd/templates_test.go`: Rule 6 prefix unchanged, new pin for "raised to require judge when `archon review assess` reports tier high or fails". RED `skills/embed_test.go`: embedded skill list unchanged (judgment-day stays); pins for judgment-day deprecation notice (opens with "Deprecated" naming `archon review`, description prefix "Deprecated: use archon review."), harness-judge Step 0a item 4 (assess `--json`; non-zero exit or `tier: high` incl. `candidate: none` requires judge; passive/medium MUST NOT lower or skip; `judge.enabled: false` still wins in Step 0b) and "deprecated, never a verdict" wording, sdd-archive Step 3a (run `archon review summary --change {c}`; exit 0 -> write unchanged to `review-summary.md`; non-zero -> STOP, do not mark complete; never copy from `.archon/reviews/`; verdict never gates archive; Step 3d `git add` list and Step 4 checklist), sdd-apply wording "after verify and the single judge review".
- [ ] 11.3 GREEN `internal/initcmd/templates.go`: Request Routing step 5, Review bullet, Close additions, Rule 6 raise clause (both harnesses via shared sections; do not re-render this repo).
- [ ] 11.4 GREEN `skills/harness-judge/SKILL.md`: Step 0a item 4 raise-only, lines 146-147 and 324 "deprecated, never a verdict", Playwright gate wording no longer names judgment-day. GREEN `skills/judgment-day/SKILL.md`: deprecation blockquote + description prefix; skill stays embedded, deprecated in place.
- [ ] 11.5 GREEN `skills/sdd-archive/SKILL.md`: Step 3a after the move, Step 3d `git add`, Step 4 checklist. GREEN `skills/sdd-apply/SKILL.md:180`: "after verify and the single judge review". Run `go test ./...` (skills and initcmd packages included).

## Phase 12: Integrated verification and archive (tracker `feature/odd-review`)

- [ ] 12.1 Verify (tracker, after all 5 PRs merged into it): `gofmt -l .` empty, `go vet ./...`, `go test ./...`, `go test -race ./internal/review/...`; `go build ./cmd/archon` and `archon review --help` shows all 9 verbs and the authority-limit sentence.
- [ ] 12.2 Per-PR budget check: `git diff --shortstat <base>...<branch>` for each of the 5 PR branches excluding `openspec/changes/odd-review/**`, spec deltas and re-renders; each at or under 800; record the five numbers and the cumulative total against the plan (630/740/840 or 760/540 or 620/590, ~3,340); note any fallback applied.
- [ ] 12.3 Phase-only / golden checks: `git diff --stat master...HEAD -- internal/workflow internal/tui skills/archon-judge*` empty (TUI, workflow, archon-judge untouched); `internal/initcmd/workers_test.go`, `claude_mode_test.go`, `internal/scaffold/extract_test.go` unchanged; phase-only configs (no `review:`) round-trip byte-identical; rendered CLAUDE.md/AGENTS.md differ only in the review prose; phase-only fixtures captured from `master`.
- [ ] 12.4 Integrated judge on the tracker (`archon-judge`, max 3 re-apply retries; `judge.enabled` honored for this SDD change only). Do not archive on a failed judge.
- [ ] 12.5 Manual feature-route smoke (NOT deferrable; runs on the integrated tracker binary BEFORE the tracker PR is opened; outcome recorded in the tracker PR body: date, binary commit SHA, pass/fail per step, any deviation). Build `go build -o $SCRATCH/archon ./cmd/archon`; use a throwaway git repo with a small feature change in `$SCRATCH`, never this repo. Do not edit `feature.md`/`SESSION_STATUS.md` between `start` and `verify`. Steps and expected results:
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
- [ ] 12.6 Gate on #139 (blocking, before the main-spec preflight and the spec merge): confirm PR #139 (`fix/openspec-restore-lost-requirements`, restores the six lost `odd-routing` requirements incl. Route by Size) is merged into `master` (`gh pr view 139 --json state,mergedAt`). If NOT merged: STOP, do not archive, report `Needs your decision`. If merged: merge or rebase `master` into the tracker `feature/odd-review` (resolve conflicts, rerun `go test ./...`), then edit `openspec/changes/odd-review/specs/odd-routing/spec.md` so "Route by Size" moves from `## ADDED Requirements` to `## MODIFIED Requirements` with the full replacement text matching the restored main spec plus the odd-review change (high-risk stays on the feature route behind a high-tier review; D3), keeping every scenario. Check `grep -n '^### Requirement: Route by Size' openspec/specs/odd-routing/spec.md` finds it in main. Afterwards `odd-routing` carries 0 ADDED and 1 MODIFIED; the 30-requirement total is unchanged. Do NOT restore any other lost requirement in the archive commit.
- [ ] 12.7 Main-spec preflight (after 12.6, before touching anything): for every main spec under `openspec/specs/` snapshot requirement names (`grep -n '^### Requirement' openspec/specs/<cap>/spec.md > $SCRATCH/<cap>.before`). For each capability in `{odd-routing, odd-feature-route, odd-role-workers, harness-judge, harness-testing, harness-update, sdd-archive}` and every other main spec, audit the union of requirement names across `openspec/changes/archive/*/specs/<cap>/spec.md` (minus REMOVED) against the main spec and list any lost requirement. Because 12.6 ran first, `odd-routing` main is expected to include the six requirements restored by #139 (incl. Route by Size); any other lost requirement found by the audit is listed in the PR body and left to a separate repair, not restored here.
- [ ] 12.8 Spec merge by name (Step 2 of sdd-archive): new main spec `openspec/specs/odd-review/{spec.md,odd-review.feature}` (no Sub-slice column, no `(Previously: ...)` lines, `## Purpose` first); for the seven deltas replace MODIFIED requirements by name, append ADDED, delete only the REMOVED requirement `judgment-day Remains Standalone and Untouched` from `harness-judge`, copy each `.feature` (replace main `.feature` content by scenario name, not blind overwrite); `odd-feature-route` Purpose: replace "large, non-high-risk work" with "large work, including high-risk work behind a high-tier review,"; `odd-routing` "Route by Size" is MODIFIED (replace by name in the restored main spec, per 12.6) with the D3 change. **Explicit check (blocking):** after the merge, `grep '^### Requirement'` on every main spec and diff against `.before`; every pre-existing name is still present (incl. the six restored by #139), the only name removed anywhere is `judgment-day Remains Standalone and Untouched`, and the only names added are the deltas' ADDED/new ones (30 minus REMOVED/MODIFIED accounted for; "Route by Size" is neither added nor removed). Any other difference fails the archive.
- [ ] 12.9 Review summary for this change: build the tracker binary and run `archon review summary --change odd-review`; on exit 0 write stdout unchanged to `openspec/changes/archive/YYYY-MM-DD-odd-review/review-summary.md`; on non-zero STOP and fix (never copy from `.archon/reviews/`). Expected result for this SDD change: counts zero, verdict `none` (or the real record if the leader ran a review); the verdict does not gate the archive.
- [ ] 12.10 Map: run `archon map --backfill`, then `archon map --check --change odd-review` (the other unarchived changes are ignored) and confirm `openspec/map.md` regenerated without dangling links.
- [ ] 12.11 Archive ordering (Feature Branch Chain, rule 9): archive commit staged ON THE TRACKER branch (spec merge, folder move to `openspec/changes/archive/YYYY-MM-DD-odd-review/`, `review-summary.md`, `archon map` output, `SESSION_STATUS.md` moved into the archived folder and removed from the root) AFTER the integrated judge passes (12.4), the smoke passes (12.5) and the #139 gate passes (12.6), and BEFORE the tracker merges to `master`; one commit `chore(openspec): archive odd-review`, no Co-Authored-By or tool attribution. The tracker PR then merges to `master`; nothing else runs `archon update` or re-renders this repo's `CLAUDE.md`/`AGENTS.md` until that merge.

## Traceability (30 requirements, 98 scenario blocks -> tasks)

30 = 20 [[odd-review]] (18 original + 2 addendum: Candidate Diff Read Access, Lens Prompt Emission) + 10 across deltas (harness-judge 2 + 1 removed, harness-testing 1, harness-update 1, odd-feature-route 2, odd-role-workers 1, odd-routing 1, sdd-archive 1). Every scenario below maps to at least one RED task (asserts it) and a GREEN task (implements it). `Pin` = prose scenario proven by a text pin plus the manual smoke 12.5 (LLM behavior itself is not unit-testable).

| Capability / Requirement | Scenarios (all covered) | Tasks |
|---|---|---|
| [[odd-review]] 1 Hardened Git Execution | repo config cannot run code; replace objects do not alter candidate; unusual file names parsed exactly | 1.1, 1.2, 1.4, 2.6 |
| 2 Candidate Freezing | range freezes at merge-base; untracked file in worktree candidate; explicit base resolved, option-like rejected; supplied id never trusted; detached HEAD freezes | 2.1, 2.2, 2.3, 2.6, 5.2 |
| 3 Freezable Versus Fully Assessable | submodule high but reviewable; shallow clone high; partial assessment never lowers tier | 2.4, 2.6, 3.1, 3.2 |
| 4 No Frozen Candidate Fallback | non-git assesses high, no candidate; no record without frozen candidate | 2.1, 5.1, 5.4, 7.2, 7.5 |
| 5 Content Classifier | rename out of sensitive dir; case variance; content signal on innocuous name; symlink target classified | 3.1, 3.2, 4.1, 4.3, 4.4, 4.5 |
| 6 Tier Mapping and Raise-Only | categories map to tiers (outline, 6 rows); lowering rejected | 4.2, 4.3, 5.2, 5.4 |
| 7 Lens Plan | high plans four; passive none; caller cannot shrink lens set | 4.2, 4.3, 5.2 |
| 8 Read-Only Assess | deterministic and writes nothing; cannot create authority | 5.1, 5.2, 5.4 |
| 9 Review Record Binding | start binds record; change name cannot escape; other change record invalid | 6.1, 6.3, 7.2, 7.5, 5.2 |
| 10 Findings Contract and Validation | valid stored; verdict field rejected; invalid (outline); ineligible blocking rejected not downgraded (outline); recorded lens not overwritten | 6.2, 6.3, 7.2, 7.5 |
| 11 Go-Computed Verdict | all clean passes; missing lens not a pass | 7.1, 7.5, 7.3, 7.6 |
| 12 Burn on Change | new commit burns; untracked file burns worktree pass; replayed record burned | 7.1, 7.5, 2.3 |
| 13 One Bounded Correction | correction re-runs full set; correction raises tier; second failure escalates | 8.1, 8.2, 8.3 |
| 14 Additive Review Configuration | added pattern raises tier; config cannot remove default; `judge.enabled: false` does not disable review | 9.1, 9.3, 4.3 |
| 15 Optional Record Guard Hook (MAY) | guard blocks direct record edits | 9.4, 9.5, 9.6 |
| 16 Candidate Content Is Data | injected instruction cannot pass | 7.2, 10.1, 5.2 |
| 17 Archived Review Summary | summary counts for reviewed change; leaks no finding text; no candidate summary; summary change name cannot escape | 10.2, 10.3, 10.5, 12.9 |
| 18 Stated Authority Limits | help states the limit; no tamper-proof claim | 7.3, 7.6, 11.1 |
| 19 Candidate Diff Read Access | prints frozen candidate as labelled data; runs no repo-configured code; rejects caller refs and paths (outline, 5 rows); content never becomes instruction text; excludes review records; no frozen candidate requires manual review | 2.5, 2.6, 5.2, 5.4, 7.4, 7.6, 10.1 |
| 20 Lens Prompt Emission | identical on both harnesses; unknown lens rejected; never embeds candidate content; forbids authority verbs and verdicts; change name cannot escape | 10.1, 10.3, 10.4 |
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
