# Autonomy follow-up

Objective: a restriction the user writes, or a new default they receive, never goes unnoticed.
Branch: `claude/project-thread-jsaujv` (from `master` at 5c8285a). Delivery: push and one PR to `master`; the user merges. Runner: `go test ./...`

## Spec

The source is the list of open advisories in `openspec/changes/archive/2026-12-23-autonomy-policy/feature.md`, which the user was told would be fixed in a short PR before `archon close`.

- S1: "a misspelled or capitalized section name (`Autonomy:`) is ignored and reads as `pr`". Checks: loading fails and names the key for a near miss of `autonomy` and for its keys written at the top level; an unrelated extra key still loads; the rules tell the agent to read a misspelled name as the most cautious mode.
- S2: "an open `archon tui` can overwrite a restriction set meanwhile". Check: a TUI save keeps the `autonomy` section that is on disk, and fails without writing when the file cannot be read.
- S3: "`archon init` and the TUI install the new rules without a notice, `update --check` words it as already applied, and the notice omits the single plan approval". Checks: the three paths announce both defaults that the user has not chosen; `--check` uses the future tense.
- S4: "the pre-push check misses content that only a merge commit introduced". Check: the rule uses `git log --cc`, which shows it.
- S5: "argument-count errors of `archon config` still print nothing". Check: a wrong argument count or flag prints its reason and exits 1.
- S6: "the SDD route has no rule to resume an interrupted delivery". Check: the rules send a session that finds an undelivered archive commit back to Delivery, on both routes.
- Assumption: wording that the review found hard to read is fixed in the same paragraphs, without changing its meaning.

## Scope

- In: `internal/config/`, `internal/initcmd/`, `internal/tui/model.go`, `cmd/archon/` and their tests; the main specs odd-routing, harness-workflow and harness-fast-track; `README.md`; the root `CLAUDE.md` and `AGENTS.md`.
- Out: `archon close`, a TUI tab for autonomy, new config keys.
- Risk: high. It touches the policy on what an agent may do without asking, so it needs a high-tier `archon review`.

## Tasks

- T1 (S1, S2, S3, S5) inline, done. RED: misplaced keys loaded, argument errors printed nothing, the TUI overwrote the section and announced nothing. GREEN: `go test ./internal/config ./internal/initcmd ./internal/tui ./cmd/archon`. Commit 22fdd90.
- T2 (S1, S4, S6) inline, done. Rules, main specs, README and the root files. RED: the pinned sentences were missing from both harnesses. GREEN: `go test ./internal/initcmd`. S4 was checked in a scratch repository: `git log -p` hides content that a merge added, `git log --cc` shows it. Commit a40bfe2.
- T3 (S1, S2, S3, S6) inline, done. Advisories of the first review cycle: the notice was lost when a step failed after writing the rules, near misses of the key names were ignored, the notice did not fit the TUI, and an unrelated request could deliver earlier work. RED: the new checks failed. GREEN: `go test ./internal/config ./internal/initcmd ./internal/tui ./cmd/archon`. Commit 335d369.
- Full suite: passes, except two `internal/tui` tests that fail only as root; both pass as an unprivileged user.

## Next step

User reviews and merges the PR. Then `archon close`.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
- 2026-12-23: the first `archon review` cycle (4 lenses, 0 blocking, 14 advisory) passed, recorded verbatim. `archon-verifier` is not installed in this session, so general-purpose agents ran the lenses with the exact prompts.
- 2026-12-23: the second `archon review` cycle (4 lenses, 0 blocking, 16 advisory) passed on the final candidate, recorded verbatim.
- Open advisories, not fixed here:
  - names further from `autonomy`, such as `autonomous:` or `delivery_mode:`, still load and read as `pr`; the general answer is a warning for every unknown top-level key;
  - a project that got the policy from the previous build is not told about the single plan approval;
  - at 80x24 the TUI notice shows in full but pushes the tab headers off the screen;
  - the notice is lost if the config becomes unreadable right after an init from the TUI;
  - a close interrupted between moving the folder and committing it has no resume rule; `archon close` will cover it.
