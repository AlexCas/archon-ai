package closing

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	sections   = []string{"Spec", "Scope", "Tasks", "Result", "Next step", "Log"}
	resultKeys = []string{"Changed", "Why", "Tested", "Not tested"}

	// Any line that starts with an id counts, whatever its list style, so an
	// unusual one cannot hide a task; a task must then match taskLine exactly.
	itemMark    = `^\W*(?:\d+[.)]\W*)?(?:[xX]\]\W*)?(?i:task\W+|requirement\W+)?`
	specLike    = regexp.MustCompile(itemMark + `(S\d+)\b`)
	taskLike    = regexp.MustCompile(itemMark + `(T\d+)\b`)
	riskLine    = regexp.MustCompile(`^- Risk: (low|medium|high)(?:\.|$)`)
	taskLine    = regexp.MustCompile(`^- (T\d+) \(([^)]+)\) (?:inline|delegated[^,]*), ([a-z ]+)(?:\.|$)`)
	specRef     = regexp.MustCompile(`^S(\d+)(?:-S?(\d+))?$`)
	shaList     = regexp.MustCompile("\\bCommits? ((?:`?[0-9a-f]{7,40}\\b`?(?:, and |, | and )?)+)")
	placeholder = regexp.MustCompile(`^<[^<>]*>\.?$`)
	shaValue    = regexp.MustCompile(`[0-9a-f]{7,40}`)
)

// document is a parsed feature.md, in LF form.
type document struct {
	lines    []string
	fenced   []bool // lines of code blocks, fences included
	crlf     bool
	start    map[string]int // index of the first line under each heading
	end      map[string]int
	highRisk bool
	commits  []taskCommit
}

type taskCommit struct{ task, sha string }

// parseDocument reads feature.md and returns every reason it is not ready to
// be closed, so the leader can fix them in one pass.
func parseDocument(text string) (*document, []string) {
	d := &document{crlf: strings.Contains(text, "\r\n"), start: map[string]int{}, end: map[string]int{}}
	d.lines = strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
	problems := d.findSections()
	has := func(name string) bool { _, ok := d.start[name]; return ok }
	specs := map[string]bool{} // id -> covered by a task
	for _, l := range d.prose("Spec") {
		if m := specLike.FindStringSubmatch(l); m != nil {
			specs[m[1]] = false
		}
	}
	if has("Spec") && len(specs) == 0 {
		problems = append(problems, "## Spec has no `- S1: ...` requirement")
	}
	if has("Scope") {
		problems = append(problems, d.checkRisk()...)
	}
	if has("Tasks") {
		problems = append(problems, d.checkTasks(specs)...)
	}
	if has("Result") {
		problems = append(problems, d.checkResult()...)
	}
	return d, problems
}

func (d *document) section(name string) []string { return d.lines[d.start[name]:d.end[name]] }

// prose is the section without its code blocks, whose lines are samples.
func (d *document) prose(name string) (out []string) {
	for i := d.start[name]; i < d.end[name]; i++ {
		if !d.fenced[i] {
			out = append(out, d.lines[i])
		}
	}
	return out
}

func (d *document) findSections() (problems []string) {
	fence, open := "", ""
	for i, l := range d.lines {
		t, inside := strings.TrimSpace(l), fence != ""
		for _, f := range []string{"```", "~~~"} {
			if strings.HasPrefix(t, f) && (fence == "" || fence == f) {
				if fence == "" {
					fence = f
				} else {
					fence = ""
				}
				break
			}
		}
		d.fenced = append(d.fenced, inside || fence != "")
		name, ok := strings.CutPrefix(l, "## ")
		if !ok || d.fenced[i] {
			continue
		}
		if open != "" {
			d.end[open] = i
		}
		open = strings.TrimSpace(name)
		if _, dup := d.start[open]; dup {
			problems = append(problems, fmt.Sprintf("feature.md has two %q sections", "## "+open))
		}
		d.start[open] = i + 1
	}
	if open != "" {
		d.end[open] = len(d.lines)
	}
	for _, s := range sections {
		if _, ok := d.start[s]; !ok {
			problems = append(problems, fmt.Sprintf("feature.md has no %q section", "## "+s))
		}
	}
	return problems
}

func (d *document) checkRisk() []string {
	found := 0
	for _, l := range d.prose("Scope") {
		if m := riskLine.FindStringSubmatch(l); m != nil {
			found++
			d.highRisk = d.highRisk || m[1] == "high"
		}
	}
	switch found {
	case 0:
		return []string{"## Scope has no `- Risk: low|medium|high. ...` line"}
	case 1:
		return nil
	}
	return []string{"## Scope has more than one Risk line"}
}

func (d *document) checkTasks(specs map[string]bool) (problems []string) {
	seen := map[string]bool{}
	for _, l := range d.prose("Tasks") {
		like := taskLike.FindStringSubmatch(l)
		if like == nil {
			continue
		}
		id := like[1]
		if seen[id] {
			problems = append(problems, id+" appears twice in ## Tasks")
		}
		seen[id] = true
		m := taskLine.FindStringSubmatch(l)
		if m == nil {
			problems = append(problems, fmt.Sprintf("%s cannot be read; write `- %s (S1) inline, done. <evidence>. Commit <sha>.`", id, id))
			continue
		}
		refs, err := expandRefs(m[2])
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", id, err))
		}
		for _, s := range refs {
			if _, ok := specs[s]; !ok {
				problems = append(problems, fmt.Sprintf("%s cites %s, which ## Spec does not define", id, s))
				continue
			}
			specs[s] = true
		}
		if m[3] != "done" {
			problems = append(problems, fmt.Sprintf("%s is %s, not done", id, m[3]))
			continue
		}
		shas := []string{}
		for _, c := range shaList.FindAllStringSubmatch(l, -1) {
			shas = append(shas, shaValue.FindAllString(c[1], -1)...)
		}
		if len(shas) == 0 {
			problems = append(problems, id+" records no commit; end its line with `Commit <sha>.`")
		}
		for _, s := range shas {
			d.commits = append(d.commits, taskCommit{id, s})
		}
	}
	if len(seen) == 0 {
		problems = append(problems, "## Tasks has no `- T1 (S1) inline, done. ...` line")
		return problems
	}
	var uncovered []string
	for s, covered := range specs {
		if !covered {
			uncovered = append(uncovered, s)
		}
	}
	slices.Sort(uncovered)
	for _, s := range uncovered {
		problems = append(problems, "no task covers "+s)
	}
	return problems
}

// expandRefs reads "S1, S3-S5" as S1, S3, S4, S5.
func expandRefs(list string) (out []string, err error) {
	for _, part := range strings.Split(list, ",") {
		m := specRef.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return out, fmt.Errorf("cannot read the requirement %q; write S1, S2 or S1-S3", strings.TrimSpace(part))
		}
		from, _ := strconv.Atoi(m[1])
		to := from
		if m[2] != "" {
			to, _ = strconv.Atoi(m[2])
		}
		if to < from || to-from > 100 {
			return out, fmt.Errorf("invalid range %q", strings.TrimSpace(part))
		}
		for n := from; n <= to; n++ {
			out = append(out, "S"+strconv.Itoa(n))
		}
	}
	return out, nil
}

func (d *document) checkResult() (problems []string) {
	for _, k := range resultKeys {
		ok := slices.ContainsFunc(d.prose("Result"), func(l string) bool {
			v, found := strings.CutPrefix(l, "- "+k+":")
			v = strings.TrimSpace(v)
			return found && v != "" && !placeholder.MatchString(v) && !strings.EqualFold(strings.Trim(v, "."), "todo")
		})
		if !ok {
			problems = append(problems, fmt.Sprintf("the `- %s: ...` line of ## Result is missing, empty or a placeholder", k))
		}
	}
	return problems
}

// closed returns the text of the document once closed: next as the next step,
// and entries at the end of the Log.
func (d *document) closed(next string, entries []string) string {
	trim := func(ls []string) []string {
		for len(ls) > 0 && strings.TrimSpace(ls[len(ls)-1]) == "" {
			ls = ls[:len(ls)-1]
		}
		return ls
	}
	body := map[string][]string{
		"Next step": {"", next, ""},
		"Log":       append(slices.Concat(trim(d.section("Log")), entries), ""),
	}
	order := []string{"Next step", "Log"}
	if d.start["Log"] > d.start["Next step"] {
		order = []string{"Log", "Next step"}
	}
	out := slices.Clone(d.lines)
	for _, s := range order { // the later section first: it does not move the other
		out = slices.Replace(out, d.start[s], d.end[s], body[s]...)
	}
	text := strings.Join(trim(out), "\n") + "\n"
	if d.crlf {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}
