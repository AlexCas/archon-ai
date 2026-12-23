package initcmd

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// The generated orchestrator file ends with a marker line holding the SHA-256
// of everything above it. The marker travels with the file in git (unlike the
// usually gitignored .archon/config.yaml), so `archon update` can tell a file
// archon wrote from one a person edited, on any machine.
const (
	templateMarkerPrefix = "<!-- archon:generated sha256:"
	templateMarkerSuffix = " -->"
)

// appendTemplateMarker returns content followed by its marker line.
func appendTemplateMarker(content string) string {
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + templateMarkerPrefix + templateHash(content) + templateMarkerSuffix + "\n"
}

// isPristineTemplate reports whether data is exactly what archon generated.
// CRLF is normalized first so a Windows checkout does not look like an edit. A
// missing marker, a wrong hash, or text after the marker all mean "not ours".
func isPristineTemplate(data []byte) bool {
	text := normalizeNewlines(string(data))
	i := strings.LastIndex(text, templateMarkerPrefix)
	if i < 0 {
		return false
	}
	return text == appendTemplateMarker(text[:i])
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func templateHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}
