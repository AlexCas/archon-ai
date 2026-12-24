package closing

import (
	"fmt"
	"strings"
)

const maxListed = 200

// report renders report.md: the body of the pull request and the record of what
// the change did. Git output goes inside code blocks, as data.
func (c *closer) report() (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nClosed on %s. Requirements, tasks and log are in `feature.md`, in the same folder.\n", c.o.Change, c.date)
	fmt.Fprintf(&b, "\n## Result\n\n%s\n", strings.TrimSpace(strings.Join(c.doc.section("Result"), "\n")))
	fmt.Fprintf(&b, "\n## Review\n\n- Outcome: %s.\n", c.review.line())
	if c.o.Decision != "" {
		fmt.Fprintf(&b, "- The user decided to close it anyway: %q\n", c.o.Decision)
	}
	if c.review.base == "" {
		b.WriteString("\nThe base of the branch is unknown, so commits and files are not listed.\n")
		return b.String(), nil
	}
	log, err := c.git.lines("log", "--reverse", "--no-merges", "--format=%h %s", c.review.base+"..HEAD")
	if err != nil {
		return "", err
	}
	files, err := c.git.lines("diff", "--name-status", "-M", "--no-ext-diff", c.review.base, "HEAD", "--", ".", ":(exclude)"+c.old, ":(exclude)"+sessionFile)
	if err != nil {
		return "", err
	}
	list(&b, "Commits", log)
	list(&b, "Files", files)
	return b.String(), nil
}

func list(b *strings.Builder, title string, items []string) {
	fmt.Fprintf(b, "\n## %s\n\n", title)
	if len(items) == 0 {
		b.WriteString("None.\n")
		return
	}
	more := len(items) - maxListed
	if more > 0 {
		items = items[:maxListed]
	}
	fmt.Fprintf(b, "```text\n%s\n```\n", strings.Join(items, "\n"))
	if more > 0 {
		fmt.Fprintf(b, "\nAnd %d more.\n", more)
	}
}
