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

- In: a new `internal/closing/` package, `cmd/archon/`, the feature-route rules in `internal/initcmd/templates.go` and their tests, the main specs odd-feature-route and odd-routing, `README.md`, the root `CLAUDE.md` and `AGENTS.md`.
- Out: `sdd-archive`, one PR per change on the SDD route (point 5), creating the commit or the pull request.
- Risk: high. It gates the end of every change and moves files, so it needs a high-tier `archon review`.

## Tasks

- T1 (S1, S2, S3) inline, pending.
- T2 (S1, S2, S3, S4) inline, pending.

## Next step

T1: the command.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
