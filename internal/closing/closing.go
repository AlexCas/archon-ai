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
	"github.com/archon-ai/archon/internal/route"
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
	Warnings []string
}

type closer struct {
	dir     string
	o       Options
	git     gitRunner
	old     string // openspec/changes/{name}
	backup  string // where the original folder waits until the close succeeds
	date    string
	session bool // SESSION_STATUS.md points to this change

	// Set by check, used by archive.
	doc    *document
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
	c := &closer{dir: dir, o: o, git: gitRunner{dir}, old: "openspec/changes/" + o.Change,
		backup: ".archon/closing/" + o.Change, date: o.Now.Format(time.DateOnly)}
	if err := c.locate(); err != nil {
		return nil, err
	}
	res := &Result{Archive: "openspec/changes/archive/" + c.date + "-" + o.Change}
	if err := c.check(res); err != nil {
		return nil, err
	}
	if o.Check {
		return res, nil
	}
	if err := c.archive(res); err != nil {
		return nil, fmt.Errorf("nothing was archived: %w", err)
	}
	return res, nil
}

func (c *closer) abs(rel string) string { return filepath.Join(c.dir, filepath.FromSlash(rel)) }

func (c *closer) exists(rel string) bool {
	_, err := os.Lstat(c.abs(rel))
	return err == nil
}

// locate checks that the change folder is there and says where it went if not.
func (c *closer) locate() error {
	if c.exists(c.backup) { // only a killed close leaves it
		return fmt.Errorf("%w: an earlier close was interrupted; delete its unfinished folder in openspec/changes/archive, if any, and move %s back to %s",
			ErrNotReady, c.backup, c.old)
	}
	fi, err := os.Lstat(c.abs(c.old))
	if err == nil && fi.IsDir() {
		return nil
	}
	if err == nil {
		return fmt.Errorf("%w: %s is not a folder", ErrUsage, c.old)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	archived, err := mapgen.ArchivedChangeNames(c.dir)
	if err != nil {
		return err
	}
	for _, a := range slices.Backward(archived) {
		if a.Name == c.o.Change {
			return fmt.Errorf("%w: %s is already archived in openspec/changes/archive/%s", ErrUsage, c.o.Change, a.Dir)
		}
	}
	return fmt.Errorf("%w: no folder %s", ErrUsage, c.old)
}

// check collects every reason the change cannot be closed, and loads the
// document and the review that archive needs. It writes nothing.
func (c *closer) check(res *Result) error {
	if c.exists(c.old + "/state.yaml") {
		return fmt.Errorf("%w: %s has a state.yaml, so it is on the SDD route; use sdd-archive", ErrUsage, c.old)
	}
	text, err := os.ReadFile(c.abs(c.old + "/feature.md"))
	if err != nil {
		return fmt.Errorf("%w: read the feature document: %v", ErrNotReady, err)
	}
	var problems []string
	c.doc, problems = parseDocument(string(text))
	if c.exists(res.Archive) {
		problems = append(problems, res.Archive+" already exists")
	}
	if fi, err := os.Lstat(c.abs("openspec/changes/archive")); err == nil && !fi.IsDir() {
		problems = append(problems, "openspec/changes/archive is not a folder")
	}
	for _, name := range []string{"feature.md", "report.md", "review-summary.md", sessionFile} {
		if fi, err := os.Lstat(c.abs(c.old + "/" + name)); err == nil && !fi.Mode().IsRegular() {
			problems = append(problems, name+" is not a regular file") // writing would follow a link
		}
	}
	branch, err := c.git.checkBranch()
	if err != nil {
		return err
	}
	problems = append(problems, branch...)
	c.review, err = reviewOf(c.dir, c.o.Change)
	if err != nil {
		return err
	}
	problems = append(problems, c.git.missingCommits(c.review.base, c.doc.commits)...)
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
	return c.checkOtherWork(res)
}

// checkOtherWork warns about uncommitted files the closing commit leaves out.
func (c *closer) checkOtherWork(res *Result) error {
	own := []string{c.old}
	if fi, err := os.Lstat(c.abs(sessionFile)); err == nil && fi.Mode().IsRegular() {
		b, err := os.ReadFile(c.abs(sessionFile))
		if err != nil {
			return err
		}
		name, _ := route.ParseActiveChange(string(b))
		if c.session = name == c.o.Change; c.session {
			own = append(own, sessionFile)
		}
	}
	dirty, err := c.git.uncommitted(own...)
	if len(dirty) > 0 {
		res.Warnings = append(res.Warnings, "uncommitted files stay out of the closing commit; commit them first if they belong to the change: "+strings.Join(dirty, ", "))
	}
	return err
}

// archive builds the archived folder from a copy, while the original waits in
// c.backup. Any failure puts everything back, so there is nothing to resume.
func (c *closer) archive(res *Result) (err error) {
	report, err := c.report()
	if err != nil {
		return err
	}
	var undo []func() error
	defer func() {
		if err == nil {
			return
		}
		for _, f := range slices.Backward(undo) {
			if uerr := f(); uerr != nil {
				err = fmt.Errorf("%w; and the project could not be restored: %v", err, uerr)
			}
		}
	}()
	// keep restores a file that the close replaces or removes.
	keep := func(rel string) error {
		b, err := os.ReadFile(c.abs(rel))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		undo = append(undo, func() error {
			if b == nil {
				if err := os.Remove(c.abs(rel)); !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				return nil
			}
			return os.WriteFile(c.abs(rel), b, 0o644)
		})
		return nil
	}

	if err := os.MkdirAll(c.abs(path.Dir(c.backup)), 0o755); err != nil {
		return err
	}
	dropBackupDir := func() error { // left alone when something else is in it
		_ = os.Remove(c.abs(path.Dir(c.backup)))
		_ = os.Remove(c.abs(".archon"))
		return nil
	}
	undo = append(undo, dropBackupDir)
	if err := os.Rename(c.abs(c.old), c.abs(c.backup)); err != nil {
		return err
	}
	undo = append(undo, func() error { return os.Rename(c.abs(c.backup), c.abs(c.old)) })
	undo = append(undo, func() error { return os.RemoveAll(c.abs(res.Archive)) })
	if err := os.CopyFS(c.abs(res.Archive), os.DirFS(c.abs(c.backup))); err != nil {
		return err
	}
	if err := c.writeRecords(res.Archive, report); err != nil {
		return err
	}
	if c.session {
		if err := keep(sessionFile); err != nil {
			return err
		}
		if err := c.moveSession(res.Archive); err != nil {
			return err
		}
	}
	if err := keep("openspec/map.md"); err != nil {
		return err
	}
	if err := c.relink(res); err != nil {
		return err
	}
	own := []string{c.old, res.Archive, "openspec/map.md"}
	if c.session {
		own = append(own, sessionFile)
	}
	if err := c.git.stage(own...); err != nil {
		return err
	}
	if err := os.RemoveAll(c.abs(c.backup)); err != nil {
		res.Warnings = append(res.Warnings, "delete "+c.backup+" by hand: "+err.Error())
		return nil
	}
	return dropBackupDir()
}

// writeRecords writes the closing files into the archived folder.
func (c *closer) writeRecords(dest, report string) error {
	entries := []string{fmt.Sprintf("- %s: closed with `archon close`; review %s.", c.date, c.review.line())}
	if c.o.Decision != "" {
		entries = append(entries, fmt.Sprintf("- %s, the user's decision to close, verbatim: %q", c.date, c.o.Decision))
	}
	for _, f := range [][2]string{
		{"report.md", report},
		{"review-summary.md", c.review.summary},
		{"feature.md", c.doc.closed("None: closed on "+c.date+".", entries)},
	} {
		if err := os.WriteFile(c.abs(dest+"/"+f[0]), []byte(f[1]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// relink adapts the relative links to the new location, regenerates the map and
// warns about the links that do not resolve afterwards.
func (c *closer) relink(res *Result) error {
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
	return nil
}

var nextStep = regexp.MustCompile(`(?m)^(- \*\*Next step\*\*:).*$`)

// moveSession moves SESSION_STATUS.md into the archived folder.
func (c *closer) moveSession(dest string) error {
	b, err := os.ReadFile(c.abs(sessionFile))
	if err != nil {
		return err
	}
	b = nextStep.ReplaceAll(b, []byte("$1 delivery"))
	if err := os.WriteFile(c.abs(dest+"/"+sessionFile), b, 0o644); err != nil {
		return err
	}
	return os.Remove(c.abs(sessionFile))
}
