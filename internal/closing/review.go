package closing

import (
	"errors"
	"fmt"
	"strings"

	"github.com/archon-ai/archon/internal/review"
)

// reviewState is what the review controller says about the change right now.
type reviewState struct {
	verdict review.Verdict
	record  *review.Record // nil when the change was never reviewed
	tier    review.Tier    // assessed, or recorded when there is a record
	base    string         // base commit; empty without a candidate
	reason  string         // why there is no candidate
	summary string
}

// reviewOf reads the review before anything is written: the archive itself
// changes the candidate.
func reviewOf(dir, change string) (reviewState, error) {
	var s reviewState
	out, rec, err := review.Verify(dir, change)
	if err != nil {
		return s, err
	}
	opts := review.Options{}
	if rec != nil {
		opts = review.Options{Base: rec.BaseRef, Stored: true}
	}
	rep, err := review.Assess(dir, change, opts, "")
	if err != nil && !errors.Is(err, review.ErrNoCandidate) {
		return s, err
	}
	s.verdict, s.record, s.tier = out.Verdict, rec, rep.Tier
	if c, ok := rep.Candidate.(*review.Candidate); ok {
		s.base = c.Base
	} else {
		s.reason = strings.Join(rep.Freezable.Reasons, "; ")
	}
	if rec != nil {
		s.tier = review.Tier(rec.Tier)
	}
	s.summary, err = review.Summary(dir, change)
	return s, err
}

// gate returns why the review does not allow the close, or "". needsUser is
// true when only the user can decide.
func (s reviewState) gate(highRisk bool, o Options) (reason string, needsUser bool) {
	start := "archon review start --change " + o.Change
	decidable := ""
	switch {
	case s.base == "":
		decidable = "no candidate can be reviewed (" + s.reason + ")"
	case s.verdict == review.VEscalated:
		decidable = "the review failed twice (escalated)"
	}
	switch {
	case decidable != "" && o.Decision == "":
		return decidable + "; show the user the findings, then pass their words with --decision", true
	case decidable != "":
		return "", false
	case o.Decision != "":
		return "--decision applies only when the review is escalated or has no candidate", false
	case s.record == nil && !highRisk && s.tier == review.Passive:
		return "", false
	case s.verdict != review.VPass:
		if s.record == nil {
			if highRisk {
				start += " --tier high"
			}
			return "the change needs a passing review; run `" + start + "`", false
		}
		return fmt.Sprintf("the review verdict is %s, not pass", s.verdict), false
	case highRisk && s.tier != review.High:
		return "the Risk line says high but the review ran at tier " + string(s.tier) + "; run `" + start + " --tier high`", false
	}
	return "", false
}

// line describes the outcome in one sentence.
func (s reviewState) line() string {
	if s.record == nil {
		if s.base == "" {
			return "not possible: no candidate"
		}
		return "not required: tier " + string(s.tier)
	}
	blocking, advisory := 0, 0
	for _, fs := range s.record.Findings {
		for _, f := range fs {
			if f.Severity == "blocking" {
				blocking++
			} else {
				advisory++
			}
		}
	}
	return fmt.Sprintf("%s at tier %s, %d blocking and %d advisory findings", s.verdict, s.tier, blocking, advisory)
}
