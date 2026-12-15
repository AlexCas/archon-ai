package review

import (
	"testing"

	"github.com/archon-ai/archon/internal/review/gittest"
)

func TestComputePrecedence(t *testing.T) {
	id := candidateID("b", "t")
	live := Live{Candidate: &Candidate{Base: "b", Tree: "t", ID: id}, Tier: Medium}
	blocking := []Finding{{Severity: "blocking", Category: "correctness", Confidence: "high", File: "a", Line: 1, Text: "x"}}
	mk := func(corr int, fs map[string][]Finding) *Record {
		return &Record{Change: "c", Candidate: *live.Candidate, Tier: "medium", Lenses: []string{"M1"}, Corrections: corr, Findings: fs}
	}
	other := Live{Candidate: &Candidate{Base: "b", Tree: "t2", ID: candidateID("b", "t2")}, Tier: Medium}
	cases := []struct {
		name         string
		rec          *Record
		live         Live
		want, cycleO Verdict
	}{
		{"none", nil, live, VNone, VNone},
		{"pass", mk(0, map[string][]Finding{"M1": {}}), live, VPass, VPass},
		{"missing lens is not a pass", mk(0, map[string][]Finding{}), live, VIncomplete, VIncomplete},
		{"blocking fails", mk(0, map[string][]Finding{"M1": blocking}), live, VFail, VFail},
		{"burned beats fail", mk(0, map[string][]Finding{"M1": blocking}), other, VBurned, VFail},
		{"burned beats pass", mk(0, map[string][]Finding{"M1": {}}), other, VBurned, VPass},
		{"escalated is sticky over burned", mk(1, map[string][]Finding{"M1": blocking}), other, VEscalated, VFail},
		{"second cycle clean passes", mk(1, map[string][]Finding{"M1": {}}), live, VPass, VPass},
		{"no live candidate burns", mk(0, map[string][]Finding{"M1": {}}), Live{Tier: Medium}, VBurned, VPass},
		{"live tier above record burns", mk(0, map[string][]Finding{"M1": {}}), Live{Candidate: live.Candidate, Tier: High}, VBurned, VPass},
		{"lens set differs from plan", func() *Record { r := mk(0, map[string][]Finding{"M1": {}}); r.Lenses = []string{"R1"}; return r }(), live, VBurned, VIncomplete},
		{"finding for unplanned lens", mk(0, map[string][]Finding{"M1": {}, "R1": {}}), live, VBurned, VPass},
		{"tampered id over other tree", func() *Record { r := mk(0, map[string][]Finding{"M1": {}}); r.Candidate.Tree = "t2"; return r }(), live, VBurned, VPass},
	}
	for _, c := range cases {
		got := Compute(c.rec, c.live)
		if got.Verdict != c.want || got.Cycle != c.cycleO {
			t.Errorf("%s: got %+v, want %s/%s", c.name, got, c.want, c.cycleO)
		}
	}
}

// recordFor stores a record bound to the current candidate, as start will.
func recordFor(t *testing.T, r *gittest.Repo, tier Tier, fs map[string][]Finding) {
	t.Helper()
	rep, err := Assess(r.Dir, "c1", Options{}, string(tier))
	if err != nil {
		t.Fatal(err)
	}
	rec := &Record{Change: "c1", BaseRef: "default", Candidate: *rep.Candidate.(*Candidate), Tier: string(rep.Tier), Lenses: rep.Lenses, Findings: fs}
	if err := WriteRecord(r.Dir, rec); err != nil {
		t.Fatal(err)
	}
}

func verdictOf(t *testing.T, r *gittest.Repo) Verdict {
	t.Helper()
	o, _, err := Verify(r.Dir, "c1")
	if err != nil {
		t.Fatal(err)
	}
	return o.Verdict
}

func featureRepo(t *testing.T) *gittest.Repo {
	r := gittest.New(t)
	r.Write("a.txt", "a\n")
	r.Commit("base")
	r.Git("checkout", "-q", "-b", "feat")
	r.Write("doc/n.md", "one\n")
	return r
}

func TestVerifyBurnOnChange(t *testing.T) {
	r := featureRepo(t)
	recordFor(t, r, Passive, map[string][]Finding{})
	if v := verdictOf(t, r); v != VPass {
		t.Fatalf("fresh = %s", v)
	}
	r.Commit("same content")
	if v := verdictOf(t, r); v != VPass {
		t.Fatalf("commit of identical content = %s, want pass", v)
	}
	r.Write("doc/n.md", "two\n")
	if v := verdictOf(t, r); v != VBurned {
		t.Fatalf("changed tree = %s", v)
	}
	r.Git("checkout", "-q", "--", "doc/n.md")
	if v := verdictOf(t, r); v != VPass {
		t.Fatalf("restored = %s", v)
	}
	r.Write("extra.txt", "untracked\n")
	if v := verdictOf(t, r); v != VBurned {
		t.Fatalf("untracked file = %s", v)
	}
}

func TestVerifyTamperAndReplay(t *testing.T) {
	r := featureRepo(t)
	recordFor(t, r, Passive, map[string][]Finding{})
	rec, _ := ReadRecord(r.Dir, "c1")
	rec.Candidate.Tree = "0000000000000000000000000000000000000000"
	_ = WriteRecord(r.Dir, rec)
	if v := verdictOf(t, r); v != VBurned {
		t.Fatalf("tampered tree with live id = %s", v)
	}
	// A pass recorded at a lower tier than the live tier is burned.
	r = featureRepo(t)
	r.Write("db/migrations/1.sql", "x\n")
	rec2 := &Record{Change: "c1", BaseRef: "default", Tier: "passive", Lenses: []string{}, Findings: map[string][]Finding{}}
	rep, _ := Assess(r.Dir, "c1", Options{}, "")
	rec2.Candidate = *rep.Candidate.(*Candidate)
	_ = WriteRecord(r.Dir, rec2)
	if v := verdictOf(t, r); v != VBurned {
		t.Fatalf("live tier above record = %s", v)
	}
}

func TestVerifyNoRecordAndNoCandidate(t *testing.T) {
	r := featureRepo(t)
	if v := verdictOf(t, r); v != VNone {
		t.Fatalf("no record = %s", v)
	}
	recordFor(t, r, Passive, map[string][]Finding{})
	rec, _ := ReadRecord(r.Dir, "c1")
	rec.BaseRef = "no-such-ref"
	_ = WriteRecord(r.Dir, rec)
	if v := verdictOf(t, r); v == VPass {
		t.Fatal("pass without a live candidate")
	}
}
