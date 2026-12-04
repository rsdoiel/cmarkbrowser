package config

import (
	"os"
	"path/filepath"
)

/** File says where one of the person's files is: the bookmarks or the history
 * file (DR-0008). The first match is the path set in the configuration file,
 * then a file of that name in the working directory, then the name in the
 * configuration directory, whether or not it exists there yet. Nothing is made
 * or moved.
 *
 * Parameters:
 *   set (string) — the configuration file's key for this file; "" when not set
 *   name (string) — the file's name, such as "bookmarks.md"
 *
 * Returns:
 *   string — the path; name alone when it is in the working directory, or when
 *     the system has no configuration directory
 *
 * Example:
 *   p := config.File(c.Bookmarks, "bookmarks.md") // "/home/me/.config/cmarkbrowser/bookmarks.md"
 */
func File(set, name string) string {
	if set != "" {
		return set
	}
	if fi, err := os.Stat(name); err == nil && !fi.IsDir() {
		return name
	}
	p, err := Path()
	if err != nil {
		return name
	}
	return filepath.Join(filepath.Dir(p), name)
}

/** MakeParent makes the configuration directory, readable only by the person,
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
		return nil // no configuration directory, so path is not in it
	}
	dir := filepath.Dir(p)
	if filepath.Dir(path) != dir {
		return nil
	}
	return os.MkdirAll(dir, 0o700)
}
