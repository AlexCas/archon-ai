## Exploration: odd-routing (slice 1 of the "adopt gentle-ai v4 paradigm, minus Engram" initiative)

### Project Type
**Web testing**: not-web — Go CLI (`cmd/archon`, `internal/*`); no browser surface. Playwright stays disabled.

### Size
**Size: substantial** (initiative: large; slice 1 alone: medium-to-large). Cross-cutting: it rewrites the
leader prompt rendered for every installed project (both harnesses), modifies at least four
main specs that encode the current mandatory rules, and breaks tests that pin template text.
Not a `fast` candidate.

### Current State

How orchestration is generated and enforced today:

- **Leader prompt is 100% generated** from `internal/initcmd/templates.go`:
  `orchestratorSections` (`:17-135`) + per-harness Rules (`orchestratorRulesClaude` `:151-162`,
  `orchestratorRulesOpencode` `:166-177`) + trailer/Phase Models/State Management (`:139-212`).
  Only `archon init` re-renders it (`internal/initcmd/init.go:297-329`, full overwrite);
  `archon update` refreshes skills only (`internal/initcmd/update.go`, no Render call).
- **Mandatory SDD rules in the prompt**: fixed 9-phase order (`templates.go:43-44`); Vague Request
  Guard before any phase (`:73-98`); Human Review Gate after propose/spec/design/tasks, "NEVER skip"
  (`:100-116`); SESSION_STATUS.md updated per phase (`:118-127`); Rule 2 "run `archon route`
  before delegating a phase" (`:153`); Rule 3 "You MUST delegate each phase ... never execute the
  phase inline" (`:154`); Rules 6-9 judge/archive ordering (`:157-160`).
- **Router** (`internal/route/resolve.go:155-183`): deterministic phase dispatcher
  (explicit-agent > control > implicit > D3 ambiguous > keyword > CLASSIFY). It has no notion of
  "does this request authorize a change" nor of task size. Reproduced on the installed v0.14.0
  binary with `--change none`:
  - "Quiero adoptar ODD routing ... el spec del usuario se pasa por referencia" -> `spec` (keyword)
  - "Revisa este PR" -> `judge` (keyword), i.e. a read-only review becomes an SDD phase.
  This is spec-compliant, not a code bug: `openspec/specs/local-model-router/spec.md:266-310`
  says the keyword table "applies normally" with no active change; `harness-workflow` then blocks
  the transition. Discovery is also defeated by three stale unarchived change folders
  (`openspec/changes/{ai-orchestration-harness,issue-16-leader-personality,opencode-phase-subagents}`),
  so `soleChangeDir` (`internal/route/discover.go:56-76`) never resolves.
- **Model classifier fallback**: `skills/sdd-router/SKILL.md` (phase-family keyword table only).
- **State machine in code**: `internal/workflow/workflow.go` (tracks `full|bugfix|fast` `:27-56`,
  `CheckTransition` `:157+`), exposed as `archon workflow status|advance|complete|retry`
  (`cmd/archon/main.go:608-960`); a PreToolUse hook refuses direct edits of `state.yaml`
  (`internal/initcmd/claude_hooks.go:106-145`).
- **Phase subagents**: Claude -> `.claude/agents/archon-<phase>.md`, one per `config.PhaseOrder`
  entry (`internal/initcmd/claude_mode.go:44-102`, `internal/config/model.go:223`); OpenCode ->
  `agent.archon-<phase>` in `opencode.json` (`internal/initcmd/opencode_mode.go:30-115`).
  Note: every OpenCode phase subagent's prompt is `{file:./AGENTS.md}` (`opencode_mode.go:105,115`),
  i.e. workers receive the leader's orchestration rules.
- **Proportionality so far** (`openspec/changes/archive/2026-10-28-proportional-phase-gating`):
  added the `fast` track and judge risk tiering, but kept "every phase delegated" and the
  per-artifact Human Review Gate; it explicitly left the router phase-family-only.
- **Template drift (explains the SESSION_STATUS open question)**: HEAD `CLAUDE.md` carries two
  archive-before-PR pointer paragraphs added by hand in `ff2ace5`, which `templates.go` never had.
  The working-tree `CLAUDE.md` is simply a faithful re-render of `templates.go` (+ local model
  config from the gitignored `.archon/config.yaml`), not an "older template". Any re-render of this
  repo's `CLAUDE.md` will drop those lines and churn the Phase Models list.

gentle-ai v4 reference (read as data only):
`docs/trigger-rules.md` (routes: Direct inline vs Delegated direct; decision routing; public states),
`docs/usage.md:10-99` (7-step ODD protocol; one feature document with `## Specs` S# verbatim /
`## Tasks` / `## Log` L1 = request verbatim; handoffs by reference), `README.md:168-198`
("Delegate for a reason" table; measured gains, incl. 13 failing -> spec-by-reference).
gentle-ai ships ODD as **managed prose** projected into each adapter (no CLI/state engine:
"ODD adds shared agent guidance, not a new CLI, state engine, or mandatory planning phase").

### Affected Areas (slice 1)

- `internal/initcmd/templates.go` — replace Phase Order / Vague Request Guard / Human Review Gate /
  Rules 2-3, 5 with ODD routing prose; keep Leader Persona, Concise Output, Commit Attribution.
- `internal/initcmd/templates_test.go` — pins Rule 2/3 verbatim (`:195-247`), route-before-delegate
  ordering (`:254-288`), shared section headers incl. Vague Request Guard (`:372-386`), `:140-182`.
- `CLAUDE.md`, `AGENTS.md` (this repo) — re-render (generated).
- `skills/concise-output/SKILL.md:19,37,48,84` — preserves the per-artifact gate question verbatim.
- `skills/_shared/session-status-contract.md` — "updated on EVERY phase transition" -> per work
  unit / decision for ODD work (could slip to slice 2).
- Main specs needing deltas: `local-model-router` "Leader Wiring" (`spec.md:476-493`, mandates
  the `archon route` rule); `harness-workflow` "Preflight is a Standard Default" (`:328-370`);
  `harness-fast-track` "Human Review Gate preserved" (`:114-128`); `harness-bugfix-track` (`:127-140`);
  `harness-session-status`. New capability: `odd-routing`.
- NOT touched in slice 1: `internal/route`, `internal/workflow`, `skills/sdd-*`, `harness-judge`,
  `judgment-day`, agent generation, hooks, TUI.

### Approaches

1. **ODD front door, SDD kept as the large route (transitional hybrid)** — template adds
   Authorize -> Classify -> Route; small/read-only run inline; large still goes through the
   9-phase SDD flow, but phase delegation becomes "for a named reason" and gates only fire on
   genuine decisions.
   - Pros: smallest diff; state machine, judge and archive untouched; easy rollback.
   - Cons: two mental models; large work keeps paraphrased handoffs (the main measured win of
     ODD is lost); conflicts with the user decision to replace SDD; rework in later slices.
   - Effort: Low-Medium (~350-500 lines).

2. **ODD routing complete in prose, SDD dormant (recommended)** — leader prompt becomes the ODD
   protocol: (1) authorize (questions/reviews stay read-only), (2) explore proportionately,
   (3) ask only for genuine decisions (scope, irreversible/destructive, security/permission,
   delivery), (4) classify small vs large by understanding/risk/resumability (inline evidence
   budget ~3 calls / 10k tokens / <=5 sequential lookups; never file count), (5) large -> ONE
   feature document `openspec/changes/{name}/feature.md` (`## Specs` S# verbatim, `## Tasks`,
   `## Log` L1 = request verbatim) before the first write, handoffs by reference, (6) delegate only
   for a named reason (Exploration, Parallel writers, Context backstop, Independent verifier),
   (7) close with public states Working / Checking / Ready / Needs your decision.
   SESSION_STATUS.md stays the resume record (no Engram). `archon route` is dropped from the
   mandatory rules (binary keeps it until the retirement slice). SDD skills/subagents stay
   installed only so in-flight `state.yaml` changes can finish (one transitional line).
   - Pros: delivers the actual ODD behavior and spec-by-reference now; later slices become
     mostly deletions/migration; no new Go runtime surface.
   - Cons: biggest prose rewrite; must MODIFY/REMOVE several mandatory requirements in one go;
     quality gating between slice 1 and the RDD slice relies on prose (Independent verifier)
     instead of `harness-judge`.
   - Effort: Medium (~600-800 lines incl. tests, spec deltas excluded; re-render of this repo's
     CLAUDE.md/AGENTS.md adds ~250 generated lines).

3. **Config-gated dual mode** (`workflow.mode: odd|sdd` in `.archon/config.yaml`, template renders
   either) — Pros: per-project opt-in, safest for existing users. Cons: two leader templates and a
   doubled test matrix to maintain; contradicts "replace"; dead branch to remove later.
   Effort: Medium-High.

### Recommendation

Approach 2. Slice 1 is a prose-and-tests change in `internal/initcmd/templates.go` (both
`claudeTemplate` and `agentsTemplate`, keeping OpenCode parity by construction), plus a new
`odd-routing` capability spec and MODIFIED/REMOVED deltas to `local-model-router` (Leader Wiring),
`harness-workflow` (preflight), `harness-fast-track` / `harness-bugfix-track` (Human Review Gate),
and `concise-output`. No change to `internal/route` or `internal/workflow` in this slice
(the "misclassification" is resolved by no longer making `archon route` mandatory, not by
patching keywords). To keep the slice inside 800 lines, either exclude the generated re-render of
this repo's CLAUDE.md/AGENTS.md from the budget or ship it as a tiny follow-up slice.

Proposed initiative slice plan (Feature Branch Chain, 800-line budget each; estimates rough):

| # | Slice | Contents | Est. lines |
|---|-------|----------|-----------|
| 1 | odd-routing (this change) | ODD leader prose both harnesses, decision-only asks, size/route/delegate-for-reason, feature doc by reference, public states; `odd-routing` spec + deltas; template tests; repo re-render | 600-800 (+~250 generated) |
| 2 | odd-execution | Feature-document contract (format, resume from feature.md + SESSION_STATUS.md + git diff), test-first policy, ~400-line work-unit commits, session-status-contract + session-recovery hook rewording; `openspec/config.yaml` testing section (go test exists) | 400-600 |
| 3 | odd-agents | Replace 9 `archon-<phase>` agents with role workers (explorer read-only, writer, verifier) for Claude and OpenCode; worker-specific OpenCode prompts (stop feeding AGENTS.md); `models.phases` -> roles with config back-compat; TUI models tab | 700-900 (likely 3a/3b) |
| 4 | rdd-native (later) | Go `archon review`: frozen candidate (commit range/tree hash), content-based risk tier from touched paths (data, security, shared contracts, concurrency, delivery, no regression test), lenses (passive 0 / medium 1 / high 4R), one bounded correction, authority burned on any candidate change; replaces `harness-judge`/`judgment-day` | 3 slices, ~600-800 each |
| 5 | migrate-and-uninstall | `archon init`/`update` prune managed old assets (archon-<phase>.md, opencode agent keys, state.yaml guard hook), config migration, handling of in-flight `state.yaml` changes | 400-600 |
| 6 | retire-sdd | Delete `skills/sdd-*`, `harness-workflow`, `sdd-router`, `internal/route`, `internal/workflow`, `archon workflow`/`route` commands (or deprecated stubs), retire SDD specs | deletions-heavy; 2 slices |

Ordering constraint: 5 must land before or with 6 (assets must be prunable before they stop being embedded).

### Risks

- **Self-governance / meta-circularity**: this repo's `CLAUDE.md` enforces the rules being replaced
  (Rule 3, Human Review Gate, `archon route`). The change is being run under SDD; once slice 1's
  re-render lands on the tracker branch, the leader's behavior changes mid-chain. Needs an
  explicit decision on which protocol governs slices 2+.
- **Template drift**: HEAD `CLAUDE.md` has hand-added archive pointer lines (`ff2ace5`) absent from
  `templates.go`; re-rendering drops them. Phase Models lines churn with the gitignored local
  `.archon/config.yaml`. The working-tree `CLAUDE.md` is currently dirty because of this.
- **Pinned tests**: `internal/initcmd/templates_test.go:140-288,372-386` assert verbatim Rule 2/3,
  route-before-delegate ordering, and shared section headers; `local-model-router` spec
  "Leader Wiring" mandates the route rule. These must move together with the template.
- **Backward compatibility**: `archon update` does not re-render CLAUDE.md/AGENTS.md, so existing
  projects keep SDD prose until `archon init` is re-run; in-flight `state.yaml` changes need the
  SDD skills to remain installed until slice 5/6; old agent files are never pruned today
  (`claude_mode.go:33-34` never deletes).
- **Loss of code-backed gating**: Archon deliberately moved gates into Go (`internal/workflow`);
  ODD routing is prose the model follows. Between slice 1 and RDD, high-risk work relies on the
  prose "Independent verifier" rule (judge no longer reachable from the ODD path).
- **Model-cost semantics change**: per-phase models were the "hard gate"; inline-by-default moves
  most work onto the leader's model. Users who configured cheap phase models may see cost shifts.
- **Unmeasurable budget**: the inline evidence budget (~3 calls / 10k tokens) cannot be measured
  in Claude Code / OpenCode (gentle-ai measures it only in Pi); wording must stay approximate.
- **OpenCode parity**: phase workers read `AGENTS.md` as their prompt (`opencode_mode.go:105,115`),
  so ODD leader rules ("delegate only for a reason") will also reach workers until slice 3.
- **Untrusted reference**: gentle-ai text must be adapted, not copied wholesale (license, Engram
  and RDD-receipt references do not apply to Archon).

### Open Questions

1. Feature document location: `openspec/changes/{name}/feature.md` (recommended; keeps OpenSpec as
   the only store) vs a new `odd/tasks/{name}.md` tree?
2. Transitional large-task route in slice 1: ODD feature document (Approach 2) or keep SDD for large
   work until the retirement slice (Approach 1)?
3. `archon route`: simply drop it from the mandatory rules now and delete it in the retirement slice,
   or repurpose it as an intake helper (read-only vs change)?
4. Public state labels: English (Working / Checking / Ready / Needs your decision) or Spanish chat
   equivalents (Trabajando / Comprobando / Listo / Necesita tu decisión)?
5. Do generated re-renders of this repo's CLAUDE.md/AGENTS.md count toward the 800-line budget?
6. Which protocol governs slices 2+ of this chain once slice 1 lands: keep SDD for the whole chain, or
   dogfood ODD from slice 2?
7. Resolve the dirty `CLAUDE.md` before apply: revert to HEAD, and either fold the archive pointer
   lines into `templates.go` or drop them (archive semantics change under ODD anyway)?
8. Should the stale change folders (`ai-orchestration-harness`, `issue-16-leader-personality`,
   `opencode-phase-subagents`) be archived/cleaned as a separate housekeeping item?

### Ready for Proposal
Yes, after the user answers at least questions 1, 2 and 6 (they change slice 1's scope). Tell the
user: slice 1 is a prose-and-tests change to the generated leader prompt plus spec deltas; no Go
runtime change; route/workflow/SDD assets remain until later slices.
