package closing

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/archon-ai/archon/internal/review"
	"github.com/archon-ai/archon/internal/review/gittest"
)

const doc = `# Login fix

Objective: users can sign in.

## Spec

- S1: "arregla el login". Check: sign in works.
- S2: "y el logout". Check: sign out works.

## Scope

- In: notes/
- Risk: RISK. Reason.

## Tasks

- T1 (S1, S2) inline, STATUS. RED then GREEN. Commit SHA.

## Result

- Changed: sign in and sign out work.
- Why: users were locked out.
- Tested: notes only.
- Not tested: nothing else.

## Next step

Close.

## Log

- L1 (2026-01-01, verbatim): "arregla el login"
`

var (
	day  = time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	dest = "openspec/changes/archive/2026-01-02-login-fix"
)

// changeRepo has a finished low-risk change on a work branch. edit receives the
// feature document before it is committed.
func changeRepo(t *testing.T, risk string, edit func(string) string) *gittest.Repo {
	t.Helper()
	r := gittest.New(t)
	r.Write("README.md", "x\n")
	r.Write("openspec/specs/auth/spec.md", "# auth\n")
	r.Commit("chore: start")
	r.Git("checkout", "-q", "-b", "work")
	r.Write("notes/login.md", "fixed\n")
	c := r.Commit("docs: fix login")
	text := strings.NewReplacer("RISK", risk, "STATUS", "done", "SHA", c[:7]).Replace(doc)
	if edit != nil {
		text = edit(text)
	}
	r.Write("openspec/changes/login-fix/feature.md", text)
	r.Write("SESSION_STATUS.md", "# Session Status\n\n- **Active change**: login-fix\n- **Next step**: close\n")
	r.Commit("docs: record the change")
	return r
}

func run(r *gittest.Repo, mod func(*Options)) (*Result, error) {
	o := Options{Change: "login-fix", Now: day}
	if mod != nil {
		mod(&o)
	}
	return Close(r.Dir, o)
}

func read(t *testing.T, r *gittest.Repo, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(r.Dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q in:\n%s", w, text)
		}
	}
}

// unchanged fails when anything in the worktree differs from HEAD.
func unchanged(t *testing.T, r *gittest.Repo) {
	t.Helper()
	if s := r.Git("status", "--porcelain"); s != "" {
		t.Errorf("the project was changed:\n%s", s)
	}
}

func TestCloseArchivesAndStages(t *testing.T) {
	r := changeRepo(t, "low", nil)
	res, err := run(r, nil)
	if err != nil || res.Archive != dest || len(res.Warnings) != 0 {
		t.Fatalf("%+v, %v", res, err)
	}
	report := read(t, r, dest+"/report.md")
	wantAll(t, report, "# login-fix", "- Changed: sign in and sign out work.", "- Not tested: nothing else.",
		"not required: tier passive", "docs: fix login", "A\tnotes/login.md")
	if strings.Contains(report, "openspec/changes/login-fix") || strings.Contains(report, "SESSION_STATUS.md") {
		t.Error("the report lists the change's own bookkeeping")
	}
	wantAll(t, read(t, r, dest+"/feature.md"), "None: closed on 2026-01-02.", "L1 (2026-01-01, verbatim)",
		"- 2026-01-02: closed with `archon close`; review not required: tier passive.")
	wantAll(t, read(t, r, dest+"/review-summary.md"), "- Change: login-fix", "- Verdict: none")
	wantAll(t, read(t, r, dest+"/SESSION_STATUS.md"), "**Next step**: delivery")
	wantAll(t, read(t, r, "openspec/map.md"), "2026-01-02-login-fix")
	for _, gone := range []string{"SESSION_STATUS.md", "openspec/changes/login-fix"} {
		if _, err := os.Stat(filepath.Join(r.Dir, gone)); err == nil {
			t.Errorf("%s was left behind", gone)
		}
	}
	if s := r.Git("diff", "--name-only") + r.Git("ls-files", "--others", "--exclude-standard"); s != "" {
		t.Errorf("not staged: %s", s)
	}
	if n := r.Git("rev-list", "--count", "HEAD"); n != "3" {
		t.Errorf("close committed: %s commits", n)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon")); err == nil {
		t.Error("the backup was left behind")
	}
	staged := r.Git("diff", "--cached")
	if _, err = run(r, nil); !errors.Is(err, ErrUsage) || !strings.Contains(err.Error(), "already archived in "+dest) {
		t.Errorf("closed twice: %v", err)
	}
	if r.Git("diff", "--cached") != staged {
		t.Error("a second run changed the archive")
	}
}

func TestCloseCheckWritesNothing(t *testing.T) {
	r := changeRepo(t, "low", nil)
	if res, err := run(r, func(o *Options) { o.Check = true }); err != nil || res.Archive != dest {
		t.Fatalf("%+v, %v", res, err)
	}
	unchanged(t, r)
}

func TestCloseRefusesUnfinishedWork(t *testing.T) {
	sub := func(old, new string) func(string) string {
		return func(s string) string { return strings.Replace(s, old, new, 1) }
	}
	cases := map[string]struct {
		edit func(string) string
		want string
	}{
		"pending task":       {sub("inline, done", "inline, pending"), "T1 is pending, not done"},
		"no tasks":           {sub("- T1", "- Work"), "no `- T1 (S1)"},
		"repeated task":      {sub("## Result", "- T1 (S1) inline, done. Commit abcdef1.\n\n## Result"), "T1 appears twice"},
		"uncovered spec":     {sub("(S1, S2)", "(S1)"), "no task covers S2"},
		"unknown spec":       {sub("(S1, S2)", "(S1-S3)"), "cites S3"},
		"unreadable ref":     {sub("(S1, S2)", "(S1, login)"), `cannot read the requirement "login"`},
		"no commit":          {func(s string) string { i := strings.Index(s, " Commit "); return s[:i] + s[i+len(" Commit 1234567."):] }, "T1 records no commit"},
		"no result":          {sub("## Result", "## Outcome"), `no "## Result" section`},
		"result placeholder": {sub("Not tested: nothing else.", "Not tested: TODO"), "`- Not tested: ...`"},
		"no risk":            {sub("- Risk: low.", "- Low risk."), "- Risk: low|medium|high"},
		"unfilled risk":      {sub("- Risk: low.", "- Risk: low|medium|high."), "- Risk: low|medium|high"},
		"two risks":          {sub("- Risk: low. Reason.", "- Risk: low. Reason.\n- Risk: high. Auth."), "more than one Risk line"},
		"no specs":           {sub("- S1:", "- One:"), "cites S1"},
		"repeated section":   {sub("## Log", "## Tasks\n\n## Log"), `two "## Tasks"`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, problems := parseDocument(c.edit(strings.NewReplacer("RISK", "low", "STATUS", "done", "SHA", "1234567").Replace(doc)))
			if got := strings.Join(problems, "\n"); !strings.Contains(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	t.Run("a missing section does not hide the rest", func(t *testing.T) {
		d, problems := parseDocument(strings.NewReplacer("RISK", "high", "STATUS", "pending", "SHA", "1234567", "## Result", "## Outcome").Replace(doc))
		wantAll(t, strings.Join(problems, "\n"), `no "## Result" section`, "T1 is pending")
		if !d.highRisk || len(problems) != 2 {
			t.Errorf("high risk %v, problems %q", d.highRisk, problems)
		}
	})
	t.Run("all at once", func(t *testing.T) {
		r := changeRepo(t, "high", func(s string) string {
			s = sub("## Result", "- T2 (S2) inline, in progress.\n\n## Result")(s)
			return sub("Tested: notes only.", "Tested:")(sub("Commit ", "Commits deadbee, ")(s))
		})
		_, err := run(r, nil)
		if !errors.Is(err, ErrNotReady) {
			t.Fatal(err)
		}
		wantAll(t, err.Error(), "T2 is in progress", "`- Tested: ...`", "commit deadbee, which is not on this branch",
			"start --change login-fix --tier high")
		unchanged(t, r)
	})
}

func TestCloseRefusesTheWrongPlace(t *testing.T) {
	t.Run("default branch", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		r.Git("checkout", "-q", "-B", "main")
		if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "default one (main)") {
			t.Errorf("%v", err)
		}
	})
	t.Run("staged files", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		r.Write("other.md", "x\n")
		r.Git("add", "other.md")
		if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "staged: other.md") {
			t.Errorf("%v", err)
		}
	})
	t.Run("SDD route", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		r.Write("openspec/changes/login-fix/state.yaml", "phase: apply\n")
		if _, err := run(r, nil); !errors.Is(err, ErrUsage) || !strings.Contains(err.Error(), "sdd-archive") {
			t.Errorf("%v", err)
		}
	})
	t.Run("names", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		for _, n := range []string{"", "../x", "archive", "missing"} {
			if _, err := run(r, func(o *Options) { o.Change = n }); !errors.Is(err, ErrUsage) {
				t.Errorf("%q: %v", n, err)
			}
		}
		unchanged(t, r)
	})
}

func TestCloseLeavesOtherWorkAlone(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write("mine.md", "x\n")
	r.Write("SESSION_STATUS.md", "- **Active change**: another\n")
	res, err := run(r, nil)
	if err != nil || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "mine.md") || !strings.Contains(res.Warnings[0], "SESSION_STATUS.md") {
		t.Fatalf("%+v, %v", res, err)
	}
	if s := r.Git("diff", "--cached", "--name-only"); strings.Contains(s, "mine.md") || strings.Contains(s, "SESSION_STATUS.md") {
		t.Errorf("staged the user's files: %s", s)
	}
	wantAll(t, read(t, r, "SESSION_STATUS.md"), "another")
}

func TestCloseSessionFile(t *testing.T) {
	// The router reads this looser form, so the close has to read it too.
	r := changeRepo(t, "low", nil)
	r.Git("rm", "-q", "--cached", "SESSION_STATUS.md")
	r.Write(".gitignore", "/SESSION_STATUS.md\n")
	r.Commit("chore: ignore the session")
	r.Write("SESSION_STATUS.md", "Active change: `login-fix`.\n")
	if _, err := run(r, nil); err != nil {
		t.Fatal(err)
	}
	wantAll(t, read(t, r, dest+"/SESSION_STATUS.md"), "login-fix")

	r = changeRepo(t, "low", nil)
	r.Write("SESSION_STATUS.md", "no pointer\n")
	r.Commit("chore: session")
	if res, err := run(r, nil); err != nil || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "names no active change") {
		t.Errorf("%+v, %v", res, err)
	}

	// An ignored file of another change must not reach git add.
	r = changeRepo(t, "low", nil)
	r.Git("rm", "-q", "--cached", "SESSION_STATUS.md")
	r.Write(".gitignore", "/SESSION_STATUS.md\n")
	r.Commit("chore: ignore the session")
	r.Write("SESSION_STATUS.md", "- **Active change**: another\n")
	if _, err := run(r, nil); err != nil {
		t.Fatal(err)
	}
}

func TestCloseWarnsAboutLinksItBreaks(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write("openspec/notes.md", "[doc](changes/login-fix/feature.md) [old](nowhere.md)\n")
	r.Commit("docs: link")
	res, err := run(r, nil)
	if err != nil || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "login-fix/feature.md") {
		t.Errorf("%+v, %v", res, err)
	}
}

func record(t *testing.T, r *gittest.Repo, lenses []string, finding string) {
	t.Helper()
	for _, l := range lenses {
		if err := review.RecordLens(r.Dir, "login-fix", l, []byte(`{"lens":"`+l+`","findings":[`+finding+`]}`)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCloseReviewGate(t *testing.T) {
	const blocking = `{"severity":"blocking","category":"correctness","confidence":"high","file":"notes/login.md","line":1,"text":"wrong"}`
	start := func(t *testing.T, r *gittest.Repo, tier string) *review.Record {
		t.Helper()
		rec, err := review.Start(r.Dir, "login-fix", review.StartOptions{Tier: tier})
		if err != nil {
			t.Fatal(err)
		}
		return rec
	}
	refuse := func(t *testing.T, r *gittest.Repo, want string) {
		t.Helper()
		if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	t.Run("high risk needs a high review", func(t *testing.T) {
		r := changeRepo(t, "high", nil)
		r.Write(".gitignore", ".archon/\n")
		r.Commit("chore: ignore")
		refuse(t, r, "archon review start --change login-fix --tier high")
		record(t, r, start(t, r, "medium").Lenses, "")
		refuse(t, r, "ran at tier medium")
	})
	t.Run("pass closes and is reported", func(t *testing.T) {
		r := changeRepo(t, "high", nil)
		rec := start(t, r, "high")
		refuse(t, r, "verdict is incomplete")
		record(t, r, rec.Lenses, "")
		if _, err := run(r, func(o *Options) { o.Decision = "close it" }); err == nil || !strings.Contains(err.Error(), "--decision applies only") {
			t.Errorf("a decision was accepted for a passing review: %v", err)
		}
		if _, err := run(r, nil); err != nil {
			t.Fatal(err)
		}
		wantAll(t, read(t, r, dest+"/report.md"), "Outcome: pass at tier high, 0 blocking and 0 advisory findings.")
		wantAll(t, read(t, r, dest+"/review-summary.md"), "- Verdict: pass")
	})
	t.Run("an edit after the review", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		record(t, r, start(t, r, "high").Lenses, "")
		r.Write("notes/login.md", "changed\n")
		refuse(t, r, "verdict is burned")
	})
	t.Run("escalated needs the user", func(t *testing.T) {
		r := changeRepo(t, "low", nil)
		record(t, r, start(t, r, "medium").Lenses, blocking)
		refuse(t, r, "verdict is fail")
		r.Write("notes/login.md", "second try\n")
		r.Commit("docs: second try")
		rec, err := review.Correct(r.Dir, "login-fix", "")
		if err != nil {
			t.Fatal(err)
		}
		record(t, r, rec.Lenses, blocking)
		if _, err := run(r, nil); !errors.Is(err, review.ErrNeedsDecision) {
			t.Fatalf("got %v, want a decision request", err)
		}
		if _, err := run(r, func(o *Options) { o.Decision = "Ciérralo así" }); err != nil {
			t.Fatal(err)
		}
		wantAll(t, read(t, r, dest+"/feature.md"), `verbatim: "Ciérralo así"`)
		wantAll(t, read(t, r, dest+"/report.md"), `decided to close it anyway: "Ciérralo así"`, "escalated at tier")
	})
}

// A failed close leaves the project as it was, so there is nothing to resume.
func TestCloseFailureRestoresEverything(t *testing.T) {
	links := func(s string) string { return s + "- [good](../../specs/auth/spec.md) [dead](nowhere.md)\n" }
	for name, breakIt := range map[string]func(r *gittest.Repo) (fix func()){
		"map": func(r *gittest.Repo) func() {
			r.Write("openspec/map.md", "<!-- MAP:START -->\nno end\n")
			r.Commit("chore: break the map")
			return func() { r.Git("rm", "-q", "openspec/map.md"); r.Git("commit", "-q", "-m", "chore: drop the map") }
		},
		"git add": func(r *gittest.Repo) func() {
			lock := filepath.Join(r.Dir, ".git", "index.lock")
			if err := os.WriteFile(lock, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			return func() { os.Remove(lock) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := changeRepo(t, "low", links)
			fix := breakIt(r)
			if _, err := run(r, nil); err == nil || !strings.Contains(err.Error(), "nothing was archived") {
				t.Fatalf("%v", err)
			}
			unchanged(t, r)
			fix()
			if _, err := run(r, nil); err != nil {
				t.Fatal(err)
			}
			text := read(t, r, dest+"/feature.md")
			wantAll(t, text, "](../../../specs/auth/spec.md)")
			if n := strings.Count(text, "closed with"); n != 1 {
				t.Errorf("%d closing entries", n)
			}
		})
	}
}

func TestCloseAfterAKilledRun(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write(".archon/closing/login-fix/feature.md", "original\n")
	r.Write(dest+"/feature.md", "unfinished\n")
	if err := os.RemoveAll(filepath.Join(r.Dir, "openspec/changes/login-fix")); err != nil {
		t.Fatal(err)
	}
	_, err := run(r, nil)
	if !errors.Is(err, ErrNotReady) {
		t.Fatal(err)
	}
	wantAll(t, err.Error(), "git reset", "delete "+dest+",", "archon map", "move .archon/closing/login-fix back to openspec/changes/login-fix")

	// A finished close that could not delete its backup is not an interrupted one.
	r = changeRepo(t, "low", nil)
	r.Write(".archon/closing/login-fix.done/feature.md", "old\n")
	if _, err := run(r, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon")); err == nil {
		t.Error("the finished backup was left behind")
	}
}

func TestCloseRefusesPathsGitIgnores(t *testing.T) {
	for _, pattern := range []string{"openspec/map.md", "openspec/changes/archive/", "report.md"} {
		r := changeRepo(t, "low", nil)
		r.Write(".gitignore", pattern+"\n")
		r.Commit("chore: ignore")
		if _, err := run(r, func(o *Options) { o.Check = true }); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "ignored by git") {
			t.Errorf("%s: %v", pattern, err)
		}
	}
}

// git add can fail after it staged some of the paths.
func TestUnstageRestoresTheIndex(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Git("mv", "openspec/changes/login-fix", "openspec/changes/moved")
	r.Write("new.md", "x\n")
	r.Git("add", "new.md")
	g := gitRunner{r.Dir}
	if err := g.unstage("openspec/changes/login-fix", "openspec/changes/moved", "never/existed"); err != nil {
		t.Fatal(err)
	}
	if s := r.Git("diff", "--cached", "--name-only"); s != "new.md" {
		t.Errorf("staged: %q", s)
	}
	if err := (gitRunner{r.Dir}).unstage("new.md"); err != nil || r.Git("diff", "--cached", "--name-only") != "" {
		t.Errorf("%v", err)
	}
}

func TestCloseKeepsTheUsersReport(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write("openspec/changes/login-fix/report.md", "my notes\n")
	r.Write("openspec/changes/login-fix/SESSION_STATUS.md", "my notes\n")
	_, err := run(r, nil)
	if !errors.Is(err, ErrNotReady) {
		t.Fatal(err)
	}
	wantAll(t, err.Error(), "report.md already exists", "SESSION_STATUS.md already exists")
	wantAll(t, read(t, r, "openspec/changes/login-fix/report.md"), "my notes")
}

func TestCloseDoesNotAdoptAFolderMovedByHand(t *testing.T) {
	r := changeRepo(t, "high", nil)
	r.Write(dest+"/report.md", "mine\n")
	r.Git("mv", "openspec/changes/login-fix/feature.md", dest+"/feature.md")
	if err := os.RemoveAll(filepath.Join(r.Dir, "openspec/changes/login-fix")); err != nil {
		t.Fatal(err)
	}
	if _, err := run(r, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("%v", err)
	}
}

func TestCloseRefusesSymlinks(t *testing.T) {
	r := changeRepo(t, "low", nil)
	target := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(target, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(r.Dir, "openspec/changes/login-fix/report.md")); err != nil {
		t.Skip(err)
	}
	if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "report.md is not a regular file") {
		t.Errorf("%v", err)
	}
	if b, _ := os.ReadFile(target); string(b) != "keep\n" {
		t.Error("wrote through the link")
	}
	r = changeRepo(t, "low", nil)
	if err := os.Symlink("../../../notes/login.md", filepath.Join(r.Dir, "openspec/changes/login-fix/link.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "link.md is not a regular file") {
		t.Errorf("a relative link breaks one level deeper: %v", err)
	}
}

func TestCloseWithoutACandidateNeedsTheUser(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Git("branch", "-m", "main", "trunk") // no default branch, so no base
	if _, err := run(r, nil); !errors.Is(err, review.ErrNeedsDecision) || !strings.Contains(err.Error(), "no candidate can be reviewed") {
		t.Fatalf("%v", err)
	}
	if _, err := run(r, func(o *Options) { o.Decision = "adelante" }); err != nil {
		t.Fatal(err)
	}
	wantAll(t, read(t, r, dest+"/report.md"), "not possible: no candidate", `"adelante"`, "commits and files are not listed")
}

func TestClosedKeepsOrderAndNewlines(t *testing.T) {
	text := strings.ReplaceAll(strings.NewReplacer("RISK", "low", "STATUS", "done", "SHA", "abcdef1").Replace(doc), "\nClose.\n", "")
	text = strings.ReplaceAll(text, "\n", "\r\n")
	d, problems := parseDocument(text)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	got := d.closed("None.", []string{"- closed"})
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Error("mixed line endings")
	}
	if want := "## Next step\r\n\r\nNone.\r\n\r\n## Log\r\n"; !strings.Contains(got, want) || !strings.HasSuffix(got, "- closed\r\n") {
		t.Errorf("%q", got)
	}
}

func filled(text string) string {
	return strings.NewReplacer("RISK", "low", "STATUS", "done", "SHA", "abcdef1").Replace(text)
}

func TestSectionsIgnoreCodeBlocks(t *testing.T) {
	text := filled(doc) + "\n```text\n## Tasks\n- T9 pending\n```\n"
	if _, problems := parseDocument(text); len(problems) != 0 {
		t.Error(problems)
	}
	text = strings.Replace(filled(doc), "## Log\n", "## Log\n\n```go test``` ok\n\n## Extra\n", 1)
	if d, _ := parseDocument(text); d.end["Log"] == len(d.lines) {
		t.Error("a code span was read as an open fence")
	}
}

// Only the documented lines are accepted: whatever else is written in a section
// that gates the close is refused, so no style can hide unfinished work.
func TestOnlyDocumentedLinesPass(t *testing.T) {
	add := map[string][]string{
		"## Result": { // appended to Tasks
			"- [ ] T2a (S1) inline, pending.", "- t2 (S1) inline, pending.", "- [ ] T-2 later", "- pending: T2 (S1)", "- [todo] T2 (S1)",
			"- WIP T2", "- Step T2 (S1)", "- [ ] write docs", "* write docs", "write docs", "### Later", "| T2 | pending |",
			"  - [ ] write docs", "  T3 (S1) inline, pending.", "  **T3** (S1) inline, pending.", "  [ ] docs", "  > - T3 pending", "```go test``` ok\n- T2 (S1) inline, pending.\n```go test``` ok", "```\n- T2 (S1) inline, pending.\n```",
		},
		"## Scope": { // appended to Spec
			"- s3: a", "- S3a: b", "- Req S3: a", "- S-3: a", "- (new) S3: a", "- [new] S3: a", "* S3: a", "1. S3: a", "### S3", "**Requirement S3**: a", "Requirement S3: a", " - Add logout too", "> - logout", "```\n- S3: a\n```",
		},
		"## Tasks": { // appended to Scope
			"- **Risk**: high", "- Risk: High. x", "- Risk: high, x", "* Risk: high. x", "  - Risk: high. x", "- risk: high.", "- Risk: high. Auth.", "```\n- Risk: high.\n```",
		},
	}
	for next, lines := range add {
		for _, l := range lines {
			if _, problems := parseDocument(strings.Replace(filled(doc), next, l+"\n\n"+next, 1)); len(problems) == 0 {
				t.Errorf("accepted before %q: %q", next, l)
			}
		}
	}
	ok := strings.NewReplacer(
		"## Scope", "- Assumption: they use the web.\n\nThe source is a ticket.\n\n## Scope",
		"## Result", "  More evidence for T1.\n\n## Result",
	).Replace(filled(doc))
	if _, problems := parseDocument(ok); len(problems) != 0 {
		t.Error(problems)
	}
}

func TestCloseWarnsAboutASiblingsLink(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write("openspec/changes/other/n.md", "[x](../login-fix/feature.md) [old](nowhere.md)\n")
	r.Commit("docs: other")
	res, err := run(r, nil)
	if err != nil || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "../login-fix/feature.md") {
		t.Errorf("%+v, %v", res, err)
	}
}

func TestCloseKeepsLinkTargets(t *testing.T) {
	r := changeRepo(t, "low", func(s string) string { return s + "- [root](../../../README.md) [changes](../) [me](feature.md)\n" })
	r.Write("openspec/README.md", "another\n")
	r.Commit("docs: readme")
	if _, err := run(r, nil); err != nil {
		t.Fatal(err)
	}
	wantAll(t, read(t, r, dest+"/feature.md"), "[root](../../../../README.md) [changes](../..) [me](feature.md)")
}

func TestCloseRefusesTrackedFilesTheArchiveWouldIgnore(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write(".gitignore", "*.log\n")
	r.Write("openspec/changes/login-fix/test.log", "ok\n")
	r.Git("add", "-f", "openspec/changes/login-fix/test.log")
	r.Commit("chore: evidence")
	if _, err := run(r, nil); !errors.Is(err, ErrNotReady) || !strings.Contains(err.Error(), "test.log is ignored by git") {
		t.Errorf("%v", err)
	}
}
