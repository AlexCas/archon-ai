# Feature: harness-activation

Objective: make the feature route reach real projects, and check pull requests automatically.
Branch: `claude/project-thread-jsaujv`. Delivery: one PR to `master`; merge is the user's decision.
Test runner: `go test ./...`

## Spec

- S1: "Añadir CI con build, vet y tests" (accepted proposal). Check: the CI run passes on this change's PR.
- S2: "regenerar `CLAUDE.md` y `AGENTS.md`" (accepted proposal). Check: both contain the Feature Route section and keep their phase models.
- S3: "hacer que `archon update` también los actualice" (accepted proposal). Check: an unedited file is refreshed and an edited one is never lost.
- Assumption: update also refreshes the Claude agents and hooks (issue #124) and adds missing OpenCode workers, because the refreshed orchestrator file names them.

## Scope

- In: `internal/initcmd/`, `cmd/archon/main.go`, `.github/workflows/ci.yml`, generated files at the root, `README.md`, main specs `harness-update` and `odd-role-workers`.
- Out: `archon review`, the autonomy policy, `archon close`, a release.
- Risk: overwriting user edits. Mitigated by the content marker, backups, and additive-only changes to `opencode.json`.

## Tasks

- T1 (S3) inline, done. RED: 7 update tests failed before the implementation. GREEN: `go test ./...` passes. Commit 34b748d.
- T2 (S1) inline, done. Test-first exception: a workflow has no local test; its three commands pass locally. Commit 337010f.
- T3 (S2) inline, done. Test-first exception: generated output. Phase models match the previous files; OpenCode judge now falls back to the verify model. Commit b081ade.
- T4 (S3) inline, done. Main specs updated in 34b748d.

## Next step

User reviews and merges the PR.

## Log

- L1 (2026-12-23, verbatim): "Partiendo de como esta archon actualmente. Que podemos hacer para mantener su rol de arnes haciendo que solicite unicamente intervencion humana cuando sea necesario, documente lo que hace en cada change y se agilicen los cambios"
- 2026-12-23, verbatim: "Entiendo. Si. Archon puede hacer push y abrir los prs"
- 2026-12-23: files without a marker (written by earlier versions) cannot be told apart from edited ones, so update keeps them and points to `--template`.
- 2026-12-23: `.gitignore` had a bare `archon` pattern that hid `.opencode/archon/`; it is now anchored.
- 2026-12-23: deviation: this document was written at close instead of before the first source write.
