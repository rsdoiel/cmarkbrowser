package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// starter is what init writes: every key there is, none of them set.
const starter = `# cmarkbrowser.yaml, see "cmarkbrowser help config".
# Every setting is optional; remove the "# " in front of one to set it.
# A relative path starts at this directory; ~ and variables are not expanded.

# user-agent: cmarkbrowser/VERSION (+https://example.org/about)
# bookmarks: bookmarks.md
# history: history.md          # or: off
# bonbon-bookmarks: /path/to/BonBon/bookmarks.opml
# db: off                      # turns the index off
# style: dark                  # dark, light, notty or ascii
# width: 80
`

/** WriteStarter makes dir, readable only by the person when it is new, and
 * writes a starting configuration file in it, with every key commented out
 * (cmarkbrowser DR-0013). A file that is there is never changed.
 *
 * Parameters:
 *   dir (string) — the directory cmarkbrowser is to keep its files in
 *
 * Returns:
 *   string — the file's path
 *   bool   — it was written
 *   error  — the directory or the file cannot be made
 *
 * Example:
 *   path, written, err := config.WriteStarter(".cmarkbrowser")
 */
func WriteStarter(dir string) (string, bool, error) {
	p := filepath.Join(dir, FileName)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return p, false, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return p, false, err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		fi, serr := os.Stat(p)
		if serr != nil {
			return p, false, serr
		}
		if !fi.Mode().IsRegular() {
			return p, false, fmt.Errorf("%s is there and is not a file", p)
		}
		return p, false, nil
	}
	if err != nil {
		return p, false, err
	}
	_, err = f.WriteString(starter)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(p) // never leave half a file
		return p, false, err
	}
	return p, true, nil
}
