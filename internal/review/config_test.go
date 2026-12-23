package review

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func parse(t *testing.T, yml string) (*Config, error) {
	t.Helper()
	return parseConfig([]byte(yml))
}

func TestConfigAbsentIsEmpty(t *testing.T) {
	for _, y := range []string{"", "judge:\n  enabled: false\n", "review:\n"} {
		c, err := parse(t, y)
		if err != nil || len(c.Paths) != 0 || len(c.Signals) != 0 {
			t.Errorf("%q: %v %+v", y, err, c)
		}
	}
	if c, err := LoadConfig(t.TempDir()); err != nil || c == nil {
		t.Errorf("missing file: %v", err)
	}
}

func TestConfigRejectsWithYAMLPath(t *testing.T) {
	cases := map[string]string{
		"review:\n  remove:\n    data: {paths: [a]}\n":                                    "review.remove",
		"review:\n  tier: low\n":                                                          "review.tier",
		"review:\n  lenses: [R1]\n":                                                       "review.lenses",
		"review:\n  add:\n    no_regression_test: {paths: [a]}\n":                         "review.add.no_regression_test",
		"review:\n  add:\n    data:\n      remove: [a]\n":                                 "review.add.data.remove",
		"review:\n  add:\n    data:\n      signals: ['(']\n":                              "review.add.data.signals[0]",
		"review:\n  add:\n    data:\n      paths: ['']\n":                                 "review.add.data.paths[0]",
		"review:\n  add:\n    data:\n      paths: ['/abs/**']\n":                          "review.add.data.paths[0]",
		"review:\n  add:\n    data:\n      paths: ['a[b']\n":                              "review.add.data.paths[0]",
		"review:\n  add:\n    data:\n      paths: [{x: 1}]\n":                             "review.add.data.paths[0]",
		"review:\n  add:\n    data:\n      paths: " + manyItems(51) + "\n":                "review.add.data.paths",
		"review:\n  add:\n    data:\n      paths: ['" + strings.Repeat("a", 201) + "']\n": "review.add.data.paths[0]",
		"review: [x]\n": "review",
	}
	for y, want := range cases {
		_, err := parse(t, y)
		if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want ErrConfig with %q", y, err, want)
		}
	}
}

func manyItems(n int) string { return "[" + strings.TrimSuffix(strings.Repeat("a,", n), ",") + "]" }

func TestConfigRejectsGlobsThatNeverMatch(t *testing.T) {
	for _, g := range []string{"./billing/**", "billing/", "a//b", "a/../b", ""} {
		if _, err := parse(t, "review: {add: {data: {paths: ['"+g+"']}}}\n"); !errors.Is(err, ErrConfig) {
			t.Errorf("%q accepted: %v", g, err)
		}
	}
}

func TestConfigAddRaisesTierAndEmptyKeepsDefaults(t *testing.T) {
	c, err := parse(t, "review:\n  add:\n    data:\n      paths: ['billing/**']\n    security: {paths: []}\n")
	if err != nil {
		t.Fatal(err)
	}
	cs := Classify(ts("billing/x.txt"), c.Paths, nil)
	if got := catNames(cs); len(got) != 1 || got[0] != "Data" || tierOf(cs, true, true) != High {
		t.Errorf("billing/** must make Data high: %v", got)
	}
	if cs := Classify(ts("internal/auth/x.go"), c.Paths, nil); cs[0].ID != "Security" {
		t.Errorf("empty security must keep defaults: %v", cs)
	}
}

func TestConfigAddSignalsAndJudgeIgnored(t *testing.T) {
	c, err := parse(t, "judge:\n  enabled: false\nreview:\n  add:\n    concurrency:\n      signals: ['(?i)mutex']\n")
	if err != nil || len(c.Signals["Concurrency"]) != 1 {
		t.Fatalf("%v %+v", err, c)
	}
}

func TestInvalidConfigFailsBeforeGit(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("b.txt", "b\n")
	r.Write(".archon/config.yaml", "review:\n  tier: low\n")
	if _, err := Assess(r.Dir, "c", Options{Base: "no-such-ref"}, ""); !errors.Is(err, ErrConfig) {
		t.Errorf("assess: %v", err)
	}
	if _, err := Start(r.Dir, "c", StartOptions{Base: "no-such-ref"}); !errors.Is(err, ErrConfig) {
		t.Errorf("start: %v", err)
	}
	if _, err := Correct(r.Dir, "c", ""); !errors.Is(err, ErrConfig) {
		t.Errorf("correct: %v", err)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon", "reviews")); err == nil {
		t.Error("store created")
	}
}

func TestAssessUsesAddedPaths(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Write("billing/x.txt", "b\n")
	r.Write(".archon/config.yaml", "review:\n  add:\n    data:\n      paths: ['billing/**']\n")
	rep, err := Assess(r.Dir, "c", Options{}, "")
	if err != nil || rep.Tier != High {
		t.Fatalf("%v %+v", err, rep)
	}
}
