// Package config says where cmarkbrowser's files are and reads its
// configuration file, cmarkbrowser.yaml, in the one directory Dir chooses
// (cmarkbrowser DR-0010). A missing file is fine; a present but wrong one is
// ErrConfig (exit 78, workspace DR-0003).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

// ErrConfig marks a configuration file that is present and wrong; wrap it with
// %w to exit 78.
var ErrConfig = errors.New("configuration")

// FileName is the configuration file's name inside the configuration directory.
const FileName = "cmarkbrowser.yaml"

// Off is the value history and db take to turn the feature off.
const Off = "off"

// Styles are the glamour styles style may name.
var Styles = []string{"dark", "light", "notty", "ascii"}

/** Config is what the configuration file holds. Keys the program does not know
 * yet are ignored, so a file written for a later version still loads. The one
 * exception is corpus, which became db: a file that still has it is wrong.
 *
 * Fields:
 *   UserAgent (string) — the User-Agent sent with every request (key user-agent);
 *     empty means cmarkbrowser/VERSION
 *   Bookmarks (string) — the Markdown file m adds to and B opens (key bookmarks);
 *     empty means bookmarks.md in the directory Dir chooses
 *   BonBon (string) — BonBon's bookmarks file, which sync-bookmarks works with
 *     (key bonbon-bookmarks); empty means BonBon/bookmarks.opml under the
 *     system's configuration directory
 *   History (string) — the file visited pages are recorded in (key history), or
 *     "off" for none; empty means history.md in the directory Dir chooses
 *   DB (string) — "off" turns S, F and find off (key db); empty otherwise, and
 *     the index is where cmarkfind.yaml says
 *   Style (string) — the glamour style (key style): dark, light, notty or ascii;
 *     empty means dark
 *   Width (int) — the columns dump wraps to (key width); 0 means 80
 *
 * Example:
 *   c, err := config.Load()
 *   if err == nil && c.UserAgent != "" { ... }
 */
type Config struct {
	UserAgent string `yaml:"user-agent"`
	Bookmarks string `yaml:"bookmarks"`
	BonBon    string `yaml:"bonbon-bookmarks"`
	History   string `yaml:"history"`
	DB        string `yaml:"db"`
	Style     string `yaml:"style"`
	Width     int    `yaml:"width"`
	// Corpus is read only to refuse it: the key is now db.
	Corpus string `yaml:"corpus"`
}

/** Path returns where the configuration file is, whether or not it exists.
 *
 * Returns:
 *   string — the file's path, in the directory Dir chooses
 *   error  — there is no home directory to find it in
 *
 * Example:
 *   p, _ := config.Path() // "/home/me/.local/share/cmarkbrowser/cmarkbrowser.yaml"
 */
func Path() (string, error) {
	dir, _ := Dir()
	if dir == "" {
		return "", errors.New("there is no home directory")
	}
	return filepath.Join(dir, FileName), nil
}

/** Load reads the configuration file.
 *
 * Returns:
 *   Config — the settings; the zero value when there is no file
 *   error  — wraps ErrConfig when the file is unreadable, not a YAML mapping,
 *     has a value of the wrong type, or a User-Agent with a control character;
 *     relative bookmarks, history and bonbon-bookmarks paths are returned
 *     joined to the file's directory
 *
 * Example:
 *   c, err := config.Load()
 */
func Load() (Config, error) {
	var c Config
	p, err := Path()
	if err != nil {
		return c, nil // no home directory, so no file to read
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, fmt.Errorf("%w: %s: %s", ErrConfig, p, err)
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("%w: %s: %s", ErrConfig, p, err)
	}
	for _, r := range c.UserAgent {
		if unicode.IsControl(r) {
			return Config{}, fmt.Errorf("%w: %s: user-agent has a control character", ErrConfig, p)
		}
	}
	if c.Corpus != "" {
		return Config{}, fmt.Errorf("%w: %s: the corpus key is now db", ErrConfig, p)
	}
	if c.DB != "" && c.DB != Off {
		return Config{}, fmt.Errorf("%w: %s: db takes only off; cmarkfind.yaml names the index file (index_file)", ErrConfig, p)
	}
	if c.Style != "" && !slices.Contains(Styles, c.Style) {
		return Config{}, fmt.Errorf("%w: %s: style %q is not one of %s", ErrConfig, p, c.Style, strings.Join(Styles, ", "))
	}
	if c.Width < 0 {
		return Config{}, fmt.Errorf("%w: %s: width %d is negative", ErrConfig, p, c.Width)
	}
	for _, path := range []*string{&c.Bookmarks, &c.History, &c.BonBon} {
		if *path != "" && *path != Off && !filepath.IsAbs(*path) {
			*path = filepath.Join(filepath.Dir(p), *path)
		}
	}
	return c, nil
}
