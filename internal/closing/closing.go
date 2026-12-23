// Package closing ends a change on the feature route: it checks that the work
// recorded in feature.md is finished and reviewed, writes the report of what was
// done, and archives the folder. It stages the result and never commits.
package closing

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/archon-ai/archon/internal/mapgen"
	"github.com/archon-ai/archon/internal/review"
)

var (
	// ErrNotReady means the change has unfinished work; the error lists all of it.
	ErrNotReady = errors.New("the change is not ready to close")
	// ErrUsage means the request itself is wrong.
	ErrUsage = errors.New("invalid request")
)

const sessionFile = "SESSION_STATUS.md"

// Options configures a close.
type Options struct {
	Change string
	// Decision is what the user said when the review cannot pass: it is escalated
	// or no candidate can be frozen.
	Decision string
	Check    bool // report only, write nothing
	Now      time.Time
}

// Result says where the archive is and what the leader should know before the
// commit.
type Result struct {
	Archive  string // slash-separated, relative to the project
	Resumed  bool   // an earlier close was interrupted after the move
	Warnings []string
}

type closer struct {
	dir    string
	o      Options
	git    gitRunner
	old    string // openspec/changes/{name}
	date   string
	doc    *document
	base   string
	review reviewState
}

// Close checks the change and, unless o.Check is set, archives and stages it.
func Close(dir string, o Options) (*Result, error) {
	if err := review.ValidateChange(o.Change); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUsage, err)
	}
	if o.Change == "archive" {
		return nil, fmt.Errorf("%w: %q is not a change", ErrUsage, o.Change)
	}
	if o.Decision = strings.TrimSpace(o.Decision); strings.ContainsFunc(o.Decision, unicode.IsControl) || len(o.Decision) > 2000 {
		return nil, fmt.Errorf("%w: --decision must be one line of at most 2000 bytes", ErrUsage)
	}
	c := &closer{dir: dir, o: o, git: gitRunner{dir}, old: "openspec/changes/" + o.Change, date: o.Now.Format(time.DateOnly)}
	fi, err := os.Lstat(c.abs(c.old))
	if errors.Is(err, fs.ErrNotExist) {
		return c.resume()
	}
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("%w: %s is not a folder", ErrUsage, c.old)
	}
	res := &Result{Archive: "openspec/changes/archive/" + c.date + "-" + o.Change}
	if err := c.check(res); err != nil {
		return nil, err
	}
	if o.Check {
		return res, nil
	}
	if err := c.archive(res.Archive); err != nil {
		return nil, err
	}
	return res, c.finish(res)
}

func (c *closer) abs(rel string) string { return filepath.Join(c.dir, filepath.FromSlash(rel)) }

// check collects every reason the change cannot be closed. It writes nothing.
func (c *closer) check(res *Result) error {
	if _, err := os.Lstat(c.abs(c.old + "/state.yaml")); err == nil {
		return fmt.Errorf("%w: %s has a state.yaml, so it is on the SDD route; use sdd-archive", ErrUsage, c.old)
	}
	text, err := os.ReadFile(c.abs(c.old + "/feature.md"))
	if err != nil {
		return fmt.Errorf("%w: read the feature document: %v", ErrNotReady, err)
	}
	if _, err := os.Lstat(c.abs(res.Archive)); err == nil {
		return fmt.Errorf("%w: %s already exists", ErrNotReady, res.Archive)
	}
	var problems []string
	c.doc, problems = parseDocument(string(text))
	branch, err := c.git.checkBranch()
	if err != nil {
		return err
	}
	problems = append(problems, branch...)
	c.review, err = reviewOf(c.dir, c.o.Change)
	if err != nil {
		return err
	}
	c.base = c.review.base
	problems = append(problems, c.git.missingCommits(c.base, c.doc.commits)...)
	gate, needsUser := c.review.gate(c.doc.highRisk, c.o)
	if len(problems) == 0 && needsUser {
		return fmt.Errorf("%w: %s", review.ErrNeedsDecision, gate)
	}
	if gate != "" {
		problems = append(problems, gate)
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w:\n- %s", ErrNotReady, strings.Join(problems, "\n- "))
	}
	dirty, err := c.git.uncommitted(c.old, sessionFile)
	if err != nil {
		return err
	}
	if len(dirty) > 0 {
		res.Warnings = append(res.Warnings, "uncommitted files stay out of the closing commit; commit them first if they belong to the change: "+strings.Join(dirty, ", "))
	}
	return nil
}

// archive writes the closing files into the change folder and moves it. A
// failure before the move restores the folder.
func (c *closer) archive(dest string) (err error) {
	report, err := c.report()
	if err != nil {
		return err
	}
	outcome := "review " + c.review.line()
	entries := []string{fmt.Sprintf("- %s: closed with `archon close`; %s.", c.date, outcome)}
	if c.o.Decision != "" {
		entries = append(entries, fmt.Sprintf("- %s, the user's decision to close, verbatim: %q", c.date, c.o.Decision))
	}
	undo := func() {}
	defer func() {
		if err != nil {
			undo()
			err = fmt.Errorf("nothing was archived: %w", err)
		}
	}()
	write := func(name, content string) error {
		p := c.abs(c.old + "/" + name)
		before, readErr := os.ReadFile(p)
		if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
			return readErr
		}
		prev := undo
		undo = func() {
			if readErr != nil {
				_ = os.Remove(p)
			} else {
				_ = os.WriteFile(p, before, 0o644)
			}
			prev()
		}
		return os.WriteFile(p, []byte(content), 0o644)
	}
	for _, f := range [][2]string{
		{"report.md", report},
		{"review-summary.md", c.review.summary},
		{"feature.md", c.doc.closed("None: closed on "+c.date+".", entries)},
	} {
		if err := write(f[0], f[1]); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(c.abs("openspec/changes/archive"), 0o755); err != nil {
		return err
	}
	return os.Rename(c.abs(c.old), c.abs(dest))
}

// resume finishes a close that stopped after the move. An archived folder that
// is already in HEAD is a closed change, not an interrupted one.
func (c *closer) resume() (*Result, error) {
	archived, err := mapgen.ArchivedChangeNames(c.dir)
	if err != nil {
		return nil, err
	}
	for _, a := range slices.Backward(archived) {
		if a.Name != c.o.Change {
			continue
		}
		rel := "openspec/changes/archive/" + a.Dir
		if c.git.inHead(rel) {
			return nil, fmt.Errorf("%w: %s is already archived in %s", ErrUsage, c.o.Change, rel)
		}
		if _, err := os.Stat(c.abs(rel + "/report.md")); err != nil {
			continue
		}
		res := &Result{Archive: rel, Resumed: true}
		if c.o.Check {
			return res, nil
		}
		return res, c.finish(res)
	}
	return nil, fmt.Errorf("%w: no folder %s", ErrUsage, c.old)
}

// finish does the steps after the move. Each one can run again, so a failure
// here is fixed by running the command once more.
func (c *closer) finish(res *Result) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("the folder is already in %s; fix this and run the same command again to finish: %w", res.Archive, err)
		}
	}()
	if err := c.moveSession(res.Archive); err != nil {
		return err
	}
	rel := func(p string) string { return strings.TrimPrefix(p, "openspec/") }
	if err := mapgen.RewriteMove(c.dir, rel(c.old), rel(res.Archive)); err != nil {
		return err
	}
	if err := mapgen.Generate(c.dir); err != nil {
		return err
	}
	issues, err := mapgen.Check(c.dir)
	if err != nil {
		return err
	}
	for _, i := range issues { // only what this close can have broken
		if strings.HasPrefix(filepath.ToSlash(i.File), res.Archive+"/") || strings.Contains(i.Detail, "changes/"+c.o.Change+"/") {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s: %s", i.File, i.Kind, i.Detail))
		}
	}
	return c.git.stage(c.old, res.Archive, "openspec/map.md", sessionFile)
}

var (
	activeChange = regexp.MustCompile(`(?m)^- \*\*Active change\*\*: *(\S+)\s*$`)
	nextStep     = regexp.MustCompile(`(?m)^(- \*\*Next step\*\*:).*$`)
)

// moveSession archives SESSION_STATUS.md when it points to this change.
func (c *closer) moveSession(dest string) error {
	b, err := os.ReadFile(c.abs(sessionFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if m := activeChange.FindSubmatch(b); m == nil || strings.Trim(string(m[1]), "`") != c.o.Change {
		return nil
	}
	b = nextStep.ReplaceAll(b, []byte("$1 delivery"))
	if err := os.WriteFile(c.abs(path.Join(dest, sessionFile)), b, 0o644); err != nil {
		return err
	}
	return os.Remove(c.abs(sessionFile))
}
