package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// isolate gives the test its own home, data, configuration and working
// directories, and returns the home.
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	t.Setenv("HOME", dir)
	t.Setenv("AppData", filepath.Join(dir, "config"))
	t.Setenv("LocalAppData", filepath.Join(dir, "data"))
	t.Setenv("CMARKBROWSER_DIR", "")
	t.Chdir(t.TempDir())
	return dir
}

// home returns the path of the file Load reads in the default directory.
func home(t *testing.T) string {
	t.Helper()
	dir := isolate(t)
	if runtime.GOOS == "darwin" {
		return filepath.Join(dir, "Library", "Application Support", "cmarkbrowser", "cmarkbrowser.yaml")
	}
	return filepath.Join(dir, "data", "cmarkbrowser", "cmarkbrowser.yaml")
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMissingFileIsNotAnError(t *testing.T) {
	home(t)
	c, err := Load()
	if err != nil || c.UserAgent != "" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestPathIsInTheUserDataDirectory(t *testing.T) {
	want := home(t)
	got, err := Path()
	if err != nil || got != want {
		t.Fatalf("Path() = %q, %v; want %q", got, err, want)
	}
}

func TestReadsUserAgent(t *testing.T) {
	p := home(t)
	write(t, p, "user-agent: my-reader/1.0 (+https://example.org)\n")
	c, err := Load()
	if err != nil || c.UserAgent != "my-reader/1.0 (+https://example.org)" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestEmptyFileIsFine(t *testing.T) {
	p := home(t)
	write(t, p, "")
	if c, err := Load(); err != nil || c.UserAgent != "" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestKeysForLaterSettingsAreNotAnError(t *testing.T) {
	p := home(t)
	write(t, p, "style: light\nwidth: 100\n")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
}

func TestWrongFileIsErrConfigNamingThePath(t *testing.T) {
	for name, text := range map[string]string{
		"not YAML":      "user-agent: [unclosed\n",
		"not a mapping": "- a\n- b\n",
		"wrong type":    "user-agent: [a, b]\n",
		"control chars": "user-agent: \"a\\nb\"\n",
	} {
		p := home(t)
		write(t, p, text)
		_, err := Load()
		if !errors.Is(err, ErrConfig) {
			t.Errorf("%s: err %v", name, err)
			continue
		}
		if !contains(err.Error(), p) {
			t.Errorf("%s: error does not name the file: %v", name, err)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestUnreadableFileIsErrConfig(t *testing.T) {
	p := home(t)
	write(t, p, "x: 1\n")
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	if f, err := os.Open(p); err == nil {
		f.Close()
		t.Skip("running as a user who can read mode 0 files")
	}
	if _, err := Load(); !errors.Is(err, ErrConfig) {
		t.Fatalf("err %v", err)
	}
}

func TestReadsTheFiveSettings(t *testing.T) {
	write(t, home(t), "bookmarks: /d/b.md\nhistory: /d/h.md\ndb: off\nstyle: light\nwidth: 100\n")
	c, err := Load()
	if err != nil || c.Bookmarks != "/d/b.md" || c.History != "/d/h.md" || c.DB != Off || c.Style != "light" || c.Width != 100 {
		t.Errorf("%+v %v", c, err)
	}
}

func TestOffIsAStringForHistoryAndDB(t *testing.T) {
	write(t, home(t), "history: off\ndb: off\n")
	c, err := Load()
	if err != nil || c.History != "off" || c.DB != "off" {
		t.Errorf("%+v %v", c, err)
	}
}

// The corpus key became db; a file that still says corpus is wrong, and the
// message names the new key, so the setting is not silently ignored.
func TestOldCorpusKeyIsErrConfigNamingDB(t *testing.T) {
	p := home(t)
	write(t, p, "corpus: /data/c.db\n")
	_, err := Load()
	if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "db") || !strings.Contains(err.Error(), p) {
		t.Errorf("err %v", err)
	}
}

func TestBadStyleOrWidthIsErrConfig(t *testing.T) {
	for _, text := range []string{"style: plaid\n", "width: -3\n", "width: wide\n"} {
		write(t, home(t), text)
		if _, err := Load(); !errors.Is(err, ErrConfig) {
			t.Errorf("%q: err %v", text, err)
		}
	}
}

func TestDBTakesOnlyOff(t *testing.T) {
	p := home(t)
	write(t, p, "db: /data/c.db\n")
	if _, err := Load(); !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "cmarkfind.yaml") || !strings.Contains(err.Error(), p) {
		t.Errorf("err %v", err)
	}
}
