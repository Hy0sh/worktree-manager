// Package safefile writes at paths a git checkout controls, where a component
// may be a symlink a hostile branch committed: a link at the leaf is replaced
// by a regular file, a directory chain resolving outside the root is refused.
package safefile

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Write puts data at path, which must live under root once every directory
// symlink is resolved. MkdirAll can still create directories through a hostile
// link first: empty directories outside the root are harmless, content is not.
func Write(root, path string, data []byte, perm fs.FileMode) error {
	return Copy(root, path, bytes.NewReader(data), perm)
}

// Copy is Write for content too big to hold in memory.
func Copy(root, path string, content io.Reader, perm fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", root, err)
	}
	dirReal, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("resolving %s: %w", filepath.Dir(path), err)
	}
	if !Within(rootReal, dirReal) {
		return fmt.Errorf("%s resolves outside %s (a symlink the checkout laid down?): move it away and retry", path, root)
	}
	// The leaf is written at the resolved directory so the check above and
	// the write below talk about the same location.
	dst := filepath.Join(dirReal, filepath.Base(path))
	if info, err := os.Lstat(dst); err == nil && info.Mode()&os.ModeSymlink != 0 {
		// A branch-controlled link could point anywhere, outside the root
		// included: the file must be the tree's own, so the link goes.
		if err := os.Remove(dst); err != nil {
			return fmt.Errorf("replacing the symlink at %s: %w", dst, err)
		}
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, content); err != nil {
		out.Close()
		// A kept stub would pass for the real file on the next start.
		os.Remove(dst)
		return err
	}
	// Close is where a full disk or a network filesystem reports a lost write.
	return out.Close()
}

// Within says whether p is root or lies under it. A bare prefix test would let
// /repo-evil pass for /repo; both paths must be resolved the same way.
func Within(root, p string) bool {
	return p == root || strings.HasPrefix(p, root+string(os.PathSeparator))
}
