package review

import (
	"path/filepath"
	"slices"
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

func TestSignalAlternatives(t *testing.T) {
	cases := map[string]string{
		`	"os/exec"`:                 "sec.exec",
		"cfg := &tls.Config{}":       "sec.tls",
		"os.Rename(a, b)":            "data.fs-remove",
		"threading.Thread(target=f)": "conc.sync",
		"asyncio.run(main())":        "conc.sync",
		"await Promise.all(jobs)":    "conc.sync",
	}
	for line, id := range cases {
		if !slices.ContainsFunc(signals, func(s signal) bool { return s.id == id && s.re.MatchString(line) }) {
			t.Errorf("%s did not match %q", id, line)
		}
	}
}

func TestAssessExecImportInInnocuousFile(t *testing.T) {
	r, _ := seeded(t)
	r.Git("checkout", "-q", "-b", "feat")
	r.Write("internal/util/helpers.go", "package util\n\nimport \"os/exec\"\n\nvar find = exec.LookPath\n")
	r.Write("internal/util/helpers_test.go", "package util\n")
	r.Commit("helpers")
	rep, err := Assess(r.Dir, "", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Tier != High || !slices.Contains(catNames(rep.Categories), catSecurity) {
		t.Fatalf("tier %s, categories %+v", rep.Tier, rep.Categories)
	}
}

func TestAssessScansCaseVariantsAndPlusPlusLines(t *testing.T) {
	cases := map[string]map[string]string{
		"case variants":    {"Notes.txt": "hello\n", "notes.txt": "rm -rf /\n"},
		"++ line":          {"n.txt": "++ rm -rf /\n"},
		"++ in the middle": {"n.txt": "a\n++n; os.RemoveAll(p)\nb\n"},
	}
	for name, files := range cases {
		r, _ := seeded(t)
		r.Git("checkout", "-q", "-b", "feat")
		for p, body := range files {
			r.Write(p, body)
		}
		if ents, _ := filepath.Glob(filepath.Join(r.Dir, "[nN]*.txt")); len(ents) != len(files) {
			t.Logf("%s: skipped on a case-insensitive filesystem", name)
			continue
		}
		rep, err := Assess(r.Dir, "", Options{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tier != High {
			t.Errorf("%s: tier %s", name, rep.Tier)
		}
	}
}

func TestAnchoredSignalsMatchTheLineContent(t *testing.T) {
	r, _ := seeded(t)
	r.Write(".archon/config.yaml", "review: {add: {data: {signals: ['^GRANT ', 'ALL;$']}}}\n")
	r.Commit("config")
	r.Git("checkout", "-q", "-b", "feat")
	for _, body := range []string{"GRANT x TO y\n", "REVOKE ALL;\r\n"} {
		r.Write("n.txt", body)
		rep, err := Assess(r.Dir, "", Options{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if rep.Tier != High {
			t.Errorf("%q: tier %s", body, rep.Tier)
		}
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
