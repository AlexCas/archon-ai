package review

import (
	"errors"
	"slices"
)

// Verdict is computed here from findings and live state only. It is never
// stored and never read from a model, a record field or any text input.
type Verdict string

const (
	VNone       Verdict = "none"
	VEscalated  Verdict = "escalated"
	VBurned     Verdict = "burned"
	VFail       Verdict = "fail"
	VIncomplete Verdict = "incomplete"
	VPass       Verdict = "pass"
)

// Live is the freshly recomputed candidate and tier. A nil Candidate means no
// frozen candidate exists.
type Live struct {
	Candidate *Candidate
	Tier      Tier
}

// Outcome carries the live verdict and the findings-only cycle outcome.
type Outcome struct {
	Verdict Verdict `json:"verdict"`
	Cycle   Verdict `json:"cycle_outcome"`
}

// Compute applies the precedence none > escalated > burned > fail >
// incomplete > pass.
func Compute(rec *Record, live Live) Outcome {
	if rec == nil {
		return Outcome{VNone, VNone}
	}
	cycle := cycleOutcome(rec)
	switch {
	case rec.Corrections == 1 && cycle == VFail:
		return Outcome{VEscalated, cycle}
	case burned(rec, live):
		return Outcome{VBurned, cycle}
	}
	return Outcome{cycle, cycle}
}

func cycleOutcome(rec *Record) Verdict {
	for _, fs := range rec.Findings {
		for _, f := range fs {
			if f.Severity == "blocking" {
				return VFail
			}
		}
	}
	for _, l := range rec.Lenses {
		if _, ok := rec.Findings[l]; !ok {
			return VIncomplete
		}
	}
	return VPass
}

// burned re-derives every binding from live state; no record field is trusted.
func burned(rec *Record, live Live) bool {
	rt := Tier(rec.Tier)
	if live.Candidate == nil || (rt != Passive && rt != Medium && rt != High) {
		return true
	}
	c, lc := rec.Candidate, live.Candidate
	if c.ID != lc.ID || c.Base != lc.Base || c.Tree != lc.Tree || c.ID != candidateID(c.Base, c.Tree) {
		return true
	}
	if live.Tier.rank() > rt.rank() || !slices.Equal(rec.Lenses, Plan(rt)) {
		return true
	}
	for l := range rec.Findings {
		if !slices.Contains(rec.Lenses, l) {
			return true
		}
	}
	return false
}

// evalState is a record with its live recomputation. Close releases git.
type evalState struct {
	rec  *Record // nil when none exists
	rep  *Report
	f    *frozen
	live Live
	out  Outcome
}

func (e *evalState) Close() {
	if e.f.g != nil {
		e.f.g.close()
	}
}

// evaluate recomputes the candidate and tier, re-resolving the stored base_ref,
// and computes the verdict. The caller must Close the state.
func evaluate(dir, change string) (*evalState, error) {
	if err := ValidateChange(change); err != nil {
		return nil, err
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	rec, err := ReadRecord(dir, change)
	if err != nil && !errors.Is(err, ErrNoRecord) {
		return nil, err
	}
	o := Options{}
	if rec != nil {
		o = Options{Base: rec.BaseRef, Stored: true}
	}
	f, err := freeze(dir, o)
	if err != nil {
		return nil, err
	}
	e := &evalState{rec: rec, f: f}
	if f.Candidate != nil {
		rep, err := assessIn(f, change, "", cfg)
		if err != nil {
			e.Close()
			return nil, err
		}
		e.rep, e.live = rep, Live{f.Candidate, rep.Tier}
	}
	e.out = Compute(rec, e.live)
	return e, nil
}

// Verify reports the live verdict of the active record of change; none when
// no record exists. It writes nothing.
func Verify(dir, change string) (Outcome, *Record, error) {
	e, err := evaluate(dir, change)
	if err != nil {
		return Outcome{}, nil, err
	}
	defer e.Close()
	return e.out, e.rec, nil
}
