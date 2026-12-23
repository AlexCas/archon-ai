# Archon AI — Harness for Spec-Driven Development

**One command. Zero manual config.**

`archon init` scaffolds the complete SDD workflow (Spec → Hard Spec → Gherkin → TDD → Judge) into any project. It auto-detects your AI agent, installs 25 skills, and writes the orchestrator instructions so you can run `sdd-explore`, `sdd-apply`, and `archon review` without touching a single config file.

---

## Quick path

```bash
# Install with Homebrew (macOS/Linux)
brew install alexcas/archon-ai/archon

# Or with Scoop (Windows)
scoop bucket add archon https://github.com/AlexCas/scoop-bucket
scoop install archon

# Or with Go
go install github.com/archon-ai/archon/cmd/archon@latest

# Initialize in your project
archon init

# Configure everything interactively (recommended)
archon tui

# Verify
archon status
```

> **Tip:** `archon tui` is the easiest way to configure the harness — models,
> mutation testing, Playwright, and the agent — and it can even initialize a
> blank project for you. See [`tui` — Interactive Configuration](#tui--interactive-configuration-recommended).

## Install

### Homebrew (macOS/Linux)

```bash
brew tap alexcas/archon-ai
brew install archon
```

### Scoop (Windows)

```bash
scoop bucket add archon https://github.com/AlexCas/scoop-bucket
scoop install archon
```

### Go

```bash
go install github.com/archon-ai/archon/cmd/archon@latest
```

### Update

```bash
# Homebrew
brew upgrade archon

# Scoop
scoop update archon

# Go
go install github.com/archon-ai/archon/cmd/archon@latest
```

## Commands

| Command | Purpose |
|---------|---------|
| `archon init` | Scaffold SDD skills, orchestrator instructions, and config in the current project |
| `archon update` | Refresh installed skills and generated project files, keeping your config and edits |
| `archon review` | Review a change: risk tier from the diff, one or four review lenses, and a verdict computed in code |
| `archon close` | Check that a change is finished, write its report and archive it |
| `archon status` | Show current harness status (agent, version, skills) |
| `archon tui` | Interactive terminal UI for configuration |
| `archon config` | Get/set/list config values (`archon config set`, `get`, `list`) |
| `archon rollback` | Remove all files created by `archon init` |
| `archon version` | Print version |

### `init` — Scaffold SDD

```bash
archon init
```

What it does:
1. Detects your AI agent (Claude, OpenCode, etc.) — and **creates the agent folder if it doesn't exist yet**, so you can bootstrap a blank project
2. Extracts 25 embedded skills into `~/.config/<agent>/skills/`
3. Creates `.archon/config.yaml` with harness metadata
4. Writes `CLAUDE.md` or `AGENTS.md` with orchestrator instructions
5. Creates `openspec/` directory structure

If a `CLAUDE.md`/`AGENTS.md` already exists, init **asks before replacing it** and aborts if you decline (use `--force` to replace without prompting).

**Flags:**

```bash
archon init --agent claude          # Override auto-detection (creates the folder if missing)
archon init --playwright            # Enable Playwright web E2E generation + execution
archon init --force                 # Replace an existing orchestrator file without prompting
archon init --dry-run               # Show what would happen without doing it
archon init --model claude-sonnet-4-6  # Default AI model for all SDD phases
```

> Prefer the interactive route? `archon tui` exposes all of these settings
> (and can run `init` for you) — see below.

### `update` — Refresh Skills and Project Files

```bash
archon update
```

Upgrades the installed skills to the version embedded in your current `archon` binary,
**without** resetting your config. It compares the
embedded skills against what's installed and classifies each as **added**, **changed**,
or **orphaned** (installed but no longer shipped). Your `models`, `playwright`,
`mutation_testing`, `judge`, `created_at`, and `agent` settings are preserved — only
`harness_version`, `skill_count`, and `skill_inventory` are updated. When there's no
gap, it reports "already up to date" and writes nothing.

It also refreshes the files archon generates in the project:

- **`CLAUDE.md`/`AGENTS.md`**, only if you have not edited it. The file ends with an
  `archon:generated` marker that detects edits. An edited file, or one written before the
  marker existed, is kept and reported; `--template` replaces it after saving a backup.
- **Claude**: `.claude/agents/archon-*.md` and `.claude/hooks/archon/` are rewritten, and the
  hooks are merged into `.claude/settings.json`. Your own agents and settings are kept.
- **OpenCode**: `.opencode/archon/*.md` is rewritten, and archon agents missing from
  `opencode.json` are added. Existing entries are never changed.

> **Machine-wide scope:** skills live in a shared directory
> (`~/.config/opencode/skills/`) that projects symlink into. Refreshing it affects
> **every** project linked to that directory. `archon update` always prints the scope so
> you know what's impacted.

**Flags:**

```bash
archon update --check    # Report what would change without writing anything
archon update --template # Replace CLAUDE.md/AGENTS.md even if edited (saves a backup)
archon update --prune    # Also remove orphaned skills (kept by default)
archon update --agent claude  # Override the agent recorded in config
```

If a project's skills were installed as **real directories** instead of symlinks
(copy-mode, e.g. on systems without symlink support), `archon update` refreshes the
shared directory but **does not** re-link that project. It emits a warning telling you to
re-run `archon init` in that project to refresh its own copy.

### `review` — Check a Change Before Closing It

`archon review` freezes the current change (commits and uncommitted files), classifies its
risk from the paths and added lines, and plans the review: none for `passive`, one lens for
`medium`, four for `high`. Workers return findings as JSON; archon computes the verdict, and
any later edit invalidates it.

```bash
archon review assess --change login-fix     # Risk tier and planned lenses (read-only)
archon review start --change login-fix      # Bind a review record to the current candidate
archon review prompt --change login-fix --lens R1               # Text to hand to the reviewer
archon review record --change login-fix --lens R1 --findings -  # Store its JSON findings
archon review verify --change login-fix     # Exit 0 only for a pass on the unchanged candidate
archon review summary --change login-fix    # Counts for the archived change folder
```

A failed review allows one `correct`. After a second failure only you can continue, with
`archon review start --change login-fix --restart`. An optional `review:` section in
`.archon/config.yaml` can add risk patterns, never remove them. Records are local files in
`.archon/reviews/`: they catch accidental, hallucinated and replayed passes, not a
determined agent working in the session.

### `close` — Finish and Archive a Change

`archon close` ends a change that has a `feature.md`. It refuses to close, and lists every reason
at once, when a task is unfinished, a requirement has no task, a recorded commit is not on the
branch, the Result is incomplete, or a required review has not passed.

```bash
archon close --change login-fix --check    # What is still missing? Writes nothing
archon close --change login-fix            # Write report.md, archive the folder and stage it
```

`report.md` says what changed, why, what was tested and what was not, with the review outcome,
the commits and the files. It is also the body of the pull request. The command never commits.
When a review failed twice or cannot run, only your decision closes the change, and `--decision`
records it in your words. SDD changes, which have a `state.yaml`, keep using `sdd-archive`.

### `tui` — Interactive Configuration (recommended)

```bash
archon tui
```

The fastest way to configure the harness — no hand-editing YAML. `archon tui` can
even **initialize a project from scratch**: if no `.archon/config.yaml` exists yet,
open the **Agent** tab and pick your agent; it creates the agent folder, `.archon/`,
and the orchestrator file for you.

Move between tabs with `Tab` / `Shift+Tab`, edit a tab, then press `Ctrl+S` to save.
Saving also regenerates `CLAUDE.md`/`AGENTS.md` so the orchestrator instructions stay
in sync with your config.

#### Sections

The TUI opens on the **Agent** tab. Tabs, in order: **Agent · Models · Judge ·
Mutation Testing · Playwright · Security**.

**🤖 Agent** — Choose the AI agent (`opencode`, `claude`, `codex`, `agents`) and
run/re-run initialization. Selecting an agent creates its folder if missing; if an
orchestrator file already exists, the TUI asks before replacing it.

**🧠 Models** — Set the default (and optional leader) model plus an optional override
per SDD phase (explore, propose, spec, design, tasks, apply, verify, **judge**,
archive). Each row is a structured `provider/model` reference with an optional
reasoning **effort** (`default`, `low`, `medium`, `high`) for reasoning-capable models.
- Providers and models are sourced from your opencode catalog; pick a provider, then a
  model, then an effort — or drop into free-form entry to type any `provider/model`
  string. A live search filter narrows long model lists as you type.
- Empty phase fields inherit the default model.

**⚖️ Judge** — Toggle the single-review judge gate that runs after `verify`.

**🧬 Mutation Testing** — Toggle mutation testing on/off and set the kill-rate
threshold with the slider. When enabled, the **judge** phase runs mutation testing
as a quality gate (must meet the threshold to pass).

**🎭 Playwright** — Toggle Playwright web E2E testing, and set the test directory and
base URL. When enabled on a web project, the harness generates Playwright specs from
your Gherkin scenarios and runs them after the **verify** and **judge** phases.

**🛡️ Security** — Toggle the opt-in security baseline and pick a profile (`cli` or
`web`). When enabled, the security baseline is woven into the SDD phases.

#### Key bindings

| Key | Action |
|-----|--------|
| `Tab` / `Shift+Tab` | Next / previous section |
| `↑` / `↓` | Move between fields / list entries |
| `←` / `→` | Adjust the slider (Mutation Testing) |
| `Enter` / `Space` | Open a picker, confirm a choice, or toggle a switch |
| `Ctrl+S` | Save (regenerates the orchestrator file) |
| `Ctrl+Q` | Quit |

### `rollback` — Clean Removal

```bash
archon rollback
```

Removes all files created by `archon init` (`.archon/`, orchestrator instructions, project-local skill directories). Safe to run anytime — it tracks every created path.

```bash
archon rollback --dry-run  # Show what would be removed
```

## SDD Workflow

After running `archon init`, your project is ready for the full SDD cycle:

```
explore → propose → spec → design → tasks → apply → verify → judge → archive
```

### Control Gates

On the SDD route, the orchestrator instructions (`CLAUDE.md`) enforce three control gates:

1. **SDD Session Preflight** — Applies a default pace, PR strategy and review budget, and asks only when the change does not fit them
2. **Vague Request Guard** — Prevents vague requests like "add auth" from being delegated without clarification
3. **Human Review Gate** — Shows you the complete plan and asks for one approval before anything is implemented

### Autonomy

Archon works from your request to an open pull request without asking for permission. It stops
only for decisions that are yours: scope, merging or releasing, anything that cannot be undone,
permissions and security, a review that failed twice, and the plan on the SDD route. Two keys
adjust this:

| Key | Values |
|---|---|
| `autonomy.delivery` | `pr` (default): push the branch and open the pull request. `push`: push only. `commit`: stop at local commits. |
| `autonomy.sdd_approval` | `plan` (default): one approval of the whole plan. `phase`: a pause after every planning phase. |

```bash
archon config set autonomy.delivery commit
```

The file must be committed for a restriction to reach other clones and cloud sessions: without
it, the defaults apply. Archon rejects a misspelled section or key instead of
ignoring it.

No value lets Archon merge. Projects created before this policy waited for you before every push:
after `archon update` they push and open pull requests too, unless you set
`autonomy.delivery commit`.

### Strict TDD Mode

If your project has a test runner (`go test`, `pytest`, `jest`, etc.), the harness detects it and activates Strict TDD Mode. Tests must be written before implementation during the `sdd-apply` phase.

## Configuration

Edit it the easy way with [`archon tui`](#tui--interactive-configuration-recommended),
or by hand. `.archon/config.yaml` (auto-generated):

```yaml
harness_version: "0.9.0"
agent: claude
skill_count: 25
created_at: "2026-06-11T00:00:00Z"
mutation_testing:
  enabled: false
  threshold: 0.80
judge:
  enabled: true          # run the single-review judge gate after verify
playwright:
  enabled: false         # generate + run Playwright E2E from Gherkin (web projects)
  test_dir: e2e
  base_url: http://localhost:3000
security:
  enabled: false         # weave the opt-in security baseline into the SDD phases
  profile: cli           # "cli" | "web"
autonomy:                # optional; these are the defaults
  delivery: pr           # "pr" | "push" | "commit"
  sdd_approval: plan     # "plan" | "phase"
models:
  default:               # structured provider/model with optional reasoning effort
    provider: anthropic
    model: claude-sonnet-4-6
  phases:
    explore:  { provider: anthropic, model: claude-opus-4-8 }
    propose:  { provider: anthropic, model: claude-opus-4-8 }
    spec:     { provider: anthropic, model: claude-sonnet-4-6 }
    design:   { provider: anthropic, model: claude-opus-4-8 }
    tasks:    { provider: anthropic, model: claude-sonnet-4-6 }
    apply:    { provider: anthropic, model: claude-sonnet-5 }
    verify:   { provider: anthropic, model: claude-opus-4-8 }
    judge:    { provider: anthropic, model: claude-sonnet-4-6 }
    archive:  { provider: anthropic, model: claude-haiku-4-5 }
skill_inventory:
  - name: sdd-init
    version: "1.0"
    source: embedded
  # ... 24 more
```

You can also set individual values from the CLI, e.g.
`archon config set playwright.enabled true` or `archon config set models.default claude-opus-4-8`,
and inspect the model configuration with `archon config list`.

## Architecture

```
archon CLI → cobra root
  ├── internal/initcmd (orchestrator + per-phase subagents)
  ├── internal/agent (detect: scan .opencode/, .claude/, etc.)
  ├── internal/scaffold (embed.FS → skill directories)
  ├── internal/config (read/write .archon/config.yaml)
  ├── internal/models (structured provider/model refs)
  ├── internal/opencode (read the opencode model catalog cache)
  ├── internal/status (harness status reporting)
  ├── internal/version (build version)
  └── internal/tui (interactive terminal UI)
```

## Requirements

- Go 1.25+ (for building from source)
- macOS or Linux (Windows support planned)
- Terminal with color support (for TUI)

## Checklist

- [ ] `brew install archon` or `go install` works
- [ ] `archon init` scaffolds skills without errors
- [ ] `archon status` shows agent and version
- [ ] `archon tui` launches and saves config
- [ ] `archon rollback` removes all created files

## Next step

Read the orchestrator instructions in your project: `cat CLAUDE.md` or `cat AGENTS.md`. Then run:

```bash
archon tui
```

Configure your models and start the SDD workflow.

---

**License**: MIT
**Repository**: https://github.com/AlexCas/archon-ai
