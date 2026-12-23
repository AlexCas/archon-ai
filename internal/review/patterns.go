package review

import (
	"regexp"
	"strings"
)

// Category names, in the fixed order they are reported.
const (
	catData     = "Data"
	catSecurity = "Security"
	catContract = "Shared contracts"
	catConc     = "Concurrency"
	catDelivery = "Delivery"
	catNoTest   = "No regression test"
)

var categoryOrder = []string{catData, catSecurity, catContract, catConc, catDelivery, catNoTest}

// pathGlobs are matched against slash-normalized, lower-case paths.
var pathGlobs = map[string][]string{
	catData: {"**/migrations/**", "**/migrate/**", "**/*.sql", "**/schema*", "**/*.prisma", "**/db/**",
		"**/database/**", "**/persistence/**", "**/*.sqlite", "**/*.db"},
	catSecurity: {"**/*auth*/**", "**/*auth*", "**/*crypt*", "**/*secret*", "**/*token*", "**/*password*",
		"**/*credential*", "**/*permission*", "**/security/**", "**/.env*", "**/*.pem", "**/*.key",
		"**/hooks/**", ".claude/**", ".opencode/**", "opencode.json", ".archon/config.yaml"},
	catContract: {"openspec/specs/**", "**/*.proto", "**/*.graphql", "**/openapi*", "**/swagger*",
		"**/*.schema.json", "**/api/**", "**/cmd/**", "**/*.d.ts", "claude.md", "agents.md"},
	catDelivery: {".github/workflows/**", ".gitlab-ci.yml", "**/dockerfile*", "**/docker-compose*",
		"**/makefile", "**/.goreleaser*", "**/install*.sh", "go.mod", "go.sum", "**/package.json",
		"**/*lock*", "**/cargo.toml", "**/pyproject.toml", "**/requirements*.txt", "**/*.tf",
		"**/k8s/**", "**/helm/**", "**/deploy/**"},
}

var testGlobs = []string{"**/*_test.*", "**/*.test.*", "**/*.spec.*", "**/test_*.py", "**/test/**",
	"**/tests/**", "**/__tests__/**", "**/*.feature"}

var sourceExts = map[string]bool{".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".py": true,
	".rs": true, ".java": true, ".kt": true, ".rb": true, ".cs": true, ".c": true, ".cc": true, ".cpp": true,
	".h": true, ".swift": true, ".php": true, ".scala": true, ".sh": true}

// globRE compiles a lower-case glob where ** spans segments and * does not.
func globRE(glob string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; {
		case strings.HasPrefix(glob[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case strings.HasPrefix(glob[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return regexp.MustCompile(b.String() + "$")
}

func compileGlobs(globs []string) []*regexp.Regexp {
	res := make([]*regexp.Regexp, len(globs))
	for i, g := range globs {
		res[i] = globRE(strings.ToLower(g))
	}
	return res
}

func matchAny(res []*regexp.Regexp, p string) bool {
	for _, re := range res {
		if re.MatchString(p) {
			return true
		}
	}
	return false
}
