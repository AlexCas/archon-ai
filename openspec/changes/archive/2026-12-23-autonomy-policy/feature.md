# Autonomy policy

Objective: Archon works alone from the request to an open PR and asks only for decisions that are the user's.
Branch: `claude/project-thread-jsaujv` (from `master` at 17fc7e4). Delivery: push and one PR to `master`; the user merges. Runner: `go test ./...`

## Spec

- S1: "haciendo que solicite unicamente intervencion humana cuando sea necesario". Checks: the rendered files hold one closed list of the decisions that belong to the user, valid on every route; nothing else pauses the work.
- S2: "Archon puede hacer push y abrir los prs". Checks: after a passing review the leader pushes the work branch and opens the PR without asking; merge, release, deletion and permission changes stay with the user and no config value grants them.
- S3 (accepted proposal, point 3): the policy lives in `.archon/config.yaml`. Checks: `autonomy.delivery` is `pr` (default), `push` or `commit`; an unknown value means `commit`; `archon config set/get` reads and validates it; an absent section stays absent after `archon update`.
- S4 (accepted proposal, point 3): the four SDD gates become one approval of the complete plan. Checks: `autonomy.sdd_approval: plan` (default) pauses once, before apply, with the whole plan; `phase` keeps the pause after every phase; apply never starts without approval.
- S5 (accepted proposal, point 3): one correction. Check: a second review failure is on the user's list.
- Assumption: the defaults apply to every project, because the user approved the behavior for Archon itself, not for one repository.

## Scope

- In: `internal/config/`, `cmd/archon/config.go`, `internal/initcmd/templates.go` and their tests; the skills that pause between SDD phases; `README.md`; the main specs of the touched behavior; the root `CLAUDE.md`, `AGENTS.md` and other generated files.
- Out: `archon close` (point 4), dropping chained PRs (point 5), a TUI tab, a release.
- Risk: high. This changes what an agent may do without asking, so it needs a high-tier `archon review`.

## Tasks

- T1 (S3) inline, done. RED: the tests did not compile without the section and its keys. GREEN: `go test ./internal/config ./cmd/archon`. Commit 340dbd2.
- T2 (S1, S2, S5) inline, done. RED: the pinned sentences were missing from both harnesses. GREEN: `go test ./internal/initcmd`. Commit 3064343.
- T3 (S4) inline, done. Same RED and GREEN as T2 for the template. Test-first exception: the skill wording has no test. Commit 3064343.
- T4 (S1-S5) inline, done. Main specs odd-routing, odd-feature-route and harness-workflow, and README. Test-first exception: documents. Commit 3064343.
- T5 (S1-S4) inline, done. Test-first exception: generated output. Only the new prose changed; models are the same and both files match. Commit 04e8b72.
- T6 (S2-S4) inline, done. Findings of the first review cycle, which passed with advisories only: a repeated init and a mistyped key loosened the policy, delivery could not resume after the close, and some skills still asked twice. RED: the new checks failed. GREEN: `go test ./internal/config ./internal/initcmd`. Commit 38c5fe1.
- T7 (S2-S4) inline, done. Findings of the second review cycle, which also passed with advisories only: rejected values printed nothing, a mistyped key was only caught by the CLI, a push could carry unrelated commits or secrets, and `archon update` widened delivery without saying so. RED: the error-output test failed. The notice test was written before its code. GREEN: `go test ./cmd/archon ./internal/initcmd ./internal/config`. Commit 8f85e47.
- Full suite at 8f85e47: passes, except two `internal/tui` tests that fail only when run as root.

## Next step

User reviews and merges the PR. Then a short follow-up for the open advisories in the Log.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
- 2026-12-23, verbatim: "Entiendo. Si. Archon puede hacer push y abrir los prs"
- 2026-12-23: the first `archon review` cycle (4 lenses, 0 blocking, 18 advisory) passed. Its findings were recorded condensed, with their original severity and category.
- 2026-12-23: the second `archon review` cycle (4 lenses, 0 blocking, 18 advisory) passed, recorded condensed like the first.
- 2026-12-23: the third `archon review` cycle (4 lenses, 0 blocking, 23 advisory) passed on the final candidate, recorded condensed. `archon-verifier` is not installed in this session, so general-purpose agents ran the lenses with the exact prompts.
- Open advisories left for a follow-up, all of them ways a restriction or the new default could go unnoticed:
  - a misspelled or capitalized section name (`Autonomy:`) is ignored and reads as `pr`;
  - an open `archon tui` can overwrite a restriction set meanwhile;
  - `archon init` and the TUI install the new rules without a notice, `update --check` words it as already applied, and the notice omits the single plan approval;
  - the pre-push check misses content that only a merge commit introduced;
  - argument-count errors of `archon config` still print nothing;
  - the SDD route has no rule to resume an interrupted delivery.
