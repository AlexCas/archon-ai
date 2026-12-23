package initcmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/archon-ai/archon/internal/config"
	"github.com/archon-ai/archon/internal/scaffold"
	"github.com/archon-ai/archon/internal/version"
)

// UpdateOptions configures a single `archon update` invocation.
type UpdateOptions struct {
	HomeDir    string
	ProjectDir string
	// Agent overrides the agent resolved from the existing config. Empty means
	// "use whatever the config already records".
	Agent string
	// Check requests a dry run: classify and report the gap, write nothing.
	Check bool
	// Prune removes orphaned skills (installed but no longer embedded) from the
	// machine-wide global dir and the project link.
	Prune bool
	// Template replaces the orchestrator file even when it was customized or
	// predates the generated marker, after saving a backup next to it.
	Template   bool
	EmbeddedFS fs.FS
}

// UpdateResult reports what `Update` found and did. It always carries the gap
// classification and the machine-wide global skills dir so the caller can
// surface scope; Wrote and Pruned reflect whether the filesystem changed.
type UpdateResult struct {
	GapReport       scaffold.GapReport
	GlobalSkillsDir string
	// CopyMode is true when the project's installed skills are real directories
	// rather than symlinks. In that case the global dir is still refreshed but
	// the project is NOT re-linked, and CopyModeWarning explains why.
	CopyMode        bool
	CopyModeWarning string
	// Wrote is true when skills were re-extracted/relinked and config was saved.
	Wrote bool
	// UpToDate is true when there were no gaps and nothing was written.
	UpToDate bool
	// Pruned lists orphaned skills removed (only when Prune is set).
	Pruned []string
	// HarnessFiles lists the generated files (relative to the project) that were
	// stale: rewritten by a normal run, only reported under Check.
	HarnessFiles []string
	// TemplateKept names an outdated orchestrator file left alone because it was
	// customized or predates the generated marker.
	TemplateKept string
	// TemplateBackup names the backup taken before Template replaced the file.
	TemplateBackup string
	// AutonomyNotice announces the autonomy defaults when the refresh brings
	// them to the project; empty when there is nothing to announce.
	AutonomyNotice string
}

// Update refreshes installed skills from the embedded set and the files archon
// generates in the project (orchestrator file, Claude agents and hooks, OpenCode
// workers) without discarding user edits: a customized orchestrator file is kept
// unless Template is set. It never resets user config. It preserves models,
// playwright, mutation_testing, judge, created_at, and agent; only
// harness_version, skill_count, and skill_inventory may change.
func Update(opts UpdateOptions) (_ *UpdateResult, err error) {
	if opts.HomeDir == "" {
		return nil, fmt.Errorf("home directory is required")
	}
	if opts.ProjectDir == "" {
		return nil, fmt.Errorf("project directory is required")
	}
	if opts.EmbeddedFS == nil {
		return nil, fmt.Errorf("embedded filesystem is required")
	}

	// Scenario: "Update before init reports an actionable error" — a missing
	// config must yield an actionable error and write nothing.
	cfg := &config.Config{HomeDir: opts.ProjectDir}
	if err := cfg.Load(os.DirFS(opts.ProjectDir)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no archon configuration found in %s; run 'archon init' first", opts.ProjectDir)
		}
		return nil, fmt.Errorf("load config: %w", err)
	}

	agentName := cfg.Agent
	if opts.Agent != "" {
		if !knownAgent(opts.Agent) {
			return nil, fmt.Errorf("unknown agent %q (valid: opencode, claude, agents, codex)", opts.Agent)
		}
		agentName = opts.Agent
	}
	if agentName == "" {
		return nil, fmt.Errorf("config does not record an agent; run 'archon init' first")
	}

	globalSkillsDir := filepath.Join(opts.HomeDir, ".config", "opencode", "skills")
	projectSkillsDir := resolveProjectSkillsDir(opts.ProjectDir, agentName)

	report, err := scaffold.ClassifyGaps(opts.EmbeddedFS, globalSkillsDir)
	if err != nil {
		return nil, fmt.Errorf("classify gaps: %w", err)
	}

	result := &UpdateResult{
		GapReport:       report,
		GlobalSkillsDir: globalSkillsDir,
	}

	// Scenario: "Copy-mode install warns without re-linking" — if the project
	// link is a real directory (not a symlink), the project keeps its own copy
	// and must update itself; we never re-link over a real directory.
	if cm, warn := detectCopyMode(projectSkillsDir); cm {
		result.CopyMode = true
		result.CopyModeWarning = warn
	}

	// Generated project files. A copy-mode project updates itself through init,
	// and an --agent override names an agent whose files config does not describe,
	// so both skip this step. Planning first means a malformed settings.json or
	// opencode.json fails before anything is written.
	plan := &harnessPlan{}
	if !result.CopyMode && agentName == cfg.Agent {
		skillCount, err := countEmbeddedSkills(opts.EmbeddedFS)
		if err != nil {
			return nil, err
		}
		plan, err = planHarness(opts.ProjectDir, cfg, skillCount, opts.Template)
		if err != nil {
			return nil, fmt.Errorf("plan generated files: %w", err)
		}
	}
	result.HarnessFiles = plan.names()
	result.TemplateKept = plan.TemplateKept
	result.TemplateBackup = plan.TemplateBackup
	templatePath := templateFilePath(opts.ProjectDir, agentName)
	if slices.Contains(result.HarnessFiles, filepath.Base(templatePath)) && !HasAutonomyRules(templatePath) {
		result.AutonomyNotice = AutonomyNotice(cfg.Autonomy, opts.Check)
		defer func() { err = KeepNotice(err, templatePath, result.AutonomyNotice) }()
	}

	// Scenario: "No gaps reports already up to date" — nothing to do, write nothing.
	if len(report.Added) == 0 && len(report.Changed) == 0 && len(report.Orphaned) == 0 && len(plan.Files) == 0 {
		result.UpToDate = true
		return result, nil
	}

	// Scenario: "Check reports the diff without writing" — report and return,
	// no filesystem mutation.
	if opts.Check {
		return result, nil
	}

	// Refresh the machine-wide global dir. For copy-mode projects we still
	// refresh the global dir but do NOT relink the project (createSymlinks would
	// overwrite the real directory), so the warning stands on its own.
	if result.CopyMode {
		if _, err := scaffold.Extract(opts.EmbeddedFS, globalSkillsDir); err != nil {
			return nil, fmt.Errorf("extract skills: %w", err)
		}
	} else {
		res, err := refreshSkills(opts.HomeDir, opts.ProjectDir, agentName, opts.EmbeddedFS)
		if err != nil {
			return nil, err
		}
		if err := plan.apply(opts.ProjectDir); err != nil {
			return nil, err
		}
		// Config preservation (spec requirement): clone the loaded config and
		// patch ONLY Version, SkillCount, SkillInventory. models, playwright,
		// mutation_testing, judge, created_at, agent and the user's additive
		// review: section ride through untouched.
		next := cfg.Clone()
		next.Version = version.Version
		next.SkillCount = len(res.Extracted)
		next.SkillInventory = res.Inventory
		next.HomeDir = opts.ProjectDir
		if err := next.Save(); err != nil {
			return nil, fmt.Errorf("save config: %w", err)
		}
		result.Wrote = true
	}

	// Scenario: "Prune removes orphaned skills" / "Orphans are kept without
	// prune" — orphans are only removed when --prune is set.
	if opts.Prune {
		for _, orphan := range report.Orphaned {
			globalPath := filepath.Join(globalSkillsDir, orphan.Name)
			if err := os.RemoveAll(globalPath); err != nil {
				return nil, fmt.Errorf("prune orphan %s: %w", orphan.Name, err)
			}
			// In copy-mode the project owns a real (non-symlink) copy of its
			// skills, and update promised not to touch it. Removing the project
			// path here would delete that real orphan copy, so we only prune the
			// global orphan and leave the project alone. In the normal (symlink)
			// case we also remove the project link so it stops pointing at a
			// pruned global skill.
			if !result.CopyMode {
				projectPath := filepath.Join(projectSkillsDir, orphan.Name)
				if err := os.RemoveAll(projectPath); err != nil {
					return nil, fmt.Errorf("prune orphan link %s: %w", orphan.Name, err)
				}
			}
			result.Pruned = append(result.Pruned, orphan.Name)
		}
		result.Wrote = true
	}

	return result, nil
}

// detectCopyMode reports whether the project's installed skills are real
// directories rather than symlinks. It scans every installed skill entry and
// treats the project as copy-mode if any entry is a real directory (not a
// symlink), since init links each skill individually and a copy-mode install
// materializes them all as real directories.
func detectCopyMode(projectSkillsDir string) (bool, string) {
	entries, err := os.ReadDir(projectSkillsDir)
	if err != nil {
		return false, ""
	}

	for _, e := range entries {
		link := filepath.Join(projectSkillsDir, e.Name())
		info, err := os.Lstat(link)
		if err != nil {
			continue
		}
		// A symlink is the expected (linked) install; skip it.
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		// A real directory containing a SKILL.md is a copy-mode install.
		if info.IsDir() {
			if _, statErr := os.Stat(filepath.Join(link, "SKILL.md")); statErr == nil {
				return true, "this project's skills are installed as real directories (copy-mode), not symlinks; " +
					"the machine-wide skills were refreshed but this project was NOT re-linked — " +
					"re-run 'archon init' here to refresh the project's own copy"
			}
		}
	}

	return false, ""
}
