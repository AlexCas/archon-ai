package review

import (
	"errors"
	"reflect"
	"testing"
)

func ts(paths ...string) []Touch {
	var out []Touch
	for _, p := range paths {
		out = append(out, Touch{Path: normPath(p), raws: []string{p}})
	}
	return out
}

func catNames(cs []Category) []string {
	var n []string
	for _, c := range cs {
		n = append(n, c.ID)
	}
	return n
}

func TestClassifyPathCategories(t *testing.T) {
	cases := map[string]string{
		"db/migrations/001.sql":    "Data",
		"Internal/AUTH/Login.go":   "Security",
		"internal/auth/token.go":   "Security", // old side of a rename
		"internal/user/author.go":  "Security", // over-match accepted
		"api/v1/svc.proto":         "Shared contracts",
		".github/workflows/ci.yml": "Delivery",
		"go.mod":                   "Delivery",
		"docs/readme.md":           "",
	}
	for p, want := range cases {
		cs := Classify(ts(p), nil, nil)
		var got string
		for _, c := range cs {
			if c.ID != "No regression test" {
				got = c.ID
			}
		}
		if got != want {
			t.Errorf("%s: got %v want %q", p, catNames(cs), want)
		}
	}
	cs := Classify(ts("Internal/AUTH/Login.go"), nil, nil)
	if cs[0].Reasons[0] != "path:internal/auth/login.go" {
		t.Errorf("reason = %v", cs[0].Reasons)
	}
}

func TestClassifyTableOrderAndNoRegressionTest(t *testing.T) {
	cs := Classify(ts("z/deploy/x.yaml", "a/db/q.sql", "cmd/x/main.go"), nil, nil)
	if got := catNames(cs); !reflect.DeepEqual(got, []string{"Data", "Shared contracts", "Delivery", "No regression test"}) {
		t.Fatalf("order = %v", got)
	}
	if cs := Classify(ts("x/main.go", "x/main_test.go"), nil, nil); len(cs) != 0 {
		t.Errorf("a touched test path must clear No regression test: %v", cs)
	}
	gone := append(ts("x/main.go"), Touch{Path: "x/main_test.go"}) // the only test was deleted
	if got := catNames(Classify(gone, nil, nil)); !reflect.DeepEqual(got, []string{"No regression test"}) {
		t.Errorf("a deleted test counted as a regression test: %v", got)
	}
	del := []Touch{{Path: "x/main.go"}} // deleted: no raw
	if cs := Classify(del, nil, nil); len(cs) != 0 {
		t.Errorf("a deletion is not an added source file: %v", cs)
	}
}

func TestClassifyExtraIsAdditive(t *testing.T) {
	cs := Classify(ts("billing/x.txt"), Extra{"Security": {"**/billing/**"}}, nil)
	if got := catNames(cs); !reflect.DeepEqual(got, []string{"Security"}) {
		t.Fatalf("extra glob: %v", got)
	}
	if cs := Classify(ts("db/q.sql"), Extra{"Data": {"zzz"}}, nil); len(cs) != 1 {
		t.Errorf("extra must not remove a default: %v", cs)
	}
}

func TestTierMappingRaiseOnlyAndPlan(t *testing.T) {
	c := func(ids ...string) []Category {
		var cs []Category
		for _, id := range ids {
			cs = append(cs, Category{ID: id})
		}
		return cs
	}
	rows := []struct {
		cats []Category
		want Tier
	}{
		{nil, Passive}, {c("No regression test"), Medium}, {c("Delivery"), Medium},
		{c("Data"), High}, {c("Security"), High}, {c("Concurrency", "No regression test"), High},
	}
	for _, r := range rows {
		if got := tierOf(r.cats, true, true); got != r.want {
			t.Errorf("%v: %s want %s", r.cats, got, r.want)
		}
	}
	if tierOf(nil, false, true) != High || tierOf(nil, true, false) != High {
		t.Error("not fully assessable or none must be high")
	}
	if got, err := Raise(Medium, "high"); err != nil || got != High {
		t.Errorf("raise: %v %v", got, err)
	}
	if got, err := Raise(High, "high"); err != nil || got != High {
		t.Errorf("equal: %v %v", got, err)
	}
	if _, err := Raise(High, "medium"); !errors.Is(err, ErrLowerTier) {
		t.Errorf("lower = %v", err)
	}
	if _, err := Raise(Passive, "extreme"); !errors.Is(err, ErrInvalidTier) {
		t.Errorf("invalid = %v", err)
	}
	if got, _ := Raise(Medium, ""); got != Medium {
		t.Errorf("empty request = %s", got)
	}
	for tier, want := range map[Tier][]string{Passive: {}, Medium: {"M1"}, High: {"R1", "R2", "R3", "R4"}} {
		if got := Plan(tier); !reflect.DeepEqual(got, want) {
			t.Errorf("plan %s = %v", tier, got)
		}
	}
}
