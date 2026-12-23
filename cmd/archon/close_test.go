package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func TestCloseCommand(t *testing.T) {
	r := gittest.New(t)
	r.Write("README.md", "x\n")
	r.Commit("chore: start")
	r.Git("checkout", "-q", "-b", "work")
	r.Write("notes.md", "x\n")
	sha := r.Commit("docs: notes")
	r.Write("openspec/changes/c1/feature.md", "# C1\n\n## Spec\n\n- S1: \"notas\".\n\n## Scope\n\n- Risk: low.\n\n## Tasks\n\n- T1 (S1) inline, pending.\n\n"+
		"## Result\n\n- Changed: a.\n- Why: b.\n- Tested: c.\n- Not tested: d.\n\n## Next step\n\nx\n\n## Log\n\n- L1: \"notas\"\n")
	r.Commit("docs: plan")
	t.Chdir(r.Dir)
	run := func(args ...string) (string, string, int) {
		var out, errb bytes.Buffer
		root := newRootCmd(&out, &errb)
		root.SetArgs(append([]string{"close"}, args...))
		code := exitCode(&errb, root.Execute())
		return out.String(), errb.String(), code
	}
	for _, args := range [][]string{{}, {"--change", "../x"}, {"--change", "c1", "--decision", ""}, {"--change", "c1", "extra"}, {"--nope"}} {
		if _, e, code := run(args...); code != 2 || e == "" {
			t.Errorf("%v: %d %q", args, code, e)
		}
	}
	if _, e, code := run("--change", "c1", "--check"); code != 5 || !strings.Contains(e, "T1 is pending") {
		t.Errorf("not ready: %d %q", code, e)
	}
	doc := strings.Replace(r.Git("show", "HEAD:openspec/changes/c1/feature.md"), "pending.", "done. Commit "+sha[:7]+".", 1)
	r.Write("openspec/changes/c1/feature.md", doc)
	r.Commit("docs: done")
	if o, e, code := run("--change", "c1", "--check"); code != 0 || !strings.Contains(o, "Ready to close c1") {
		t.Errorf("check: %d %q %q", code, o, e)
	}
	if o, e, code := run("--change", "c1"); code != 0 || !strings.Contains(o, "-c1/report.md") || !strings.Contains(o, `"chore(openspec): archive c1"`) {
		t.Errorf("close: %d %q %q", code, o, e)
	}
}
