package tui

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/config"
	"github.com/archon-ai/archon/internal/initcmd"
	"github.com/archon-ai/archon/internal/opencode"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestNewModel(t *testing.T) {
	cfg := &config.Config{
		Agent: "opencode",
		Models: config.ModelConfig{
			Default: config.ModelRef{Model: "gpt-4"},
			Phases: map[string]config.ModelRef{
				"explore": {Model: "claude-sonnet-4"},
			},
		},
		MutationTesting: config.MutationTesting{
			Enabled:   true,
			Threshold: 0.75,
		},
	}
	m := NewModel(cfg, "/tmp/test")

	if m.config != cfg {
		t.Error("config should be set")
	}
	if m.projectDir != "/tmp/test" {
		t.Errorf("projectDir = %q, want %q", m.projectDir, "/tmp/test")
	}
	if m.activeTab != AgentTab {
		t.Errorf("activeTab = %d, want %d", m.activeTab, AgentTab)
	}
	if m.quitting {
		t.Error("quitting should be false")
	}
	if m.modelsTab.rows[0].ref.FullID() != "gpt-4" {
		t.Errorf("default model row ref = %q, want %q", m.modelsTab.rows[0].ref.FullID(), "gpt-4")
	}
	if !m.mutationTab.enabled {
		t.Error("mutation enabled should be true")
	}
	if m.mutationTab.threshold.Value != 75 {
		t.Errorf("mutation threshold = %d, want 75", m.mutationTab.threshold.Value)
	}
	if m.agentTab.selectedAgent != "opencode" {
		t.Errorf("agent = %q, want %q", m.agentTab.selectedAgent, "opencode")
	}
}

func TestModel_Init(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	cmd := m.Init()
	if cmd != nil {
		t.Error("Init() should return nil")
	}
}

func TestModel_Update_WindowSize(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	msg := tea.WindowSizeMsg{Width: 80, Height: 24}

	newModel, cmd := m.Update(msg)
	model := newModel.(Model)

	if model.width != 80 {
		t.Errorf("width = %d, want 80", model.width)
	}
	if model.height != 24 {
		t.Errorf("height = %d, want 24", model.height)
	}
	if cmd != nil {
		t.Error("Update(WindowSize) should return nil cmd")
	}
}

func TestModel_Update_TabNavigation(t *testing.T) {
	m := NewModel(&config.Config{}, "")

	// Test Tab key
	msg := tea.KeyMsg{Type: tea.KeyTab}
	newModel, _ := m.Update(msg)
	model := newModel.(Model)

	if model.activeTab != ModelsTab {
		t.Errorf("activeTab after Tab = %d, want %d", model.activeTab, ModelsTab)
	}

	// Test Shift+Tab key
	msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	newModel, _ = model.Update(msg)
	model = newModel.(Model)

	if model.activeTab != AgentTab {
		t.Errorf("activeTab after Shift+Tab = %d, want %d", model.activeTab, AgentTab)
	}
}

// TestModel_Update_ShiftTabWrapsFromAgent verifies that a single Shift+Tab
// from a freshly-constructed model (default AgentTab) wraps around to the
// last tab, SecurityTab (index 5; tabCount=6 after Impeccable+Graphify removal).
func TestModel_Update_ShiftTabWrapsFromAgent(t *testing.T) {
	m := NewModel(&config.Config{}, "")

	if m.activeTab != AgentTab {
		t.Fatalf("precondition failed: activeTab = %d, want %d", m.activeTab, AgentTab)
	}

	msg := tea.KeyMsg{Type: tea.KeyShiftTab}
	newModel, _ := m.Update(msg)
	model := newModel.(Model)

	if model.activeTab != SecurityTab {
		t.Errorf("activeTab after Shift+Tab from AgentTab = %d, want %d", model.activeTab, SecurityTab)
	}
}

func TestModel_Update_Quit(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}, Alt: false}

	newModel, cmd := m.Update(msg)
	model := newModel.(Model)

	if !model.quitting {
		t.Error("quitting should be true")
	}
	if cmd == nil {
		t.Error("Update(Quit) should return a cmd")
	}
}

func TestModel_Update_Save(t *testing.T) {
	cfg := &config.Config{
		HomeDir: t.TempDir(),
		Models: config.ModelConfig{
			Default: config.ModelRef{Model: "gpt-4"},
		},
	}
	m := NewModel(cfg, cfg.HomeDir)
	m.width = 80
	m.height = 24

	msg := tea.KeyMsg{Type: tea.KeyCtrlS}
	newModel, cmd := m.Update(msg)
	model := newModel.(Model)

	if cmd == nil {
		t.Error("Update(Save) should return a cmd")
	}

	// Execute the save command
	if cmd != nil {
		result := cmd()
		if result == nil {
			t.Error("save cmd should return a message")
		}
		if str, ok := result.(string); ok {
			if !strings.HasPrefix(str, "✓ Configuration saved") {
				t.Errorf("save result = %q, want %q", str, "✓ Configuration saved")
			}
		}
	}

	_ = model
}

func TestModel_View(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	view := m.View()
	if view != "Loading..." {
		t.Errorf("View() without size = %q, want %q", view, "Loading...")
	}

	// With size
	m.width = 80
	m.height = 24
	view = m.View()
	if view == "" {
		t.Error("View() should not be empty")
	}
	if view == "Loading..." {
		t.Error("View() should not be Loading... with size set")
	}
}

func TestModel_View_Quitting(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	m.quitting = true
	view := m.View()
	if view != "" {
		t.Errorf("View() when quitting = %q, want empty", view)
	}
}

func TestModel_renderTabs(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	m.width = 80
	rendered := m.renderTabs()
	if rendered == "" {
		t.Error("renderTabs() should not be empty")
	}
}

// TestModel_renderTabs_Order verifies the tab header renders the labels in
// the order Agent, Models, Judge, Mutation Testing, Playwright — i.e. that
// Agent is now the first tab. Robust to styling/ANSI: it only asserts the
// relative order of the substrings within the rendered string.
func TestModel_renderTabs_Order(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	m.width = 80
	rendered := m.renderTabs()

	labels := []string{"Agent", "Models", "Judge", "Mutation Testing", "Playwright", "Security"}
	lastIndex := -1
	for _, label := range labels {
		idx := strings.Index(rendered, label)
		if idx == -1 {
			t.Fatalf("renderTabs() output missing label %q; rendered:\n%s", label, rendered)
		}
		if idx <= lastIndex {
			t.Errorf("label %q at index %d is not after previous label (index %d); order broken; rendered:\n%s", label, idx, lastIndex, rendered)
		}
		lastIndex = idx
	}
}

func TestModel_renderTabContent(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	m.width = 80
	m.height = 24

	m.activeTab = ModelsTab
	content := m.renderTabContent()
	if content == "" {
		t.Error("renderTabContent() for ModelsTab should not be empty")
	}

	m.activeTab = MutationTab
	content = m.renderTabContent()
	if content == "" {
		t.Error("renderTabContent() for MutationTab should not be empty")
	}

	m.activeTab = AgentTab
	content = m.renderTabContent()
	if content == "" {
		t.Error("renderTabContent() for AgentTab should not be empty")
	}
}

func TestModel_renderHelp(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	help := m.renderHelp()
	if help == "" {
		t.Error("renderHelp() should not be empty")
	}
}

func TestModel_renderStatus(t *testing.T) {
	m := NewModel(&config.Config{}, "")
	m.statusMsg = "Test message"
	m.statusErr = false
	rendered := m.renderStatus()
	if rendered == "" {
		t.Error("renderStatus() should not be empty")
	}

	m.statusErr = true
	rendered = m.renderStatus()
	if rendered == "" {
		t.Error("renderStatus() with error should not be empty")
	}
}

func TestCheckTerminal(t *testing.T) {
	// In a test environment, stdin is typically not a terminal
	err := CheckTerminal()
	if err == nil {
		// This might pass in some environments, but typically fails in tests
		t.Log("CheckTerminal() passed — stdin is a terminal (unexpected in tests)")
	}
	// We don't assert failure because it depends on the test environment
}

func TestModelsTabState_ApplyToConfig(t *testing.T) {
	cfg := &config.Config{
		Models: config.ModelConfig{
			Default: config.ModelRef{Model: "gpt-4"},
			Phases: map[string]config.ModelRef{
				"explore": config.ParseModelRef("gpt-4o"),
				"propose": config.ParseModelRef("claude-opus-4-8"),
			},
		},
	}
	state := newModelsTabState(cfg, map[string]opencode.Provider{}, nil)

	// Set default via picker (direct ref mutation, as if user picked/free-formed)
	state.rows[0].ref = config.ParseModelRef("claude-sonnet-4")
	state.rows[0].changed = true

	// Find and set explore row
	for i, r := range state.rows {
		if r.phase == "explore" {
			state.rows[i].ref = config.ParseModelRef("gpt-4o")
			state.rows[i].changed = true
		}
		if r.phase == "propose" {
			// Clear propose → should be deleted
			state.rows[i].ref = config.ModelRef{}
			state.rows[i].changed = true
		}
	}

	outCfg := &config.Config{Models: config.ModelConfig{Phases: map[string]config.ModelRef{}}}
	state.applyToConfig(outCfg)

	if outCfg.Models.Default.FullID() != "claude-sonnet-4" {
		t.Errorf("default = %q, want %q", outCfg.Models.Default.FullID(), "claude-sonnet-4")
	}
	if outCfg.Models.Phases["explore"].FullID() != "gpt-4o" {
		t.Errorf("explore = %q, want %q", outCfg.Models.Phases["explore"].FullID(), "gpt-4o")
	}
	if _, exists := outCfg.Models.Phases["propose"]; exists {
		t.Error("propose should be deleted when empty")
	}
}

func TestMutationTabState_Toggle(t *testing.T) {
	state := newMutationTabState(config.MutationTesting{Enabled: false})

	if state.enabled {
		t.Error("enabled should be false")
	}

	state.update(tea.KeyMsg{Type: tea.KeyEnter})
	if !state.enabled {
		t.Error("enabled should be true after toggle")
	}
}

func TestMutationTabState_Slider(t *testing.T) {
	state := newMutationTabState(config.MutationTesting{Enabled: false, Threshold: 0.5})

	state.focused = 1
	state.update(tea.KeyMsg{Type: tea.KeyRight})
	if state.threshold.Value != 51 {
		t.Errorf("threshold = %d, want 51", state.threshold.Value)
	}

	state.update(tea.KeyMsg{Type: tea.KeyLeft})
	if state.threshold.Value != 50 {
		t.Errorf("threshold = %d, want 50", state.threshold.Value)
	}
}

func TestMutationTabState_ApplyToConfig(t *testing.T) {
	cfg := &config.Config{}
	state := newMutationTabState(config.MutationTesting{Enabled: true, Threshold: 0.75})
	state.enabled = false
	state.threshold.SetValue(25)

	state.applyToConfig(cfg)

	if cfg.MutationTesting.Enabled {
		t.Error("enabled should be false")
	}
	if cfg.MutationTesting.Threshold != 0.25 {
		t.Errorf("threshold = %f, want 0.25", cfg.MutationTesting.Threshold)
	}
}

func TestAgentTabState_Navigation(t *testing.T) {
	state := newAgentTabState("opencode")

	state.update(tea.KeyMsg{Type: tea.KeyDown})
	if state.focusedIndex != 0 {
		t.Errorf("focusedIndex = %d, want 0", state.focusedIndex)
	}

	state.update(tea.KeyMsg{Type: tea.KeyDown})
	if state.focusedIndex != 1 {
		t.Errorf("focusedIndex = %d, want 1", state.focusedIndex)
	}

	state.update(tea.KeyMsg{Type: tea.KeyUp})
	if state.focusedIndex != 0 {
		t.Errorf("focusedIndex = %d, want 0", state.focusedIndex)
	}
}

func TestAgentTabState_Select(t *testing.T) {
	state := newAgentTabState("opencode")

	state.focusedIndex = 1 // claude
	state.update(tea.KeyMsg{Type: tea.KeyEnter})

	if state.selectedAgent != "claude" {
		t.Errorf("selectedAgent = %q, want %q", state.selectedAgent, "claude")
	}
	if !state.confirmingInit {
		t.Error("confirmingInit should be true")
	}
}

func TestAgentTabState_ConfirmCancel(t *testing.T) {
	state := newAgentTabState("opencode")
	state.selectedAgent = "claude"
	state.confirmingInit = true

	state.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})

	if state.confirmingInit {
		t.Error("confirmingInit should be false after cancel")
	}
}

func TestAgentTabState_SetInitResult(t *testing.T) {
	state := newAgentTabState("opencode")
	state.setInitResult("Success", false)

	if state.initResult != "Success" {
		t.Errorf("initResult = %q, want %q", state.initResult, "Success")
	}
	if state.initError {
		t.Error("initError should be false")
	}

	state.setInitResult("Error", true)
	if !state.initError {
		t.Error("initError should be true")
	}
}

func TestSaveConfig_RegeneratesClaudeMD(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "claude",
		Version:    "1.0.0",
		SkillCount: 10,
	}
	m := NewModel(cfg, tmpDir)

	cmd := m.saveConfig()
	result := cmd()

	if err, ok := result.(error); ok {
		t.Fatalf("saveConfig() returned error: %v", err)
	}

	// Verify CLAUDE.md was created with gate sections
	claudeMD := filepath.Join(tmpDir, "CLAUDE.md")
	data, err := os.ReadFile(claudeMD)
	if err != nil {
		t.Fatalf("CLAUDE.md not created: %v", err)
	}

	content := string(data)
	requiredSections := []string{
		"SDD Session Preflight",
		"Vague Request Guard",
		"Human Review Gate",
		"standard default",
	}
	for _, section := range requiredSections {
		if !strings.Contains(content, section) {
			t.Errorf("CLAUDE.md missing section %q", section)
		}
	}
}

func TestSaveConfig_RegeneratesAgentsMD(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "opencode",
		Version:    "1.0.0",
		SkillCount: 10,
	}
	m := NewModel(cfg, tmpDir)

	cmd := m.saveConfig()
	result := cmd()

	if err, ok := result.(error); ok {
		t.Fatalf("saveConfig() returned error: %v", err)
	}

	// Verify AGENTS.md was created with gate sections
	agentsMD := filepath.Join(tmpDir, "AGENTS.md")
	data, err := os.ReadFile(agentsMD)
	if err != nil {
		t.Fatalf("AGENTS.md not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "SDD Session Preflight") {
		t.Error("AGENTS.md missing SDD Session Preflight section")
	}
	if !strings.Contains(content, "Human Review Gate") {
		t.Error("AGENTS.md missing Human Review Gate section")
	}
}

func TestSaveConfig_DoesNotWriteClaudeAgentsWithoutModels(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "claude",
		Version:    "1.0.0",
		SkillCount: 10,
	}
	m := NewModel(cfg, tmpDir)

	cmd := m.saveConfig()
	result := cmd()

	if err, ok := result.(error); ok {
		t.Fatalf("saveConfig() returned error: %v", err)
	}

	// No models are configured, so WriteClaudeAgents must be a no-op: no
	// .claude/agents/ directory at all. .claude/ itself (and .claude/hooks/)
	// IS expected to exist — hooks are tied to the claude agent selection,
	// not to model resolution, so WriteClaudeHooks always runs for agent
	// "claude" regardless of whether any phase model is set.
	agentsDir := filepath.Join(tmpDir, ".claude", "agents")
	if _, err := os.Stat(agentsDir); !os.IsNotExist(err) {
		t.Fatalf(".claude/agents/ should not be created when no models resolve (stat err = %v)", err)
	}
}

// TestSaveConfig_WritesClaudeHooks verifies the save path actually invokes
// WriteClaudeHooks for agent "claude" — the same unconditional, tied-to-
// agent-selection behavior as the CLI init path (internal/initcmd/init.go),
// not a separate opt-in the TUI could forget to wire up.
func TestSaveConfig_WritesClaudeHooks(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "claude",
		Version:    "1.0.0",
		SkillCount: 10,
	}
	m := NewModel(cfg, tmpDir)

	cmd := m.saveConfig()
	result := cmd()

	if err, ok := result.(error); ok {
		t.Fatalf("saveConfig() returned error: %v", err)
	}

	scriptPath := filepath.Join(tmpDir, ".claude", "hooks", "archon", "commit-attribution.sh")
	if _, err := os.Stat(scriptPath); err != nil {
		t.Fatalf("hook script not written: %v", err)
	}

	settingsData, err := os.ReadFile(filepath.Join(tmpDir, ".claude", "settings.json"))
	if err != nil {
		t.Fatalf("settings.json not written: %v", err)
	}
	if !strings.Contains(string(settingsData), "commit-attribution.sh") {
		t.Errorf("settings.json does not reference commit-attribution.sh: %s", settingsData)
	}
}

func TestSaveConfig_FailureDoesNotMutateInMemoryConfig(t *testing.T) {
	// Use a read-only directory so Save() will fail
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "opencode",
		Version:    "0.9.0",
		SkillCount: 5,
	}
	m := NewModel(cfg, tmpDir)
	m.width = 80
	m.height = 24

	// Set some tab values that would be applied
	m.modelsTab.rows[0].ref = config.ParseModelRef("gpt-4")
	m.modelsTab.rows[0].changed = true

	// Make the directory read-only so Save fails
	if err := os.Chmod(tmpDir, 0o555); err != nil {
		t.Fatalf("chmod failed: %v", err)
	}
	defer os.Chmod(tmpDir, 0o755) // restore for cleanup

	cmd := m.saveConfig()
	result := cmd()

	// Should return error
	if _, ok := result.(error); !ok {
		t.Fatalf("expected error, got: %v", result)
	}

	// Verify in-memory config was NOT mutated
	if m.config.Models.Default.FullID() != "" {
		t.Errorf("in-memory config was mutated: Models.Default = %q", m.config.Models.Default.FullID())
	}
	if m.config.Agent != "opencode" {
		t.Errorf("in-memory config was mutated: Agent = %q", m.config.Agent)
	}
}

func TestSaveConfig_RegenerateFailureKeepsOriginalConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "opencode",
		Version:    "0.9.0",
		SkillCount: 5,
	}
	m := NewModel(cfg, tmpDir)
	m.width = 80
	m.height = 24

	// First save succeeds
	cmd := m.saveConfig()
	result := cmd()
	if err, ok := result.(error); ok {
		t.Fatalf("first save failed: %v", err)
	}

	// Verify first save worked
	agentsMD := filepath.Join(tmpDir, "AGENTS.md")
	data, err := os.ReadFile(agentsMD)
	if err != nil {
		t.Fatalf("AGENTS.md not found: %v", err)
	}
	originalContent := string(data)

	// Make project dir read-only so regenerateTemplate fails
	if err := os.Chmod(tmpDir, 0o555); err != nil {
		t.Fatalf("chmod failed: %v", err)
	}
	defer os.Chmod(tmpDir, 0o755)

	// Try to save again (should fail at regenerateTemplate)
	cmd = m.saveConfig()
	result = cmd()
	if _, ok := result.(error); !ok {
		t.Fatalf("expected error on regenerate failure, got: %v", result)
	}

	// Verify original AGENTS.md is unchanged
	data, err = os.ReadFile(agentsMD)
	if err != nil {
		t.Fatalf("AGENTS.md missing: %v", err)
	}
	if string(data) != originalContent {
		t.Error("AGENTS.md was modified when regenerateTemplate failed")
	}

	// Verify in-memory config is unchanged
	if m.config.Version != "0.9.0" {
		t.Errorf("in-memory config was mutated: Version = %q", m.config.Version)
	}
}

func TestSaveConfig_UpdatesExistingTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tmpDir,
		Agent:      "opencode",
		Version:    "0.9.0",
		SkillCount: 5,
	}
	m := NewModel(cfg, tmpDir)

	// First save
	cmd := m.saveConfig()
	if result := cmd(); result != nil {
		if _, ok := result.(error); ok {
			t.Fatalf("first saveConfig() error: %v", result)
		}
	}

	// Update config
	cfg.Version = "1.0.0"
	cfg.SkillCount = 20

	// Second save
	cmd = m.saveConfig()
	if result := cmd(); result != nil {
		if _, ok := result.(error); ok {
			t.Fatalf("second saveConfig() error: %v", result)
		}
	}

	// Verify template was updated with new values
	agentsMD := filepath.Join(tmpDir, "AGENTS.md")
	data, err := os.ReadFile(agentsMD)
	if err != nil {
		t.Fatalf("AGENTS.md not found: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "1.0.0") {
		t.Error("AGENTS.md should contain updated version 1.0.0")
	}
	if !strings.Contains(content, "Skills: 20") {
		t.Error("AGENTS.md should contain updated skill count 20")
	}
}

// S7: the TUI save path must produce the same opencode.json agent.archon-leader
// as a direct initcmd merge with the same leader model, byte-for-byte.
func TestSaveConfig_OpencodeLeaderMatchesInitMerge(t *testing.T) {
	const leader = "anthropic/claude-sonnet-4-20250514"

	// TUI save path: drive saveConfig for an opencode project whose Models.Leader
	// is set, then read the resulting opencode.json.
	tuiDir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    tuiDir,
		Agent:      "opencode",
		Version:    "1.0.0",
		SkillCount: 10,
		Models:     config.ModelConfig{Leader: config.ParseModelRef(leader)},
	}
	m := NewModel(cfg, tuiDir)

	result := m.saveConfig()()
	if err, ok := result.(error); ok {
		t.Fatalf("saveConfig() returned error: %v", err)
	}

	tuiBytes, err := os.ReadFile(filepath.Join(tuiDir, "opencode.json"))
	if err != nil {
		t.Fatalf("TUI opencode.json not written: %v", err)
	}

	// Reference path: a direct merge with the same models config into a fresh dir.
	initDir := t.TempDir()
	if _, err := initcmd.MergeOpencodeAgent(initDir, config.ModelConfig{Leader: config.ParseModelRef(leader)}, io.Discard); err != nil {
		t.Fatalf("MergeOpencodeAgent() error = %v", err)
	}
	initBytes, err := os.ReadFile(filepath.Join(initDir, "opencode.json"))
	if err != nil {
		t.Fatalf("init opencode.json not written: %v", err)
	}

	if !bytes.Equal(tuiBytes, initBytes) {
		t.Errorf("TUI save != init merge:\nTUI:\n%s\ninit:\n%s", tuiBytes, initBytes)
	}
}

// TestModelsTab_LeaderWarningGuard verifies the leader row is present for opencode
// agents and absent for non-opencode agents. The per-row Validate advisory is
// dropped (D2); this test asserts leader-row presence/absence, not the ⚠ guard.
func TestModelsTab_LeaderWarningGuard(t *testing.T) {
	// opencode agent: leader row renders.
	cfg := &config.Config{Agent: "opencode", Models: config.ModelConfig{Leader: config.ParseModelRef("openai/gpt-4o")}}
	state := newModelsTabState(cfg, map[string]opencode.Provider{}, nil)
	view := state.view(80, 24)
	if !contains(view, "Leader") {
		t.Fatalf("leader row should render for opencode; view:\n%s", view)
	}
	// No per-row advisory ⚠ in the new picker (D2 drop).
	if contains(view, "⚠") {
		t.Errorf("new picker should not emit per-row ⚠ advisory; view:\n%s", view)
	}

	// Non-opencode agent: no leader row.
	cfg2 := &config.Config{Agent: "claude", Models: config.ModelConfig{Leader: config.ParseModelRef("openai/gpt-4o")}}
	state2 := newModelsTabState(cfg2, map[string]opencode.Provider{}, nil)
	view2 := state2.view(80, 24)
	if contains(view2, "Leader") {
		t.Errorf("leader row should NOT render for non-opencode; view:\n%s", view2)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TUI save renders the Workers block and emits worker agents like `archon init`.
func TestSaveConfig_WritesOpencodeWorkersAndBlock(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{
		HomeDir:    dir,
		Agent:      "opencode",
		Version:    "1.0.0",
		SkillCount: 10,
		Models: config.ModelConfig{
			Roles: map[string]config.ModelRef{"verifier": config.ParseModelRef("anthropic/claude-opus-4-8")},
		},
	}
	m := NewModel(cfg, dir)
	if result := m.saveConfig()(); result != nil {
		if err, ok := result.(error); ok {
			t.Fatalf("saveConfig() error: %v", err)
		}
	}

	raw, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("opencode.json not written: %v", err)
	}
	var doc struct {
		Agent map[string]map[string]any `json:"agent"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if got := doc.Agent["archon-verifier"]["model"]; got != "anthropic/claude-opus-4-8" {
		t.Errorf("archon-verifier model = %v", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "archon", "verifier.md")); err != nil {
		t.Errorf("verifier prompt file missing: %v", err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "`archon-verifier`): anthropic/claude-opus-4-8") {
		t.Errorf("AGENTS.md missing Workers line:\n%s", md)
	}
}

// A save without edits must not rewrite a canonical (config.Save-produced)
// config and must not introduce a roles key.
func TestSaveConfig_NoEditsIsByteIdentical(t *testing.T) {
	dir := t.TempDir()
	seed := &config.Config{
		HomeDir:         dir,
		Agent:           "claude",
		Version:         "1.0.0",
		SkillCount:      10,
		Judge:           config.Judge{Enabled: true},
		MutationTesting: config.MutationTesting{Threshold: 0.8},
		Security:        config.Security{Profile: "cli"},
		Models: config.ModelConfig{
			Default: config.ParseModelRef("anthropic/claude-sonnet-5"),
			Phases: map[string]config.ModelRef{
				"apply":  config.ParseModelRef("anthropic/claude-sonnet-5"),
				"design": {Model: "claude-opus-4-8", Effort: "high"}, // legacy bare alias
			},
		},
	}
	if err := seed.Save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".archon", "config.yaml")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	loaded := &config.Config{HomeDir: dir}
	if err := loaded.Load(os.DirFS(dir)); err != nil {
		t.Fatal(err)
	}
	m := NewModel(loaded, dir)
	if result := m.saveConfig()(); result != nil {
		if err, ok := result.(error); ok {
			t.Fatalf("saveConfig() error: %v", err)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("config changed on no-edit save:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if strings.Contains(string(after), "roles") {
		t.Error("roles key must not be written")
	}
}

func TestSaveConfig_KeepsAutonomySetMeanwhile(t *testing.T) {
	dir := t.TempDir()
	seed := &config.Config{HomeDir: dir, Agent: "claude"}
	if err := seed.Save(); err != nil {
		t.Fatal(err)
	}
	load := func() *config.Config {
		t.Helper()
		c := &config.Config{HomeDir: dir}
		if err := c.Load(os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
		return c
	}
	m := NewModel(load(), dir)

	want := config.Autonomy{Delivery: "commit", SDDApproval: "phase"}
	outside := load()
	outside.Autonomy = want
	if err := outside.Save(); err != nil {
		t.Fatal(err)
	}
	if err, ok := m.saveConfig()().(error); ok {
		t.Fatal(err)
	}
	if got := load().Autonomy; got != want {
		t.Errorf("the open TUI overwrote autonomy: %+v", got)
	}

	path := filepath.Join(dir, ".archon", "config.yaml")
	broken := []byte("autonomy: {delivry: commit}\n")
	if err := os.WriteFile(path, broken, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.saveConfig()().(error); !ok {
		t.Error("saved over a config that cannot be read")
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, broken) {
		t.Errorf("the unreadable config was replaced:\n%s", got)
	}
}

func TestSaveConfig_AnnouncesNewRulesOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("old rules\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewModel(&config.Config{HomeDir: dir, Agent: "claude"}, dir)
	if msg, _ := m.saveConfig()().(string); !strings.Contains(msg, "autonomy.delivery commit") {
		t.Errorf("no notice: %q", msg)
	}
	if msg, _ := m.saveConfig()().(string); msg != "✓ Configuration saved" {
		t.Errorf("second save: %q", msg)
	}
}

func TestSaveConfig_FailureAfterTheRulesStillAnnounces(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewModel(&config.Config{HomeDir: dir, Agent: "claude"}, dir)
	if err, ok := m.saveConfig()().(error); !ok || !strings.Contains(err.Error(), "autonomy.delivery commit") {
		t.Errorf("the notice was lost: %v", err)
	}
}

func TestAgentInit_AnnouncesAndFitsTheScreen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	m := NewModel(&config.Config{HomeDir: dir, Agent: "claude"}, dir)
	sized, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	m = sized.(Model)

	next, _ := m.Update(m.runAgentInit("claude", false)())
	view := next.(Model).View()
	if !strings.Contains(view, "autonomy.delivery") || !strings.Contains(view, "merging stays with") {
		t.Errorf("no notice after init:\n%s", view)
	}
	if h := lipgloss.Height(view); h > 30 {
		t.Errorf("the notice makes the view %d lines high:\n%s", h, view)
	}
	if w := lipgloss.Width(view); w > 80 {
		t.Errorf("the view is %d columns wide", w)
	}
}
