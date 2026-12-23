package initcmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/archon-ai/archon/internal/config"
)

// HasAutonomyRules reports whether the orchestrator file at path already holds
// the autonomy policy. Read it before writing the file: only a project that gets
// the policy for the first time needs the notice.
func HasAutonomyRules(path string) bool {
	b, err := os.ReadFile(path)
	// The heading is the one in templates.go.
	return err == nil && strings.Contains(normalizeNewlines(string(b)), "\n## Autonomy\n")
}

// KeepNotice adds notice to err when the rules already reached the file at path:
// the next run finds them there and would not announce them.
func KeepNotice(err error, path, notice string) error {
	if err == nil || notice == "" || !HasAutonomyRules(path) {
		return err
	}
	return fmt.Errorf("%w\n\n%s", err, notice)
}

// AutonomyNotice tells the user what the rules do without asking, for each
// setting they have not chosen. It is empty when they chose both. pending words
// it as something that has not happened yet.
func AutonomyNotice(a config.Autonomy, pending bool) string {
	var lines []string
	if a.Delivery == "" {
		s := "Archon now pushes the work branch and opens the pull request without asking; merging stays with you."
		if pending {
			s = "After the update, Archon will push the work branch and open the pull request without asking; merging stays with you."
		}
		lines = append(lines, s, "  Run 'archon config set autonomy.delivery commit' to keep the work local.")
	}
	if a.SDDApproval == "" {
		s := "On the SDD route, Archon now asks for one approval of the whole plan, not one per phase."
		if pending {
			s = "On the SDD route, after the update, Archon will ask for one approval of the whole plan, not one per phase."
		}
		lines = append(lines, s, "  Run 'archon config set autonomy.sdd_approval phase' to approve every phase.")
	}
	return strings.Join(lines, "\n")
}
