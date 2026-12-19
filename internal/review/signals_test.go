package review

import (
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func TestSignalTable(t *testing.T) {
	cases := map[string]string{
		"data.ddl":       "DROP TABLE users;",
		"data.delete":    "delete from users where 1",
		"data.fs-remove": "os.RemoveAll(dir)",
		"sec.exec":       `exec.Command("sh", "-c", x)`,
		"sec.tls":        "InsecureSkipVerify: true",
		"sec.key":        "-----BEGIN RSA PRIVATE KEY-----",
		"sec.cred":       `password = "hunter2"`,
		"sec.perm":       "os.Chmod(p, 0o777)",
		"contract.cli":   `cmd.Flags().String("x", "", "")`,
		"conc.go":        "go func() {",
		"conc.sync":      "var mu sync.Mutex",
	}
	for id, line := range cases {
		hit := false
		for _, s := range signals {
			if s.id == id && s.re.MatchString(line) {
				hit = true
			}
		}
		if !hit {
			t.Errorf("%s did not match %q", id, line)
		}
	}
	if len(signals) != len(cases) {
		t.Errorf("signal table has %d entries, want %d", len(signals), len(cases))
	}
}

func TestClassifyHitReasonsNeverLineContent(t *testing.T) {
	cs := Classify(ts("docs/notes.txt"), nil, []Hit{{Category: "Security", Signal: "sec.tls", Path: "docs/notes.txt"}})
	if len(cs) != 1 || cs[0].ID != "Security" || cs[0].Reasons[0] != "signal:sec.tls@docs/notes.txt" {
		t.Fatalf("%+v", cs)
	}
}

func TestAssessScansAddedLinesOnly(t *testing.T) {
	r := gittest.New(t)
	r.Write("notes.txt", "exec.Command(\"old\")\n")
	r.Commit("base")
	r.Write("notes.txt", "exec.Command(\"old\")\nplain\n")
	r.Write("readme.txt", "InsecureSkipVerify: true\n")
	rep, err := Assess(r.Dir, "c", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := rep.JSON()
	s := string(b)
	if !strings.Contains(s, "signal:sec.tls@readme.txt") {
		t.Errorf("innocuous name with signal must be classified:\n%s", s)
	}
	if strings.Contains(s, "sec.exec") || strings.Contains(s, "InsecureSkipVerify") {
		t.Errorf("context lines or line content leaked:\n%s", s)
	}
	if rep.Tier != High {
		t.Errorf("tier = %s", rep.Tier)
	}
}

func TestAssessAddedSignalsFromConfig(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("b.txt", "take the Mutex here\n")
	r.Write(".archon/config.yaml", "review:\n  add:\n    concurrency:\n      signals: ['Mutex']\n")
	rep, err := Assess(r.Dir, "c", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := rep.JSON(); !strings.Contains(string(b), "signal:conc.added@b.txt") {
		t.Errorf("%s", b)
	}
}

func TestScanCapMarksNotAssessable(t *testing.T) {
	old := maxScanBytes
	maxScanBytes = 10
	defer func() { maxScanBytes = old }()
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("b.txt", strings.Repeat("x\n", 50))
	rep, err := Assess(r.Dir, "c", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if rep.FullyAssessable.Value || rep.Tier != High || !strings.Contains(strings.Join(rep.FullyAssessable.Reasons, ";"), "content scan") {
		t.Errorf("%+v", rep)
	}
}
