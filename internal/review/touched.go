package review

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// Touch is one path the candidate touches. Path is slash-normalized and
// lower-case, ready for matching; raws are the git paths of the files that exist
// in the candidate, kept for the content scan. Paths that differ only in case
// share one Touch and keep every raw path.
type Touch struct {
	Path   string `json:"path"`
	Reason string `json:"reason,omitempty"`
	raws   []string
}

// gitErrorReason starts every reason for content that git could not read once
// the candidate was frozen. Such a candidate is high, never an error or a pass.
const gitErrorReason = "git error after freezing: "

func normPath(p string) string { return strings.ToLower(strings.ReplaceAll(p, `\`, "/")) }

// touchedPaths lists every path the candidate changes: deletions, both sides
// of renames and copies, and the in-repository target of a new symlink. The
// second result lists why the candidate is not fully assessable.
func touchedPaths(g *runner, base, tree, excl string) ([]Touch, []string, error) {
	var reasons []string
	raw, err := g.out("diff-tree", "-r", "-z", "--raw", "--no-abbrev", "-M", "-C", base, tree, "--", ".", excl)
	if err != nil {
		// Rename detection reads blobs a partial clone may lack; trees suffice here.
		reasons = append(reasons, gitErrorReason+"rename detection")
		raw, err = g.out("diff-tree", "-r", "-z", "--raw", "--no-abbrev", "--no-renames", base, tree, "--", ".", excl)
	}
	if err != nil {
		return nil, append(reasons, gitErrorReason+"list of touched paths"), nil
	}
	seen := map[string]*Touch{}
	add := func(t Touch) {
		if old, ok := seen[t.Path]; ok {
			old.raws = append(old.raws, t.raws...)
			return
		}
		seen[t.Path] = &t
	}
	toks := splitZ(raw)
	for i := 0; i < len(toks); {
		meta := strings.Fields(strings.TrimPrefix(toks[i], ":"))
		i++
		if len(meta) < 5 {
			return nil, nil, fmt.Errorf("unexpected diff-tree record %q", toks[i-1])
		}
		st, n := meta[4][0], 1
		if st == 'R' || st == 'C' {
			n = 2
		}
		if i+n > len(toks) {
			return nil, nil, fmt.Errorf("truncated diff-tree record %q", toks[i-1])
		}
		for j, p := range toks[i : i+n] {
			t := Touch{Path: normPath(p)}
			if j == n-1 && st != 'D' {
				t.raws = []string{p}
			}
			add(t)
		}
		p := toks[i+n-1]
		i += n
		if meta[1] != "120000" || st == 'D' {
			continue
		}
		target, err := g.out("cat-file", "blob", meta[3])
		if err != nil {
			reasons = append(reasons, gitErrorReason+"symlink target of "+p)
			continue
		}
		target = strings.ReplaceAll(target, `\`, "/")
		dest := path.Join(path.Dir(strings.ReplaceAll(p, `\`, "/")), target)
		if strings.HasPrefix(target, "/") || dest == ".." || strings.HasPrefix(dest, "../") {
			reasons = append(reasons, "symlink target escapes the repository: "+p)
		} else {
			add(Touch{Path: normPath(dest), Reason: "symlink target of " + normPath(p)})
		}
	}
	if len(seen) > maxScanPaths {
		reasons = append(reasons, fmt.Sprintf("more than %d touched paths", maxScanPaths))
	}
	out := make([]Touch, 0, len(seen))
	for _, t := range seen {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, reasons, nil
}
