package initcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"

	"github.com/archon-ai/archon/internal/config"
	"github.com/archon-ai/archon/internal/version"
)

// harnessFile is one generated file whose content on disk is out of date.
type harnessFile struct {
	Rel  string // slash-separated, relative to the project
	Data []byte
	Mode fs.FileMode
}

// harnessPlan is what `archon update` would do to the generated project files.
type harnessPlan struct {
	Files          []harnessFile
	TemplateKept   string // customized orchestrator file left alone
	TemplateBackup string // existing file to copy here before replacing it
}

// planHarness compares the files archon generates for cfg.Agent with the ones
// in projectDir. It never writes to projectDir: agents and hooks are rendered by
// the same writers init uses, into a temporary staging directory.
func planHarness(projectDir string, cfg *config.Config, skillCount int, replaceTemplate bool) (*harnessPlan, error) {
	plan := &harnessPlan{}
	if err := plan.addTemplate(projectDir, cfg, skillCount, replaceTemplate); err != nil {
		return nil, err
	}

	stage, err := os.MkdirTemp("", "archon-update-")
	if err != nil {
		return nil, fmt.Errorf("create staging dir: %w", err)
	}
	defer os.RemoveAll(stage)

	switch cfg.Agent {
	case "claude":
		err = plan.addClaude(projectDir, stage, cfg.Models)
	case "opencode":
		err = plan.addOpencode(projectDir, stage, cfg.Models)
	}
	if err != nil {
		return nil, err
	}
	return plan, nil
}

// addTemplate plans the orchestrator file. Only a file that still matches its
// generated marker is refreshed; an edited one, or one written before the marker
// existed, is kept unless replace is set, which backs it up first.
func (p *harnessPlan) addTemplate(projectDir string, cfg *config.Config, skillCount int, replace bool) error {
	path := templateFilePath(projectDir, cfg.Agent)
	name := filepath.Base(path)

	render := RenderAgentsMD
	if cfg.Agent == "claude" {
		render = RenderClaudeMD
	}
	content, err := render(TemplateData{
		ProjectName:    filepath.Base(projectDir),
		Agent:          cfg.Agent,
		HarnessVersion: version.Version,
		SkillCount:     skillCount,
		PhaseModels:    config.ResolvePhaseModels(cfg.Models),
		RoleModels:     config.ResolveRoleModels(cfg.Models),
	})
	if err != nil {
		return fmt.Errorf("render %s: %w", name, err)
	}

	existing, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", name, err)
	case normalizeNewlines(string(existing)) == content:
		return nil
	case isPristineTemplate(existing):
	case !replace:
		p.TemplateKept = name
		return nil
	default:
		if p.TemplateBackup, err = freeBackupName(projectDir, name); err != nil {
			return err
		}
	}
	p.Files = append(p.Files, harnessFile{Rel: name, Data: []byte(content), Mode: 0o644})
	return nil
}

// freeBackupName returns the first of name.bak, name.bak1, ... that is unused.
func freeBackupName(projectDir, name string) (string, error) {
	candidate := name + ".bak"
	for i := 1; ; i++ {
		_, err := os.Lstat(filepath.Join(projectDir, candidate))
		if errors.Is(err, fs.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("check backup %s: %w", candidate, err)
		}
		candidate = fmt.Sprintf("%s.bak%d", name, i)
	}
}

// addClaude plans the archon-owned agent files, hook scripts and the hook
// registration merged into the user's settings.json.
func (p *harnessPlan) addClaude(projectDir, stage string, models config.ModelConfig) error {
	const settingsRel = ".claude/settings.json"
	settings, err := readOptional(filepath.Join(projectDir, settingsRel))
	if err != nil {
		return err
	}
	if settings != nil {
		if err := writeFileAtomicDir(filepath.Join(stage, settingsRel), settings); err != nil {
			return fmt.Errorf("stage settings.json: %w", err)
		}
	}
	if _, err := writeClaudeAgents(stage, models, io.Discard); err != nil {
		return err
	}
	if _, err := writeClaudeHooks(stage, io.Discard); err != nil {
		return err
	}
	return p.addStaged(projectDir, stage, func(rel string, have, want []byte) bool {
		if rel == settingsRel {
			return sameJSON(have, want)
		}
		return bytes.Equal(have, want)
	})
}

// addOpencode plans the archon-owned worker prompts and any archon agent or
// provider missing from opencode.json. That file is hand-editable, so existing
// entries are never changed.
func (p *harnessPlan) addOpencode(projectDir, stage string, models config.ModelConfig) error {
	const rel = "opencode.json"
	written, err := mergeOpencodeAgent(stage, models, io.Discard)
	if err != nil || written == "" {
		return err
	}
	existing, err := readOptional(filepath.Join(projectDir, rel))
	if err != nil {
		return err
	}
	if existing != nil {
		generated, err := os.ReadFile(written)
		if err != nil {
			return fmt.Errorf("read staged %s: %w", rel, err)
		}
		merged, err := addMissingEntries(existing, generated)
		if err != nil {
			return fmt.Errorf("merge %s: %w", rel, err)
		}
		if err := os.WriteFile(written, merged, 0o644); err != nil {
			return fmt.Errorf("stage %s: %w", rel, err)
		}
	}
	return p.addStaged(projectDir, stage, func(_ string, have, want []byte) bool {
		return bytes.Equal(have, want)
	})
}

// addStaged plans every staged file that is absent or different in projectDir.
func (p *harnessPlan) addStaged(projectDir, stage string, same func(rel string, have, want []byte) bool) error {
	return filepath.WalkDir(stage, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(stage, path)
		if err != nil {
			return err
		}
		want, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		have, err := readOptional(filepath.Join(projectDir, rel))
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if have != nil && same(slashRel, have, want) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		p.Files = append(p.Files, harnessFile{Rel: slashRel, Data: want, Mode: info.Mode().Perm()})
		return nil
	})
}

// apply writes the planned files, backing up the orchestrator file first.
func (p *harnessPlan) apply(projectDir string) error {
	for i, f := range p.Files {
		path := filepath.Join(projectDir, filepath.FromSlash(f.Rel))
		if i == 0 && p.TemplateBackup != "" {
			old, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("back up %s: %w", f.Rel, err)
			}
			if err := writeFileAtomic(filepath.Join(projectDir, p.TemplateBackup), old); err != nil {
				return fmt.Errorf("back up %s: %w", f.Rel, err)
			}
		}
		if err := writeFileAtomicDir(path, f.Data); err != nil {
			return fmt.Errorf("write %s: %w", f.Rel, err)
		}
		if err := os.Chmod(path, f.Mode); err != nil {
			return fmt.Errorf("set mode of %s: %w", f.Rel, err)
		}
	}
	return nil
}

func (p *harnessPlan) names() []string {
	var names []string
	for _, f := range p.Files {
		names = append(names, f.Rel)
	}
	return names
}

// addMissingEntries copies into existing the agent and provider entries that
// only generated has. It returns existing untouched when nothing is missing.
func addMissingEntries(existing, generated []byte) ([]byte, error) {
	var doc, gen map[string]any
	if err := json.Unmarshal(existing, &doc); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(generated, &gen); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	changed := false
	for _, key := range []string{"agent", "provider"} {
		want, _ := gen[key].(map[string]any)
		have, ok := doc[key].(map[string]any)
		if !ok {
			if doc[key] != nil {
				return nil, fmt.Errorf("%q is not an object", key)
			}
			have = map[string]any{}
		}
		for name, entry := range want {
			if _, exists := have[name]; !exists {
				have[name] = entry
				doc[key] = have
				changed = true
			}
		}
	}
	if !changed {
		return existing, nil
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// readOptional reads path, returning nil data when it does not exist.
func readOptional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if data == nil {
		data = []byte{}
	}
	return data, nil
}

func sameJSON(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// countEmbeddedSkills counts the skills scaffold.Extract would extract.
func countEmbeddedSkills(embeddedFS fs.FS) (int, error) {
	matches, err := fs.Glob(embeddedFS, "*/SKILL.md")
	if err != nil {
		return 0, fmt.Errorf("count embedded skills: %w", err)
	}
	return len(matches), nil
}
