package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxFindingsBytes caps a findings input.
	MaxFindingsBytes = 256 << 10
	// MaxFindingText caps one finding text, in Unicode characters.
	MaxFindingText = 600
)

// ErrFindingsRejected marks findings that failed validation (exit 3). Nothing
// is stored when it is returned. Messages are fixed text plus an index: input
// content is never echoed.
var ErrFindingsRejected = errors.New("findings rejected")

func reject(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrFindingsRejected, fmt.Sprintf(format, a...))
}

var (
	severities = []string{"blocking", "advisory"}
	confidence = []string{"high", "medium", "low"}
	categories = []string{"correctness", "security", "reliability", "resilience", "readability", "performance", "test", "style", "other"}
)

type findingsInput struct {
	Lens     string    `json:"lens"`
	Findings []Finding `json:"findings"`
}

// ReadFindingsFile reads findings bytes from stdin (path "-") or a regular
// file, capped at MaxFindingsBytes.
func ReadFindingsFile(path string, stdin io.Reader) ([]byte, error) {
	r := stdin
	if path != "-" {
		fi, err := os.Stat(path)
		if err != nil {
			return nil, reject("findings file unreadable")
		}
		if !fi.Mode().IsRegular() {
			return nil, reject("findings file is not a regular file")
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, reject("findings file unreadable")
		}
		defer f.Close()
		r = f
	}
	b, err := io.ReadAll(io.LimitReader(r, MaxFindingsBytes+1))
	if err != nil {
		return nil, reject("findings input unreadable")
	}
	if len(b) > MaxFindingsBytes {
		return nil, reject("findings input over %d bytes", MaxFindingsBytes)
	}
	return b, nil
}

// ParseFindings validates raw input for lens (steps 6-10). inScope reports
// whether a cleaned repo-relative file is in the candidate tree or touched
// set. On any failure it returns nil and stores nothing.
func ParseFindings(data []byte, lens string, inScope func(string) bool) ([]Finding, error) {
	if len(data) > MaxFindingsBytes {
		return nil, reject("findings input over %d bytes", MaxFindingsBytes)
	}
	if !utf8.Valid(data) {
		return nil, reject("findings input is not valid UTF-8")
	}
	var in findingsInput
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return nil, reject("findings JSON is invalid or has unknown fields")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, reject("trailing data after findings JSON")
	}
	if in.Lens != lens {
		return nil, reject("JSON lens does not match --lens")
	}
	if in.Findings == nil {
		return nil, reject("findings key is missing or null")
	}
	if hasDuplicateKeys(json.NewDecoder(bytes.NewReader(data))) {
		return nil, reject("findings JSON repeats a key")
	}
	for i, f := range in.Findings {
		if err := validateFinding(f, inScope); err != nil {
			return nil, reject("finding %d: %v", i, err)
		}
	}
	return in.Findings, nil
}

// hasDuplicateKeys reports whether any object in the next JSON value repeats a
// key. encoding/json keeps the last one and folds case (Unicode too), so a repeated key
// could silently erase a finding. The input already decoded into the bounded
// findings shape, so token errors and deep nesting cannot occur.
func hasDuplicateKeys(dec *json.Decoder) bool {
	open, _ := dec.Token()
	d, ok := open.(json.Delim)
	if !ok {
		return false
	}
	seen := map[string]bool{}
	for dec.More() {
		if d == '{' {
			tok, _ := dec.Token()
			key, _ := tok.(string)
			if key = strings.ToLower(strings.ToUpper(key)); seen[key] {
				return true
			}
			seen[key] = true
		}
		if hasDuplicateKeys(dec) {
			return true
		}
	}
	_, _ = dec.Token() // the closing delimiter
	return false
}

func validateFinding(f Finding, inScope func(string) bool) error {
	switch {
	case !slices.Contains(severities, f.Severity):
		return errors.New("invalid severity")
	case !slices.Contains(categories, f.Category):
		return errors.New("invalid category")
	case !slices.Contains(confidence, f.Confidence):
		return errors.New("invalid confidence")
	}
	if inScope != nil {
		if err := validFile(f.File); err != nil {
			return err
		}
		if !inScope(f.File) {
			return errors.New("file is not in the candidate")
		}
	}
	n := utf8.RuneCountInString(f.Text)
	switch {
	case f.Line < 1:
		return errors.New("line must be >= 1")
	case strings.TrimSpace(f.Text) == "":
		return errors.New("text is empty")
	case n > MaxFindingText:
		return fmt.Errorf("text over %d characters", MaxFindingText)
	}
	if f.Severity == "blocking" && (f.Category != "correctness" || f.Confidence != "high") {
		return errors.New("blocking requires category correctness with high confidence")
	}
	return nil
}

func validFile(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) ||
		strings.Contains(p, `\`) || path.Clean(p) != p || p == ".." || strings.HasPrefix(p, "../") || strings.Contains(p, "/../") {
		return errors.New("file must be a clean repo-relative path")
	}
	if strings.IndexFunc(p, unicode.IsControl) >= 0 {
		return errors.New("file contains control characters")
	}
	return nil
}

// AddLens records validated findings for lens in the active record of change.
// The lens must be planned and not yet recorded: a recorded lens is never
// overwritten. On any error the record file is left untouched.
func AddLens(root, change, lens string, fs []Finding) error {
	rec, err := ReadRecord(root, change)
	if err != nil {
		return err
	}
	if !slices.Contains(rec.Lenses, lens) {
		return reject("lens is not planned for this record")
	}
	if _, done := rec.Findings[lens]; done {
		return reject("lens already recorded this cycle")
	}
	for i, f := range fs {
		if err := validateFinding(f, nil); err != nil {
			return reject("finding %d: %v", i, err)
		}
	}
	if fs == nil {
		fs = []Finding{}
	}
	if rec.Findings == nil {
		rec.Findings = map[string][]Finding{}
	}
	rec.Findings[lens] = fs
	return WriteRecord(root, rec)
}
