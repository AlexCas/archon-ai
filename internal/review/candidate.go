package review

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var (
	// ErrInvalidBase is a usage error: an option-like or unresolvable --base.
	ErrInvalidBase = errors.New("invalid base ref")
	// ErrNoCandidate means no candidate could be frozen: manual review is required.
	ErrNoCandidate = errors.New("manual review required: no frozen candidate")
)

// NoCandidateError carries the reason a candidate is none.
type NoCandidateError struct{ Reason string }

func (e *NoCandidateError) Error() string   { return ErrNoCandidate.Error() + ": " + e.Reason }
func (e *NoCandidateError) Is(t error) bool { return t == ErrNoCandidate }

// Candidate is a frozen review target. ID covers base and tree only.
type Candidate struct {
	Kind string `json:"kind"` // "range" or "worktree"
	Base string `json:"base"`
	Head string `json:"head"`
	Tree string `json:"tree"`
	ID   string `json:"id"`
}

// Options select the base. Base "" or "default" means the default branch;
// Stored re-resolves a recorded base_ref, where a failure is none, not an error.
type Options struct {
	Base   string
	Stored bool
}

// Result is the outcome of a freeze. Candidate nil means none.
type Result struct {
	Candidate  *Candidate
	NoneReason string
	Assessable bool
	Reasons    []string // why the candidate is not fully assessable
}

type frozen struct {
	Result
	g *runner
}

// ValidateBaseRef rejects refs that git could read as options or that carry
// whitespace or control characters. It runs before any git call.
func ValidateBaseRef(ref string) error {
	bad := ref == "" || strings.HasPrefix(ref, "-")
	for _, c := range ref {
		bad = bad || unicode.IsSpace(c) || unicode.IsControl(c)
	}
	if bad {
		return fmt.Errorf("%w: %q", ErrInvalidBase, ref)
	}
	return nil
}

// Freeze recomputes the candidate for dir from git. It never trusts a
// caller-supplied id and never writes to the real repository.
func Freeze(dir string, o Options) (*Result, error) {
	f, err := freeze(dir, o)
	if err != nil {
		return nil, err
	}
	if f.g != nil {
		f.g.close()
	}
	return &f.Result, nil
}

func none(reason string) *frozen { return &frozen{Result: Result{NoneReason: reason}} }

func freeze(dir string, o Options) (*frozen, error) {
	if o.Base != "" && !o.Stored {
		if err := ValidateBaseRef(o.Base); err != nil {
			return nil, err
		}
	}
	g, err := newRunner(dir)
	if errors.Is(err, ErrGitUnavailable) {
		return none("git unavailable"), nil
	} else if err != nil {
		return nil, err
	}
	f, err := freezeIn(g, o)
	if err != nil || f.Candidate == nil {
		g.close()
		f.g = nil
	}
	return f, err
}

func freezeIn(g *runner, o Options) (*frozen, error) {
	root, err := g.out("rev-parse", "--show-toplevel")
	if err != nil {
		return none("not a git repository"), nil
	}
	g.root = strings.TrimSpace(root)
	head, err := g.out("rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil {
		return none("HEAD unborn or unresolvable"), nil
	}
	head = strings.TrimSpace(head)
	base, reason, err := resolveBase(g, head, o)
	if err != nil || reason != "" {
		return none(reason), err
	}
	tree, err := g.out("rev-parse", "--verify", "HEAD^{tree}")
	if err != nil {
		return nil, err
	}
	tree = strings.TrimSpace(tree)
	reasons := shallowReasons(g)
	return &frozen{g: g, Result: Result{
		Candidate:  &Candidate{Kind: "range", Base: base, Head: head, Tree: tree, ID: candidateID(base, tree)},
		Assessable: len(reasons) == 0, Reasons: reasons,
	}}, nil
}

// candidateID is the hex SHA-256 of base and tree; head is not part of it.
func candidateID(base, tree string) string {
	sum := sha256.Sum256([]byte("archon-review/v1\n" + base + "\n" + tree + "\n"))
	return hex.EncodeToString(sum[:])
}

// shallowReasons reports a shallow repository, whose history cannot be trusted.
func shallowReasons(g *runner) []string {
	if out, err := g.out("rev-parse", "--is-shallow-repository"); err == nil && strings.TrimSpace(out) == "true" {
		return []string{"shallow repository"}
	}
	return nil
}

// resolveBase returns the base commit, or a none reason, or ErrInvalidBase.
func resolveBase(g *runner, head string, o Options) (base, reason string, err error) {
	commit := func(ref string) (string, bool) {
		out, err := g.out("rev-parse", "--verify", "--quiet", ref+"^{commit}")
		return strings.TrimSpace(out), err == nil
	}
	if o.Base != "" && o.Base != "default" {
		if o.Stored && ValidateBaseRef(o.Base) != nil {
			return "", "stored base_ref " + o.Base + " no longer resolves", nil
		}
		if b, ok := commit(o.Base); ok {
			return b, "", nil
		}
		if o.Stored {
			return "", "stored base_ref " + o.Base + " no longer resolves", nil
		}
		return "", "", fmt.Errorf("%w: %q does not resolve to a commit", ErrInvalidBase, o.Base)
	}
	refs := []string{"refs/remotes/origin/main", "refs/remotes/origin/master", "refs/heads/main", "refs/heads/master"}
	if sym, err := g.out("symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"); err == nil {
		refs = append([]string{strings.TrimSpace(sym)}, refs...)
	}
	for _, ref := range refs {
		if def, ok := commit(ref); ok {
			mb, err := g.out("merge-base", head, def)
			if err != nil {
				return "", "no merge-base with " + ref + "; pass --base", nil
			}
			return strings.TrimSpace(mb), "", nil
		}
	}
	return "", "no default branch found; pass --base", nil
}
