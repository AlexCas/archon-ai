package tui

import (
	"testing"

	"github.com/archon-ai/archon/internal/config"
)

func rowLabels(st *modelsTabState) []string {
	out := make([]string, len(st.rows))
	for i, r := range st.rows {
		out[i] = r.label
	}
	return out
}

func rowByLabel(t *testing.T, st *modelsTabState, label string) int {
	t.Helper()
	for i, r := range st.rows {
		if r.label == label {
			return i
		}
	}
	t.Fatalf("no row %q in %v", label, rowLabels(st))
	return -1
}

func TestModelsTab_ThreeRoleRowsAlwaysShown(t *testing.T) {
	st := newModelsTabState(&config.Config{Agent: "claude"}, nil, nil)
	want := []string{"Default", "explorer", "writer", "verifier"}
	got := rowLabels(&st)
	if len(got) != len(want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows = %v, want %v", got, want)
		}
	}
	for _, r := range st.rows[1:] {
		if r.kind != rowRole {
			t.Errorf("row %s kind = %v, want rowRole", r.label, r.kind)
		}
	}
}

func TestModelsTab_RolePickWritesRoleOnly(t *testing.T) {
	cfg := &config.Config{Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{"apply": config.ParseModelRef("openai/gpt-4o")},
	}}
	st := newModelsTabState(cfg, nil, nil)
	i := rowByLabel(t, &st, "writer")
	st.rows[i].ref = config.ParseModelRef("anthropic/claude-sonnet-5")
	st.rows[i].changed = true

	out := cfg.Clone()
	st.applyToConfig(out)
	if got := out.Models.Roles["writer"].FullID(); got != "anthropic/claude-sonnet-5" {
		t.Errorf("writer = %q", got)
	}
	if got := out.Models.Phases["apply"].FullID(); got != "openai/gpt-4o" {
		t.Errorf("phase apply changed to %q", got)
	}
	if len(out.Models.Roles) != 1 {
		t.Errorf("roles = %v, want only writer", out.Models.Roles)
	}
}

func TestModelsTab_ClearedRoleDeletesKey(t *testing.T) {
	cfg := &config.Config{Models: config.ModelConfig{
		Roles: map[string]config.ModelRef{
			"verifier": config.ParseModelRef("anthropic/claude-opus-4-8"),
			"writer":   config.ParseModelRef("anthropic/claude-sonnet-5"),
		},
	}}
	st := newModelsTabState(cfg, nil, nil)
	i := rowByLabel(t, &st, "verifier")
	st.rows[i].ref = config.ModelRef{}
	st.rows[i].changed = true

	out := cfg.Clone()
	st.applyToConfig(out)
	if _, ok := out.Models.Roles["verifier"]; ok {
		t.Error("verifier key should be deleted")
	}
	if _, ok := out.Models.Roles["writer"]; !ok {
		t.Error("untouched writer must survive")
	}
}

func TestModelsTab_ConfiguredPhasesShowAfterRoles(t *testing.T) {
	cfg := &config.Config{Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{
			"judge":  config.ParseModelRef("openai/gpt-4o"),
			"design": {BaseURL: "http://localhost:1234/v1"},
			"spec":   {Effort: "high"}, // effort-only: not "configured"
		},
	}}
	st := newModelsTabState(cfg, nil, nil)
	got := rowLabels(&st)
	want := []string{"Default", "explorer", "writer", "verifier", "design", "judge"}
	if len(got) != len(want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows = %v, want %v", got, want)
		}
	}
}

func TestModelsTab_PhaseFreeConfigShowsNoPhaseRows(t *testing.T) {
	st := newModelsTabState(&config.Config{}, nil, nil)
	for _, r := range st.rows {
		if r.kind == rowPhase {
			t.Errorf("unexpected phase row %s", r.label)
		}
	}
}

func TestModelsTab_HiddenPhaseNeverWrittenOrDeleted(t *testing.T) {
	cfg := &config.Config{Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{"spec": {Effort: "high"}},
	}}
	st := newModelsTabState(cfg, nil, nil)
	i := rowByLabel(t, &st, "explorer")
	st.rows[i].ref = config.ParseModelRef("openai/gpt-4o")
	st.rows[i].changed = true

	out := cfg.Clone()
	st.applyToConfig(out)
	if got := out.Models.Phases["spec"]; got.Effort != "high" {
		t.Errorf("hidden effort-only spec entry lost: %+v", got)
	}
	if _, ok := out.Models.Phases["explore"]; ok {
		t.Error("hidden explore phase must not be written")
	}
	if len(out.Models.Phases) != 1 {
		t.Errorf("phases = %v", out.Models.Phases)
	}
}

func TestModelsTab_UntouchedLegacyBareAliasPreserved(t *testing.T) {
	legacy := config.ModelRef{Model: "claude-opus-4-8", Effort: "high"} // Provider empty
	cfg := &config.Config{Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{"design": legacy},
		Roles:  map[string]config.ModelRef{"writer": {Effort: "low"}},
	}}
	st := newModelsTabState(cfg, nil, nil)
	out := &config.Config{}
	st.applyToConfig(out)
	if out.Models.Phases["design"] != legacy {
		t.Errorf("design = %+v, want %+v", out.Models.Phases["design"], legacy)
	}
	if out.Models.Roles["writer"] != (config.ModelRef{Effort: "low"}) {
		t.Errorf("effort-only role entry not preserved: %+v", out.Models.Roles["writer"])
	}
}

func TestModelsTab_UntouchedAbsentRoleNotCreated(t *testing.T) {
	st := newModelsTabState(&config.Config{}, nil, nil)
	out := &config.Config{}
	st.applyToConfig(out)
	if len(out.Models.Roles) != 0 {
		t.Errorf("roles = %v, want none", out.Models.Roles)
	}
}

func TestModelsTab_ClearingChangedPhaseRowDeletesEntry(t *testing.T) {
	cfg := &config.Config{Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{"design": config.ParseModelRef("openai/gpt-4o")},
	}}
	st := newModelsTabState(cfg, nil, nil)
	i := rowByLabel(t, &st, "design")
	st.rows[i].ref = config.ModelRef{}
	st.rows[i].changed = true
	out := cfg.Clone()
	st.applyToConfig(out)
	if _, ok := out.Models.Phases["design"]; ok {
		t.Error("design should be deleted")
	}
}

func TestModelsTab_AllPhasesSetEditOnlyExplorerKeepsPhases(t *testing.T) {
	phases := map[string]config.ModelRef{}
	for _, p := range config.PhaseOrder {
		phases[p] = config.ParseModelRef("openai/gpt-4o")
	}
	cfg := &config.Config{Models: config.ModelConfig{Phases: phases}}
	st := newModelsTabState(cfg, nil, nil)
	i := rowByLabel(t, &st, "explorer")
	st.rows[i].ref = config.ParseModelRef("anthropic/claude-haiku-4-5")
	st.rows[i].changed = true
	out := cfg.Clone()
	st.applyToConfig(out)
	for _, p := range config.PhaseOrder {
		if out.Models.Phases[p] != phases[p] {
			t.Errorf("phase %s changed: %+v", p, out.Models.Phases[p])
		}
	}
}

func TestModelsTab_LeaderStaysOpenCodeOnlyAndLast(t *testing.T) {
	cl := newModelsTabState(&config.Config{Agent: "claude"}, nil, nil)
	op := newModelsTabState(&config.Config{Agent: "opencode", Models: config.ModelConfig{
		Phases: map[string]config.ModelRef{"design": config.ParseModelRef("openai/gpt-4o")},
	}}, nil, nil)
	for _, r := range cl.rows {
		if r.kind == rowLeader {
			t.Error("claude must not show Leader")
		}
	}
	if op.rows[len(op.rows)-1].kind != rowLeader {
		t.Errorf("opencode last row = %v, want Leader", rowLabels(&op))
	}
}
