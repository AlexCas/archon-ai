package closing

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type gitRunner struct{ dir string }

func (g gitRunner) run(args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", g.dir, "--no-pager", "-c", "core.quotePath=false", "-c", "color.ui=false"}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

func (g gitRunner) lines(args ...string) ([]string, error) {
	out, err := g.run(args...)
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(out, "\n"), nil
}

// checkBranch reports why the closing commit cannot be made from here.
func (g gitRunner) checkBranch() (problems []string, err error) {
	if _, err := g.run("rev-parse", "--show-toplevel"); err != nil {
		return nil, fmt.Errorf("%w: a close needs a git repository: %v", ErrNotReady, err)
	}
	branch, err := g.run("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		problems = append(problems, "HEAD is detached; check out the work branch")
	}
	defaults := []string{"main", "master"}
	if ref, err := g.run("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		defaults = append(defaults, strings.TrimPrefix(ref, "origin/"))
	}
	if slices.Contains(defaults, branch) {
		problems = append(problems, "the current branch is the default one ("+branch+"); create the work branch first")
	}
	staged, err := g.lines("diff", "--cached", "--name-only")
	if err != nil {
		return nil, err
	}
	if len(staged) > 0 {
		problems = append(problems, "the closing commit holds only the archive, but these files are staged: "+strings.Join(staged, ", "))
	}
	return problems, nil
}

// missingCommits reports the recorded commits that are not part of the branch.
func (g gitRunner) missingCommits(base string, recorded []taskCommit) (problems []string) {
	revs := "HEAD"
	if base != "" {
		revs = base + "..HEAD"
	}
	branch, err := g.lines("rev-list", revs)
	if err != nil {
		return []string{err.Error()}
	}
	for _, r := range recorded {
		if !slices.ContainsFunc(branch, func(c string) bool { return strings.HasPrefix(c, r.sha) }) {
			problems = append(problems, fmt.Sprintf("%s records commit %s, which is not on this branch", r.task, r.sha))
		}
	}
	return problems
}

// uncommitted lists changed and untracked files outside the given paths.
func (g gitRunner) uncommitted(except ...string) ([]string, error) {
	args := []string{"status", "--porcelain", "--untracked-files=normal", "--", "."}
	for _, p := range except {
		args = append(args, ":(exclude)"+p)
	}
	entries, err := g.lines(args...)
	for i, e := range entries {
		entries[i] = strings.TrimSpace(e[2:])
	}
	return entries, err
}

func (g gitRunner) inHead(rel string) bool {
	out, err := g.run("ls-tree", "HEAD", "--", rel)
	return err == nil && out != ""
}

// stage adds the given paths, deletions included. git rejects a path it does
// not know, so a path that neither exists nor is tracked is left out.
func (g gitRunner) stage(paths ...string) error {
	args := []string{"add", "-A", "--"}
	for _, p := range paths {
		tracked, err := g.run("ls-files", "--", p)
		if err != nil {
			return err
		}
		if _, statErr := os.Lstat(filepath.Join(g.dir, filepath.FromSlash(p))); statErr == nil || tracked != "" {
			args = append(args, p)
		}
	}
	_, err := g.run(args...)
	return err
}
