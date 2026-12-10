package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// Why Dir chose a directory.
const (
	FromEnv     = "CMARKBROWSER_DIR"
	FromLocal   = "./" + LocalDirName
	FromDefault = "default"
)

// LocalDirName is the folder a research workspace keeps its own files in.
const LocalDirName = ".cmarkbrowser"

/** Dir returns the one directory that holds the configuration file, the
 * bookmarks, the history and the sync state, and says why (cmarkbrowser
 * DR-0010): the CMARKBROWSER_DIR variable, else a .cmarkbrowser directory in the
 * working directory (that one only, never a parent's), else cmarkbrowser/ in the
 * user's data directory, as cmarkfind chooses its own. Nothing is made.
 *
 * Returns:
 *   string — the directory; "" when it is the default and there is no home
 *   string — FromEnv, FromLocal or FromDefault
 *
 * Example:
 *   dir, why := config.Dir() // "/home/me/.local/share/cmarkbrowser", "default"
 */
func Dir() (string, string) {
	if d := os.Getenv("CMARKBROWSER_DIR"); d != "" {
		if abs, err := filepath.Abs(d); err == nil {
			d = abs
		}
		return d, FromEnv
	}
	if fi, err := os.Stat(LocalDirName); err == nil && fi.IsDir() {
		if abs, err := filepath.Abs(LocalDirName); err == nil {
			return abs, FromLocal
		}
	}
	base, err := dataDir()
	if err != nil {
		return "", FromDefault
	}
	return filepath.Join(base, "cmarkbrowser"), FromDefault
}

// dataDir is the user's data directory: $XDG_DATA_HOME or ~/.local/share, else
// ~/Library/Application Support on macOS and %LocalAppData% on Windows.
func dataDir() (string, error) {
	v := ""
	switch runtime.GOOS {
	case "windows":
		v = os.Getenv("LocalAppData")
	case "darwin":
	default:
		v = os.Getenv("XDG_DATA_HOME")
	}
	if v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", errors.New("there is no home directory")
	}
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Local"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support"), nil
	}
	return filepath.Join(home, ".local", "share"), nil
}

/** InWorkspace says whether Dir has chosen a directory other than the user's
 * default one, by either the variable or ./.cmarkbrowser.
 *
 * Returns:
 *   bool — the files in use are a workspace's own
 *
 * Example:
 *   if config.InWorkspace() && c.BonBon == "" { ... } // no sync here
 */
func InWorkspace() bool {
	dir, from := Dir()
	if from == FromDefault {
		return false
	}
	base, err := dataDir()
	return err != nil || filepath.Clean(dir) != filepath.Join(base, "cmarkbrowser")
}
