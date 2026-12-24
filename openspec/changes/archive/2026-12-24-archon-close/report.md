# archon-close

Closed on 2026-12-24. Requirements, tasks and log are in `feature.md`, in the same folder.

## Result

- Changed: `archon close --change NAME` closes a feature-route change. It lists everything that is missing, writes `report.md`, archives the folder and stages the closing commit. `feature.md` has a new Result section, the report is the pull request body, and small changes are documented by their commit body. Archiving a change no longer breaks the links between its own files.
- Why: closing was a manual list of steps that nothing checked, and the record of what a change did depended on the agent remembering to write it.
- Tested: the whole Go suite, except two `internal/tui` tests that fail only when run as root; each gate of the command; this change is closed with the command itself.
- Not tested: a real agent session following the new rules, and Windows.

## Review

- Outcome: escalated at tier high, 1 blocking and 16 advisory findings.
- The user decided to close it anyway: "Archivar y abrir el PR"

## Commits

```text
ed50397 feat(close): add archon close
92fd50c feat(harness): close changes with archon close
934b96e docs(openspec): record the tasks and result of archon-close
f1a4521 fix(close): undo a failed close and fix the first review
f315d6f docs(openspec): record the first review of archon-close
c681bdb fix(close): restore the index and survive a killed close
12f8296 docs(openspec): record the second review of archon-close
6478327 fix(close): accept only documented lines and keep link targets
080f87e docs(openspec): record the extra review pass of archon-close
d7cf5ad fix(close): refuse indented tasks and reworded requirements
e6968ab docs(openspec): record the last check of archon-close
```

## Files

```text
M	AGENTS.md
M	CLAUDE.md
M	README.md
A	cmd/archon/close.go
A	cmd/archon/close_test.go
M	cmd/archon/main.go
A	internal/closing/closing.go
A	internal/closing/closing_test.go
A	internal/closing/document.go
A	internal/closing/git.go
A	internal/closing/report.go
A	internal/closing/review.go
M	internal/initcmd/templates.go
M	internal/initcmd/templates_odd_test.go
M	internal/mapgen/archive.go
M	internal/mapgen/archive_test.go
M	internal/mapgen/links.go
M	internal/mapgen/links_test.go
M	internal/route/discover.go
M	openspec/map.md
M	openspec/specs/odd-feature-route/odd-feature-route.feature
M	openspec/specs/odd-feature-route/spec.md
M	openspec/specs/odd-routing/odd-routing.feature
M	openspec/specs/odd-routing/spec.md
```
