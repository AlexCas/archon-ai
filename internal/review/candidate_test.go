package review

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func frozenT(t *testing.T, dir string, o Options) *frozen {
	t.Helper()
	f, err := freeze(dir, o)
	if err != nil {
		t.Fatal(err)
	}
	if f.g != nil {
		t.Cleanup(f.g.close)
	}
	return f
}

func seeded(t *testing.T) (*gittest.Repo, string) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Write("gone.txt", "g\n")
	r.Write("run.sh", "#!/bin/sh\n")
	return r, r.Commit("base")
}

func TestFreezeRangeAndDefaultBranch(t *testing.T) {
	r, c0 := seeded(t)
	r.Write("b.txt", "b\n")
	c1 := r.Commit("c1")
	r.Git("checkout", "-q", "-b", "feat")
	r.Write("c.txt", "c\n")
	head := r.Commit("c2")
	res, err := Freeze(r.Dir, Options{})
	if err != nil || res.Candidate == nil {
		t.Fatalf("%v %+v", err, res)
	}
	if res.Candidate.Kind != "range" || res.Candidate.Base != c1 || res.Candidate.Head != head {
		t.Errorf("%+v want base %s", res.Candidate, c1)
	}
	r.Git("update-ref", "refs/remotes/origin/main", c0)
	if res, _ = Freeze(r.Dir, Options{}); res.Candidate.Base != c0 {
		t.Errorf("origin/main must beat main: %+v", res.Candidate)
	}
	r.Git("update-ref", "refs/remotes/origin/dev", c1)
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/dev")
	if res, _ = Freeze(r.Dir, Options{}); res.Candidate.Base != c1 {
		t.Errorf("origin/HEAD must win: %+v", res.Candidate)
	}
	r.Git("checkout", "-q", "--detach", "HEAD")
	if res, _ = Freeze(r.Dir, Options{}); res.Candidate == nil || len(res.Candidate.Head) != 40 {
		t.Errorf("detached HEAD must freeze: %+v", res)
	}
	r.Git("branch", "-m", "main", "master")
	r.Git("symbolic-ref", "--delete", "refs/remotes/origin/HEAD")
	r.Git("update-ref", "-d", "refs/remotes/origin/main")
	r.Git("update-ref", "-d", "refs/remotes/origin/dev")
	if res, _ = Freeze(r.Dir, Options{}); res.Candidate == nil || res.Candidate.Base != c1 {
		t.Errorf("master fallback: %+v", res)
	}
	r.Git("branch", "-m", "master", "trunk")
	if res, _ = Freeze(r.Dir, Options{}); res.Candidate != nil || !strings.Contains(res.NoneReason, "--base") {
		t.Errorf("no default must suggest --base: %+v", res)
	}
}

func TestFreezeNone(t *testing.T) {
	r := gittest.New(t)
	for name, want := range map[string]string{r.Dir: "unborn", t.TempDir(): "not a git repository"} {
		if res, err := Freeze(name, Options{}); err != nil || res.Candidate != nil || !strings.Contains(res.NoneReason, want) {
			t.Errorf("%s: %+v %v", name, res, err)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if res, err := Freeze(r.Dir, Options{}); err != nil || res.Candidate != nil || res.NoneReason != "git unavailable" {
		t.Errorf("no git: %+v %v", res, err)
	}
}

func TestBaseRefValidation(t *testing.T) {
	r, c0 := seeded(t)
	r.Write("b.txt", "b\n")
	r.Commit("c1")
	for _, bad := range []string{"", "-x", "--output=/tmp/x", "a b", "a\tb", "a\x01b"} {
		if ValidateBaseRef(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	out := filepath.Join(t.TempDir(), "x")
	for _, bad := range []string{"--output=" + out, "nope"} {
		if _, err := Freeze(r.Dir, Options{Base: bad}); !errors.Is(err, ErrInvalidBase) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("option-like base reached git")
	}
	if res, _ := Freeze(r.Dir, Options{Base: "HEAD~1"}); res.Candidate == nil || res.Candidate.Base != c0 {
		t.Errorf("HEAD~1: %+v", res)
	}
	for _, o := range []Options{{Base: "nope", Stored: true}, {Base: "--output=" + out, Stored: true}} {
		if res, err := Freeze(r.Dir, o); err != nil || res.Candidate != nil ||
			res.NoneReason != "stored base_ref "+o.Base+" no longer resolves" {
			t.Errorf("stored %q: %+v %v", o.Base, res, err)
		}
	}
	if res, _ := Freeze(r.Dir, Options{Base: "default", Stored: true}); res.Candidate == nil {
		t.Error("stored default must resolve")
	}
}

func TestRangeCandidateID(t *testing.T) {
	r, c0 := seeded(t)
	r.Write("a.txt", "changed\n")
	c1 := r.Commit("c1")
	a := frozenT(t, r.Dir, Options{Base: c0}).Candidate
	sum := sha256.Sum256([]byte("archon-review/v1\n" + c0 + "\n" + a.Tree + "\n"))
	if a.ID != hex.EncodeToString(sum[:]) || a.Kind != "range" || a.Head != c1 {
		t.Fatalf("%+v", a)
	}
	r.Git("commit", "-q", "--amend", "-m", "reworded")
	if b := frozenT(t, r.Dir, Options{Base: c0}).Candidate; b.ID != a.ID || b.Head == a.Head {
		t.Errorf("head is not part of the id: %+v vs %+v", b, a)
	}
	if c := frozenT(t, r.Dir, Options{Base: "HEAD"}).Candidate; c.ID == a.ID {
		t.Error("base change must change id")
	}
	r.Write("a.txt", "again\n")
	r.Commit("c2")
	if c := frozenT(t, r.Dir, Options{Base: c0}).Candidate; c.ID == a.ID {
		t.Error("content change must change id")
	}
}

func TestShallowRepositoryIsNotAssessable(t *testing.T) {
	r, _ := seeded(t)
	if res := frozenT(t, r.Dir, Options{}).Result; res.Candidate == nil || !res.Assessable || len(res.Reasons) != 0 {
		t.Errorf("clean candidate: %+v", res)
	}
	r.Write("b.txt", "b\n")
	r.Commit("c1")
	dst := filepath.Join(t.TempDir(), "shallow")
	r.Git("clone", "-q", "--depth=1", "file://"+r.Dir, dst)
	if res := frozenT(t, dst, Options{}).Result; res.Candidate == nil || res.Assessable || !strings.Contains(res.Reasons[0], "shallow") {
		t.Errorf("shallow: %+v", res)
	}
}

func TestWorktreeFreeze(t *testing.T) {
	r, c0 := seeded(t)
	r.Git("update-index", "--add", "--cacheinfo", "160000,"+c0+",sub")
	idx, _ := os.ReadFile(filepath.Join(r.Dir, ".git", "index"))
	r.Write("new.txt", "n\n")
	r.Write(".archon/reviews/rec.json", "{}")
	_ = os.Remove(filepath.Join(r.Dir, "gone.txt"))
	_ = os.Chmod(filepath.Join(r.Dir, "run.sh"), 0o755)
	secret := filepath.Join(t.TempDir(), "secret")
	_ = os.WriteFile(secret, []byte("SECRET"), 0o600)
	_ = os.Symlink(secret, filepath.Join(r.Dir, "ln"))
	f := frozenT(t, r.Dir, Options{})
	c := f.Candidate
	if c.Kind != "worktree" || c.Head != c0 {
		t.Fatalf("%+v", c)
	}
	if after, _ := os.ReadFile(filepath.Join(r.Dir, ".git", "index")); string(after) != string(idx) {
		t.Error("real index modified")
	}
	ls, err := f.g.out("ls-tree", "-r", c.Tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"100644 blob", "\tnew.txt", "100755 blob", "\trun.sh", "120000 blob", "\tln", "160000 commit " + c0 + "\tsub"} {
		if !strings.Contains(ls, want) {
			t.Errorf("missing %q in\n%s", want, ls)
		}
	}
	for _, bad := range []string{"gone.txt", ".archon"} {
		if strings.Contains(ls, bad) {
			t.Errorf("%s must be absent", bad)
		}
	}
	for _, l := range strings.Split(ls, "\n") {
		if strings.HasSuffix(l, "\tln") {
			blob, _ := f.g.out("cat-file", "blob", strings.Fields(l)[2])
			if blob != secret {
				t.Errorf("symlink followed: %q", blob)
			}
		}
	}
}

func TestWorktreeCandidateID(t *testing.T) {
	r, c0 := seeded(t)
	r.Write("a.txt", "changed\n")
	a := frozenT(t, r.Dir, Options{}).Candidate
	sum := sha256.Sum256([]byte("archon-review/v1\n" + c0 + "\n" + a.Tree + "\n"))
	if a.ID != hex.EncodeToString(sum[:]) || a.Kind != "worktree" {
		t.Fatalf("%+v", a)
	}
	r.Commit("same content")
	b := frozenT(t, r.Dir, Options{Base: c0}).Candidate
	if b.Kind != "range" || b.ID != a.ID {
		t.Errorf("committing identical content must keep id: %+v vs %+v", b, a)
	}
	if c := frozenT(t, r.Dir, Options{Base: "HEAD"}).Candidate; c.ID == a.ID {
		t.Error("base change must change id")
	}
	r.Write("a.txt", "again\n")
	if c := frozenT(t, r.Dir, Options{Base: c0}).Candidate; c.ID == a.ID {
		t.Error("content change must change id")
	}
}

func TestAssessabilityReasons(t *testing.T) {
	cases := map[string]struct {
		setup func(r *gittest.Repo, c0 string)
		want  string
	}{
		"gitlink":  {func(r *gittest.Repo, c0 string) { r.Git("update-index", "--add", "--cacheinfo", "160000,"+c0+",sub") }, "submodule"},
		"binary":   {func(r *gittest.Repo, _ string) { r.Write("bin.dat", "a\x00b") }, "binary"},
		"abs link": {func(r *gittest.Repo, _ string) { _ = os.Symlink("/etc/passwd", filepath.Join(r.Dir, "l")) }, "symlink"},
		"up link":  {func(r *gittest.Repo, _ string) { _ = os.Symlink("../x", filepath.Join(r.Dir, "l")) }, "symlink"},
		"nested": {func(r *gittest.Repo, _ string) {
			_ = os.Mkdir(filepath.Join(r.Dir, "nested"), 0o755)
			r.Git("-C", filepath.Join(r.Dir, "nested"), "init", "-q")
		}, "nested repository"},
	}
	for name, tc := range cases {
		r, c0 := seeded(t)
		tc.setup(r, c0)
		res := frozenT(t, r.Dir, Options{}).Result
		if res.Candidate == nil || res.Assessable || !strings.Contains(strings.Join(res.Reasons, ";"), tc.want) {
			t.Errorf("%s: %+v", name, res)
		}
	}
	r, _ := seeded(t)
	if res := frozenT(t, r.Dir, Options{}).Result; !res.Assessable || len(res.Reasons) != 0 {
		t.Errorf("clean candidate: %+v", res)
	}
	g := newRunnerT(t, r.Dir)
	if rs := assessReasons(g, strings.Repeat("0", 40), strings.Repeat("1", 40), ":(top,exclude,literal).archon"); len(rs) != 1 || !strings.Contains(rs[0], "git error") {
		t.Errorf("post-freeze git error: %v", rs)
	}
}

func TestIgnoredSubmoduleChangeIsStillSeen(t *testing.T) {
	r, c0 := seeded(t)
	r.Write(".gitmodules", "[submodule \"sub\"]\n\tpath = sub\n\turl = ./sub\n\tignore = all\n")
	r.Git("add", ".gitmodules")
	r.Git("update-index", "--add", "--cacheinfo", "160000,"+c0+",sub")
	r.Git("commit", "-q", "-m", "add sub")
	c1 := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	r.Git("checkout", "-q", "-b", "feat")
	r.Git("update-index", "--cacheinfo", "160000,"+c1+",sub")
	r.Git("commit", "-q", "-m", "bump sub")
	rep, err := Assess(r.Dir, "", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Tier != High || len(rep.Touched) != 1 || !strings.Contains(strings.Join(rep.FullyAssessable.Reasons, ";"), "submodule") {
		t.Fatalf("tier %s, touched %+v, reasons %v", rep.Tier, rep.Touched, rep.FullyAssessable.Reasons)
	}
}

func TestTrailingCarriageReturnNameIsHashedItself(t *testing.T) {
	r, _ := seeded(t)
	r.Write("foo", "plain")
	r.Write("foo\r", "one")
	before := frozenT(t, r.Dir, Options{}).Candidate.ID
	r.Write("foo\r", "two")
	if after := frozenT(t, r.Dir, Options{}).Candidate.ID; after == before {
		t.Fatal("editing a name that ends in CR did not change the candidate")
	}
}

func TestFreezeFailureIsAnErrorNotAPanic(t *testing.T) {
	r, _ := seeded(t)
	r.Write(".git/index", "junk")
	if rep, err := Assess(r.Dir, "", Options{}, ""); err == nil {
		t.Fatalf("corrupt index assessed: %+v", rep)
	}
}

func TestDiff(t *testing.T) {
	r, _ := seeded(t)
	r.Write("a.txt", "a\nmore\n")
	r.Write("forged.txt", DiffDataLabel)
	r.Write(".archon/reviews/rec.json", "{}")
	out, err := Diff(r.Dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	n := 0
	for _, l := range lines {
		if l+"\n" == DiffDataLabel {
			n++
		}
	}
	if !strings.HasPrefix(out, DiffDataLabel) || n != 1 || !strings.Contains(out, "+more") || strings.Contains(out, "rec.json") {
		t.Errorf("label count %d\n%s", n, out)
	}
	empty := gittest.New(t)
	if out, err := Diff(empty.Dir, Options{}); out != "" || !errors.Is(err, ErrNoCandidate) {
		t.Errorf("none: %q %v", out, err)
	}
}

func TestSymlinkedParentIsNeverFollowed(t *testing.T) {
	r := gittest.New(t)
	r.Write("dir/f.txt", "tracked\n")
	r.Write("sub/deep/g.txt", "deep\n")
	r.Commit("base")
	outside := t.TempDir()
	for _, n := range []string{"f.txt", "deep/g.txt"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(outside, n)), 0o755)
		_ = os.WriteFile(filepath.Join(outside, n), []byte("SECRET\n"), 0o600)
	}
	secret := r.Git("hash-object", filepath.Join(outside, "f.txt"))
	_ = os.RemoveAll(filepath.Join(r.Dir, "dir"))
	_ = os.RemoveAll(filepath.Join(r.Dir, "sub"))
	_ = os.Symlink(outside, filepath.Join(r.Dir, "dir"))
	_ = os.MkdirAll(filepath.Join(r.Dir, "sub"), 0o755)
	_ = os.Symlink(filepath.Join(outside, "deep"), filepath.Join(r.Dir, "sub", "deep"))
	f := frozenT(t, r.Dir, Options{})
	if f.Candidate == nil || f.Assessable {
		t.Fatalf("a symlinked parent must make the candidate not assessable: %+v", f.Result)
	}
	reasons := strings.Join(f.Reasons, ";")
	for _, p := range []string{"dir/f.txt", "sub/deep/g.txt"} {
		if !strings.Contains(reasons, "symlinked parent directory: "+p) {
			t.Errorf("no reason for %s: %v", p, f.Reasons)
		}
	}
	if _, err := f.g.out("cat-file", "-e", secret); err == nil {
		t.Error("content outside the repository was hashed into the candidate")
	}
	ls, _ := f.g.out("ls-tree", "-r", f.Candidate.Tree)
	if strings.Contains(ls, "f.txt") || strings.Contains(ls, "g.txt") {
		t.Errorf("paths behind a symlinked parent must be left out:\n%s", ls)
	}
}
