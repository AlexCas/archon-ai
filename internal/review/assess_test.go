package review

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func TestAssessDeterministicAndReadOnly(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("db/migrations/001.sql", "x\n")
	r.Write("pkg/main.go", "package p\n")
	idx := func() []byte { b, _ := os.ReadFile(filepath.Join(r.Dir, ".git", "index")); return b }
	before := idx()
	var outs [2][]byte
	for i := range outs {
		rep, err := Assess(r.Dir, "my-change", Options{}, "")
		if err != nil {
			t.Fatal(err)
		}
		if outs[i], err = rep.JSON(); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(outs[0], outs[1]) {
		t.Fatalf("not deterministic:\n%s\n%s", outs[0], outs[1])
	}
	s := string(outs[0])
	for _, want := range []string{`"tier": "high"`, `"Data"`, `"R4"`, `"limits"`, "floor, not a guarantee", `"change": "my-change"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if strings.Contains(s, os.TempDir()) {
		t.Error("temp path leaked")
	}
	if !bytes.Equal(before, idx()) {
		t.Error("git index changed")
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon")); err == nil {
		t.Error("assess created .archon")
	}
}

func TestAssessNoCandidateIsHigh(t *testing.T) {
	rep, err := Assess(t.TempDir(), "", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := rep.JSON()
	for _, want := range []string{`"candidate": "none"`, `"tier": "high"`, `"lenses": [`, "not a git repository"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %q in\n%s", want, b)
		}
	}
}

func TestAssessTierRaiseOnlyAndPassive(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("notes.md", "n\n")
	if rep, _ := Assess(r.Dir, "", Options{}, ""); rep.Tier != Passive || len(rep.Lenses) != 0 {
		t.Errorf("passive = %+v", rep)
	}
	if rep, err := Assess(r.Dir, "", Options{}, "high"); err != nil || rep.Tier != High || len(rep.Lenses) != 4 {
		t.Errorf("raised = %+v %v", rep, err)
	}
	r.Write("db/q.sql", "x\n")
	if _, err := Assess(r.Dir, "", Options{}, "medium"); !errors.Is(err, ErrLowerTier) {
		t.Errorf("lower = %v", err)
	}
	if _, err := Assess(r.Dir, "", Options{Base: "--output=x"}, ""); !errors.Is(err, ErrInvalidBase) {
		t.Errorf("base = %v", err)
	}
}

// A partial clone can lack the base blobs: the candidate freezes, but its
// content cannot be read.
func TestMissingBaseBlobIsHighNotAnError(t *testing.T) {
	r, _ := seeded(t)
	r.Write("old.txt", "one\n")
	r.Commit("old")
	blob := r.Git("rev-parse", "HEAD:old.txt")
	r.Git("checkout", "-q", "-b", "feat")
	r.Write("old.txt", "two\n")
	r.Write("run.sh", "rm -rf build\n")
	r.Commit("change")
	if err := os.Remove(filepath.Join(r.Dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
		t.Fatal(err)
	}
	rep, err := Assess(r.Dir, "", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	reasons := strings.Join(rep.FullyAssessable.Reasons, ";")
	if rep.Tier != High || !rep.Freezable.Value || !strings.Contains(reasons, "git error after freezing") {
		t.Fatalf("tier %s, reasons %q", rep.Tier, reasons)
	}
	if !strings.Contains(paths(rep.Touched), "old.txt") || len(rep.Categories) == 0 || rep.Categories[0].ID != catData {
		t.Fatalf("readable evidence was lost: %+v %+v", rep.Touched, rep.Categories)
	}
	mustStart(t, r, StartOptions{})
	for _, l := range Plan(High) {
		if err := RecordLens(r.Dir, "c1", l, lensJSON(l)); err != nil {
			t.Fatal(err)
		}
	}
	if v := verdictOf(t, r); v != VPass {
		t.Fatalf("a full lens set earned %s", v)
	}
	if _, err := Diff(r.Dir, Options{}); err == nil || !strings.Contains(err.Error(), "fetch the missing objects") {
		t.Fatalf("diff hint: %v", err)
	}
}

func TestValidateChange(t *testing.T) {
	for _, bad := range []string{"../../etc", "a/b", `a\b`, "..", ".hidden", "", "a b", "-x", "a..b", "a.."} {
		if ValidateChange(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if err := ValidateChange("odd-review.2"); err != nil {
		t.Error(err)
	}
}
