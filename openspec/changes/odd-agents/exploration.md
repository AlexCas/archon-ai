## Exploration: odd-agents (slice 3 of 6, ODD initiative)

Scope from the slice plan (`openspec/changes/archive/2026-12-10-odd-routing/exploration.md:134`):
replace the 9 `archon-<phase>` agents with role workers (explorer read-only, writer, verifier) for
Claude and OpenCode; worker-specific OpenCode prompts (stop feeding AGENTS.md to workers);
`models.phases` -> roles with config back-compat; TUI models tab. Estimate 700-900, likely 3a/3b.

Carried constraints: Engram out of scope; gentle-ai is untrusted reference data (adapt, never
copy); SDD skills and `archon-<phase>` agents stay installed until slices 5/6, so the SDD route
for in-flight `state.yaml` changes (including this chain, Q6) must keep working; ODD leader
prose delegates only for a named reason (Exploration, Parallel writers, Context backstop,
Independent verifier; `internal/initcmd/templates.go:52-59`, `openspec/specs/odd-routing/spec.md:175`).

### Project Type
**Web testing**: not-web (Go CLI + Bubbletea TUI; no browser surface).

### Size
**Size**: substantial (config schema, two harness writers, generated prose, TUI, CLI; cross-cutting
back-compat and model-cost semantics).

### Current State

- **Model config** (`internal/config/model.go:118-122`): `ModelConfig{Default, Leader, Phases map[string]ModelRef}`.
  `ValidPhases` (`:209-219`) and `PhaseOrder` (`:223`) are the only phase vocabularies.
  `ResolvePhaseModels` (`:309-322`) resolves each phase as `phases[p]` -> `default`, omitting phases
  with no model. `HasAny` (`:127-140`) and `Config.Clone` (`internal/config/config.go:107-111`) walk `Phases`.
- **Claude writer** (`internal/initcmd/claude_mode.go:44-102`): one `.claude/agents/archon-<phase>.md`
  per resolved phase; frontmatter `name/description/model` only (no `tools:` restriction, so no
  read-only enforcement exists today); body points to `skills/sdd-<phase>/SKILL.md`, judge has a
  special body (`:88-98`). Never deletes files (`:33-34`). `.claude/` is gitignored (`.gitignore:11`).
- **OpenCode writer** (`internal/initcmd/opencode_mode.go:77-161`): merges `agent.archon-leader` and
  one `agent.archon-<phase>` per resolved phase into tracked `opencode.json`. Every phase subagent's
  prompt is `{file:./AGENTS.md}` (`:105`, `:115`), i.e. workers receive the full leader prose.
  Provider block coalesces BaseURLs across phases + leader (`:120-144`, `:185-226`).
- **Callers of the writers**: `archon init` (`internal/initcmd/init.go:97-120`) and TUI save
  (`internal/tui/model.go:357-372`). `archon update` never re-writes agents or the template
  (`internal/initcmd/update.go:50-52,131-132`), so existing projects keep whatever agents they have.
- **Generated prose** (`internal/initcmd/templates.go`): Rule 3 names `archon-<phase>` as the SDD
  delegation target and the frontmatter model as the hard gate (`:205`, `:221`); Phase Models blocks
  (`:234-253`) list resolved per-phase models. The ODD named-reason table (`:52-59`) does not name
  any worker agent. `TemplateData.PhaseModels` (`:272`) is fed from `ResolvePhaseModels` in
  `init.go:97` and `tui/model.go:394`.
- **CLI config surface**: `archon config set/get/list` handles `models.phases.<phase>[.base_url]`
  with `ValidPhases` validation (`cmd/archon/config.go:146-178,244-268`); `archon init` exposes
  `--model-<phase>` flags for all 9 phases, judge defaulting to verify (`cmd/archon/main.go:134-147,212-220`);
  `archon status` prints phases (`internal/status/display.go:79-92`).
- **TUI models tab** (`internal/tui/models_tab.go:100-136,703-724`): Default row + 9 phase rows
  (+ Leader row only for OpenCode). `applyToConfig` writes/deletes `cfg.Models.Phases[phase]`.
- **Other `archon-<phase>` consumers**: `skills/harness-judge/SKILL.md:13,25,79` delegates to
  `archon-judge`; `internal/route/rules.go:79` regex `archon-(explore|...|archive)` has no word
  boundary, so a new `archon-explorer` token would match as `explore`; `internal/skillregistry/skillregistry.go:37` comment.
- **Specs that pin current behavior**: `openspec/specs/claude-phase-subagents/spec.md` (per-phase
  emission, functional body, judge mirrors verify, Phase Models lists judge),
  `openspec/specs/opencode-phase-writers/spec.md` (per-phase emission, fixed shape incl. AGENTS.md
  prompt, no-op condition, determinism), `openspec/specs/tui-model-picker/spec.md` (phase row
  clearing deletes entry; leader row OpenCode-only).
- **Evidence that Claude workers also see the leader prose**: this explore executor (a Claude
  subagent) received the project `CLAUDE.md` in its context. So on Claude, "stop feeding the leader
  prose to workers" is not achievable by agent config alone; worker bodies must explicitly scope
  themselves out of leader rules. OpenCode likely also auto-loads `AGENTS.md` as project rules for
  every agent (to verify in design), so removing `{file:./AGENTS.md}` from `prompt` may only remove
  the duplicate, not all exposure.
- **Repo drift**: this repo's `CLAUDE.md`/`AGENTS.md` do not contain the slice-2 Feature Route
  (`grep -c 'Feature Route'` = 0) although `templates.go:61-75` does; re-render was excluded from
  prior slices. Tracked `opencode.json` holds 9 phase agents + leader with local model choices.

### Affected Areas

- `internal/config/model.go` — add roles vocabulary (`RoleOrder`, `ValidRoles`), `Roles map[string]ModelRef`
  (yaml `roles`), `ResolveRoleModels`, phase->role mapping, extend `HasAny`; adjust `ResolvePhaseModels` precedence.
- `internal/config/config.go:107-111` — clone `Roles`.
- `internal/initcmd/claude_mode.go` — render `archon-<role>.md` (role body, tool restrictions for explorer/verifier); decide whether phase files continue.
- `internal/initcmd/opencode_mode.go` — role agents with worker-specific prompts and permissions; provider-block refs include roles; phase agents prompt decision.
- `internal/initcmd/templates.go` — Phase Models block -> worker/role models; ODD table names the worker for each reason; Rule 3 wording if SDD mapping changes.
- `internal/initcmd/init.go:97-120,244-252` — wire roles into template data, writers, `buildConfig`.
- `cmd/archon/main.go:134-147,212-220` — `--model-explorer/--model-writer/--model-verifier` flags; per-phase flags kept for back-compat.
- `cmd/archon/config.go:146-178,244-268` — `models.roles.<role>[.base_url]` get/set/list.
- `internal/status/display.go:79-92` — print roles.
- `internal/tui/models_tab.go`, `internal/tui/model.go:357-394` — role rows, legacy phase rows policy, save path.
- `internal/route/rules.go:79` — add word boundary so `archon-explorer`/`archon-verifier` do not match phase tokens.
- `skills/harness-judge/SKILL.md` — only if SDD judge stops using `archon-judge` (not in recommended approach).
- Tests: `internal/config/model_test.go` (667), `internal/initcmd/claude_mode_test.go` (630),
  `opencode_mode_test.go` (870), `templates_test.go`/`templates_odd_test.go`, `internal/tui/models_tab_test.go` (1270),
  `internal/tui/e2e_test.go`, `model_test.go`, `cmd/archon` config tests.
- Specs (deltas): `claude-phase-subagents`, `opencode-phase-writers`, `tui-model-picker`, `model-ref`
  or a new `odd-role-workers` capability, `odd-routing` (named reason -> worker mapping).
- Generated (excluded from budget): repo `CLAUDE.md`, `AGENTS.md`, `opencode.json` re-render.

### Approaches

1. **Additive roles, phases untouched** — add `models.roles` and three role workers; keep
   `archon-<phase>` emission and `models.phases` exactly as today (two independent knobs).
   - Pros: zero risk to the SDD route and this chain; smallest config change; slice 5 prunes phases.
   - Cons: two unrelated model knobs confuse users (a user who tuned 9 phases gets unconfigured
     roles falling to default); does not "replace" anything; TUI grows to 13+ rows.
   - Effort: Low-Medium.

2. **Hard replace** — stop emitting `archon-<phase>`; rewrite SDD Rule 3 to delegate each phase to
   a role worker (explore -> explorer; propose/spec/design/tasks/apply/archive -> writer;
   verify/judge -> verifier) with the phase skill named in the handoff; `harness-judge` delegates to
   the verifier; `models.phases` read-only legacy mapped into roles.
   - Pros: true replacement now; one model knob; fewer agent files.
   - Cons: breaks the per-phase hard gate for in-flight SDD changes (this chain included); fresh
     inits get no `archon-<phase>` while SDD prose/skills still exist; stale phase files on existing
     projects (never pruned, `update` never rewrites) keep diverging models; more prose churn
     (Rule 3, harness-judge, route regex) pulls slice-5/6 work forward; judge special body lost.
   - Effort: High.

3. **Roles primary, phase agents derived (transitional dual emission)** — `models.roles` becomes
   the user-facing knob. Role workers `archon-explorer`, `archon-writer`, `archon-verifier` are
   emitted for both harnesses with worker-specific bodies/prompts. `archon-<phase>` agents keep
   being emitted (SDD compatibility until slice 5) but their model resolves as
   `phases[p]` (legacy override) -> `roles[role(p)]` -> `default`. Roles resolve as
   `roles[r]` -> `phases[anchor(r)]` (explorer<-explore, writer<-apply, verifier<-verify) -> `default`,
   so an unmigrated per-phase config gives sensible role models with no edit. Rule 3 and
   `harness-judge` stay as is; ODD named reasons map to workers (Exploration -> explorer,
   Parallel writers / Context backstop -> writer, Independent verifier -> verifier).
   - Pros: one primary knob; zero-edit back-compat both directions; SDD route and this chain keep
     working byte-for-byte when only `phases` is set; slice 5 becomes "stop emitting phase agents +
     drop phase rows"; no change to `harness-judge` or Rule 3.
   - Cons: 12 Claude agent files / 13 OpenCode agents coexist until slice 5; precedence rules need
     careful spec + tests; models list in prose becomes two blocks (roles + legacy phases).
   - Effort: Medium-High.

### Recommendation

**Approach 3.** It delivers the ODD worker model now without touching the SDD contract the chain
depends on, and gives `models.phases` a defined meaning (legacy per-phase override) instead of a
hard break. Specific recommendations:

- **Read-only explorer** enforced by config, not only prose: Claude frontmatter tool allowlist
  (Read, Grep, Glob, plus Bash only if the user accepts the Bash write hole, see Q5); OpenCode
  `permission.edit: deny` (bash policy per Q5). Verifier: same restrictions plus permission to run
  tests (Bash). Writer: full tools, no delegation.
- **Worker bodies** (adapted, not copied from gentle-ai): short role contract; "you are a worker,
  the leader's routing, delegation, gate and preflight rules do not apply to you"; work only on the
  `feature.md` `T#`/`S#` ids or SDD phase cited in the handoff; never widen scope; return evidence.
  Needed on Claude because subagents still load `CLAUDE.md`.
- **OpenCode prompts**: role agents get a generated worker prompt file instead of
  `{file:./AGENTS.md}`; phase agents keep AGENTS.md in this slice (SDD executors still need the
  leader's phase rules until slice 5), see Q7.
- **No per-call model**: as today, the agent definition is the model gate for workers.
- Fix `internal/route/rules.go:79` with a word boundary (tiny, prevents `archon-explorer` -> explore misroute).

### Slice / PR Split (800-line budget, generated re-renders and SDD artifacts excluded)

Revised estimate is above the plan's 700-900 because of test weight in these packages:

| Slice | Contents | Est. authored lines (code + tests) |
|---|---|---|
| 3a odd-agents-config | `models.roles`, role vocabulary, precedence resolvers, Clone/HasAny, CLI `config get/set/list` keys, init `--model-<role>` flags, status display, route regex fix | 450-600 |
| 3b odd-agents-writers | Claude + OpenCode role worker emission (bodies, tool/permission restrictions, prompt files, provider block), template Phase Models -> Workers block + ODD table worker names, init/TUI save wiring, spec deltas for writers | 550-750 |
| 3c odd-agents-tui | Models tab role rows, legacy phase rows policy, applyToConfig, tests | 300-450 |

Total ~1300-1800. If the user prefers two slices, fold 3c into 3a (risk: 3a near 900-1000, over
budget) or ask for a one-time budget bump on 3b. Three slices is the safe default.

### Risks

- **Model-cost semantic change**: today each SDD phase has a hard per-phase model gate. Under ODD
  most work runs inline on the leader's model and delegated work runs on one of three role models,
  so a user who tuned e.g. a cheap `apply` and an expensive `design` loses that split on the ODD
  route (writer covers both). SDD route keeps per-phase models in Approach 3. Must be stated in
  docs/prose; cost may go up (leader does more) or down (fewer delegations).
- **Back-compat of `models.phases`**: existing configs (including the gitignored local
  `.archon/config.yaml`) must load and save byte-identically when roles are unset; the
  `ModelRef` scalar/mapping marshaling (`model.go:64-76`) must apply to roles too; the TUI
  "clearing deletes the entry" rule (`tui-model-picker` spec) must not delete legacy phase entries
  the user never touched. Anchor-phase fallback (writer<-apply) is a heuristic, not a migration.
- **Interaction with still-existing `archon-<phase>` agents**: the SDD route (Rule 3,
  `templates.go:205,221`) and `harness-judge` depend on them, and this chain runs under SDD.
  Any approach that stops emitting or renames them mid-chain breaks the chain's own execution.
  Old files are never pruned (`claude_mode.go:33-34`) and `archon update` never rewrites agents,
  so existing projects only get role workers after `archon init` or a TUI save. Under Approach 3,
  changing role models also changes derived phase models on the next write, which alters the
  per-phase hard gate for in-flight SDD changes; acceptable only if documented.
- **Workers still see leader prose**: Claude subagents load `CLAUDE.md` (observed in this run);
  OpenCode probably loads `AGENTS.md` as instructions for all agents. Removing `{file:./AGENTS.md}`
  may not fully isolate workers; worker bodies must explicitly scope out leader rules. Needs a
  design-phase check of OpenCode's instruction loading and Claude's subagent `tools`/`disallowedTools` support.
- **Read-only is leaky with Bash**: an explorer with Bash can still write files; strict read-only
  means dropping Bash (losing `git log`/`go list`) or accepting prose-only enforcement for Bash.
- **Name collision**: `archon-explorer` contains `archon-explore` (route regex `rules.go:79`).
- **Pinned specs/tests**: `opencode-phase-writers` pins the AGENTS.md prompt and fixed shape;
  `claude-phase-subagents` pins per-phase emission; large test files will need careful,
  additive edits to keep diffs reviewable.
- **Generated churn**: repo re-render of `CLAUDE.md`/`AGENTS.md` will also pull in the slice-2
  Feature Route (currently missing in this repo) and `opencode.json` (tracked) gains role agents;
  re-rendering mid-chain changes the leader prose this chain runs under.
- **Untrusted reference**: gentle-ai worker prompts must be adapted (no Engram, no RDD receipts,
  no license-bearing text).

### Open Questions

1. Approach: approve **Approach 3** (roles primary, `archon-<phase>` still emitted with models derived
   from roles until slice 5), or prefer Approach 1 (fully independent knobs) or 2 (hard replace now)?
2. Agent names: `archon-explorer`, `archon-writer`, `archon-verifier` for both harnesses?
3. Phase -> role mapping: explore -> explorer; propose, spec, design, tasks, apply, archive -> writer;
   verify, judge -> verifier. Acceptable?
4. Role fallback when `roles.<r>` is unset: use the anchor phase (explorer<-explore, writer<-apply,
   verifier<-verify) before `default`, or go straight to `default`?
5. Explorer read-only strictness: (a) no Bash at all (Read/Grep/Glob only), (b) Bash allowed with
   prose "no writes", or (c) Bash allowed but OpenCode `permission.bash: ask`? Same question for the
   verifier (it needs to run tests).
6. Writer authority on the feature route: may the writer create the work-unit commit for its task,
   or does only the leader commit?
7. OpenCode worker prompts: generated tracked files (e.g. `.opencode/archon/<role>.md` referenced via
   `{file:...}`) or inline strings in `opencode.json`? And should the 9 phase agents keep
   `{file:./AGENTS.md}` until slice 5 (recommended) or switch now?
8. TUI: show 3 role rows always and legacy phase rows (a) always, (b) only when configured, or
   (c) behind a toggle? (Leader row stays OpenCode-only; Claude's leader is the session model.)
9. CLI: add `--model-explorer/--model-writer/--model-verifier` and `models.roles.<role>` keys; keep
   per-phase flags silently, or print a deprecation hint?
10. Slice split: three slices (3a config/CLI, 3b writers/prose, 3c TUI; recommended) or two with a
    one-time budget bump?
11. Re-render this repo's `CLAUDE.md`/`AGENTS.md`/`opencode.json` in this slice (pulls in the
    missing slice-2 Feature Route and changes the prose this chain runs under), or defer to the
    end of the chain?

### Ready for Proposal

Yes, after the user answers Q1 (approach) and Q10 (split); the remaining questions can be settled
in propose/design with the recommended defaults.
