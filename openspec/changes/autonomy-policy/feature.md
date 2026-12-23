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

- T1 (S3) inline, pending: `autonomy` config section, defaults and CLI keys.
- T2 (S1, S2, S5) inline, pending: Autonomy section, routing step 3 and feature-route Delivery.
- T3 (S4) inline, pending: one plan approval on the SDD route, in the template and the skills.
- T4 (S1-S5) inline, pending: main specs and README.
- T5 (S1-S4) inline, pending: regenerate this repository's harness files.

## Next step

T1.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
- 2026-12-23, verbatim: "Entiendo. Si. Archon puede hacer push y abrir los prs"
