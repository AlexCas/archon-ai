# Design: ODD Routing Front Door (slice 1)

<!-- Implements [[odd-routing]]; modifies [[local-model-router]], [[harness-workflow]], [[harness-fast-track]], [[harness-bugfix-track]]. See [proposal](proposal.md). -->

## Technical Approach

Prose-and-tests change to `internal/initcmd/templates.go`. ODD prose lives only in shared `orchestratorSections` (parity by construction); `orchestratorRulesClaude`/`orchestratorRulesOpencode` diverge only in Rule 3's model-gate clause, as today. No runtime change.

## Architecture Decisions

| Decision | Choice | Rejected | Rationale |
|---|---|---|---|
| Placement | New `## Request Routing` after `## Concise Chat Output`, before all SDD sections | Rules-block only | Read first; Rules are per-harness |
| SDD scoping | Headings `## SDD Route: Phase Order`, `## SDD Session Preflight (SDD route)`, `## Vague Request Guard (SDD route)`, `## Human Review Gate (SDD route)`, each with a scope line | Body qualifiers only | Scope visible; `tui/model_test.go` substrings still match |
| In-flight changes | SDD intro: "a change with an existing `state.yaml` stays on the SDD route" | Silent | Contains meta-circularity |
| `archon route` | Dropped from Rules; one "optional helper" mention | Keep Rule 2 | REMOVED Leader Wiring |
| Rule count | Keep 10; Rule 2 slot reused | Rule 11 | Pinned count stays meaningful |
| Re-render | Uncommitted throwaway render with each file's current trailer values | `archon init` here | `init` churns skills/hooks |

## Prose Structure (`orchestratorSections`, in order)

1. `## Leader Persona` — unchanged.
2. `## Concise Chat Output` — gate question preserved "on the SDD route"; preserve `Needs your decision` asks (1b).
3. `## Request Routing` (NEW): Authorize (read-only never writes, commits, or starts a phase) → Explore proportionately → Ask only genuine decisions (scope, irreversible/destructive, security/permission, delivery) → Classify by understanding/risk/resumability (approximate ~3 calls/~10k tokens/≤5 sequential lookups; never file count; unclear/high-risk/not-resumable = large) → Route (small inline: no phases, `state.yaml`, preflight, or gates; large: SDD route; `fast` only on explicit request) → Delegate for a named reason (4-row table; state it; in doubt, inline) → Public states (one line: exactly `Working`, `Checking`, `Ready`, `Needs your decision`; chat translates).
4. `## SDD Route: Phase Order` — scope intro, phases, then Q7 lines folded verbatim from HEAD `CLAUDE.md` (single-PR, Feature Branch Chain, Stacked-to-Main convergence).
5. Preflight — deviation (d) removed; inline work never triggers it.
6. Vague Request Guard — small bugs inline; SDD-route bugs use `track: bugfix`.
7. Human Review Gate — inline work has no per-artifact gate.
8. Session Status — archive bullet takes HEAD's Q7 wording (1b).
9. Commit Attribution — unchanged.

Rules preamble: "Rules 2–9 apply on the SDD route." 1 Run Request Routing first. 2 Check harness-workflow before phase transitions; `archon route` optional. 3 (per-harness) delegate each phase to `archon-<phase>` (named-reason delegation lives in Request Routing step 6). 4–10 unchanged.

## Data Flow

    request -> Authorize --read-only--> answer, no writes
                  | change
               Classify --small--> inline (genuine decisions only)
                  | large / existing state.yaml
               SDD route -> preflight, guard, phases, gates

## File Changes

| File | Action | Slice |
|---|---|---|
| `internal/initcmd/templates_odd_test.go` | Create | 1a, 1b |
| `internal/initcmd/templates_test.go` | Modify pins | 1a |
| `internal/initcmd/templates.go` | Modify | 1a, 1b |
| `openspec/specs/local-model-router/local-model-router.feature` | Delete stale "Leader wiring" banner + scenario (~L343-353); archive merges delta scenario | 1a |
| `skills/concise-output/SKILL.md` | Scope gate items to SDD route; preserve `Needs your decision`; drop stale "A–E" | 1b |
| `skills/sdd-explore/SKILL.md` | Step 3c: stop suggesting `fast` (explicit-request rule) | 1b |
| `skills/harness-workflow/SKILL.md` | Align `fast` entry with explicit-user-request rule (drop sizing-suggestion/deviation-question wording) | tracker (judge retry 2) |
| `CLAUDE.md`, `AGENTS.md` | Re-render (generated) | tracker, last |

## Testing Strategy (red commit precedes prose)

| Test | Asserts (both harnesses) |
|---|---|
| `ODDFrontDoor` | Table subtest per odd-routing requirement: key substrings |
| `ODDOrdering` | Persona < Request Routing < SDD Route < Rules |
| `ODDParity` | Text before `## Rules` byte-identical |
| `NoMandatoryArchonRoute` | No "Before delegating a phase, run"; each `archon route` line says "optional"; replaces deleted `ArchonRouteInstructionPrecedesDelegateRule` |
| `PublicStatesExact` | States line has exactly four labels |
| `SDDGatesScoped` | `(SDD route)` headings; no deviation (d) |
| `ArchiveOrderingLines` (1b) | Single-PR, FBC, Stacked substrings |
| Edited | `ContainSDDSessionPreflight`, `AgentsAndClaudeSharedSections`, `FiveRules`, `LeaderPersona` |

Behavioral scenarios are prose-level: tests assert the instruction; verify walks them manually.

## Work Units / Slices

| Slice | Commits | Lines |
|---|---|---|
| 1a | red tests + `.feature` cleanup; prose + Rules → green | ~450 |
| 1b | Q7 fold + test; concise template + skill | ~120 |
| Tracker | re-render (excluded, Q5), then archive | generated |

## Migration / Rollout

No migration. Existing projects re-run `archon init`.

## Risks

- Re-render changes this repo's leader mid-chain; mitigated by the in-flight rule and last placement.
- ~~`skills/sdd-explore/SKILL.md:117` still suggests `fast`~~ Resolved: fixed in 1b (939f738, 0ae6da2, 038cf35).
- `AGENTS.md` trailer is stale (advisory Phase Models); re-render changes it.

## Open Questions

- [x] SDD artifacts (~1,100 lines) exceed 800 alone: resolved: committed on the tracker, outside slice budgets.
- [x] Fix `sdd-explore` line 117 in 1b or defer? Resolved: fixed in 1b (939f738, 0ae6da2, 038cf35).
