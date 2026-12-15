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
