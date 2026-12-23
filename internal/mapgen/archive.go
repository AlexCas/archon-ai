package mapgen

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// RewriteMove rewrites each relative Markdown link in the .md files now
// living at {root}/openspec/{newRel} (post-move) that the move broke, so it
// resolves to the same absolute target as when the folder lived at
// {root}/openspec/{oldRel}. oldRel/newRel are slash-separated paths relative
// to openspec/, e.g. "changes/x" and "changes/archive/2026-01-01-x".
// Wikilinks and .feature files are never touched. Writes are atomic.
func RewriteMove(root, oldRel, newRel string) error {
	newAbs := filepath.Join(root, "openspec", filepath.FromSlash(newRel))

	return filepath.WalkDir(newAbs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}

		relFromNew, err := filepath.Rel(newAbs, p)
		if err != nil {
			return fmt.Errorf("rel %s: %w", p, err)
		}
		subDir := path.Dir(filepath.ToSlash(relFromNew))

		fileOldDir := path.Join(oldRel, subDir)
		fileNewDir := path.Join(newRel, subDir)

		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		content := string(data)

		// Only a link that is broken here and that the shift repairs is
		// rewritten. Links inside the moved folder still resolve, dead links stay
		// as they were authored, and repeated Backfill runs produce zero diff.
		rewritten := rewriteIf(content, fileOldDir, fileNewDir, func(target, newTarget string) bool {
			_, ok := Resolve(p, target)
			_, repaired := Resolve(p, newTarget)
			return !ok && repaired
		})
		if rewritten == content {
			return nil
		}

		tmp := p + ".tmp"
		if err := os.WriteFile(tmp, []byte(rewritten), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", tmp, err)
		}
		if err := os.Rename(tmp, p); err != nil {
			return fmt.Errorf("rename %s: %w", tmp, err)
		}
		return nil
	})
}
