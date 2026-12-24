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
//
// It works on folders archived at any time, so it only repairs links that are
// broken: see Relocate for a move that has just happened.
func RewriteMove(root, oldRel, newRel string) error {
	// Links inside the moved folder still resolve, dead links stay as they were
	// authored, and repeated Backfill runs produce zero diff.
	return rewriteLinks(root, oldRel, newRel, func(p, _, target, newTarget string) bool {
		_, ok := Resolve(p, target)
		_, repaired := Resolve(p, newTarget)
		return !ok && repaired
	})
}

// Relocate adapts the links of a folder that has just moved from oldRel to
// newRel, so each one keeps its target. It must run once per move. Links to
// files of the folder itself stay, and so do the links that were already dead.
func Relocate(root, oldRel, newRel string) error {
	return rewriteLinks(root, oldRel, newRel, func(p, oldDir, target, newTarget string) bool {
		clean, _, _ := strings.Cut(target, "#")
		abs := path.Join(oldDir, clean)
		if abs == oldRel || strings.HasPrefix(abs, oldRel+"/") {
			return false
		}
		_, exists := Resolve(p, newTarget)
		return exists
	})
}

// rewriteLinks shifts the links that accept approves, given the file, its folder
// before the move, and the current and shifted targets.
func rewriteLinks(root, oldRel, newRel string, accept func(p, oldDir, target, newTarget string) bool) error {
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

		rewritten := rewrite(content, fileOldDir, fileNewDir, func(target, newTarget string) bool {
			return accept(p, fileOldDir, target, newTarget)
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
