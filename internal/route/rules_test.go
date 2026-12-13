package route

import "testing"

func TestMatchExplicitAgent_WordBoundary(t *testing.T) {
	tests := []struct {
		msg   string
		phase string
		ok    bool
	}{
		{"lanza archon-explore.", "explore", true},
		{"run archon-verify, then stop", "verify", true},
		{"archon-archive", "archive", true},
		{"delegate to archon-explorer", "", false},
		{"delegate to archon-writer", "", false},
		{"delegate to archon-verifier", "", false},
	}
	for _, tt := range tests {
		got, ok := matchExplicitAgent(tt.msg)
		if ok != tt.ok || got != tt.phase {
			t.Errorf("matchExplicitAgent(%q) = %q,%v want %q,%v", tt.msg, got, ok, tt.phase, tt.ok)
		}
	}
}
