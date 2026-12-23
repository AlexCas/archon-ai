package review

import (
	"fmt"
	"regexp"
	"strings"
)

// Scan caps: total diff bytes and number of scanned paths.
var maxScanBytes = 4 << 20

type signal struct {
	id, cat string
	re      *regexp.Regexp
}

// signals are RE2 patterns matched against ADDED lines only.
var signals = []signal{
	{"data.ddl", catData, regexp.MustCompile(`(?i)\b(create|alter|drop|truncate)\s+(table|index|database|schema|view)\b`)},
	{"data.delete", catData, regexp.MustCompile(`(?i)\bdelete\s+from\b`)},
	{"data.fs-remove", catData, regexp.MustCompile(`\bos\.(Remove(All)?|Rename)\(|\bshutil\.rmtree\b|\bfs\.(rm|unlink|rmdir)(Sync)?\(|\brm\s+-[a-zA-Z]*[rf]`)},
	{"sec.exec", catSecurity, regexp.MustCompile(`"os/exec"|\bexec\.Command(Context)?\(|\bsubprocess\.|\bchild_process\b|\bos\.system\(|\beval\(`)},
	{"sec.tls", catSecurity, regexp.MustCompile(`InsecureSkipVerify|\btls\.Config\b|rejectUnauthorized\s*:\s*false|\bverify\s*=\s*False\b`)},
	{"sec.key", catSecurity, regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----|\bAKIA[0-9A-Z]{16}\b`)},
	{"sec.cred", catSecurity, regexp.MustCompile(`(?i)\b(password|passwd|secret|api[_-]?key|token)\b\s*[:=]\s*["'][^"']+["']`)},
	{"sec.perm", catSecurity, regexp.MustCompile(`\bos\.(Chmod|Chown)\(|\bchmod\s+[0-7]{3,4}\b|\b0o?777\b`)},
	{"contract.cli", catContract, regexp.MustCompile(`\.(Persistent)?Flags\(\)\.|\bcobra\.Command\{|\bos\.Exit\(`)},
	{"conc.go", catConc, regexp.MustCompile(`\bgo\s+(func\b|[A-Za-z_][\w.]*\()`)},
	{"conc.sync", catConc, regexp.MustCompile(`\bsync\.|\bsync/atomic\b|\batomic\.|\bmake\(chan\b|<-\s*chan\b|\bthreading\.|\basyncio\.|\bPromise\.all\b`)},
}

// addedID names the signal id of a user-added pattern per category.
var addedID = map[string]string{catData: "data.added", catSecurity: "sec.added", catContract: "contract.added",
	catConc: "conc.added", catDelivery: "delivery.added"}

// scanAdded runs the signal table plus the configured signals over the added
// lines of every existing touched path. Output is capped; a hit-cap or
// git-error reason makes the candidate not fully assessable.
func scanAdded(g *runner, base, tree string, touched []Touch, cfg *Config) ([]Hit, []string) {
	var hits []Hit
	var reasons []string
	total, paths := 0, 0
	for _, t := range touched {
		seen := map[string]bool{}
		hit := func(cat, id string) {
			if !seen[id] {
				seen[id] = true
				hits = append(hits, Hit{Category: cat, Signal: id, Path: t.Path})
			}
		}
		for _, raw := range t.raws {
			if paths++; paths > maxScanPaths {
				return hits, append(reasons, fmt.Sprintf("content scan: more than %d paths", maxScanPaths))
			}
			out, err := g.out("diff-tree", "-p", "-r", "-U0", "--no-renames", base, tree, "--", ":(literal)"+raw)
			if err != nil {
				reasons = append(reasons, gitErrorReason+"content of "+raw)
				continue
			}
			if total += len(out); total > maxScanBytes {
				return hits, append(reasons, fmt.Sprintf("content scan: diff larger than %d bytes", maxScanBytes))
			}
			scanPatch(out, cfg, hit)
		}
	}
	return hits, reasons
}

// scanPatch reports the signals on the added lines of one file's patch. The
// "+++" header sits before the first hunk; after it every "+" line is content,
// including one whose own text starts with "++".
func scanPatch(patch string, cfg *Config, hit func(cat, id string)) {
	inHunk := false
	for _, line := range strings.Split(patch, "\n") {
		if strings.HasPrefix(line, "@@") {
			inHunk = true
		}
		if !inHunk || !strings.HasPrefix(line, "+") {
			continue
		}
		// Patterns see the file's own line, so ^ and $ mean what they say.
		line = strings.TrimSuffix(line[1:], "\r")
		for _, s := range signals {
			if s.re.MatchString(line) {
				hit(s.cat, s.id)
			}
		}
		for cat, res := range cfg.Signals {
			for _, re := range res {
				if re.MatchString(line) {
					hit(cat, addedID[cat])
				}
			}
		}
	}
}
