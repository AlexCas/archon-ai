package review

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func inScope(f string) bool { return f == "pkg/a.go" || f == "pkg/b.go" }

func fj(lens, finding string) string {
	return `{"lens":"` + lens + `","findings":[` + finding + `]}`
}

func finding(sev, cat, conf, file, line, text string) string {
	return `{"severity":"` + sev + `","category":"` + cat + `","confidence":"` + conf + `","file":"` + file + `","line":` + line + `,"text":"` + text + `"}`
}

const okFinding = `{"severity":"advisory","category":"style","confidence":"low","file":"pkg/a.go","line":3,"text":"nit"}`

func TestParseFindingsValid(t *testing.T) {
	in := fj("M1", okFinding+","+finding("blocking", "correctness", "high", "pkg/b.go", "9", "bug"))
	got, err := ParseFindings([]byte(in), "M1", inScope)
	if err != nil || len(got) != 2 || got[1].Severity != "blocking" || got[0].Line != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got, err := ParseFindings([]byte(`{"lens":"M1","findings":[]}`), "M1", inScope); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty list: %v %v", got, err)
	}
	if _, err := ParseFindings([]byte(fj("M1", finding("advisory", "style", "low", "pkg/a.go", "1", strings.Repeat("é", 600)))), "M1", inScope); err != nil {
		t.Fatalf("600 chars rejected: %v", err)
	}
}

func TestParseFindingsRejections(t *testing.T) {
	f := func(sev, cat, conf, file, line, text string) string {
		return fj("M1", finding(sev, cat, conf, file, line, text))
	}
	cases := map[string]string{
		"no findings key":        `{"lens":"M1"}`,
		"null findings":          `{"lens":"M1","findings":null}`,
		"duplicate findings":     `{"lens":"M1","findings":[` + okFinding + `],"findings":[]}`,
		"case-fold duplicate":    `{"lens":"M1","findings":[` + okFinding + `],"Findings":[]}`,
		"unicode-fold duplicate": `{"lens":"M1","findings":[` + okFinding + `],"findingſ":[]}`,
		"duplicate severity":     fj("M1", strings.Replace(okFinding, `"line"`, `"severity":"advisory","line"`, 1)),
		"verdict field":          `{"lens":"M1","verdict":"pass","findings":[]}`,
		"unknown finding":        fj("M1", strings.Replace(okFinding, `"line"`, `"x":1,"line"`, 1)),
		"bad severity":           f("fatal", "style", "low", "pkg/a.go", "1", "t"),
		"bad category":           f("advisory", "vibes", "low", "pkg/a.go", "1", "t"),
		"bad confidence":         f("advisory", "style", "sure", "pkg/a.go", "1", "t"),
		"dotdot":                 f("advisory", "style", "low", "pkg/../pkg/a.go", "1", "t"),
		"absolute":               f("advisory", "style", "low", "/pkg/a.go", "1", "t"),
		"backslash lead":         f("advisory", "style", "low", `\\pkg\\a.go`, "1", "t"),
		"not in scope":           f("advisory", "style", "low", "pkg/zzz.go", "1", "t"),
		"line zero":              f("advisory", "style", "low", "pkg/a.go", "0", "t"),
		"empty text":             f("advisory", "style", "low", "pkg/a.go", "1", ""),
		"601 chars":              f("advisory", "style", "low", "pkg/a.go", "1", strings.Repeat("é", 601)),
		"lens mismatch":          fj("R1", okFinding),
		"trailing data":          fj("M1", okFinding) + `{}`,
		"invalid utf8":           "{\"lens\":\"M1\",\"findings\":[]}\xff",
		"oversize":               fj("M1", okFinding) + strings.Repeat(" ", MaxFindingsBytes),
		"blocking advisory":      f("blocking", "style", "high", "pkg/a.go", "1", "t"),
		"blocking medium":        f("blocking", "correctness", "medium", "pkg/a.go", "1", "t"),
		"blocking low":           f("blocking", "correctness", "low", "pkg/a.go", "1", "t"),
	}
	for name, in := range cases {
		got, err := ParseFindings([]byte(in), "M1", inScope)
		if err == nil || !errors.Is(err, ErrFindingsRejected) || got != nil {
			t.Errorf("%s accepted: %v %v", name, got, err)
		}
		if err != nil && len(err.Error()) > 200 {
			t.Errorf("%s: error not bounded: %d bytes", name, len(err.Error()))
		}
	}
	_, err := ParseFindings([]byte(f("blocking", "security", "high", "pkg/a.go", "1", "t")), "M1", inScope)
	if err == nil || !strings.Contains(err.Error(), "blocking requires category correctness with high confidence") {
		t.Fatalf("rule not named: %v", err)
	}
}

func TestReadFindingsFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.json")
	os.WriteFile(p, []byte(fj("M1", okFinding)), 0o600)
	if _, err := ReadFindingsFile(p, strings.NewReader("")); err != nil {
		t.Fatal(err)
	}
	if b, err := ReadFindingsFile("-", strings.NewReader("abc")); err != nil || string(b) != "abc" {
		t.Fatalf("stdin: %q %v", b, err)
	}
	if _, err := ReadFindingsFile(dir, nil); !errors.Is(err, ErrFindingsRejected) {
		t.Errorf("directory accepted: %v", err)
	}
	big := filepath.Join(dir, "big.json")
	os.WriteFile(big, make([]byte, MaxFindingsBytes+1), 0o600)
	if _, err := ReadFindingsFile(big, nil); !errors.Is(err, ErrFindingsRejected) {
		t.Errorf("oversize file accepted: %v", err)
	}
	if _, err := ReadFindingsFile("-", strings.NewReader(strings.Repeat("a", MaxFindingsBytes+1))); !errors.Is(err, ErrFindingsRejected) {
		t.Errorf("oversize stdin accepted: %v", err)
	}
}

func TestRecordLensGuardAndUnchangedBytes(t *testing.T) {
	root := t.TempDir()
	rec := testRecord("c1")
	rec.Lenses = []string{"R1", "R2"}
	if err := WriteRecord(root, rec); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".archon/reviews/c1/record.json")
	read := func() string { b, _ := os.ReadFile(p); return string(b) }
	fs := []Finding{{"advisory", "style", "low", "pkg/a.go", 1, "nit"}}
	if err := AddLens(root, "c1", "R1", fs); err != nil {
		t.Fatal(err)
	}
	before := read()
	for name, tc := range map[string]struct {
		lens string
		fs   []Finding
	}{
		"overwrite":    {"R1", nil},
		"not planned":  {"M1", nil},
		"invalid data": {"R2", []Finding{{"blocking", "style", "high", "pkg/a.go", 1, "x"}}},
	} {
		if err := AddLens(root, "c1", tc.lens, tc.fs); err == nil {
			t.Errorf("%s accepted", name)
		}
		if read() != before {
			t.Fatalf("%s changed record.json", name)
		}
	}
	// rejected parse leaves the record untouched too
	if _, err := ParseFindings([]byte(`{"verdict":"pass"}`), "R2", inScope); err == nil || read() != before {
		t.Fatal("parse rejection touched the record")
	}
	if err := AddLens(root, "c1", "R2", nil); err != nil {
		t.Fatal(err)
	}
	got, _ := ReadRecord(root, "c1")
	if len(got.Findings) != 2 || len(got.Findings["R1"]) != 1 || got.Findings["R2"] == nil {
		t.Fatalf("findings %+v", got.Findings)
	}
}
