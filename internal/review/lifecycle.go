package review

import (
	"errors"
	"fmt"
	"slices"
)

var (
	// ErrNeedsDecision is exit 7: escalated or correction bound exhausted.
	ErrNeedsDecision = errors.New("Needs your decision")
	// ErrBurned is exit 6: the record no longer matches the live candidate.
	ErrBurned = errors.New("review burned: the candidate changed")
	// ErrConflict is exit 8: no record, lens not planned or already recorded.
	ErrConflict = errors.New("review state conflict")
)

// StartOptions are the caller-chosen inputs of Start. Tier can only raise.
type StartOptions struct{ Base, Tier string }

// Start freezes the candidate and binds a new record to it. The same candidate
// returns the existing record untouched, unless the tier rose: then the lenses
// are planned again, and recorded findings of an unfinished or failing cycle are
// a conflict because re-planning would drop them. Without a frozen candidate nothing is
// written, so no authority can exist without one.
func Start(dir, change string, o StartOptions) (*Record, error) { return start(dir, change, o, false) }

// Restart archives the active record to history/ and binds a fresh one, the
// only way past an escalation. It never deletes a record and skips the new
// candidate rules of Start, so the caller MUST gate it on the user (the CLI
// requires a terminal and a typed change name).
func Restart(dir, change string, o StartOptions) (*Record, error) { return start(dir, change, o, true) }

func start(dir, change string, o StartOptions, restart bool) (*Record, error) {
	if err := ValidateChange(change); err != nil {
		return nil, err
	}
	if _, err := Raise(Passive, o.Tier); err != nil {
		return nil, err
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	f, err := freeze(dir, Options{Base: o.Base})
	if err != nil {
		return nil, err
	}
	if f.Candidate == nil {
		return nil, &NoCandidateError{f.NoneReason}
	}
	defer f.g.close()
	old, err := ReadRecord(dir, change)
	if err != nil && !errors.Is(err, ErrNoRecord) {
		return nil, err
	}
	rep, err := assessIn(f, change, o.Tier, cfg)
	if err != nil {
		return nil, err
	}
	c, ref, corrections := f.Candidate, o.Base, 0
	if old != nil && !restart {
		out := cycleOutcome(old)
		if old.Candidate == *c || (old.Candidate.ID == c.ID && old.Candidate.Base == c.Base && old.Candidate.Tree == c.Tree) {
			if rep.Tier.rank() <= Tier(old.Tier).rank() {
				return old, nil
			}
			if out == VFail && old.Corrections != 0 {
				return nil, fmt.Errorf("%w: the one correction is used; the user may run start --restart", ErrNeedsDecision)
			}
			if out != VPass && len(old.Findings) != 0 {
				return nil, fmt.Errorf("%w: findings are already recorded at tier %s; finish the cycle before raising the tier", ErrConflict, old.Tier)
			}
			ref, corrections = old.BaseRef, old.Corrections
		} else if out == VFail || (old.Corrections != 0 && out != VPass) {
			// A new candidate may not reset the correction bound or bury a failure.
			return nil, fmt.Errorf("%w: run correct, or have the user run --restart", ErrNeedsDecision)
		}
	}
	if ref == "" {
		ref = "default"
	}
	rec := &Record{Change: change, BaseRef: ref, Candidate: *c, Tier: string(rep.Tier), Lenses: rep.Lenses,
		Corrections: corrections, Findings: map[string][]Finding{}}
	if old != nil {
		if _, err := ArchiveRecord(dir, change); err != nil {
			return nil, err
		}
	}
	if err := WriteRecord(dir, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// Correct opens the one bounded correction. It is allowed only when the stored
// cycle failed on its findings and no correction was used; the live verdict is
// not consulted because the fix itself changes the candidate. The new cycle
// re-freezes the candidate, may only raise the tier, and starts with no
// findings so the full lens set runs again. The old cycle goes to history/.
func Correct(dir, change, requested string) (*Record, error) {
	if err := ValidateChange(change); err != nil {
		return nil, err
	}
	if _, err := Raise(Passive, requested); err != nil {
		return nil, err
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	old, err := ReadRecord(dir, change)
	if errors.Is(err, ErrNoRecord) {
		return nil, fmt.Errorf("%w: no review record; run start", ErrConflict)
	} else if err != nil {
		return nil, err
	}
	if cycleOutcome(old) != VFail {
		return nil, fmt.Errorf("%w: no failing cycle to correct", ErrConflict)
	}
	if old.Corrections != 0 {
		return nil, fmt.Errorf("%w: the one correction is used; the user may run start --restart", ErrNeedsDecision)
	}
	f, err := freeze(dir, Options{Base: old.BaseRef, Stored: true})
	if err != nil {
		return nil, err
	}
	if f.g != nil {
		defer f.g.close()
	}
	if f.Candidate == nil {
		return nil, &NoCandidateError{f.NoneReason}
	}
	rep, err := assessIn(f, change, "", cfg)
	if err != nil {
		return nil, err
	}
	floor := rep.Tier
	if Tier(old.Tier).rank() > floor.rank() {
		floor = Tier(old.Tier)
	}
	tier, err := Raise(floor, requested)
	if err != nil {
		return nil, err
	}
	rec := &Record{Change: change, BaseRef: old.BaseRef, Candidate: *f.Candidate, Tier: string(tier),
		Lenses: Plan(tier), Corrections: 1, Findings: map[string][]Finding{}}
	if _, err := ArchiveRecord(dir, change); err != nil {
		return nil, err
	}
	if err := WriteRecord(dir, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// RecordLens validates and stores the findings of one lens. The verdict is
// never read from data: it is recomputed from the stored findings.
func RecordLens(dir, change, lens string, data []byte) error {
	e, err := evaluate(dir, change)
	if err != nil {
		return err
	}
	defer e.Close()
	switch {
	case e.f.Candidate == nil:
		return &NoCandidateError{e.f.NoneReason}
	case e.rec == nil:
		return fmt.Errorf("%w: no review record; run start", ErrConflict)
	case e.out.Verdict == VEscalated:
		return ErrNeedsDecision
	case e.out.Verdict == VBurned:
		return ErrBurned
	case !slices.Contains(e.rec.Lenses, lens):
		return fmt.Errorf("%w: lens is not planned for this record", ErrConflict)
	}
	if _, done := e.rec.Findings[lens]; done {
		return fmt.Errorf("%w: lens already recorded this cycle", ErrConflict)
	}
	names, err := e.f.g.out("ls-tree", "-r", "-z", "--name-only", e.f.Candidate.Tree)
	if err != nil {
		return err
	}
	scope := map[string]bool{}
	for _, p := range splitZ(names) {
		scope[normPath(p)] = true
	}
	for _, t := range e.rep.Touched {
		scope[t.Path] = true
	}
	fs, err := ParseFindings(data, lens, func(file string) bool { return scope[normPath(file)] })
	if err != nil {
		return err
	}
	return AddLens(dir, change, lens, fs)
}

// StatusReport is the read-only view of a review: verdict and cycle outcome
// are reported separately, and the live candidate is "none" when it cannot be
// frozen (including a stored base_ref that no longer resolves).
type StatusReport struct {
	Schema       string   `json:"schema"`
	Change       string   `json:"change"`
	Candidate    string   `json:"candidate"`
	Verdict      Verdict  `json:"verdict"`
	CycleOutcome Verdict  `json:"cycle_outcome"`
	Tier         string   `json:"tier"`
	Lenses       []string `json:"lenses"`
	Limits       string   `json:"limits"`
}

// Status recomputes the verdict of change. It writes nothing.
func Status(dir, change string) (*StatusReport, error) {
	e, err := evaluate(dir, change)
	if err != nil {
		return nil, err
	}
	defer e.Close()
	st := &StatusReport{Schema: "archon-review-status/v1", Change: change, Candidate: "none", Verdict: e.out.Verdict,
		CycleOutcome: e.out.Cycle, Tier: "none", Lenses: []string{}, Limits: LimitsSentence}
	if e.live.Candidate != nil {
		st.Candidate = e.live.Candidate.ID
	}
	if e.rec != nil {
		st.Tier, st.Lenses = e.rec.Tier, append(st.Lenses, e.rec.Lenses...)
	}
	return st, nil
}
