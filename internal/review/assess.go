package review

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// LimitsSentence is the fixed authority-limit statement carried by every report.
const LimitsSentence = "Path classification is a floor, not a guarantee: tiers come from path patterns and a scan of added lines. " +
	"A record is a local file the reviewed agent can write, so this protects against accidental, hallucinated and replayed passes, not a determined in-session agent."

var changeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// ValidateChange rejects change names that could escape a review directory,
// including any name that contains "..".
func ValidateChange(name string) error {
	if !changeName.MatchString(name) || strings.Contains(name, "..") {
		if len(name) > 40 {
			name = name[:40] + "..."
		}
		return fmt.Errorf("invalid change name %q", name)
	}
	return nil
}

// Flag is a boolean verdict with the reasons that explain it.
type Flag struct {
	Value   bool     `json:"value"`
	Reasons []string `json:"reasons"`
}

// Report is the deterministic assess output: no timestamps, no temp paths.
type Report struct {
	Schema          string     `json:"schema"`
	Change          string     `json:"change"`
	Candidate       any        `json:"candidate"` // *Candidate, or "none"
	Freezable       Flag       `json:"freezable"`
	FullyAssessable Flag       `json:"fully_assessable"`
	Touched         []Touch    `json:"touched"`
	Categories      []Category `json:"categories"`
	Tier            Tier       `json:"tier"`
	Lenses          []string   `json:"lenses"`
	Limits          string     `json:"limits"`
}

// JSON renders the report with a stable field and slice order.
func (r *Report) JSON() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

// Assess freezes and classifies the candidate in dir. It is read-only. An
// unknown or lower requested tier fails before git runs or after computing.
func Assess(dir, change string, o Options, requested string) (*Report, error) {
	if _, err := Raise(Passive, requested); err != nil {
		return nil, err
	}
	cfg, err := LoadConfig(dir)
	if err != nil {
		return nil, err
	}
	f, err := freeze(dir, o)
	if err != nil {
		return nil, err
	}
	if f.g != nil {
		defer f.g.close()
	}
	return assessIn(f, change, requested, cfg)
}

// assessIn classifies an already frozen candidate; the caller closes f.g.
func assessIn(f *frozen, change, requested string, cfg *Config) (*Report, error) {
	var err error
	rep := &Report{Schema: "archon-review-assess/v1", Change: change, Touched: []Touch{}, Categories: []Category{}}
	if f.Candidate == nil {
		rep.Candidate = "none"
		rep.Freezable = Flag{false, []string{f.NoneReason}}
		rep.FullyAssessable = Flag{false, []string{f.NoneReason}}
	} else {
		touched, reasons, err := touchedPaths(f.g, f.Candidate.Base, f.Candidate.Tree, f.excl)
		if err != nil {
			return nil, err
		}
		if touched == nil {
			touched = []Touch{}
		}
		hits, scanReasons := scanAdded(f.g, f.Candidate.Base, f.Candidate.Tree, touched, cfg)
		reasons = append(append(reasons, scanReasons...), f.Reasons...)
		sort.Strings(reasons)
		reasons = slices.Compact(reasons)
		rep.Candidate = f.Candidate
		rep.Freezable = Flag{true, []string{}}
		rep.FullyAssessable = Flag{len(reasons) == 0, append([]string{}, reasons...)}
		rep.Touched = touched
		rep.Categories = Classify(touched, cfg.Paths, hits)
	}
	computed := tierOf(rep.Categories, rep.FullyAssessable.Value, f.Candidate != nil)
	if rep.Tier, err = Raise(computed, requested); err != nil {
		return nil, err
	}
	rep.Lenses, rep.Limits = Plan(rep.Tier), LimitsSentence
	return rep, nil
}
