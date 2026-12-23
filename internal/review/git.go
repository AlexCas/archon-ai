// Package review is the deterministic ODD review controller: it freezes a
// candidate from git through one hardened runner. It has no LLM client.
package review

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ErrGitUnavailable means no git binary is on PATH.
var ErrGitUnavailable = errors.New("git unavailable")

// GitError is a failed git invocation.
type GitError struct {
	Args   []string
	Stderr string
	Err    error
}

func (e *GitError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(e.Args, " "), e.Err, strings.TrimSpace(e.Stderr))
}

func (e *GitError) Unwrap() error { return e.Err }

// runner executes git with repository-configured code paths disabled.
type runner struct {
	git   string
	root  string
	tmp   string   // private dir: empty hooks dir, empty graft file, temp objects/index
	extra []string // env applied to every call (temp object store)
}

func newRunner(root string) (*runner, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, ErrGitUnavailable
	}
	tmp, err := os.MkdirTemp("", "archon-review-")
	if err != nil {
		return nil, err
	}
	if err := os.Mkdir(filepath.Join(tmp, "hooks"), 0o700); err == nil {
		err = os.WriteFile(filepath.Join(tmp, "empty"), nil, 0o600)
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
		return nil, err
	}
	return &runner{git: git, root: root, tmp: tmp}, nil
}

func (r *runner) close() { _ = os.RemoveAll(r.tmp) }

// env drops every inherited GIT_* key (GIT_DIR, GIT_INDEX_FILE and
// GIT_CONFIG_PARAMETERS would redirect git), then sets the hardened keys.
func (r *runner) env(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(kv), "GIT_") {
			env = append(env, kv)
		}
	}
	env = append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_NO_REPLACE_OBJECTS=1", "GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0", "GIT_NO_LAZY_FETCH=1", "GIT_GRAFT_FILE="+filepath.Join(r.tmp, "empty"), "LC_ALL=C")
	return append(append(env, r.extra...), extra...)
}

func (r *runner) argv(args []string) []string {
	a := []string{"-C", r.root, "--no-pager",
		"-c", "core.fsmonitor=false", "-c", "core.hooksPath=" + filepath.Join(r.tmp, "hooks"),
		"-c", "core.untrackedCache=false", "-c", "core.quotePath=false",
		"-c", "submodule.recurse=false", "-c", "protocol.allow=never", args[0]}
	switch args[0] {
	case "diff", "diff-tree", "diff-index", "diff-files":
		// Without --ignore-submodules=none, "ignore = all" in the candidate's own
		// .gitmodules hides a submodule change.
		a = append(a, "--no-ext-diff", "--no-textconv", "--no-color", "--ignore-submodules=none")
	}
	return append(a, args[1:]...)
}

func (r *runner) run(stdin string, env []string, args ...string) (string, error) {
	cmd := exec.Command(r.git, r.argv(args)...)
	cmd.Env = r.env(env...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", &GitError{Args: args, Stderr: errb.String(), Err: err}
	}
	return out.String(), nil
}

func (r *runner) out(args ...string) (string, error) { return r.run("", nil, args...) }

// splitZ splits NUL-terminated git output.
func splitZ(s string) []string {
	s = strings.TrimSuffix(s, "\x00")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}
