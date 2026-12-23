package review

import (
	"errors"
	"fmt"
	"path"
	"sort"
)

// Tier is the review depth. It is computed from content and can only be raised.
type Tier string

const (
	Passive Tier = "passive"
	Medium  Tier = "medium"
	High    Tier = "high"
)

var (
	// ErrLowerTier is a usage error: a requested tier below the computed one.
	ErrLowerTier = errors.New("requested tier is lower than the computed tier")
	// ErrInvalidTier is a usage error: an unknown tier name.
	ErrInvalidTier = errors.New("invalid tier")
)

// Category is a matched risk category with sorted reasons.
type Category struct {
	ID      string   `json:"id"`
	Reasons []string `json:"reasons"`
}

// Extra adds path globs per category name. It can only add, never remove.
type Extra map[string][]string

// Hit is a content signal found on an added line of a path.
type Hit struct {
	Category string
	Signal   string
	Path     string
}

// Classify maps touched paths and added-line signal hits to categories in
// fixed order. A signal reason names the signal and path, never line content.
func Classify(touched []Touch, extra Extra, hits []Hit) []Category {
	reasons := map[string][]string{}
	for _, cat := range categoryOrder[:5] {
		res := compileGlobs(append(append([]string{}, pathGlobs[cat]...), extra[cat]...))
		for _, t := range touched {
			if matchAny(res, t.Path) {
				reasons[cat] = append(reasons[cat], "path:"+t.Path)
			}
		}
	}
	for _, h := range hits {
		reasons[h.Category] = append(reasons[h.Category], "signal:"+h.Signal+"@"+h.Path)
	}
	tests := compileGlobs(append(append([]string{}, testGlobs...), extra[catNoTest]...))
	testTouched := false
	for _, t := range touched {
		testTouched = testTouched || (len(t.raws) > 0 && matchAny(tests, t.Path)) // a deleted test tests nothing
	}
	if !testTouched {
		for _, t := range touched {
			if len(t.raws) > 0 && sourceExts[path.Ext(t.Path)] {
				reasons[catNoTest] = append(reasons[catNoTest], "path:"+t.Path)
			}
		}
	}
	var out []Category
	for _, cat := range categoryOrder {
		if rs := reasons[cat]; len(rs) > 0 {
			sort.Strings(rs)
			out = append(out, Category{ID: cat, Reasons: rs})
		}
	}
	return out
}

// tierOf is high for Data, Security, two or more categories, an unassessable
// candidate or no candidate; medium for exactly one other category.
func tierOf(cats []Category, assessable, frozen bool) Tier {
	switch {
	case !assessable || !frozen || len(cats) > 1:
		return High
	case len(cats) == 0:
		return Passive
	case cats[0].ID == catData || cats[0].ID == catSecurity:
		return High
	}
	return Medium
}

func (t Tier) rank() int { return map[Tier]int{Passive: 0, Medium: 1, High: 2}[t] }

// Raise returns max(computed, requested). An empty request keeps the computed
// tier; a lower or unknown request is a usage error.
func Raise(computed Tier, requested string) (Tier, error) {
	if requested == "" {
		return computed, nil
	}
	r := Tier(requested)
	if r != Passive && r != Medium && r != High {
		return computed, fmt.Errorf("%w: %q", ErrInvalidTier, requested)
	}
	if r.rank() < computed.rank() {
		return computed, fmt.Errorf("%w: computed %s, requested %s", ErrLowerTier, computed, r)
	}
	return r, nil
}

// Plan derives the lens ids from the tier alone.
func Plan(t Tier) []string {
	switch t {
	case Medium:
		return []string{"M1"}
	case High:
		return []string{"R1", "R2", "R3", "R4"}
	}
	return []string{}
}
