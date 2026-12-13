package mapgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureGraph() *Graph {
	return &Graph{
		Capabilities: []Capability{
			{Name: "alpha", Purpose: "Handles the alpha capability."},
			{Name: "beta", Purpose: "Handles the beta capability."},
		},
		Changes: []Change{
			{Name: "my-feature", Phase: "design", Status: "in_progress", Doc: "proposal.md"},
			{Name: "old-feature", Archived: true, Date: "2026-01-05", Doc: "proposal.md"},
		},
		Edges: []Edge{
			{FromChange: "my-feature", ToCapability: "alpha"},
			{FromChange: "my-feature", ToCapability: "beta"},
			{FromChange: "old-feature", ToCapability: "alpha"},
		},
	}
}

// TestRender_Golden compares Render's output against testdata/map_body.golden.
// Regenerate the fixture by hand if fixtureGraph or the render format changes.
func TestRender_Golden(t *testing.T) {
	got := Render(fixtureGraph())

	want, err := os.ReadFile(filepath.Join("testdata", "map_body.golden"))
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}

	if got != string(want) {
		t.Errorf("Render() mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRender_Idempotent(t *testing.T) {
	g := fixtureGraph()
	if Render(g) != Render(g) {
		t.Error("Render(g) is not stable across repeated calls on the same graph")
	}
}

func TestRender_ChangeDocLinks(t *testing.T) {
	g := &Graph{
		Changes: []Change{
			{Name: "a-prop", Phase: "design", Status: "in_progress", Doc: "proposal.md"},
			{Name: "b-feat", Phase: "apply", Status: "in_progress", Doc: "feature.md"},
			{Name: "empty-change", Phase: "explore", Status: "in_progress", Doc: ""},
			{Name: "old-feat", Archived: true, Date: "2026-12-12", Doc: "feature.md"},
			{Name: "old-none", Archived: true, Date: "2026-12-12", Doc: ""},
		},
	}
	got := Render(g)

	for _, want := range []string{
		"[a-prop](changes/a-prop/proposal.md)",
		"[b-feat](changes/b-feat/feature.md)",
		"| empty-change | ",
		"- [old-feat](changes/archive/2026-12-12-old-feat/feature.md)",
		"- old-none\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Render() missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "changes/empty-change") {
		t.Errorf("Render() links the document-less active change:\n%s", got)
	}
	if strings.Contains(got, "old-none)") || strings.Contains(got, "[old-none]") {
		t.Errorf("Render() links the document-less archived change:\n%s", got)
	}
}
