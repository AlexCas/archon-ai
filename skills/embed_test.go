package skills

import (
	"io/fs"
	"strings"
	"testing"
)

func TestFS_ContainsSkills(t *testing.T) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) == 0 {
		t.Error("No skills found in embedded FS")
	}

	expectedSkills := []string{
		"sdd-init",
		"sdd-propose",
		"sdd-spec",
		"sdd-design",
		"sdd-tasks",
		"sdd-apply",
		"sdd-verify",
		"sdd-archive",
		"judgment-day",
		"sdd-router",
	}

	foundSkills := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() {
			foundSkills[entry.Name()] = true
		}
	}

	for _, expected := range expectedSkills {
		if !foundSkills[expected] {
			t.Errorf("Expected skill %q not found in embedded FS", expected)
		}
	}
}

func TestFS_SKILLMdAccessible(t *testing.T) {
	entries, err := fs.ReadDir(FS, ".")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) == 0 {
		t.Skip("No skills to test")
	}

	firstSkill := entries[0].Name()
	path := firstSkill + "/SKILL.md"

	data, err := fs.ReadFile(FS, path)
	if err != nil {
		t.Errorf("ReadFile(%s) error = %v", path, err)
	}

	if len(data) == 0 {
		t.Errorf("SKILL.md for %s is empty", firstSkill)
	}
}

func TestWorkUnitCommitsSkill_FeatureRouteRelationship(t *testing.T) {
	data, err := fs.ReadFile(FS, "work-unit-commits/SKILL.md")
	if err != nil {
		t.Fatalf("ReadFile(work-unit-commits/SKILL.md) error = %v", err)
	}
	content := string(data)

	for _, want := range []string{
		"## Feature Route Relationship",
		"about 400 authored lines",
		"advisory",
		"per commit",
		"per PR",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("work-unit-commits/SKILL.md missing %q", want)
		}
	}
}

func TestSkills_ReviewIntegration(t *testing.T) {
	cases := []struct {
		skill string
		want  []string
		ban   []string
	}{
		{"judgment-day", []string{
			`description: "Deprecated: use archon review.`,
			"> **Deprecated.** Use `archon review`.",
			"never a review verdict",
		}, nil},
		{"harness-judge", []string{
			"archon review assess --change {change-name} --json",
			"non-zero exit or `tier: high` (including `candidate: none`)",
			"MUST NOT lower or skip",
			"deprecated, never a verdict",
		}, []string{"standalone opt-in"}},
		{"sdd-archive", []string{
			"archon review summary --change {change-name}",
			"BEFORE Step 2",
			"review-summary.md",
			"never copy anything from `.archon/reviews/`",
			"does not gate the archive",
		}, nil},
		{"sdd-apply", []string{"after verify and the single judge review"}, []string{"after verify and judgment-day"}},
	}
	for _, c := range cases {
		t.Run(c.skill, func(t *testing.T) {
			data, err := fs.ReadFile(FS, c.skill+"/SKILL.md")
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range c.want {
				if !strings.Contains(string(data), w) {
					t.Errorf("missing %q", w)
				}
			}
			for _, b := range c.ban {
				if strings.Contains(string(data), b) {
					t.Errorf("still contains %q", b)
				}
			}
		})
	}
}
