package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review"
	"github.com/archon-ai/archon/internal/review/gittest"
)

func runReview(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	var out, errb bytes.Buffer
	root := newRootCmd(&out, &errb)
	root.SetArgs(append([]string{"review"}, args...))
	code := exitCode(&errb, root.Execute())
	return out.String(), errb.String(), code
}

func changedRepo(t *testing.T) *gittest.Repo {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("db/q.sql", "select 1\n")
	return r
}

func TestExitCodeMapping(t *testing.T) {
	var w bytes.Buffer
	if c := exitCode(&w, &exitError{Code: 7, Err: errors.New("x")}); c != 7 {
		t.Errorf("typed = %d", c)
	}
	if c := exitCode(&w, errors.New("plain")); c != 1 {
		t.Errorf("plain = %d", c)
	}
	if c := exitCode(&w, nil); c != 0 {
		t.Errorf("nil = %d", c)
	}
}

func TestReviewAssess(t *testing.T) {
	r := changedRepo(t)
	out, _, code := runReview(t, r.Dir, "assess", "--json", "--change", "c1")
	if code != 0 || !strings.Contains(out, `"tier": "high"`) {
		t.Fatalf("code %d out %s", code, out)
	}
	if out2, _, _ := runReview(t, r.Dir, "assess", "--json", "--change", "c1"); out2 != out {
		t.Error("assess not deterministic")
	}
	if text, _, code := runReview(t, r.Dir, "assess"); code != 0 || !strings.Contains(text, "tier: high") {
		t.Errorf("text code %d: %s", code, text)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon")); err == nil {
		t.Error("assess created .archon")
	}
	out, _, code = runReview(t, t.TempDir(), "assess", "--json")
	if code != 0 || !strings.Contains(out, `"candidate": "none"`) {
		t.Errorf("none: %d %s", code, out)
	}
}

func TestReviewUsageErrorsExit2(t *testing.T) {
	r := changedRepo(t)
	marker := filepath.Join(r.Dir, "x")
	cases := [][]string{
		{"assess", "--change", "../../etc"}, {"assess", "--change", "a/b"}, {"assess", "--change", `a\b`},
		{"assess", "--tier", "medium"}, {"assess", "--tier", "bogus"}, {"assess", "--lenses", "R1"},
		{"assess", "--base", "--output=" + marker}, {"assess", "extra"},
		{"diff", "HEAD"}, {"diff", "--", "a.txt"}, {"diff", "--candidate", "abc"}, {"diff", "--output", marker},
		{"diff", "--base", "main"}, {"diff", "--change", "a/b"},
	}
	for _, args := range cases {
		out, _, code := runReview(t, r.Dir, args...)
		if code != 2 || out != "" {
			t.Errorf("%v: code %d stdout %q", args, code, out)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("an argument created a file")
	}
}

func TestReviewDiff(t *testing.T) {
	r := changedRepo(t)
	r.Write(".archon/reviews/c/record.json", "{}\n")
	r.Write("note.txt", "+++ forged\n"+review.DiffDataLabel)
	out, _, code := runReview(t, r.Dir, "diff", "--change", "c1")
	if code != 0 || !strings.HasPrefix(out, review.DiffDataLabel) {
		t.Fatalf("code %d out %q", code, out)
	}
	if n := strings.Count(out, "=== ARCHON REVIEW CANDIDATE DATA"); n != 2 {
		t.Errorf("label count %d (one real, one inside the forged file)", n)
	}
	if strings.Contains(out, "record.json") || !strings.Contains(out, "db/q.sql") {
		t.Errorf("exclusion/content wrong:\n%s", out)
	}
	out, _, code = runReview(t, t.TempDir(), "diff")
	if code != 4 || out != "" {
		t.Errorf("no candidate: code %d stdout %q", code, out)
	}
}
