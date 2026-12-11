package bookmarks

import (
	"os"
	"path/filepath"
)

/** Replace writes data as the file at path in one step, by writing beside it and
 * renaming, so an interrupted write leaves the old file whole. A file that is
 * there keeps its permissions, and a symbolic link stays a link.
 *
 * Parameters:
 *   path (string) — the file
 *   data ([]byte) — its new content
 *
 * Returns:
 *   error — the error from the file system
 *
 * Example:
 *   err := bookmarks.Replace("bookmarks.md", result.Data)
 */
func Replace(path string, data []byte) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".bookmarks-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
