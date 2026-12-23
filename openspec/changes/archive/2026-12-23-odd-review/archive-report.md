# Archive Report: odd-review

**Date**: 2026-12-23

## Judge outcome

The integrated judge did **not** pass. It ran five rounds (the fifth, past the three-retry cap,
was authorized by the user) and found nine blocking defects, all fixed with tests; see
`verify-report.md`. The fix for round 5 has had no independent review. The user was shown this
and chose to archive and open the PR. `state.yaml` marks the judge phase completed on that
decision, not on a passing verdict.

## Specs merged

- New main spec `odd-review` (20 requirements).
- Added: `Feature Route Review Gate`, `Verifier Runs Review Lenses`, `Archived Review Summary
  Step`, `judgment-day Deprecated`.
- Replaced by name: `Computed Per-Change Risk Tier`, `Playwright execution after verify and
  judge`, `Skill refresh preserves user config`, `Feature Route Close`, `Route by Size`.
- Removed: `judgment-day Remains Standalone and Untouched`. No other name was lost.

## Reconciled tasks

- 12.2: slices 4c-1 and 4c-2 landed as commits in a single PR, so there is no per-PR measure.
- 12.4: closed by the user's decision above.

## Known issues left alone

- `archon map --check` reports six dangling links in `harness-init`, `harness-judge` and
  `sdd-phase-skills` main specs; they predate this change.
- A name audit of archived deltas shows older requirements missing or renamed in the main specs
  of `archon-map`, `claude-phase-subagents`, `concise-output`, `graphify-integration`,
  `harness-init`, `harness-judge`, `harness-workflow`, `local-model-provider`,
  `opencode-phase-writers`, `sdd-phase-skills`, `sdd-preflight` and `tui-tabs`. They need a
  separate look; some are only format differences.
- This repository's own `CLAUDE.md` and `AGENTS.md` still carry the previous prose until
  `archon update` runs after the merge.
