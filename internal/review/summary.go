package review

import (
	"fmt"
	"strings"
)

// Summary renders the counts-only review summary kept in the archived change
// folder. It never includes finding text or locations. The verdict is the live
// one, so callers run it before the archive itself changes the candidate.
// Without a record, tier and candidate come from a read-only assessment.
func Summary(dir, change string) (string, error) {
	e, err := evaluate(dir, change)
	if err != nil {
		return "", err
	}
	defer e.Close()

	candidate, tier := "none", string(High)
	if e.live.Candidate != nil {
		candidate, tier = e.live.Candidate.ID, string(e.live.Tier)
	}
	var run []string
	blocking, advisory := 0, 0
	if e.rec != nil {
		candidate, tier = e.rec.Candidate.ID, e.rec.Tier
		for _, l := range e.rec.Lenses {
			if _, ok := e.rec.Findings[l]; ok {
				run = append(run, l)
			}
		}
		for _, fs := range e.rec.Findings {
			for _, f := range fs {
				if f.Severity == "blocking" {
					blocking++
				} else {
					advisory++
				}
			}
		}
	}
	lenses := "none"
	if len(run) > 0 {
		lenses = strings.Join(run, ", ")
	}
	return fmt.Sprintf("# Review Summary\n\n- Change: %s\n- Candidate: %s\n- Tier: %s\n- Lenses run: %s\n"+
		"- Findings: %d blocking, %d advisory\n- Verdict: %s\n\n"+
		"Counts only. Full records stay local in `.archon/reviews/` and are not committed.\n",
		change, candidate, tier, lenses, blocking, advisory, e.out.Verdict), nil
}
