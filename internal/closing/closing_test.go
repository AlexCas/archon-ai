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
	if strings.Contains(report, "openspec/changes/login-fix") {
		t.Error("the report lists the change's own documents")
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

	// Before the commit a second run finishes the same archive; after it, it is an error.
	if res, err = run(r, nil); err != nil || !res.Resumed || res.Archive != dest {
		t.Errorf("rerun: %+v, %v", res, err)
	}
	r.Git("commit", "-q", "-m", "chore: archive")
	if _, err = run(r, nil); !errors.Is(err, ErrUsage) || !strings.Contains(err.Error(), "already archived") {
		t.Errorf("closed twice: %v", err)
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
		"unreadable task":    {sub("- T1 (S1, S2) inline, done", "- [ ] T1: do it"), "T1 cannot be read"},
		"no tasks":           {sub("- T1", "- Work"), "no `- T1 (S1)"},
		"repeated task":      {sub("## Result", "- T1 (S1) inline, done. Commit abcdef1.\n\n## Result"), "T1 appears twice"},
		"uncovered spec":     {sub("(S1, S2)", "(S1)"), "no task covers S2"},
		"unknown spec":       {sub("(S1, S2)", "(S1-S3)"), "cites S3"},
		"unreadable ref":     {sub("(S1, S2)", "(S1, login)"), `cannot read the requirement "login"`},
		"no commit":          {func(s string) string { i := strings.Index(s, " Commit "); return s[:i] + s[i+len(" Commit 1234567."):] }, "T1 records no commit"},
		"no result":          {sub("## Result", "## Outcome"), `no "## Result" section`},
		"result placeholder": {sub("Not tested: nothing else.", "Not tested: TODO"), "`- Not tested: ...`"},
		"no risk":            {sub("- Risk: low.", "- Low risk."), "- Risk: low|medium|high"},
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
	if err != nil || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "mine.md") {
		t.Fatalf("%+v, %v", res, err)
	}
	if s := r.Git("diff", "--cached", "--name-only"); strings.Contains(s, "mine.md") {
		t.Errorf("staged the user's file: %s", s)
	}
	wantAll(t, read(t, r, "SESSION_STATUS.md"), "another")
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

func TestCloseFailureRestoresTheFolder(t *testing.T) {
	r := changeRepo(t, "low", nil)
	// A file where the archive directory goes makes the last step before the move fail.
	r.Write("openspec/changes/archive", "x\n")
	r.Commit("chore: block")
	if _, err := run(r, nil); err == nil || !strings.Contains(err.Error(), "nothing was archived") {
		t.Fatalf("%v", err)
	}
	unchanged(t, r)
}

func TestCloseResumesAfterTheMove(t *testing.T) {
	r := changeRepo(t, "low", nil)
	r.Write("openspec/map.md", "<!-- MAP:START -->\nbroken, no end\n")
	r.Commit("chore: break the map")
	_, err := run(r, nil)
	if err == nil || !strings.Contains(err.Error(), "run the same command again") {
		t.Fatalf("%v", err)
	}
	if err := os.Remove(filepath.Join(r.Dir, "openspec/map.md")); err != nil {
		t.Fatal(err)
	}
	if res, err := run(r, nil); err != nil || !res.Resumed {
		t.Fatalf("%+v, %v", res, err)
	}
	if s := r.Git("diff", "--name-only") + r.Git("ls-files", "--others", "--exclude-standard"); s != "" {
		t.Errorf("not staged: %s", s)
	}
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

func TestSectionsIgnoreCodeBlocks(t *testing.T) {
	text := strings.NewReplacer("RISK", "low", "STATUS", "done", "SHA", "abcdef1", "## Scope\n", "```text\n## Tasks\n- T9 pending\n```\n\n## Scope\n").Replace(doc)
	if _, problems := parseDocument(text); len(problems) != 0 {
		t.Error(problems)
	}
}
