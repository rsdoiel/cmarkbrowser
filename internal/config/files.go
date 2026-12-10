package config

import (
	"os"
	"path/filepath"
)

/** File says where one of the person's files is, the bookmarks or the history:
 * the path set in the configuration file, else the name in the directory Dir
 * chooses, whether or not it exists there yet. Nothing is made or moved.
 *
 * Parameters:
 *   set (string) — the configuration file's key for this file; "" when not set
 *   name (string) — the file's name, such as "bookmarks.md"
 *
 * Returns:
 *   string — the path; name alone when there is no home directory
 *
 * Example:
 *   p := config.File(c.Bookmarks, "bookmarks.md") // "/home/me/.local/share/cmarkbrowser/bookmarks.md"
 */
func File(set, name string) string {
	if set != "" {
		return set
	}
	p, err := Path()
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(p), name)
}

/** MakeParent makes the directory Dir chooses, readable only by the person,
 * when path is directly in it and it is missing. It is called before a file is
 * first written there. A directory that exists is left as it is, and no other
 * directory is ever made: a path the person named must have its folder.
 *
 * Parameters:
 *   path (string) — the file about to be written
 *
 * Returns:
 *   error — the error from the file system (an *os.PathError)
 *
 * Example:
 *   if err := config.MakeParent(p); err != nil { return err }
 */
func MakeParent(path string) error {
	p, err := Path()
	if err != nil {
		return nil // no home directory, so path is not in it
	}
	dir := filepath.Dir(p)
	if filepath.Dir(path) != dir {
		return nil
	}
	return os.MkdirAll(dir, 0o700)
}
