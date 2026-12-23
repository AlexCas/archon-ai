package review

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func summaryText(candidate, tier, lenses, counts, verdict string) string {
	return "# Review Summary\n\n- Change: c1\n- Candidate: " + candidate + "\n- Tier: " + tier +
		"\n- Lenses run: " + lenses + "\n- Findings: " + counts + "\n- Verdict: " + verdict +
		"\n\nCounts only. Full records stay local in `.archon/reviews/` and are not committed.\n"
}

func TestSummaryCountsWithoutFindingText(t *testing.T) {
	r := featureRepo(t)
	rec := mustStart(t, r, StartOptions{Tier: "high"})
	for _, l := range []string{"R4", "R1", "R2", "R3"} {
		var fs []string
		if l < "R3" {
			fs = append(fs, findJSON("advisory", "style", "doc/n.md", "secret-token-123"))
		}
		if err := RecordLens(r.Dir, "c1", l, lensJSON(l, fs...)); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(r.Dir, ".archon", "reviews", "c1", "record.json")
	before, _ := os.ReadFile(path)
	got, err := Summary(r.Dir, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if want := summaryText(rec.Candidate.ID, "high", "R1, R2, R3, R4", "0 blocking, 2 advisory", "pass"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(got, "secret-token-123") || strings.Contains(got, "doc/n.md") {
		t.Error("summary leaks finding text or location")
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("summary modified the record")
	}
	r.Write("doc/n.md", "changed\n")
	if got, _ = Summary(r.Dir, "c1"); !strings.Contains(got, "- Verdict: burned\n") {
		t.Errorf("changed candidate must read burned:\n%s", got)
	}
}

func TestSummaryWithoutRecord(t *testing.T) {
	r := featureRepo(t)
	rep, err := Assess(r.Dir, "c1", Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Summary(r.Dir, "c1")
	if want := summaryText(rep.Candidate.(*Candidate).ID, "passive", "none", "0 blocking, 0 advisory", "none"); err != nil || got != want {
		t.Errorf("err %v, got:\n%s\nwant:\n%s", err, got, want)
	}
	if _, err := os.Stat(filepath.Join(r.Dir, ".archon")); err == nil {
		t.Error("summary wrote .archon")
	}
	got, err = Summary(t.TempDir(), "c1")
	if want := summaryText("none", "high", "none", "0 blocking, 0 advisory", "none"); err != nil || got != want {
		t.Errorf("no candidate: err %v, got:\n%s", err, got)
	}
	if out, err := Summary(r.Dir, "../../etc"); err == nil || out != "" {
		t.Error("escaping change name accepted")
	}
}
