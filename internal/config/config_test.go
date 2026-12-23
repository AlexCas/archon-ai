package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"gopkg.in/yaml.v3"
)

func TestConfig_Load(t *testing.T) {
	tests := []struct {
		name    string
		fs      fstest.MapFS
		want    Config
		wantErr bool
	}{
		{
			name: "valid config",
			fs: fstest.MapFS{
				".archon/config.yaml": &fstest.MapFile{
					Data: []byte(`harness_version: "1.0.0"
agent: opencode
skill_count: 23
created_at: 2026-06-10T00:00:00Z
mutation_testing:
  enabled: true
  tool: gremlins
  threshold: 0.80
models:
  default: claude-sonnet-4
  phases:
    apply: gpt-4o
skill_inventory:
  - name: sdd-init
    version: "2.0"
    source: embedded
`),
				},
			},
			want: Config{
				Version:    "1.0.0",
				Agent:      "opencode",
				SkillCount: 23,
				CreatedAt:  time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
				MutationTesting: MutationTesting{
					Enabled:   true,
					Tool:      "gremlins",
					Threshold: 0.80,
				},
				// S1c-1: flat-string scalars decode to ModelRef{Model: value}
				Models: ModelConfig{
					Default: ModelRef{Model: "claude-sonnet-4"},
					Phases:  map[string]ModelRef{"apply": {Model: "gpt-4o"}},
				},
				SkillInventory: []SkillInventory{
					{Name: "sdd-init", Version: "2.0", Source: "embedded"},
				},
			},
			wantErr: false,
		},
		{
			// S1c-1: mapping-form fixture decodes to structured ModelRef
			name: "mapping-form model ref",
			fs: fstest.MapFS{
				".archon/config.yaml": &fstest.MapFile{
					Data: []byte(`harness_version: "1.0.0"
agent: opencode
models:
  default:
    provider: opencode
    model: deepseek-v4-pro
`),
				},
			},
			want: Config{
				Version: "1.0.0",
				Agent:   "opencode",
				Models: ModelConfig{
					Default: ModelRef{Provider: "opencode", Model: "deepseek-v4-pro"},
				},
			},
			wantErr: false,
		},
		{
			name: "minimal config",
			fs: fstest.MapFS{
				".archon/config.yaml": &fstest.MapFile{
					Data: []byte(`harness_version: "1.0.0"
agent: claude
`),
				},
			},
			want: Config{
				Version: "1.0.0",
				Agent:   "claude",
			},
			wantErr: false,
		},
		{
			name:    "missing config",
			fs:      fstest.MapFS{},
			want:    Config{},
			wantErr: true,
		},
		{
			name: "invalid yaml",
			fs: fstest.MapFS{
				".archon/config.yaml": &fstest.MapFile{
					Data: []byte(`invalid: yaml: content: [`),
				},
			},
			want:    Config{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Config
			err := got.Load(tt.fs)

			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if got.Version != tt.want.Version {
					t.Errorf("Version = %v, want %v", got.Version, tt.want.Version)
				}
				if got.Agent != tt.want.Agent {
					t.Errorf("Agent = %v, want %v", got.Agent, tt.want.Agent)
				}
				if got.SkillCount != tt.want.SkillCount {
					t.Errorf("SkillCount = %v, want %v", got.SkillCount, tt.want.SkillCount)
				}
				if !got.CreatedAt.Equal(tt.want.CreatedAt) {
					t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, tt.want.CreatedAt)
				}
				if got.MutationTesting.Enabled != tt.want.MutationTesting.Enabled {
					t.Errorf("MutationTesting.Enabled = %v, want %v", got.MutationTesting.Enabled, tt.want.MutationTesting.Enabled)
				}
				if got.MutationTesting.Tool != tt.want.MutationTesting.Tool {
					t.Errorf("MutationTesting.Tool = %v, want %v", got.MutationTesting.Tool, tt.want.MutationTesting.Tool)
				}
				if got.MutationTesting.Threshold != tt.want.MutationTesting.Threshold {
					t.Errorf("MutationTesting.Threshold = %v, want %v", got.MutationTesting.Threshold, tt.want.MutationTesting.Threshold)
				}
				if got.Models.Default != tt.want.Models.Default {
					t.Errorf("Models.Default = %+v, want %+v", got.Models.Default, tt.want.Models.Default)
				}
				if len(got.Models.Phases) != len(tt.want.Models.Phases) {
					t.Errorf("Models.Phases length = %d, want %d", len(got.Models.Phases), len(tt.want.Models.Phases))
				} else {
					for k, v := range tt.want.Models.Phases {
						if got.Models.Phases[k] != v {
							t.Errorf("Models.Phases[%q] = %+v, want %+v", k, got.Models.Phases[k], v)
						}
					}
				}
			}
		})
	}
}

func TestConfig_Save(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := &Config{
		Version:    "1.0.0",
		Agent:      "opencode",
		SkillCount: 23,
		CreatedAt:  time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		MutationTesting: MutationTesting{
			Enabled:   true,
			Tool:      "gremlins",
			Threshold: 0.80,
		},
		SkillInventory: []SkillInventory{
			{Name: "sdd-init", Version: "2.0", Source: "embedded"},
		},
		HomeDir: tmpDir,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	var loaded Config
	if err := loaded.Load(fstest.MapFS{}); err == nil {
		t.Error("Load() should fail with empty FS")
	}

	loaded.HomeDir = tmpDir
	mapFS := fstest.MapFS{}
	if err := loaded.Load(mapFS); err != nil {
		t.Logf("Note: Load from MapFS after Save requires actual file system")
	}
}

// TestConfig_CloneRoundtrip builds a fully-populated Config with every field set
// to a non-zero value, clones it, and asserts the clone is a deep-equal but
// independent copy. It fails loudly if a new Config field is added without being
// copied in Clone (the clone would then differ from the original via DeepEqual).
func TestConfig_CloneRoundtrip(t *testing.T) {
	// S1c-3: Default/Leader/Phases use ModelRef values
	original := &Config{
		Version:    "1.2.3",
		Agent:      "claude",
		SkillCount: 24,
		CreatedAt:  time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC),
		MutationTesting: MutationTesting{
			Enabled:   true,
			Tool:      "gremlins",
			Threshold: 0.85,
		},
		Playwright: Playwright{
			Enabled: true,
			TestDir: "e2e",
			BaseURL: "http://localhost:3000",
		},
		Security: Security{
			Enabled: true,
			Profile: "web",
		},
		Autonomy: Autonomy{Delivery: "push", SDDApproval: "phase"},
		Models: ModelConfig{
			Default: ModelRef{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
			Leader:  ModelRef{Provider: "anthropic", Model: "claude-opus-4-8"},
			Phases: map[string]ModelRef{
				"apply":  {Provider: "ollama", Model: "llama3", BaseURL: "http://localhost:11434/v1"},
				"verify": {Model: "claude-haiku-4-5"},
				"judge":  {Model: "claude-opus-4-8"},
			},
		},
		SkillInventory: []SkillInventory{
			{Name: "sdd-init", Version: "2.0", Source: "embedded"},
		},
		HomeDir: "/tmp/project",
		Review:  &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"},
	}

	clone := original.Clone()

	// Deep equality: every field must be copied. A field added to Config but not
	// to Clone would show up here as a difference.
	if !reflect.DeepEqual(clone, original) {
		t.Fatalf("Clone() is not deep-equal to original.\n got: %+v\nwant: %+v", clone, original)
	}

	// Distinct pointer.
	if clone == original {
		t.Fatal("Clone() returned the same pointer as the original")
	}

	// S1c-3: Independent maps — mutating the clone must not affect the original.
	clone.Models.Phases["apply"] = ModelRef{Model: "MUTATED"}
	if original.Models.Phases["apply"] == (ModelRef{Model: "MUTATED"}) {
		t.Error("mutating clone.Models.Phases affected the original (shared map)")
	}

	// Independent slices: mutating the clone must not affect the original.
	clone.SkillInventory[0].Version = "MUTATED"
	if original.SkillInventory[0].Version == "MUTATED" {
		t.Error("mutating clone.SkillInventory affected the original (shared slice)")
	}
}

func TestConfig_Roundtrip(t *testing.T) {
	tmpDir := t.TempDir()

	// S1c-4: Default/Leader/Phases use ModelRef values
	original := &Config{
		Version:    "1.0.0",
		Agent:      "opencode",
		SkillCount: 23,
		CreatedAt:  time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		MutationTesting: MutationTesting{
			Enabled:   true,
			Tool:      "gremlins",
			Threshold: 0.80,
		},
		Models: ModelConfig{
			Default: ModelRef{Provider: "anthropic", Model: "claude-opus-4-8"},
			Leader:  ModelRef{Provider: "anthropic", Model: "claude-sonnet-4-20250514"},
			Phases:  map[string]ModelRef{"apply": {Provider: "openai", Model: "claude-sonnet-4-6"}},
		},
		SkillInventory: []SkillInventory{
			{Name: "sdd-init", Version: "2.0", Source: "embedded"},
			{Name: "sdd-propose", Version: "1.5", Source: "embedded"},
		},
		HomeDir: tmpDir,
	}

	if err := original.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Load from the real file Save() wrote, so this exercises the actual
	// serialize -> reload path (not an empty in-memory FS).
	loaded := &Config{HomeDir: tmpDir}
	if err := loaded.Load(os.DirFS(tmpDir)); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.Version != original.Version {
		t.Errorf("Version = %v, want %v", loaded.Version, original.Version)
	}
	if loaded.Agent != original.Agent {
		t.Errorf("Agent = %v, want %v", loaded.Agent, original.Agent)
	}
	if loaded.SkillCount != original.SkillCount {
		t.Errorf("SkillCount = %v, want %v", loaded.SkillCount, original.SkillCount)
	}
	// S1c-4: ModelRef is a comparable value type — direct comparison works.
	if loaded.Models.Leader != original.Models.Leader {
		t.Errorf("Models.Leader = %+v, want %+v", loaded.Models.Leader, original.Models.Leader)
	}
	if loaded.Models.Default != original.Models.Default {
		t.Errorf("Models.Default = %+v, want %+v", loaded.Models.Default, original.Models.Default)
	}
}

// TestConfig_FlatStringRoundtripByteIdentical asserts that a legacy flat-string
// models block loads and re-marshals with its models: block byte-identical. (S1c-2, M4)
func TestConfig_FlatStringRoundtripByteIdentical(t *testing.T) {
	// The legacy flat fixture as it would appear in config.yaml
	modelsBlock := "models:\n  default: claude-sonnet-4\n  phases:\n    apply: gpt-4o\n"
	fullYAML := "harness_version: 1.0.0\nagent: opencode\n" + modelsBlock

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".archon", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(configPath, []byte(fullYAML), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := &Config{HomeDir: tmpDir}
	if err := cfg.Load(os.DirFS(tmpDir)); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Marshal just the models block to compare
	got, err := yaml.Marshal(cfg.Models)
	if err != nil {
		t.Fatalf("yaml.Marshal(models) error = %v", err)
	}

	// The expected models block (without the "models:" wrapper key, just the value)
	// yaml.Marshal of ModelConfig should produce: default: claude-sonnet-4\nphases:\n    apply: gpt-4o\n
	wantModels := "default: claude-sonnet-4\nphases:\n    apply: gpt-4o\n"
	gotStr := string(got)
	if gotStr != wantModels {
		t.Errorf("models block round-trip mismatch:\n got: %q\nwant: %q", gotStr, wantModels)
	}

	// Assert empty-leader config does NOT produce a leader: key
	if strings.Contains(gotStr, "leader:") {
		t.Error("models block contains unexpected 'leader:' key for empty leader")
	}

	// Assert a config with NO models key saves without inventing a models: block
	minimalYAML := "harness_version: 1.0.0\nagent: opencode\n"
	if err := os.WriteFile(configPath, []byte(minimalYAML), 0o644); err != nil {
		t.Fatalf("WriteFile minimal: %v", err)
	}
	var minCfg Config
	minCfg.HomeDir = tmpDir
	if err := minCfg.Load(os.DirFS(tmpDir)); err != nil {
		t.Fatalf("Load() minimal error = %v", err)
	}
	// Save and re-read; models block must not appear
	if err := minCfg.Save(); err != nil {
		t.Fatalf("Save() minimal error = %v", err)
	}
	savedBytes, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(savedBytes), "models:") {
		t.Errorf("saved minimal config contains unexpected 'models:' block:\n%s", savedBytes)
	}
}

// TestSecurity_DefaultOff asserts that loading a config with no security block
// yields Security{Enabled:false, Profile:""} — the zero value, default-off.
func TestSecurity_DefaultOff(t *testing.T) {
	fs := fstest.MapFS{
		".archon/config.yaml": &fstest.MapFile{
			Data: []byte("harness_version: \"1.0.0\"\nagent: claude\n"),
		},
	}
	var cfg Config
	if err := cfg.Load(fs); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Security.Enabled {
		t.Error("Security.Enabled = true; want false when block is absent")
	}
	if cfg.Security.Profile != "" {
		t.Errorf("Security.Profile = %q; want empty when block is absent", cfg.Security.Profile)
	}
}

// TestConfig_SlashedScalarRoundtripByteIdentical asserts that a legacy
// provider-qualified scalar (the documented `provider/model` form, e.g. the
// --leader flag) re-marshals as the SAME one-line scalar, not a mapping — so an
// existing config that used provider/model strings is not churned on save. (M4,
// judge issue 1)
func TestConfig_SlashedScalarRoundtripByteIdentical(t *testing.T) {
	// leader uses the documented provider/model scalar; a phase too
	modelsBlock := "default: claude-sonnet-4\nleader: anthropic/claude-sonnet-4-20250514\nphases:\n    apply: opencode/deepseek-v4-pro\n"

	var mc ModelConfig
	if err := yaml.Unmarshal([]byte(modelsBlock), &mc); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	// Sanity: the slashed scalar split into provider + model
	if mc.Leader.Provider != "anthropic" || mc.Leader.Model != "claude-sonnet-4-20250514" {
		t.Fatalf("leader split wrong: %+v", mc.Leader)
	}

	got, err := yaml.Marshal(mc)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != modelsBlock {
		t.Errorf("slashed-scalar round-trip mismatch:\n got: %q\nwant: %q", string(got), modelsBlock)
	}
	// Explicitly assert no value churned into a mapping
	if strings.Contains(string(got), "provider:") {
		t.Errorf("a scalar value was rewritten as a mapping:\n%s", got)
	}
}

func TestPhaseOnlyConfigByteIdentical(t *testing.T) {
	want, err := os.ReadFile("testdata/phase_only.yaml") // captured from master before roles existed
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".archon"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".archon", "config.yaml"), want, 0o644); err != nil {
		t.Fatal(err)
	}
	c := &Config{HomeDir: dir}
	if err := c.Load(os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(c.configPath())
	if string(got) != string(want) {
		t.Fatalf("phase-only config changed:\n%s", got)
	}
	if strings.Contains(string(got), "roles") {
		t.Error("roles key emitted for empty Roles")
	}
}

func TestRolesRoundTrip(t *testing.T) {
	in := "models:\n    roles:\n        writer: opus\n        verifier:\n            provider: anthropic\n            model: claude-opus-5\n            effort: high\n    phases:\n        apply: anthropic/claude-sonnet-4-6\n"
	var c Config
	if err := yaml.Unmarshal([]byte(in), &c); err != nil {
		t.Fatal(err)
	}
	if c.Models.Roles["writer"] != (ModelRef{Model: "opus"}) {
		t.Fatalf("writer = %+v", c.Models.Roles["writer"])
	}
	if c.Models.Phases["apply"].FullID() != "anthropic/claude-sonnet-4-6" || len(c.Models.Phases) != 1 {
		t.Fatalf("phases rewritten: %+v", c.Models.Phases)
	}
	out, err := yaml.Marshal(&c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "writer: opus\n") {
		t.Errorf("scalar not preserved:\n%s", out)
	}
	var again Config
	if err := yaml.Unmarshal(out, &again); err != nil || !reflect.DeepEqual(again.Models, c.Models) {
		t.Errorf("round trip mismatch: %v", err)
	}
}

func TestCloneRoles(t *testing.T) {
	orig := &Config{Models: ModelConfig{Roles: map[string]ModelRef{"writer": {Provider: "a", Model: "b", Effort: "high", BaseURL: "http://x"}}}}
	cl := orig.Clone()
	if !reflect.DeepEqual(cl.Models.Roles, orig.Models.Roles) {
		t.Fatal("clone differs")
	}
	cl.Models.Roles["writer"] = ModelRef{Model: "changed"}
	if orig.Models.Roles["writer"].Model != "b" {
		t.Error("clone shares Roles backing map")
	}
	if (&Config{}).Clone().Models.Roles != nil {
		t.Error("nil Roles must stay nil")
	}
}

func TestConfig_ReviewNodeRoundtrip(t *testing.T) {
	src := "harness_version: x\nreview:\n    # keep me\n    add:\n        data:\n            paths: [billing/**]\n"
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".archon"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".archon", "config.yaml"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &Config{HomeDir: dir}
	if err := c.Load(os.DirFS(dir)); err != nil || c.Review == nil {
		t.Fatalf("load: %v %v", err, c.Review)
	}
	cl := c.Clone()
	if cl.Review == c.Review || !reflect.DeepEqual(cl.Review, c.Review) {
		t.Fatal("Clone must deep-copy the review node")
	}
	cl.Review.Content[1].Content[0].Value = "MUTATED"
	if c.Review.Content[1].Content[0].Value == "MUTATED" {
		t.Fatal("clone shares the node")
	}
	cl = c.Clone()
	if err := cl.Save(); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(filepath.Join(dir, ".archon", "config.yaml"))
	if !strings.Contains(string(out), "# keep me") || !strings.Contains(string(out), "billing/**") {
		t.Errorf("review not preserved verbatim:\n%s", out)
	}
	bare := &Config{HomeDir: t.TempDir(), Version: "v"}
	if err := bare.Clone().Save(); err != nil {
		t.Fatal(err)
	}
	out, _ = os.ReadFile(filepath.Join(bare.HomeDir, ".archon", "config.yaml"))
	if strings.Contains(string(out), "review") {
		t.Errorf("absent section must stay absent:\n%s", out)
	}
}
