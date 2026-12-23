package config

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type MutationTesting struct {
	Enabled   bool    `yaml:"enabled"`
	Tool      string  `yaml:"tool,omitempty"`
	Threshold float64 `yaml:"threshold,omitempty"`
}

// Judge controls the judge phase: single focused review via archon-judge plus
// any enabled quality gates (mutation testing, Playwright E2E). When disabled,
// the orchestrator skips the entire judge phase and advances from verify
// straight to archive. Defaults to enabled when the section is absent.
type Judge struct {
	Enabled bool `yaml:"enabled"`
}

// Playwright controls generation and execution of Playwright end-to-end tests
// derived from Gherkin scenarios. When enabled, the harness generates Playwright
// specs from the feature files during the apply phase and runs them after the
// verify and judge phases.
type Playwright struct {
	Enabled bool   `yaml:"enabled"`
	TestDir string `yaml:"test_dir,omitempty"`
	BaseURL string `yaml:"base_url,omitempty"`
}

// Security controls the security-baseline opt-in gate. When enabled, the
// harness injects security-review hooks across the propose, spec, tasks,
// verify, and judge phases. Profiles are restricted to "cli" and "web".
// Defaults to disabled (Enabled:false) when the block is absent.
type Security struct {
	Enabled bool   `yaml:"enabled"`
	Profile string `yaml:"profile,omitempty"` // "cli" | "web"
}

// Autonomy sets how far the leader goes without asking. It can only choose among
// steps that can be undone: merging, releasing, deleting and changing permissions
// always need the user, so no value here grants them.
type Autonomy struct {
	Delivery    string `yaml:"delivery,omitempty"`     // "pr" (default) | "push" | "commit"
	SDDApproval string `yaml:"sdd_approval,omitempty"` // "plan" (default) | "phase"
}

// autonomyKeys lists the YAML keys of Autonomy; a new field needs its key here.
// checkAutonomyName also rejects them, and names close to them, at the top level,
// so a key cannot resemble the name of another section.
var autonomyKeys = []string{"delivery", "sdd_approval"}

// UnmarshalYAML rejects unknown keys: a typo such as "delivry: commit" would
// otherwise turn the restriction the user wrote into the default.
func (a *Autonomy) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: autonomy must be a mapping", n.Line)
	}
	for i := 0; i < len(n.Content); i += 2 {
		if k := n.Content[i]; !slices.Contains(autonomyKeys, k.Value) {
			return fmt.Errorf("line %d: unknown key %q in autonomy (supported: %s)", k.Line, k.Value, strings.Join(autonomyKeys, ", "))
		}
	}
	type plain Autonomy
	return n.Decode((*plain)(a))
}

// checkAutonomyName rejects top-level keys that look like a misspelled or
// misplaced autonomy section. YAML ignores unknown keys, so a restriction under
// "Autonomy:" or "autonomy.delivery:" would otherwise read as the default.
func checkAutonomyName(data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	top := doc.Content[0].Content
	for i := 0; i < len(top); i += 2 {
		k := top[i]
		if k.Value == "autonomy" {
			continue
		}
		name := strings.ToLower(k.Value)
		if strings.HasPrefix(name, "autonomy") || editDistance(name, "autonomy") <= 2 {
			return fmt.Errorf("line %d: unknown section %q; did you mean \"autonomy\"?", k.Line, k.Value)
		}
		for _, key := range autonomyKeys {
			if editDistance(name, key) <= 2 {
				return fmt.Errorf("line %d: unknown section %q; %s belongs inside the autonomy section", k.Line, k.Value, key)
			}
		}
	}
	return nil
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	row := make([]int, len(rb)+1)
	for j := range row {
		row[j] = j
	}
	for i, ca := range ra {
		diag := row[0]
		row[0] = i + 1
		for j, cb := range rb {
			cost := 1
			if ca == cb {
				cost = 0
			}
			diag, row[j+1] = row[j+1], min(row[j+1]+1, row[j]+1, diag+cost)
		}
	}
	return row[len(rb)]
}

// DeliveryModes and SDDApprovalModes list the valid values, default first and
// most cautious last.
var (
	DeliveryModes    = []string{"pr", "push", "commit"}
	SDDApprovalModes = []string{"plan", "phase"}
)

// EffectiveDelivery returns the mode in force: the default when unset, the most
// cautious one when the value is unknown.
func (a Autonomy) EffectiveDelivery() string { return effectiveMode(a.Delivery, DeliveryModes) }

// EffectiveSDDApproval returns "plan" when unset and "phase" when the value is
// unknown.
func (a Autonomy) EffectiveSDDApproval() string {
	return effectiveMode(a.SDDApproval, SDDApprovalModes)
}

func effectiveMode(v string, modes []string) string {
	switch {
	case v == "":
		return modes[0]
	case slices.Contains(modes, v):
		return v
	}
	return modes[len(modes)-1]
}

type SkillInventory struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Source  string `yaml:"source"`
}

type Config struct {
	Version         string          `yaml:"harness_version"`
	Agent           string          `yaml:"agent"`
	SkillCount      int             `yaml:"skill_count"`
	CreatedAt       time.Time       `yaml:"created_at"`
	MutationTesting MutationTesting `yaml:"mutation_testing"`
	Judge           Judge           `yaml:"judge"`
	Playwright      Playwright      `yaml:"playwright"`
	Security        Security        `yaml:"security"`
	Autonomy        Autonomy        `yaml:"autonomy,omitempty"`
	Models          ModelConfig     `yaml:"models,omitempty"`
	// Review is the additive ODD review section. It is kept as a raw node so
	// config load/save round-trips it verbatim; internal/review validates it.
	Review         *yaml.Node       `yaml:"review,omitempty"`
	SkillInventory []SkillInventory `yaml:"skill_inventory"`
	HomeDir        string           `yaml:"-"`
}

func (c *Config) configPath() string {
	return filepath.Join(c.HomeDir, ".archon", "config.yaml")
}

func (c *Config) Load(fsys fs.FS) error {
	data, err := fs.ReadFile(fsys, ".archon/config.yaml")
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	// The judge phase runs by default; an absent judge section means "enabled".
	// Pre-seed the default so unmarshal only overrides it when the YAML sets it
	// explicitly (e.g. `judge: {enabled: false}`).
	c.Judge.Enabled = true

	if err := yaml.Unmarshal(data, c); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	if err := checkAutonomyName(data); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}

	// yaml.v3 decodes into a *yaml.Node field as an empty node; take the real
	// node from a value-typed decode so the section round-trips verbatim.
	var raw struct {
		Review yaml.Node `yaml:"review"`
	}
	c.Review = nil
	if err := yaml.Unmarshal(data, &raw); err == nil && raw.Review.Kind != 0 {
		c.Review = &raw.Review
	}

	return nil
}

// Clone returns a deep copy of the Config: maps and slices are copied so the
// clone shares no mutable state with the original. It is a hand-rolled,
// field-by-field copy.
//
// IMPORTANT: every new Config field MUST be added here. A field that is added to
// the struct but not copied below is silently dropped on every `archon update`
// (which clones the loaded config before patching it). The round-trip test in
// config_test.go (TestConfig_CloneRoundtrip) fails loudly if a field is missed.
func (c *Config) Clone() *Config {
	clone := &Config{
		Version:         c.Version,
		Agent:           c.Agent,
		SkillCount:      c.SkillCount,
		CreatedAt:       c.CreatedAt,
		HomeDir:         c.HomeDir,
		MutationTesting: c.MutationTesting,
		Judge:           c.Judge,
		Playwright:      c.Playwright,
		Security:        c.Security,
		Autonomy:        c.Autonomy,
		Models:          ModelConfig{Default: c.Models.Default, Leader: c.Models.Leader, Phases: make(map[string]ModelRef, len(c.Models.Phases))},
		SkillInventory:  make([]SkillInventory, len(c.SkillInventory)),
	}
	for k, v := range c.Models.Phases {
		clone.Models.Phases[k] = v
	}
	if c.Models.Roles != nil {
		clone.Models.Roles = make(map[string]ModelRef, len(c.Models.Roles))
		for k, v := range c.Models.Roles {
			clone.Models.Roles[k] = v
		}
	}
	copy(clone.SkillInventory, c.SkillInventory)
	clone.Review = cloneNode(c.Review)
	return clone
}

func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	c := *n
	if n.Content != nil {
		c.Content = make([]*yaml.Node, len(n.Content))
		for i, ch := range n.Content {
			c.Content[i] = cloneNode(ch)
		}
	}
	if n.Alias != nil {
		c.Alias = cloneNode(n.Alias)
	}
	return &c
}

func (c *Config) Save() error {
	path := c.configPath()
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temp config: %w", err)
	}

	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename config: %w", err)
	}

	return nil
}
