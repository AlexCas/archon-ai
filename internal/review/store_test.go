package review

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testRecord(change string) *Record {
	return &Record{
		Schema: RecordSchema, Change: change, BaseRef: "default",
		Candidate: Candidate{Kind: "range", Base: "b1", Head: "h1", Tree: "t1", ID: "0123456789abcdef0123"},
		Tier:      "medium", Lenses: []string{"M1"}, Findings: map[string][]Finding{},
	}
}

func TestStoreLayoutAndModes(t *testing.T) {
	root := t.TempDir()
	userIgnore := filepath.Join(root, ".gitignore")
	if err := os.WriteFile(userIgnore, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteRecord(root, testRecord("my-change")); err != nil {
		t.Fatal(err)
	}
	rev := filepath.Join(root, ".archon", "reviews")
	if b, _ := os.ReadFile(filepath.Join(rev, ".gitignore")); string(b) != "*\n" {
		t.Fatalf("gitignore = %q", b)
	}
	if b, _ := os.ReadFile(userIgnore); string(b) != "keep\n" {
		t.Fatalf("user .gitignore edited: %q", b)
	}
	if runtime.GOOS != "windows" {
		for _, d := range []string{rev, filepath.Join(rev, "my-change")} {
			if fi, _ := os.Stat(d); fi.Mode().Perm() != 0o700 {
				t.Errorf("%s mode %v", d, fi.Mode().Perm())
			}
		}
		if fi, _ := os.Stat(filepath.Join(rev, "my-change", "record.json")); fi.Mode().Perm() != 0o600 {
			t.Errorf("record mode %v", fi.Mode().Perm())
		}
	}
	ents, _ := os.ReadDir(filepath.Join(rev, "my-change"))
	if len(ents) != 1 {
		t.Fatalf("temp files left behind: %v", ents)
	}
	got, err := ReadRecord(root, "my-change")
	if err != nil || got.Candidate.ID != "0123456789abcdef0123" || got.Change != "my-change" {
		t.Fatalf("roundtrip: %+v %v", got, err)
	}
}

func TestStoreAbsentRecord(t *testing.T) {
	root := t.TempDir()
	if _, err := ReadRecord(root, "c1"); err != ErrNoRecord {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".archon")); err == nil {
		t.Fatal("read created directories")
	}
}

func TestStoreRejectsBadNamesBeforeAnyPath(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{"", "..", "../x", "a/b", `a\b`, "-x", ".hidden", strings.Repeat("a", 101)} {
		if _, err := ReadRecord(root, bad); err == nil || err == ErrNoRecord {
			t.Errorf("ReadRecord(%q) = %v", bad, err)
		}
		if err := WriteRecord(root, testRecord(bad)); err == nil {
			t.Errorf("WriteRecord(%q) accepted", bad)
		}
		if _, err := ArchiveRecord(root, bad); err == nil {
			t.Errorf("ArchiveRecord(%q) accepted", bad)
		}
	}
	if ents, _ := os.ReadDir(root); len(ents) != 0 {
		t.Fatalf("root touched: %v", ents)
	}
}

func TestStoreRefusesSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks")
	}
	for _, tc := range []struct{ name, link string }{
		{"reviews", ".archon/reviews"}, {"change", ".archon/reviews/c1"},
	} {
		root := t.TempDir()
		spy := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, ".archon/reviews"), 0o700); err != nil {
			t.Fatal(err)
		}
		if tc.name == "reviews" {
			os.Remove(filepath.Join(root, ".archon/reviews"))
		}
		if err := os.Symlink(spy, filepath.Join(root, tc.link)); err != nil {
			t.Fatal(err)
		}
		if err := WriteRecord(root, testRecord("c1")); err == nil {
			t.Errorf("%s: write followed symlink", tc.name)
		}
		if _, err := ReadRecord(root, "c1"); err == nil || err == ErrNoRecord {
			t.Errorf("%s: read err = %v", tc.name, err)
		}
		if ents, _ := os.ReadDir(spy); len(ents) != 0 {
			t.Errorf("%s: spy dir touched: %v", tc.name, ents)
		}
	}
	// symlinked record.json is refused too
	root := t.TempDir()
	if err := WriteRecord(root, testRecord("c1")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".archon/reviews/c1/record.json")
	os.Remove(p)
	spy := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(spy, []byte("{}"), 0o600)
	os.Symlink(spy, p)
	if _, err := ReadRecord(root, "c1"); err == nil || err == ErrNoRecord {
		t.Errorf("symlinked record read: %v", err)
	}
}

func TestStoreRefusesRecordItCouldNotReadBack(t *testing.T) {
	root := t.TempDir()
	if err := WriteRecord(root, testRecord("c1")); err != nil {
		t.Fatal(err)
	}
	big := testRecord("c1")
	big.Findings = map[string][]Finding{"M1": {{Text: strings.Repeat("<", maxRecordBytes/6+1)}}}
	if err := WriteRecord(root, big); err == nil {
		t.Error("oversize record written")
	}
	if _, err := ReadRecord(root, "c1"); err != nil {
		t.Errorf("the previous record was damaged: %v", err)
	}
}

func TestStoreStrictDecode(t *testing.T) {
	root := t.TempDir()
	if err := WriteRecord(root, testRecord("c1")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".archon/reviews/c1/record.json")
	good, _ := os.ReadFile(p)
	for name, mut := range map[string]string{
		"unknown field":  strings.Replace(string(good), `"tier"`, `"verdict": "pass", "tier"`, 1),
		"unknown schema": strings.Replace(string(good), RecordSchema, "archon-review-record/v9", 1),
		"trailing data":  string(good) + "{}",
		"wrong change":   strings.Replace(string(good), `"c1"`, `"c2"`, 1),
		"garbage":        "nope",
	} {
		os.WriteFile(p, []byte(mut), 0o600)
		if _, err := ReadRecord(root, "c1"); err == nil || err == ErrNoRecord {
			t.Errorf("%s accepted: %v", name, err)
		}
	}
}

func TestStoreRecordCopiedToOtherChangeInvalid(t *testing.T) {
	root := t.TempDir()
	if err := WriteRecord(root, testRecord("a")); err != nil {
		t.Fatal(err)
	}
	if err := WriteRecord(root, testRecord("b")); err != nil {
		t.Fatal(err)
	}
	src, _ := os.ReadFile(filepath.Join(root, ".archon/reviews/a/record.json"))
	os.WriteFile(filepath.Join(root, ".archon/reviews/b/record.json"), src, 0o600)
	if _, err := ReadRecord(root, "b"); err == nil || err == ErrNoRecord {
		t.Fatalf("copied record accepted: %v", err)
	}
}

func TestStoreArchiveMovesToHistory(t *testing.T) {
	root := t.TempDir()
	if _, err := ArchiveRecord(root, "c1"); err != ErrNoRecord {
		t.Fatalf("archive without record: %v", err)
	}
	if err := WriteRecord(root, testRecord("c1")); err != nil {
		t.Fatal(err)
	}
	name, err := ArchiveRecord(root, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, "-0123456789ab.json") {
		t.Fatalf("history name %q", name)
	}
	dir := filepath.Join(root, ".archon/reviews/c1")
	if _, err := os.Stat(filepath.Join(dir, "record.json")); err == nil {
		t.Fatal("active record still present")
	}
	if _, err := os.Stat(filepath.Join(dir, "history", name)); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(filepath.Join(dir, "history")); fi.Mode().Perm() != 0o700 {
			t.Errorf("history mode %v", fi.Mode().Perm())
		}
	}
}
