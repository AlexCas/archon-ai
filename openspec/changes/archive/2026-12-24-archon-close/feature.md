# archon close

Objective: closing a change is one command that refuses unfinished work and leaves a readable record of what was done.
Branch: `claude/project-thread-jsaujv` (from `master` at e77b9ac). Delivery: push and one PR to `master`; the user merges. Runner: `go test ./...`

## Spec

- S1: "documente lo que hace en cada change". Checks: a change cannot be closed without a Result that says what changed, why, what was tested and what was not; the close writes `report.md` with that Result, the review outcome, the commits and the files; the pull request uses it as its body.
- S2: "se agilicen los cambios". Checks: `archon close --change NAME` replaces the manual close (summary, folder move, `SESSION_STATUS.md`, links, map, staging) with one command, and `--check` reports everything that is missing at once without writing.
- S3 (accepted proposal, point 4): the close is backed by code. Checks: it refuses a change with an unfinished task, a requirement no task covers, a recorded commit that is not on the branch, or a review that the risk or the tier requires and has not passed; an escalated review or a missing candidate needs the user's decision, which is recorded verbatim.
- S4 (accepted proposal, point 4): small changes are documented by their commit. Check: the rules ask for a commit body that says what changed, why, what was tested and what was not, and for no other document.
- Assumption: the command stages the closing commit but does not create it, because commits belong to the leader and to the user's authorship rules.
- Assumption: the SDD route keeps `sdd-archive`; the command refuses a change that has a `state.yaml`.

## Scope

- In: a new `internal/closing/` package, the link rewriter in `internal/mapgen/` and the session parser in `internal/route/` that it uses, `cmd/archon/`, the feature-route rules in `internal/initcmd/templates.go` and their tests, the main specs odd-feature-route and odd-routing, `README.md`, the root `CLAUDE.md` and `AGENTS.md`.
- Out: `sdd-archive`, one PR per change on the SDD route (point 5), creating the commit or the pull request.
- Risk: high. It gates the end of every change and moves files, so it needs a high-tier `archon review`.

## Tasks

- T1 (S1, S2, S3) inline, done. The command. Test-first exception: the package tests were written with the code, not before it; removing each of seven gates or safeguards by hand made a test fail. GREEN: `go test ./internal/closing ./cmd/archon`. Commit ed50397.
- T2 (S1, S2, S3, S4) inline, done. Rules, main specs, README and the root files. RED: the pinned sentences were missing from both harnesses. GREEN: `go test ./internal/initcmd`. Commit 92fd50c.
- T3 (S2, S3) inline, done. Findings of the first review cycle, which failed: the session file of another change was staged, resuming an interrupted close shifted links twice and skipped the gates, and an ignored session file blocked every retry. Also fixed: hidden list styles, an unfilled risk line, symlinked records, and the link rewriter in `internal/mapgen/`, which broke links inside the moved folder. RED: the new checks failed. GREEN: `go test ./internal/closing ./internal/mapgen ./internal/route ./cmd/archon`. Commit f1a4521.
- T4 (S2, S3) inline, done. Findings of the second review cycle: a failed `git add` left part of the archive staged, the recovery advice after a killed close could lose files, and more line styles hid unfinished tasks. Test-first exception: the tests were written before the code but first run with it; the lenses had reproduced each defect, and removing three of the safeguards by hand made a test fail. GREEN: `go test ./internal/closing ./internal/mapgen ./internal/route ./cmd/archon`. Commit c681bdb.
- T5 (S2, S3) inline, done. Findings of an extra independent pass on the fixed code: other line styles still hid unfinished tasks, a sibling's broken link was not reported, some links changed target, and a tracked file the archive ignores was dropped. The command now accepts only the documented lines. RED: the new tests failed. GREEN: `go test ./internal/closing ./internal/mapgen ./internal/route`. Commit 6478327.
- T6 (S3) inline, done. Two regressions of T5 that a second independent pass found: a requirement written as "Requirement S2" and an indented task were skipped again. RED: the added lines were accepted. GREEN: `go test ./internal/closing ./cmd/archon`. Commit d7cf5ad.

## Result

- Changed: `archon close --change NAME` closes a feature-route change. It lists everything that is missing, writes `report.md`, archives the folder and stages the closing commit. `feature.md` has a new Result section, the report is the pull request body, and small changes are documented by their commit body. Archiving a change no longer breaks the links between its own files.
- Why: closing was a manual list of steps that nothing checked, and the record of what a change did depended on the agent remembering to write it.
- Tested: the whole Go suite, except two `internal/tui` tests that fail only when run as root; each gate of the command; this change is closed with the command itself.
- Not tested: a real agent session following the new rules, and Windows.

## Next step

None: closed on 2026-12-24.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
- 2026-12-23: the first `archon review` cycle (4 lenses, 5 blocking findings on 3 distinct defects, 14 advisory) failed, recorded verbatim. `archon-verifier` is not installed in this session, so general-purpose agents ran the lenses with the exact prompts.
- 2026-12-23: the scope now includes `internal/mapgen/` and `internal/route/`, because the command depends on both and the first had a defect that every close would hit.
- 2026-12-24: the second `archon review` cycle (4 lenses, 1 blocking, 16 advisory) failed, so the review is escalated. Its R2 findings come from a run that saved them before a usage limit stopped the others; R1, R3 and R4 ran again on the same candidate.
- 2026-12-24: while the user's decision was pending, an independent agent reviewed c681bdb outside `archon review` (its record stays escalated). It reproduced 2 blocking and 10 advisory findings; T5 fixes them.
- 2026-12-24: another independent agent checked 6478327: nothing blocking, 7 advisory. T6 fixes the two regressions. Known limits that stay: plain prose in Spec is not refused; a `.gitignore` inside the change folder is not checked; links with a title, reference links, links from files outside `openspec/` and links to the root `SESSION_STATUS.md` can break without a warning; an interrupt that no git call sees lets the close finish; the recovery advice also refreshes a map that was already stale.
- 2026-12-24: closed with `archon close`; review escalated at tier high, 1 blocking and 16 advisory findings.
- 2026-12-24, the user's decision to close, verbatim: "Archivar y abrir el PR"
