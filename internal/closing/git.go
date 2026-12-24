package closing

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type gitRunner struct{ dir string }

func (g gitRunner) command(args ...string) *exec.Cmd {
	return exec.Command("git", append([]string{"-C", g.dir, "--no-pager", "-c", "core.quotePath=false", "-c", "color.ui=false"}, args...)...)
}

func (g gitRunner) run(args ...string) (string, error) {
	cmd := g.command(args...)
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

// unstage puts the index entries of the given paths back to HEAD.
func (g gitRunner) unstage(paths ...string) error {
	staged, err := g.lines(append([]string{"diff", "--cached", "--name-only", "--no-renames", "--"}, paths...)...)
	if err != nil || len(staged) == 0 {
		return err
	}
	_, err = g.run(append([]string{"reset", "-q", "--"}, paths...)...)
	return err
}

// ignored lists the archived paths that git would leave out of the commit: the
// map, the files the close writes, and every file of the change that it does
// not ignore today.
func (g gitRunner) ignored(old, dest string) ([]string, error) {
	files, err := g.lines("ls-files", "--cached", "--others", "--exclude-standard", "--", old)
	if err != nil {
		return nil, err
	}
	paths := []string{"openspec/map.md", dest + "/report.md", dest + "/review-summary.md"}
	for _, f := range files {
		paths = append(paths, dest+strings.TrimPrefix(f, old))
	}
	cmd := g.command("check-ignore", "-z", "--stdin")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00"))
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 { // none is ignored
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("git check-ignore: %w", err)
	}
	return strings.Split(strings.TrimRight(string(out), "\x00"), "\x00"), nil
}
