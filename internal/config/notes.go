package config

import (
	"fmt"
	"os"
	"path/filepath"
)

/** Notes says which of the person's files are there and not in use (cmarkbrowser
 * DR-0010, items 3 and 9): a bookmarks.md or history.md in the working
 * directory, and, in the default directory, the files of v0.0.7 in the
 * configuration directory that have none of their name in the new one. Nothing
 * is read, moved or made.
 *
 * Parameters:
 *   c (Config) — the configuration, as Load returns it
 *
 * Returns:
 *   []string — one line each; nil when there is nothing to say
 *
 * Example:
 *   for _, n := range config.Notes(c) { fmt.Fprintln(os.Stderr, "note:", n) }
 */
func Notes(c Config) []string {
	var notes []string
	for _, f := range []struct{ set, name, key string }{
		{c.Bookmarks, "bookmarks.md", "bookmarks"},
		{c.History, "history.md", "history"},
	} {
		if f.set == Off {
			continue
		}
		loose, err := os.Stat(f.name)
		if err != nil || loose.IsDir() {
			continue
		}
		used := File(f.set, f.name)
		if fi, err := os.Stat(used); err == nil && os.SameFile(loose, fi) {
			continue
		}
		notes = append(notes, fmt.Sprintf("./%s is not used (%s is %s); to use it, move it into ./%s or set the %s key",
			f.name, f.key, used, LocalDirName, f.key))
	}
	return append(notes, oldFiles()...)
}

// oldFiles names what v0.0.7 left in the configuration directory.
func oldFiles() []string {
	dir, from := Dir()
	base, err := os.UserConfigDir()
	if from != FromDefault || dir == "" || err != nil {
		return nil
	}
	old := filepath.Join(base, "cmarkbrowser")
	var notes []string
	for _, name := range []string{FileName, "bookmarks.md", "history.md"} {
		if _, err := os.Stat(filepath.Join(old, name)); err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			continue // already there, or one directory for both, as on macOS
		}
		n := fmt.Sprintf("%s is no longer read; move it to %s", filepath.Join(old, name), dir)
		if name == "bookmarks.md" {
			n += " (a moved file syncs with BonBon as new: what one side deleted since the last sync comes back)"
		}
		notes = append(notes, n)
	}
	return notes
}
