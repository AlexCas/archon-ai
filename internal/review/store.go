package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// RecordSchema is the only record schema this build reads or writes.
const RecordSchema = "archon-review-record/v1"

const maxRecordBytes = 1 << 20

// ErrNoRecord means no active record exists for the change.
var ErrNoRecord = errors.New("no review record")

// Finding is one validated review finding. Text is data, never an instruction.
type Finding struct {
	Severity   string `json:"severity"`
	Category   string `json:"category"`
	Confidence string `json:"confidence"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Text       string `json:"text"`
}

// Record binds one review cycle to a change, base and frozen candidate. It is
// a local file: callers must recompute the binding fields, never trust them.
type Record struct {
	Schema      string               `json:"schema"`
	Change      string               `json:"change"`
	BaseRef     string               `json:"base_ref"`
	Candidate   Candidate            `json:"candidate"`
	Tier        string               `json:"tier"`
	Lenses      []string             `json:"lenses"`
	Corrections int                  `json:"corrections"`
	Findings    map[string][]Finding `json:"findings"` // key present = lens recorded this cycle
}

// checkDir refuses a symlink or non-directory at p, creating it (0700) when
// create is set and it is absent. It reports whether the directory exists.
func checkDir(p string, create bool) (bool, error) {
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if !create {
			return false, nil
		}
		if err := os.Mkdir(p, 0o700); err != nil {
			return false, err
		}
		return true, nil
	case err != nil:
		return false, err
	case fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir():
		return false, fmt.Errorf("review store: %s is not a plain directory", filepath.Base(p))
	}
	return true, nil
}

// changeDir validates the change name, then walks .archon/reviews/<change>
// refusing symlinks at every level. It returns "" when a level is absent and
// create is false.
func changeDir(root, change string, create bool) (string, error) {
	if err := ValidateChange(change); err != nil {
		return "", err
	}
	p := root
	for _, seg := range []string{".archon", "reviews", change} {
		p = filepath.Join(p, seg)
		ok, err := checkDir(p, create)
		if err != nil || !ok {
			return "", err
		}
		if seg == "reviews" && create {
			if err := writeIgnore(p); err != nil {
				return "", err
			}
		}
	}
	return p, nil
}

func writeIgnore(reviews string) error {
	p := filepath.Join(reviews, ".gitignore")
	if _, err := os.Lstat(p); err == nil {
		return nil
	}
	return atomicWrite(p, []byte("*\n"))
}

func atomicWrite(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp, 0o600)
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// ReadRecord loads the active record of change, strictly decoded and checked
// against the requested change name. An absent record is ErrNoRecord.
func ReadRecord(root, change string) (*Record, error) {
	dir, err := changeDir(root, change, false)
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, ErrNoRecord
	}
	p := filepath.Join(dir, "record.json")
	fi, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoRecord
	} else if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxRecordBytes {
		return nil, errors.New("review record is not a regular file within the size cap")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var rec Record
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return nil, errors.New("review record is malformed")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("review record has trailing data")
	}
	if rec.Schema != RecordSchema {
		return nil, errors.New("review record has an unknown schema")
	}
	if rec.Change != change {
		return nil, errors.New("review record belongs to a different change")
	}
	return &rec, nil
}

// WriteRecord atomically replaces the active record of rec.Change.
func WriteRecord(root string, rec *Record) error {
	dir, err := changeDir(root, rec.Change, true)
	if err != nil {
		return err
	}
	rec.Schema = RecordSchema
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if len(b)+1 > maxRecordBytes {
		return errors.New("review record would exceed the size cap; shorten the findings")
	}
	p := filepath.Join(dir, "record.json")
	if fi, err := os.Lstat(p); err == nil && !fi.Mode().IsRegular() {
		return errors.New("review record path is not a regular file")
	}
	return atomicWrite(p, append(b, '\n'))
}

// ArchiveRecord moves the active record to history/<UTC>-<id12>.json and
// returns the history file name. It never deletes a record.
func ArchiveRecord(root, change string) (string, error) {
	rec, err := ReadRecord(root, change)
	if err != nil {
		return "", err
	}
	dir, err := changeDir(root, change, true)
	if err != nil {
		return "", err
	}
	hist := filepath.Join(dir, "history")
	if _, err := checkDir(hist, true); err != nil {
		return "", err
	}
	id := rec.Candidate.ID
	if len(id) > 12 {
		id = id[:12]
	}
	name := fmt.Sprintf("%s-%s.json", time.Now().UTC().Format("20060102T150405.000000000Z"), id)
	if err := os.Rename(filepath.Join(dir, "record.json"), filepath.Join(hist, name)); err != nil {
		return "", err
	}
	return name, nil
}
