package initcmd

import (
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/config"
)

func TestRenderAgentsMD(t *testing.T) {
	data := TemplateData{
		ProjectName:    "test-project",
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     23,
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	checks := []string{
		"ARCHON AI Orchestrator",
		"explore → propose → spec → design → tasks → apply → verify → judge → archive",
		"Agent: opencode",
		"Harness Version: 1.0.0",
		"Skills: 23",
		".archon/config.yaml",
	}

	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Errorf("RenderAgentsMD() missing %q", check)
		}
	}
}

func TestRenderClaudeMD(t *testing.T) {
	data := TemplateData{
		ProjectName:    "test-project",
		Agent:          "claude",
		HarnessVersion: "2.0.0",
		SkillCount:     15,
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	checks := []string{
		"ARCHON AI Orchestrator",
		"Agent: claude",
		"Harness Version: 2.0.0",
		"Skills: 15",
	}

	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Errorf("RenderClaudeMD() missing %q", check)
		}
	}
}

func TestRenderAgentsMD_EmptyData(t *testing.T) {
	data := TemplateData{}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	if content == "" {
		t.Error("RenderAgentsMD() returned empty content")
	}

	if !strings.Contains(content, "ARCHON AI Orchestrator") {
		t.Error("RenderAgentsMD() missing title")
	}
}

func TestRenderTemplate_InvalidTemplate(t *testing.T) {
	data := TemplateData{}

	_, err := renderTemplate("test", "{{.Invalid", data)
	if err == nil {
		t.Error("renderTemplate() should fail with invalid template")
	}
}

func TestRenderAgentsMD_AllFieldsPopulated(t *testing.T) {
	data := TemplateData{
		ProjectName:    "my-project",
		Agent:          "codex",
		HarnessVersion: "3.1.4",
		SkillCount:     42,
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	if !strings.Contains(content, "codex") {
		t.Error("Agent name not rendered")
	}
	if !strings.Contains(content, "3.1.4") {
		t.Error("Harness version not rendered")
	}
	if !strings.Contains(content, "42") {
		t.Error("Skill count not rendered")
	}
}

func TestTemplates_ContainSDDSessionPreflight(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	tests := []struct {
		name   string
		render func(TemplateData) (string, error)
	}{
		{"AGENTS.md", RenderAgentsMD},
		{"CLAUDE.md", RenderClaudeMD},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := tt.render(data)
			if err != nil {
				t.Fatalf("render error = %v", err)
			}

			required := []string{
				"## SDD Session Preflight (SDD route)",
				"## Vague Request Guard (SDD route)",
				"## Human Review Gate (SDD route)",
				"## Request Routing",
				archiveSinglePRLine,
				archiveChainParagraph,
				"¿Quieres ajustar algo en esta fase antes de continuar?",
				"Ritmo",
				"un plan, una aprobación",
				"OpenSpec",
				"ask-but-default-chained",
				"800",
				"standard default",
				"deviation",
				"playwright.enabled",
			}

			for _, req := range required {
				if !strings.Contains(content, req) {
					t.Errorf("%s missing %q", tt.name, req)
				}
			}

			// Removed content must not appear in the rendered output.
			removed := []string{
				"Impeccable",
				"Graphify",
				"Engram",
				"Ambos",
				"impeccable.enabled",
				"graphify.enabled",
				"AskUserQuestion",
				"A–G",
				"seven",
				"group F",
				"group G",
				"Group F",
				"Group G",
				"Antes de continuar con SDD",
				`Responda con "usar recomendado"`,
				"```text",
				"A1 Interactivo",
				"B1 OpenSpec",
			}

			for _, old := range removed {
				if strings.Contains(content, old) {
					t.Errorf("%s still contains removed preflight string %q", tt.name, old)
				}
			}
		})
	}
}

func TestTemplates_FiveRules(t *testing.T) {
	// Rules shared across both harnesses (rules 1, 2, 4-10). Rule 3 is
	// per-harness (see rule3Want below).
	sharedRules := []string{
		"1. Run Request Routing first",
		"2. Check harness-workflow before any phase transition; `archon route` is an optional helper",
		"4. Write/update SESSION_STATUS.md at the root on every phase transition",
		"5. Before apply, run the Human Review Gate as `autonomy.sdd_approval` says",
		"6. After verify, invoke harness-judge",
		"(track + size, raised to require judge when `archon review assess` reports tier high or fails)",
		"7. When playwright.enabled, run the generated Playwright tests after verify and judge pass",
		"8. On judge fail: re-apply with feedback (max 3 retries; in a Feature Branch Chain the integrated judge on the tracker uses the same cap)",
		"9. In the single-PR flow, run archive (spec merge, folder move, `archon map`, SESSION_STATUS.md move) as one commit AFTER judge passes and BEFORE opening the PR",
		"10. Commits carry ONLY the user's authorship — no Co-Authored-By or tool attribution",
	}

	tests := []struct {
		name      string
		render    func(TemplateData) (string, error)
		rule3Want string
	}{
		{
			name:      "AGENTS.md",
			render:    RenderAgentsMD,
			rule3Want: "3. You MUST delegate each phase by invoking its `archon-<phase>` subagent via your delegation tool — never execute the phase inline on your own model",
		},
		{
			name:      "CLAUDE.md",
			render:    RenderClaudeMD,
			rule3Want: "3. You MUST delegate each phase by invoking its `archon-<phase>` subagent via your delegation tool — never execute the phase inline on your own model; do not pass a per-call model parameter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := TemplateData{
				Agent:          "opencode",
				HarnessVersion: "1.0.0",
				SkillCount:     10,
			}
			content, err := tt.render(data)
			if err != nil {
				t.Fatalf("render error = %v", err)
			}

			// Check shared rules are present in both harness docs.
			for _, rule := range sharedRules {
				if !strings.Contains(content, rule) {
					t.Errorf("%s missing rule %q", tt.name, rule)
				}
			}

			// Check the per-harness Rule 3 (delegate) wording.
			if !strings.Contains(content, tt.rule3Want) {
				t.Errorf("%s missing rule 3 %q", tt.name, tt.rule3Want)
			}

			// Ensure there is no rule 11 (exactly 10 rules).
			if strings.Contains(content, "11. ") {
				t.Errorf("%s should have exactly 10 rules, found rule 11", tt.name)
			}
		})
	}
}

func TestTemplates_BacktickRendering(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	// Verify backtick placeholder was replaced with actual backticks
	backtickChecks := []string{
		"`openspec/changes/{change-name}/`",
		"`playwright.enabled`",
		"`sdd-explore`",
		"`sdd-propose`",
		"`internal/billing`",
	}

	for _, check := range backtickChecks {
		if !strings.Contains(content, check) {
			t.Errorf("RenderAgentsMD() missing backtick-wrapped text %q", check)
		}
	}

	// Verify no § placeholder remains
	if strings.Contains(content, "§") {
		t.Error("RenderAgentsMD() still contains § placeholder — backtick replacement failed")
	}
}

func TestTemplates_NoPreflightCodeBlock(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	// The legacy fenced Spanish preflight prompt has been replaced by per-group
	// AskUserQuestion prose; no ```text code block should remain.
	if strings.Contains(content, "```text") {
		t.Error("RenderAgentsMD() contains legacy ```text preflight code block — should be removed")
	}
}

// TestTemplates_AgentsAndClaudeSharedSections verifies that both harness docs
// share the common orchestratorSections content while allowing per-harness
// differences in the Rules and Phase Models blocks.
func TestTemplates_AgentsAndClaudeSharedSections(t *testing.T) {
	data := TemplateData{
		Agent:          "test-agent",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	agents, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	claude, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	// Both docs must share the SDD Session Preflight, Vague Request Guard, and
	// Human Review Gate sections from orchestratorSections.
	sharedSections := []string{
		"## SDD Session Preflight (SDD route)",
		"## Vague Request Guard (SDD route)",
		"## Human Review Gate (SDD route)",
		"## Leader Persona",
		"## Request Routing",
		"## SDD Route: Phase Order",
		"## Session Status (SESSION_STATUS.md) — MANDATORY",
		archiveSessionStatusBullet,
		"## Commit Attribution (HARD RULE)",
	}
	for _, section := range sharedSections {
		if !strings.Contains(agents, section) {
			t.Errorf("AGENTS.md missing shared section %q", section)
		}
		if !strings.Contains(claude, section) {
			t.Errorf("CLAUDE.md missing shared section %q", section)
		}
	}

	// Templates must differ in their Rule 2 wording (by design).
	if agents == claude {
		t.Error("agentsTemplate and claudeTemplate are identical — per-harness Rule 3 divergence is missing")
	}
}

func TestTemplates_PhaseModelsBlock(t *testing.T) {
	data := TemplateData{
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels: config.ResolvePhaseModels(config.ModelConfig{
			Phases: map[string]config.ModelRef{
				"explore": {Model: "opus"},
				"propose": {Model: "sonnet"},
				"design":  {Model: "opus"},
			},
		}),
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	mustContain := []string{
		"## Phase Models",
		"- explore: opus",
		"- propose: sonnet",
		"- design: opus",
	}
	for _, want := range mustContain {
		if !strings.Contains(content, want) {
			t.Errorf("rendered content missing %q", want)
		}
	}

	// No raw display strings and no unresolved placeholder leak through.
	if strings.Contains(content, "Opus 4.8") {
		t.Error("rendered content contains raw display string \"Opus 4.8\"")
	}
	if strings.Contains(content, backtickPlaceholder) {
		t.Error("rendered content still contains § placeholder")
	}
}

func TestTemplates_PhaseModelsNonClaudeDefault(t *testing.T) {
	data := TemplateData{
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels:    config.ResolvePhaseModels(config.ModelConfig{Default: config.ModelRef{Model: "gemini-2.5-pro"}}),
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	if !strings.Contains(content, "## Phase Models") {
		t.Error("rendered content missing ## Phase Models block for non-Claude default")
	}
	if !strings.Contains(content, "gemini-2.5-pro") {
		t.Error("rendered content missing catalog id \"gemini-2.5-pro\"")
	}
}

func TestTemplates_PhaseModelsOmittedWhenEmpty(t *testing.T) {
	data := TemplateData{
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels:    nil,
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	if strings.Contains(content, "## Phase Models") {
		t.Error("rendered content should omit ## Phase Models header when PhaseModels is nil")
	}
}

func TestTemplates_PhaseModelsBlockMatchesAcrossPaths(t *testing.T) {
	// Non-Claude default mixed with per-phase Claude and OpenAI values, so the
	// across-paths byte-identity check exercises a non-Claude default too
	// (spec scenario: "Non-Claude default renders an identical block across paths").
	mc := config.ModelConfig{
		Default: config.ModelRef{Model: "gemini-2.5-pro"},
		Phases: map[string]config.ModelRef{
			"explore": {Model: "opus"},
			"tasks":   {Model: "gpt-4o"},
			"verify":  {Model: "haiku"},
		},
	}

	// Mirror init's writeTemplate data construction.
	initData := TemplateData{
		ProjectName:    "proj",
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels:    config.ResolvePhaseModels(mc),
	}
	// Mirror the TUI regenerateTemplate data construction for the same config.
	tuiData := TemplateData{
		ProjectName:    "proj",
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels:    config.ResolvePhaseModels(mc),
	}

	initContent, err := RenderClaudeMD(initData)
	if err != nil {
		t.Fatalf("init render error = %v", err)
	}
	tuiContent, err := RenderClaudeMD(tuiData)
	if err != nil {
		t.Fatalf("tui render error = %v", err)
	}

	initBlock := phaseModelsBlock(t, initContent)
	tuiBlock := phaseModelsBlock(t, tuiContent)
	if initBlock != tuiBlock {
		t.Errorf("phase model blocks differ across paths:\ninit:\n%s\ntui:\n%s", initBlock, tuiBlock)
	}
}

// phaseModelsBlock extracts the "## Phase Models" section up to the next "##"
// header so the two render paths can be compared byte-for-byte.
func phaseModelsBlock(t *testing.T, content string) string {
	t.Helper()
	start := strings.Index(content, "## Phase Models")
	if start == -1 {
		t.Fatal("content missing ## Phase Models block")
	}
	rest := content[start+len("## Phase Models"):]
	if end := strings.Index(rest, "\n## "); end != -1 {
		return content[start : start+len("## Phase Models")+end]
	}
	return content[start:]
}

func TestTemplates_LeaderPersona(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	tests := []struct {
		name   string
		render func(TemplateData) (string, error)
	}{
		{"AGENTS.md", RenderAgentsMD},
		{"CLAUDE.md", RenderClaudeMD},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, err := tt.render(data)
			if err != nil {
				t.Fatalf("render error = %v", err)
			}

			// Verify persona section header is present
			if !strings.Contains(content, "## Leader Persona") {
				t.Errorf("%s missing ## Leader Persona section", tt.name)
			}

			// Verify ordering: persona must come before Phase Order
			personaIdx := strings.Index(content, "## Leader Persona")
			phaseOrderIdx := strings.Index(content, "## SDD Route: Phase Order")
			if personaIdx == -1 || phaseOrderIdx == -1 {
				t.Errorf("%s missing persona or phase order section", tt.name)
			} else if personaIdx >= phaseOrderIdx {
				t.Errorf("%s persona section should come before Phase Order", tt.name)
			}

			// Verify all 4 domains are covered
			requiredDomains := []string{
				"**Scope**:",
				"**Language**:",
				"**Tone**:",
				"**Behavior**:",
			}
			for _, domain := range requiredDomains {
				if !strings.Contains(content, domain) {
					t.Errorf("%s missing persona domain %q", tt.name, domain)
				}
			}

			// Verify key rules are present
			keyRules := []string{
				"ALWAYS reply in the user's current language",
				"neutral/professional Spanish",
				"Do NOT use voseo",
				"Warm and direct",
				"avoid CAPS",
				"Seek clarification",
				"Never say",
			}
			for _, rule := range keyRules {
				if !strings.Contains(content, rule) {
					t.Errorf("%s missing key rule %q", tt.name, rule)
				}
			}
		})
	}
}

// 5.8a: CLAUDE.md names subagents as the hard gate (not advisory).
func TestTemplates_ClaudePhaseModelsIsHardGate(t *testing.T) {
	data := TemplateData{
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels: config.ResolvePhaseModels(config.ModelConfig{
			Default: config.ParseModelRef("anthropic/claude-sonnet-4-6"),
		}),
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	if !strings.Contains(content, "## Phase Models") {
		t.Error("CLAUDE.md missing ## Phase Models block")
	}

	// Must reference archon-<phase> subagents as the binding.
	if !strings.Contains(content, "archon-<phase>") {
		t.Error("CLAUDE.md Phase Models block does not name archon-<phase> subagents")
	}

	// Must not call model selection "advisory". Scoped to the Phase Models
	// section only (not a whole-document scan) — "advisory" may legitimately
	// appear elsewhere in the document. Do not widen this back to
	// strings.Contains(content, "advisory") over the full render.
	if strings.Contains(phaseModelsBlock(t, content), "advisory") {
		t.Error("CLAUDE.md Phase Models block must not use the word \"advisory\"")
	}

	// Must not leak platform precedence noise into the generated doc.
	if strings.Contains(content, "CLAUDE_CODE_SUBAGENT_MODEL") {
		t.Error("CLAUDE.md must not mention CLAUDE_CODE_SUBAGENT_MODEL (implementation noise)")
	}
}

// 5.8b: AGENTS.md Phase Models block states the binding lives in opencode.json.
func TestTemplates_AgentsPhaseModelsPointsAtOpencodeJSON(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
		PhaseModels: config.ResolvePhaseModels(config.ModelConfig{
			Default: config.ParseModelRef("anthropic/claude-sonnet-4-6"),
		}),
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	if !strings.Contains(content, "## Phase Models") {
		t.Error("AGENTS.md missing ## Phase Models block")
	}

	if !strings.Contains(content, "opencode.json") {
		t.Error("AGENTS.md Phase Models block must state that the binding lives in opencode.json")
	}
}

// 5.8c: CLAUDE.md routes delegation to the named subagent and instructs no
// per-call model parameter.
func TestTemplates_ClaudeDelegationRuleNamesSubagentAndNoPerCallModel(t *testing.T) {
	data := TemplateData{
		Agent:          "claude",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	content, err := RenderClaudeMD(data)
	if err != nil {
		t.Fatalf("RenderClaudeMD() error = %v", err)
	}

	// Rule 2 must name archon-<phase> as the delegation target.
	if !strings.Contains(content, "archon-<phase>") {
		t.Error("CLAUDE.md delegation rule does not name archon-<phase> as the delegation target")
	}

	// Rule 2 must instruct the leader not to pass a per-call model parameter.
	if !strings.Contains(content, "per-call model parameter") {
		t.Error("CLAUDE.md delegation rule must instruct the leader not to pass a per-call model parameter")
	}
}

// 5.8d: AGENTS.md routes delegation to the named subagent.
func TestTemplates_AgentsDelegationRuleNamesSubagent(t *testing.T) {
	data := TemplateData{
		Agent:          "opencode",
		HarnessVersion: "1.0.0",
		SkillCount:     10,
	}

	content, err := RenderAgentsMD(data)
	if err != nil {
		t.Fatalf("RenderAgentsMD() error = %v", err)
	}

	// Rule 2 must name archon-<phase> as the delegation target.
	if !strings.Contains(content, "archon-<phase>") {
		t.Error("AGENTS.md delegation rule does not name archon-<phase> as the delegation target")
	}
}

// --- ODD workers prose (odd-agents 3b) ---

func workersTestData() TemplateData {
	return TemplateData{
		Agent: "test-agent", HarnessVersion: "1.0.0", SkillCount: 10,
		PhaseModels: []config.PhaseModel{{Phase: "judge", Model: "anthropic/claude-opus-4-8"}},
		RoleModels: []config.RoleModel{
			{Role: "explorer", Model: "anthropic/claude-haiku-4-5"},
			{Role: "writer", Model: "anthropic/claude-sonnet-5"},
			{Role: "verifier", Model: "anthropic/claude-opus-5"},
		},
	}
}

func workersSection(t *testing.T, content string) string {
	t.Helper()
	i := strings.Index(content, "## Workers")
	if i < 0 {
		t.Fatal("missing ## Workers block")
	}
	rest := content[i+len("## Workers"):]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		return content[i : i+len("## Workers")+j]
	}
	return content[i:]
}

func TestWorkersBlock_ListsRolesIdenticallyOnBothHarnesses(t *testing.T) {
	var blocks []string
	for _, h := range oddHarnesses {
		content, err := h.render(workersTestData())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Index(content, "## Phase Models") > strings.Index(content, "## Workers") {
			t.Errorf("%s: Workers must follow Phase Models", h.name)
		}
		if !strings.Contains(content, "- judge: anthropic/claude-opus-4-8") {
			t.Errorf("%s: Phase Models must still list judge", h.name)
		}
		b := workersSection(t, content)
		for _, want := range []string{
			"`archon-explorer`): anthropic/claude-haiku-4-5",
			"`archon-writer`): anthropic/claude-sonnet-5",
			"`archon-verifier`): anthropic/claude-opus-5",
			"do not pass a per-call model",
			"SDD phases keep the per-phase models",
		} {
			if !strings.Contains(b, want) {
				t.Errorf("%s: Workers block missing %q", h.name, want)
			}
		}
		blocks = append(blocks, b)
	}
	if blocks[0] != blocks[1] {
		t.Error("Workers block must be identical on both harnesses")
	}
}

func TestWorkersBlock_OmittedWithoutRoles(t *testing.T) {
	for _, h := range oddHarnesses {
		d := workersTestData()
		d.RoleModels = nil
		content, err := h.render(d)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(content, "## Workers") {
			t.Errorf("%s: Workers block must not render without roles", h.name)
		}
	}
}

func TestNamedReasonTable_NamesWorkers(t *testing.T) {
	for _, h := range oddHarnesses {
		content := oddRender(t, h)
		for _, row := range []string{
			"| Exploration | `archon-explorer` |",
			"| Parallel writers | `archon-writer` |",
			"| Context backstop | `archon-writer` |",
			"| Independent verifier | `archon-verifier` |",
		} {
			if !strings.Contains(content, row) {
				t.Errorf("%s: table missing %q", h.name, row)
			}
		}
		if !strings.Contains(content, "| Named reason | Worker | Delegate when |") {
			t.Errorf("%s: missing Worker column header", h.name)
		}
		if !strings.Contains(content, "never send write work to `archon-explorer` or `archon-verifier`") {
			t.Errorf("%s: missing read-only worker line", h.name)
		}
	}
}
