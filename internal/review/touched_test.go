package review

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

const body = "line one\nline two\nline three\nline four\nline five\nline six\n"

func touchedOf(t *testing.T, r *gittest.Repo) ([]Touch, []string) {
	t.Helper()
	f := frozenT(t, r.Dir, Options{})
	if f.Candidate == nil {
		t.Fatalf("no candidate: %s", f.NoneReason)
	}
	ts, rs, err := touchedPaths(f.g, f.Candidate.Base, f.Candidate.Tree, f.excl)
	if err != nil {
		t.Fatal(err)
	}
	return ts, rs
}

func paths(ts []Touch) string {
	var ps []string
	for _, x := range ts {
		ps = append(ps, x.Path)
	}
	return strings.Join(ps, ",")
}

func TestTouchedRenameDeleteAndCaseFold(t *testing.T) {
	r := gittest.New(t)
	r.Write("internal/auth/token.go", body)
	r.Write("old/gone.txt", "bye\n")
	r.Write("internal/util/.keep", "k\n")
	r.Commit("base")
	r.Git("mv", "internal/auth/token.go", "internal/util/t.go")
	r.Git("rm", "-q", "old/gone.txt")
	r.Write("Internal/AUTH/Login.go", "x\n")
	ts, rs := touchedOf(t, r)
	if got := paths(ts); got != "internal/auth/login.go,internal/auth/token.go,internal/util/t.go,old/gone.txt" {
		t.Fatalf("paths = %s", got)
	}
	if len(rs) != 0 {
		t.Errorf("unexpected reasons %v", rs)
	}
}

func TestTouchedCopyKeepsBothSides(t *testing.T) {
	r := gittest.New(t)
	r.Write("src/a.go", body)
	r.Commit("base")
	r.Write("src/a.go", body+"extra\n")
	r.Write("src/b.go", body)
	ts, _ := touchedOf(t, r)
	if got := paths(ts); got != "src/a.go,src/b.go" {
		t.Fatalf("paths = %s", got)
	}
}

func TestTouchedUnusualNames(t *testing.T) {
	r := gittest.New(t)
	r.Write("seed", "s\n")
	r.Commit("base")
	r.Write("we ird\nname.txt", "x\n")
	r.Write("ñandú.go", "x\n")
	ts, _ := touchedOf(t, r)
	if got := paths(ts); !strings.Contains(got, "we ird\nname.txt") || !strings.Contains(got, "ñandú.go") {
		t.Fatalf("paths = %q", got)
	}
}

func TestTouchedSymlinkTargets(t *testing.T) {
	r := gittest.New(t)
	r.Write("seed", "s\n")
	r.Commit("base")
	_ = os.MkdirAll(filepath.Join(r.Dir, "docs"), 0o755)
	_ = os.Symlink("../.github/workflows/ci.yml", filepath.Join(r.Dir, "docs", "link"))
	_ = os.Symlink("../../etc/passwd", filepath.Join(r.Dir, "docs", "up"))
	ts, rs := touchedOf(t, r)
	found := false
	for _, x := range ts {
		if x.Path == ".github/workflows/ci.yml" && x.Reason == "symlink target of docs/link" {
			found = true
		}
	}
	if !found {
		t.Errorf("symlink target not touched: %+v", ts)
	}
	if !strings.Contains(strings.Join(rs, ";"), "symlink target escapes the repository: docs/up") {
		t.Errorf("escaping link not reported: %v", rs)
	}
}

func TestTouchedCapReportsReason(t *testing.T) {
	r := gittest.New(t)
	r.Write("seed", "s\n")
	r.Commit("base")
	for i := 0; i <= maxScanPaths; i++ {
		r.Write(fmt.Sprintf("many/f%d", i), "x\n")
	}
	_, rs := touchedOf(t, r)
	if !strings.Contains(strings.Join(rs, ";"), "more than 2000 touched paths") {
		t.Errorf("cap reason missing: %v", rs)
	}
}
