package review

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func newRunnerT(t *testing.T, dir string) *runner {
	t.Helper()
	g, err := newRunner(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(g.close)
	return g
}

func TestEnvScrubsInheritedGit(t *testing.T) {
	r := gittest.New(t)
	for _, k := range []string{"GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE", "GIT_CONFIG_PARAMETERS"} {
		t.Setenv(k, "/nonexistent")
	}
	g := newRunnerT(t, r.Dir)
	own := map[string]bool{"GIT_CONFIG_NOSYSTEM": true, "GIT_NO_REPLACE_OBJECTS": true, "GIT_OPTIONAL_LOCKS": true,
		"GIT_TERMINAL_PROMPT": true, "GIT_NO_LAZY_FETCH": true, "GIT_GRAFT_FILE": true}
	seen := map[string]string{}
	for _, kv := range g.env() {
		k, v, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "GIT_") {
			if !own[k] {
				t.Errorf("inherited %s leaked", k)
			}
			seen[k] = v
		}
	}
	if seen["GIT_CONFIG_NOSYSTEM"] != "1" || seen["GIT_NO_REPLACE_OBJECTS"] != "1" || len(seen) != len(own) {
		t.Errorf("own env wrong: %v", seen)
	}
	if _, err := g.out("rev-parse", "--show-toplevel"); err != nil {
		t.Fatalf("runner honoured inherited GIT_DIR: %v", err)
	}
}

func TestArgvOverridesAndDiffFamily(t *testing.T) {
	g := newRunnerT(t, t.TempDir())
	hooks := filepath.Join(g.tmp, "hooks")
	if fi, err := os.Stat(hooks); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("hooks dir: %v %v", fi, err)
	}
	a := strings.Join(g.argv([]string{"diff-tree", "-p", "A", "B"}), " ")
	for _, want := range []string{"--no-pager", "-c core.fsmonitor=false", "-c core.hooksPath=" + hooks,
		"-c core.untrackedCache=false", "-c core.quotePath=false", "-c submodule.recurse=false",
		"-c protocol.allow=never", "diff-tree --no-ext-diff --no-textconv --no-color --ignore-submodules=none -p A B"} {
		if !strings.Contains(a, want) {
			t.Errorf("argv missing %q in %s", want, a)
		}
	}
	if b := strings.Join(g.argv([]string{"ls-files", "-z"}), " "); strings.Contains(b, "--no-textconv") {
		t.Errorf("non-diff command got diff flags: %s", b)
	}
	g.close()
	if _, err := os.Stat(g.tmp); !os.IsNotExist(err) {
		t.Errorf("temp dir not removed: %v", err)
	}
}

func TestZParsingExactNames(t *testing.T) {
	r := gittest.New(t)
	names := []string{"a\nb.txt", "q\"uote.txt", "sp ace.txt", "é/ü.txt"}
	for _, n := range names {
		r.Write(n, "x")
	}
	r.Commit("init")
	out, err := newRunnerT(t, r.Dir).out("ls-files", "-z")
	if err != nil {
		t.Fatal(err)
	}
	got := splitZ(out)
	slices.Sort(got)
	want := slices.Clone(names)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestRepoConfigRunsNoCode(t *testing.T) {
	r := gittest.New(t)
	script, marker := r.Marker()
	r.Write("a.txt", "one\n")
	r.Write(".gitattributes", "* diff=x filter=x\n")
	r.Commit("one")
	r.Write("a.txt", "two\n")
	r.Commit("two")
	r.Write("a.txt", "three\n")
	hooks := filepath.Join(t.TempDir(), "hooks")
	_ = os.MkdirAll(hooks, 0o755)
	_ = os.Symlink(script, filepath.Join(hooks, "post-index-change"))
	for k, v := range map[string]string{"diff.external": script, "diff.x.textconv": script,
		"filter.x.clean": script, "core.fsmonitor": script, "core.hooksPath": hooks} {
		r.Git("config", k, v)
	}
	// Control: raw git does run the configured code, so the check below is meaningful.
	_ = exec.Command("git", "-C", r.Dir, "diff", "HEAD~1", "HEAD").Run()
	if _, err := os.Stat(marker); err != nil {
		t.Skip("control: raw git did not run configured scripts here")
	}
	_ = os.Remove(marker)
	g := newRunnerT(t, r.Dir)
	for _, args := range [][]string{{"diff", "HEAD~1", "HEAD"}, {"diff-tree", "-p", "HEAD~1", "HEAD"},
		{"hash-object", "-w", "--no-filters", "a.txt"}, {"ls-files", "-z", "-s"}, {"ls-files", "-z", "--others", "--exclude-standard"}} {
		_ = os.Remove(marker)
		if _, err := g.out(args...); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Fatalf("configured code ran under the hardened runner: %v", args)
		}
	}
}

func TestReplaceObjectsIgnored(t *testing.T) {
	r := gittest.New(t)
	r.Write("a.txt", "one\n")
	r.Commit("one")
	r.Write("a.txt", "two\n")
	r.Commit("two")
	want := r.Git("rev-parse", "HEAD^{tree}")
	r.Git("replace", "HEAD", "HEAD~1")
	if r.Git("rev-parse", "HEAD^{tree}") == want {
		t.Fatal("control: replace had no effect on raw git")
	}
	got, err := newRunnerT(t, r.Dir).out("rev-parse", "HEAD^{tree}")
	if err != nil || strings.TrimSpace(got) != want {
		t.Fatalf("got %q err %v want %q", got, err, want)
	}
}
