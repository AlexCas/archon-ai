# Session Status Contract

Shared module. Defines `SESSION_STATUS.md`: a single, human-readable, per-session
snapshot that lets any agent resume an SDD or feature-route session without
losing context — even if the previous agent was closed mid-phase.

## Why this exists

`state.yaml` (per change) tracks phase state but is machine-oriented and scoped per
change. `SESSION_STATUS.md` is the fast,
at-a-glance resume point for the WHOLE session, kept at the repository ROOT while
work is in progress.

**These two files are two different sources of truth describing the same phase
state, so they can drift apart if `SESSION_STATUS.md`'s "Current phase" line and
"Phase History" section are hand-typed.** Get both from
`archon workflow status --change <name>` — it renders them directly from
`state.yaml` (`internal/workflow.State.StatusLine`/`PhaseHistoryMarkdown`) — and
paste the block verbatim. The rest of the file (Preflight, Artifacts, Open
Questions, Resume Hint) genuinely needs the orchestrator's own judgment and stays
hand-written prose.

## Location & lifecycle

- **Active session**: `SESSION_STATUS.md` lives at the repository root.
- **Written/updated**: on EVERY phase transition — at the start of a phase
  (status `in_progress`) and again when the phase completes (status `completed`).
- **Crash recovery**: if the agent is closed unexpectedly, the file remains at the
  root. The next session MUST read it FIRST, before any other action, to restore
  context.
- **Archive**: during `sdd-archive`, MOVE the file into the archived change folder
  (`openspec/changes/archive/YYYY-MM-DD-{change-name}/SESSION_STATUS.md`) as part of
  the staged archive commit — before the PR is opened in the single-PR flow, or on
  the **tracker branch** before the tracker PR merges to `main` in the Feature
  Branch Chain flow — then delete it from the root. It stays root-resident through
  the integrated judge in the chain flow.
- **Feature-route close**: the closing commit moves `SESSION_STATUS.md` into
  `openspec/changes/archive/YYYY-MM-DD-{name}/` only when its `Active change`
  matches the change being closed; a pointer naming another change stays at the
  root.
- **One file per session**: if a new change starts in the same session, the file
  is updated to reflect the active change. The header always names the current
  change.

## Format

Write Markdown with this exact top-level structure:

```markdown
# Session Status

- **Session started**: <ISO 8601 UTC>
- **Last updated**: <ISO 8601 UTC>
- **Active change**: <change-name>
- **Current phase**: <phase> (<in_progress | completed>)
- **Next recommended**: <phase or action>

## Preflight
- Plan approval: <plan | phase>, <pending | approved ISO 8601 UTC>
- Artifact store: openspec
- Chained PR strategy: <ask-always | single-pr-default | force-chained | auto-forecast>
- Review budget: <N> lines
- Web project (Playwright): <yes | no | unknown>

## Phase History
- [x] explore — completed <ts>
- [x] propose — completed <ts>
- [ ] spec — in_progress <ts>
- [ ] design
- [ ] tasks
- [ ] apply
- [ ] verify
- [ ] judge
- [ ] archive

## Artifacts
- proposal: openspec/changes/<name>/proposal.md
- specs: openspec/changes/<name>/specs/<domain>/spec.md
- features (Gherkin): openspec/changes/<name>/specs/<domain>/*.feature
- design / tasks / verify-report: <paths as they are produced>

## Open Questions / Blockers
- <bullet list, or "none">

## Resume Hint
<One or two sentences: what the next agent should do first to continue.>
```

## Feature-route pointer

On the feature route there is no `state.yaml` and no phase history, so
`SESSION_STATUS.md` is a thin pointer to the feature document instead of the
SDD format above. It carries only:

- `Active change` — the change name, with the label verbatim so the route
  resolver can still parse it.
- `Route` — `feature`.
- `Feature document` — `openspec/changes/{active-change}/feature.md`. The path
  MUST stay inside `openspec/changes/{active-change}/`; never point it at a
  document outside that folder.
- `Branch` — the working branch.
- `Next step` — the next unfinished task id from the feature document.

No task list and no phase history: the feature document is the single source of
truth for tasks and progress, and the pointer never duplicates it. The pointer MUST be
refreshed whenever the next step changes.

```markdown
# Session Status

- **Active change**: my-feature
- **Route**: feature
- **Feature document**: openspec/changes/my-feature/feature.md
- **Branch**: feature/my-feature
- **Next step**: T2
```

## Rules

- Use ISO 8601 UTC timestamps everywhere.
- Update via atomic write (temp file + rename).
- Keep it concise — it is a resume aid, not a transcript. Link to artifacts by
  path rather than copying their content.
- NEVER commit `SESSION_STATUS.md` from the root as a permanent file; it is a
  working-session artifact that gets archived (moved) at the end. It MAY be left
  uncommitted at the root between sessions for crash recovery.
- The orchestrator owns this file. Sub-agents report their results; the
  orchestrator records them here on each transition.
