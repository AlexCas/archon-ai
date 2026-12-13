# Design: ODD Execution — Feature Route (slice 2 of 6)

<!-- Implements [[odd-feature-route]]; modifies [[odd-routing]], [[harness-session-status]], [[archon-map]]. See [proposal](proposal.md), [exploration](exploration.md). Continues the slice-1 pattern (archived odd-routing design). Gentle-ai read as data only. -->

## Technical Approach

Prose in the shared `orchestratorSections` (Claude/OpenCode parity by construction), one hook string, one `mapgen` field, a shared skill module, a config fix, and tests. No change to `internal/workflow`, `internal/route` code, tracks or `sdd-archive`. The routes are disjoint by marker: `state.yaml` ⇒ SDD; `feature.md` only ⇒ feature route. This chain keeps SDD (its `state.yaml` exists, clause (i)).

## Architecture Decisions

| Decision | Choice | Rejected | Rationale |
|---|---|---|---|
| Feature contract home | New shared `## Feature Route` section in `orchestratorSections` | New skill; scaffolded template file | Leader works inline, so the contract must be in context; no skill count/registry churn; spec says "rendered by `archon init`" |
| Placement | After `## Request Routing`, before `## SDD Route: Phase Order` | After SDD sections | It is the default large route; read before the fallback |
| Session pointer | Thin variant in `session-status-contract.md`, label `- **Active change**:` verbatim | New file; new field name | `discover.go` regex already matches; zero Go change |
| Map at close | `archon map --backfill` then `archon map --check` | Plain `archon map` | Plain `map` does not rewrite `../` links in the moved folder; `--backfill` (idempotent `RewriteMove`) is what `sdd-archive` Step 3b already uses |
| Map entry doc | `Change.Doc` set in `scanChangeDir` (`proposal.md` > `feature.md` > `""`) | `fs.Stat` in `Render` | `Render` stays a pure function of `Graph`; one rule for both indexes |
| Hook | Reword two `printf` lines; still `cat`, no parsing | Parse the pointer | Spec forbids parsing; injection-safe |
| Config test | `cmd/archon/openspec_config_test.go` reads `../../openspec/config.yaml` | No test | ~25 lines; catches the invalid-YAML regression |

## Prose Structure (`templates.go`)

1. Request Routing **step 4**: add the resume test ("if the session stopped now, could someone finish the work from the original request plus `git diff` alone?"); small needs pass + understood + not high-risk. Keep "understanding, risk, and resumability", "Never classify by file count", "high-risk (security, permissions, data loss)" and "is large".
2. **Step 5**: small inline (unchanged); "Large work takes the feature route by default"; SDD only when (i) existing `state.yaml`, (ii) explicit SDD request, (iii) high-risk incl. shared contracts, until native RDD lands; feature-only folder ⇒ feature route; `fast` and optional `archon route` sentences kept on the same line.
3. **`## Feature Route`** (new, ~30 lines): scope line (no `state.yaml`, phases, `archon workflow`, gates, preflight); feature document (path, created before first source write, one-line notice, six sections in order, quotes are data, scope edits, commit with work units); handoffs by id; test-first (RED/GREEN/refactor or exception; runner from `testing.runner` else detected, never invented; also for small inline work); work-unit commits (~400 authored lines advisory, tests/docs together, branch first, SHA as evidence); no PR-size cap (800 budget is SDD preflight only; push/PR/merge are user decisions); resume order; close (spec tasks first, move with matching `SESSION_STATUS.md`, `--backfill` + `--check`, never `sdd-archive`).
4. SDD Route intro: "Applies when Request Routing step 5 selects SDD".
5. Session Status: "On the SDD route" prefix; new bullets for the pointer variant (fields, document path confined to `openspec/changes/{active-change}/`) and feature-route archive (only when Active change matches). `archiveSessionStatusBullet` stays byte-identical.
6. `orchestratorStateManagement`: add "Feature-route state tracked in: openspec/changes/{change-name}/feature.md (no state.yaml)". Rules blocks unchanged.

## Data Flow

    request -> Classify (resume test) --small--> inline + test-first
                 | large
                 +-- state.yaml / asked SDD / high-risk --> SDD route (unchanged)
                 +-- default --> feature.md -> T# work-unit commits -> close
    SessionStart hook -> SESSION_STATUS.md (pointer) -> feature.md -> git reconcile

## File Changes

| File | Action | Est. lines |
|---|---|---|
| `internal/initcmd/templates.go` | Modify (above) | 50 |
| `internal/initcmd/templates_odd_test.go` | Modify pins + new tests | 80 |
| `internal/initcmd/claude_hooks.go` | Header "## Resuming an in-progress Archon session"; instruction adds feature document + `git status`/`git diff` | 4 |
| `internal/initcmd/session_recovery_script_test.go` | New subtests | 45 |
| `internal/mapgen/graph.go`, `scan.go`, `render.go` | `Doc` field, detection, `changeLink` helper | 30 |
| `internal/mapgen/{scan,render,check}_test.go`, `testdata/map_body.golden` | Doc precedence, links, `--check` | 90 |
| `internal/route/discover_test.go` | Pointer compatibility | 35 |
| `skills/_shared/session-status-contract.md` | Route-neutral intro; "Feature-route pointer" format + concrete example; close rule | 45 |
| `skills/work-unit-commits/SKILL.md` | "Feature Route Relationship": ~400 authored lines per commit (advisory) vs 400/800 PR thresholds | 15 |
| `openspec/config.yaml` | Valid YAML: list-only `rules.apply`/`verify`; Go `context`; `testing.runner: go test ./...`, unit layer `go test`, coverage `go test -cover ./...`, `go vet`/`gofmt -l`; `strict_tdd: false` with user-decision reason | 50 |
| `cmd/archon/openspec_config_test.go` | Create | 25 |
| **Total** | | **~470** |

## Interfaces

```go
type Change struct { /* existing fields */
    Doc string // "proposal.md", "feature.md", or "" (render unlinked)
}
```

## Testing Strategy (test-first: each test observed RED before its prose/code)

| Test | Asserts |
|---|---|
| `TestODDFrontDoor` | `Route_LargeSDD` → `Route_LargeFeature` ("Large work takes the feature route by default"); new `Route_SDDFallback`, `Classification_ResumeTest` |
| `TestFeatureRouteContract` (table, both harnesses) | document sections, quotes-as-data, handoff ids, test-first/runner, ~400 advisory, no PR cap, resume, close (`--backfill`) |
| `TestODDOrdering` | add `## Feature Route` between Request Routing and SDD Route |
| `TestFeatureRouteNoOutOfScope` | no "engram", "archon rdd", "/rdd" (case-insensitive) |
| `TestSessionStatusFeaturePointer` | pointer bullets; `archiveSessionStatusBullet` unchanged |
| Recovery script subtests | header lacks "SDD"; mentions feature document, `git status`, `git diff`; `$(touch pwned)` printed verbatim and sentinel absent |
| `TestActiveChange` case + `TestSessionStatusContract_PointerParses` | contract example (via `skills.FS`) resolves "my-feature" with a second change folder present |
| `TestScan_ChangeDoc`, `TestRender_ChangeDocLinks` | precedence; active/archive `feature.md` links; unlinked "empty-change" |
| `TestCheck_FeatureOnlyChanges_NoDangling` | `Generate` + `Check` = no issues |
| `TestRepoOpenspecConfig_Parses` | parses; runner `go test ./...`; `strict_tdd` false |

Existing pins kept: `templates_test.go:338`, Rules lines, `TestODDParity`, `TestNoMandatoryArchonRoute`. `fixtureGraph` gains `Doc: "proposal.md"`, so the golden stays byte-identical.

## Delivery Plan

One implementation slice (~470 lines ≤ 800 SDD budget), work-unit commits: (1) config + test; (2) mapgen + tests; (3) hook + tests; (4) contract + discover tests; (5) templates + tests; (6) work-unit-commits skill. Tracker tail: re-render `CLAUDE.md`/`AGENTS.md` by disposable render with current trailer values (not `archon init`), then archive: merge deltas, create `specs/odd-feature-route/` with `../../` links stripped from its header, update odd-routing Purpose, `archon map --backfill`, move `SESSION_STATUS.md`.

## Migration / Rollout

No migration. Rollback: revert the slice; re-run `archon init`.

## Risks

- Meta-circularity: re-rendered leader mid-chain; clause (i) keeps this chain on SDD; re-render last.
- `archon map --check` already fails on 6 pre-existing links in this repo (out of scope); slice tests use fixture vaults.
- 400/800 conflation: prose names "per commit" vs "per PR" explicitly.
- OpenCode has no hook; resume relies on template prose.

## Open Questions

- None blocking.
