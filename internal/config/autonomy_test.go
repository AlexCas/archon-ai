package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAutonomyEffectiveValues(t *testing.T) {
	cases := []struct {
		in                 Autonomy
		delivery, approval string
	}{
		{Autonomy{}, "pr", "plan"},
		{Autonomy{Delivery: "push", SDDApproval: "phase"}, "push", "phase"},
		{Autonomy{Delivery: "commit", SDDApproval: "plan"}, "commit", "plan"},
		// An unknown value never grants more than the most cautious mode.
		{Autonomy{Delivery: "merge", SDDApproval: "never"}, "commit", "phase"},
	}
	for _, c := range cases {
		if d, a := c.in.EffectiveDelivery(), c.in.EffectiveSDDApproval(); d != c.delivery || a != c.approval {
			t.Errorf("%+v = %s, %s; want %s, %s", c.in, d, a, c.delivery, c.approval)
		}
	}
}

func TestAutonomyRoundTripAndAbsentStaysAbsent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".archon", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(yml string) (string, Autonomy) {
		t.Helper()
		if err := os.WriteFile(path, []byte(yml), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg := &Config{HomeDir: dir}
		if err := cfg.Load(os.DirFS(dir)); err != nil {
			t.Fatal(err)
		}
		clone := cfg.Clone()
		if err := clone.Save(); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b), clone.Autonomy
	}
	if out, _ := save("agent: claude\n"); strings.Contains(out, "autonomy") {
		t.Errorf("an absent section was written:\n%s", out)
	}
	want := Autonomy{Delivery: "push", SDDApproval: "phase"}
	out, got := save("agent: claude\nautonomy:\n  delivery: push\n  sdd_approval: phase\n")
	if got != want || !strings.Contains(out, "delivery: push") || !strings.Contains(out, "sdd_approval: phase") {
		t.Errorf("lost on update: %+v\n%s", got, out)
	}
}

func TestAutonomyRejectsKeysItWouldIgnore(t *testing.T) {
	load := func(yml string) (Autonomy, error) {
		var c Config
		err := c.Load(fstest.MapFS{".archon/config.yaml": {Data: []byte("agent: claude\nautonomy: " + yml + "\n")}})
		return c.Autonomy, err
	}
	// A typo must not turn a restriction into the default.
	for _, bad := range []string{"{delivry: commit}", "{Delivery: commit}", "{delivery: commit, merge: true}", "commit", "[commit]"} {
		if _, err := load(bad); err == nil || !strings.Contains(err.Error(), "autonomy") {
			t.Errorf("%s accepted: %v", bad, err)
		}
	}
	for _, empty := range []string{"", "{}", "{delivery: }", `{delivery: "", sdd_approval: ""}`} {
		if a, err := load(empty); err != nil || a.EffectiveDelivery() != "pr" || a.EffectiveSDDApproval() != "plan" {
			t.Errorf("%q: %+v, %v", empty, a, err)
		}
	}
}

func TestAutonomyRejectsMisplacedSection(t *testing.T) {
	load := func(yml string) error {
		var c Config
		return c.Load(fstest.MapFS{".archon/config.yaml": {Data: []byte("agent: claude\n" + yml + "\n")}})
	}
	for key, bad := range map[string]string{
		"Autonomy":     "Autonomy: {delivery: commit}",
		"AUTONOMY":     "AUTONOMY: {delivery: commit}",
		"autonmy":      "autonmy: {delivery: commit}",
		"autonomía":    "autonomía: {delivery: commit}",
		"delivery":     "delivery: commit",
		"SDD_approval": "SDD_approval: phase",
		"delivry":      "delivry: commit",
		"sdd-approval": "sdd-approval: phase",

		"autonomy.delivery": "autonomy.delivery: commit",
		"autonomy_policy":   "autonomy_policy: {delivery: commit}",
	} {
		if err := load(bad); err == nil || !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), "autonomy") {
			t.Errorf("%s accepted: %v", bad, err)
		}
	}
	// The message points at the key, not at its value.
	if err := load("Autonomy:\n  delivery: commit"); err == nil || !strings.Contains(err.Error(), "line 2:") {
		t.Errorf("wrong line: %v", err)
	}
	for _, ok := range []string{"", "team: core", "automation: {on: true}", "autonomy: {delivery: push}"} {
		if err := load(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
}
