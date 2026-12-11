package initcmd

import (
	"regexp"
	"strings"
	"testing"
)

type oddHarness struct {
	name   string
	render func(TemplateData) (string, error)
}

var oddHarnesses = []oddHarness{
	{"CLAUDE.md", RenderClaudeMD},
	{"AGENTS.md", RenderAgentsMD},
}

func oddRender(t *testing.T, h oddHarness) string {
	t.Helper()
	content, err := h.render(TemplateData{Agent: "test-agent", HarnessVersion: "1.0.0", SkillCount: 10})
	if err != nil {
		t.Fatalf("%s render error = %v", h.name, err)
	}
	return content
}

// TestODDFrontDoor asserts one ODD requirement per subtest on both harnesses.
func TestODDFrontDoor(t *testing.T) {
	cases := []struct {
		name string
		want []string
	}{
		{"Authorization_ReadOnly", []string{
			"read-only request (question, explanation, review) stays read-only",
			"MUST NOT write files, commit, change state, or start an SDD phase",
		}},
		{"Authorization_ChangeAllowed", []string{"explicit request to change something authorizes that change"}},
		{"Decision_Destructive", []string{
			"scope, irreversible or destructive actions, security or permission, or delivery",
			"report `Needs your decision` and wait",
		}},
		{"Decision_Routine", []string{"NEVER ask for confirmation of routine, reversible steps"}},
		{"Classification_NotByFileCount", []string{
			"understanding, risk, and resumability",
			"Never classify by file count",
		}},
		{"Classification_HighRisk", []string{"high-risk (security, permissions, data loss)", "is large"}},
		{"Route_SmallInline", []string{"Small work runs inline", "no phases, no state.yaml, no preflight, no gates"}},
		{"Route_LargeSDD", []string{"Large work takes the SDD route", "`track: fast` only on explicit user request"}},
		{"Delegation_Named", []string{"Exploration", "Parallel writers", "Context backstop", "Independent verifier", "State the reason in the handoff"}},
		{"Delegation_Unnamed", []string{"no named reason applies, do NOT delegate", "When in doubt, stay inline"}},
		{"States_Translation", []string{"chat translates them into the user's language"}},
		{"HarnessRendering", []string{"## Request Routing", "optional helper"}},
	}
	for _, h := range oddHarnesses {
		content := oddRender(t, h)
		for _, c := range cases {
			t.Run(h.name+"/"+c.name, func(t *testing.T) {
				for _, w := range c.want {
					if !strings.Contains(content, w) {
						t.Errorf("%s missing %q", h.name, w)
					}
				}
			})
		}
	}
}

func TestODDOrdering(t *testing.T) {
	order := []string{"## Leader Persona", "## Request Routing", "## SDD Route: Phase Order", "## Rules"}
	for _, h := range oddHarnesses {
		t.Run(h.name, func(t *testing.T) {
			content := oddRender(t, h)
			prev := -1
			for _, marker := range order {
				idx := strings.Index(content, marker)
				if idx < 0 {
					t.Fatalf("%s missing %q", h.name, marker)
				}
				if idx <= prev {
					t.Errorf("%s: %q out of order", h.name, marker)
				}
				prev = idx
			}
		})
	}
}

func TestODDParity(t *testing.T) {
	var heads []string
	for _, h := range oddHarnesses {
		content := oddRender(t, h)
		idx := strings.Index(content, "## Rules")
		if idx < 0 {
			t.Fatalf("%s missing ## Rules", h.name)
		}
		heads = append(heads, content[:idx])
	}
	if heads[0] != heads[1] {
		t.Error("text before ## Rules differs between CLAUDE.md and AGENTS.md")
	}
}

func TestNoMandatoryArchonRoute(t *testing.T) {
	for _, h := range oddHarnesses {
		t.Run(h.name, func(t *testing.T) {
			content := oddRender(t, h)
			if strings.Contains(content, "Before delegating a phase, run") {
				t.Error("rendered prompt still mandates running archon route before delegating")
			}
			for _, line := range strings.Split(content, "\n") {
				if strings.Contains(line, "archon route") && !strings.Contains(line, "optional") {
					t.Errorf("archon route mention is not marked optional: %q", line)
				}
			}
		})
	}
}

func TestPublicStatesExact(t *testing.T) {
	want := []string{"Working", "Checking", "Ready", "Needs your decision"}
	tick := regexp.MustCompile("`([^`]+)`")
	for _, h := range oddHarnesses {
		t.Run(h.name, func(t *testing.T) {
			content := oddRender(t, h)
			var line string
			for _, l := range strings.Split(content, "\n") {
				if strings.Contains(l, "Public states") {
					line = l
					break
				}
			}
			if line == "" {
				t.Fatal("no Public states line")
			}
			var got []string
			for _, m := range tick.FindAllStringSubmatch(line, -1) {
				got = append(got, m[1])
			}
			if strings.Join(got, "|") != strings.Join(want, "|") {
				t.Errorf("public states = %v, want %v", got, want)
			}
		})
	}
}

func TestSDDGatesScoped(t *testing.T) {
	for _, h := range oddHarnesses {
		t.Run(h.name, func(t *testing.T) {
			content := oddRender(t, h)
			for _, heading := range []string{
				"## SDD Session Preflight (SDD route)",
				"## Vague Request Guard (SDD route)",
				"## Human Review Gate (SDD route)",
			} {
				if !strings.Contains(content, heading) {
					t.Errorf("%s missing heading %q", h.name, heading)
				}
			}
			if strings.Contains(content, "(d) ") {
				t.Error("deviation (d) still present")
			}
			if strings.Contains(content, "never auto-selected") {
				t.Error("fast-track suggestion deviation still present")
			}
		})
	}
}

// Archive-ordering lines (Q7), verbatim from master's CLAUDE.md.
const (
	archiveSinglePRLine = "In the single-PR flow the archive commit is staged BEFORE the PR is opened, so archive history travels inside the change's PR."

	archiveChainParagraph = "In the Feature Branch Chain flow the archive commit is staged on the tracker branch\n" +
		"after the integrated judge passes and before the tracker merges to `main` (Full\n" +
		"rule: `openspec/specs/harness-workflow/spec.md` \"Terminal Phase Ordering (Feature\n" +
		"Branch Chain)\" and the `chained-pr` skill). When archive-before-PR is in effect,\n" +
		"pure Stacked-to-Main is unsupported: the orchestrator converges to Feature Branch\n" +
		"Chain at `sdd-tasks` strategy selection (full rule:\n" +
		"`openspec/specs/harness-workflow/spec.md` \"Stacked-to-Main Archive Convergence\" and\n" +
		"the `chained-pr` skill)."

	archiveSessionStatusBullet = "- During `archive`, MOVE `SESSION_STATUS.md` into the archived change folder as part of the staged archive commit, before the PR is opened (single-PR flow) or on the tracker branch before the tracker PR merges to `main` (Feature Branch Chain flow), then remove it from the root."
)

// TestArchiveOrderingLines asserts the archive-ordering prose in both harnesses.
func TestArchiveOrderingLines(t *testing.T) {
	cases := []struct{ name, want string }{
		{"SinglePR", archiveSinglePRLine},
		{"FeatureBranchChain_StackedConvergence", archiveChainParagraph},
		{"SessionStatusArchiveBullet", archiveSessionStatusBullet},
	}
	for _, h := range oddHarnesses {
		out := oddRender(t, h)
		for _, c := range cases {
			t.Run(h.name+"/"+c.name, func(t *testing.T) {
				if !strings.Contains(out, c.want) {
					t.Errorf("%s missing archive-ordering text:\n%s", h.name, c.want)
				}
			})
		}
		// Phase Order placement: lines follow the phase list, precede Preflight.
		phase := strings.Index(out, "## SDD Route: Phase Order")
		pre := strings.Index(out, "## SDD Session Preflight (SDD route)")
		for _, c := range cases[:2] {
			i := strings.Index(out, c.want)
			if i < phase || i > pre {
				t.Errorf("%s: %s not between Phase Order and Preflight", h.name, c.name)
			}
		}
	}
}

// TestRule3IsSDDOnly asserts no rule in 2-9 prescribes non-SDD behavior:
// named-reason delegation lives in Request Routing step 6 only.
func TestRule3IsSDDOnly(t *testing.T) {
	for _, h := range oddHarnesses {
		t.Run(h.name, func(t *testing.T) {
			content := oddRender(t, h)
			idx := strings.Index(content, "## Rules")
			if idx < 0 {
				t.Fatalf("missing ## Rules")
			}
			rules := content[idx:]
			start := strings.Index(rules, "\n3. ")
			end := strings.Index(rules, "\n4. ")
			if start < 0 || end < start {
				t.Fatalf("rule 3 not found")
			}
			if rule3 := rules[start:end]; strings.Contains(rule3, "Outside the SDD route") {
				t.Errorf("rule 3 prescribes non-SDD behavior: %q", rule3)
			}
			routing := content[:idx]
			if !strings.Contains(routing, "6. **Delegate only for a named reason.**") {
				t.Error("Request Routing step 6 named-reason rule missing")
			}
		})
	}
}
