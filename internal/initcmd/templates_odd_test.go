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
