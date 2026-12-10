package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheDefaultDirectory(t *testing.T) {
	want := filepath.Dir(home(t))
	got, from := Dir()
	if got != want || from != FromDefault {
		t.Errorf("Dir() = %q, %q; want %q", got, from, want)
	}
}

func TestADotDirectoryInTheWorkingDirectoryIsUsed(t *testing.T) {
	isolate(t)
	os.Mkdir(".cmarkbrowser", 0o755)
	want, _ := filepath.Abs(".cmarkbrowser")
	if got, from := Dir(); got != want || from != FromLocal {
		t.Errorf("Dir() = %q, %q", got, from)
	}
}

func TestAParentsDotDirectoryAndAPlainFileAreNotUsed(t *testing.T) {
	def := filepath.Dir(home(t))
	os.Mkdir(".cmarkbrowser", 0o755)
	os.Mkdir("sub", 0o755)
	t.Chdir("sub")
	if got, _ := Dir(); got != def {
		t.Errorf("a parent's: %q", got)
	}
	os.WriteFile(".cmarkbrowser", nil, 0o644)
	if got, _ := Dir(); got != def {
		t.Errorf("a file: %q", got)
	}
}

func TestTheVariableComesFirstAndIsMadeAbsolute(t *testing.T) {
	isolate(t)
	os.Mkdir(".cmarkbrowser", 0o755)
	t.Setenv("CMARKBROWSER_DIR", "research")
	want, _ := filepath.Abs("research")
	if got, from := Dir(); got != want || from != FromEnv {
		t.Errorf("Dir() = %q, %q", got, from)
	}
}

func TestLoadReadsTheChosenDirectoryAloneAndResolvesItsPaths(t *testing.T) {
	write(t, home(t), "style: light\nwidth: 100\n")
	write(t, filepath.Join(".cmarkbrowser", FileName), "bookmarks: b.md\nhistory: off\nbonbon-bookmarks: ../bb.opml\n")
	c, err := Load()
	dir, _ := filepath.Abs(".cmarkbrowser")
	if err != nil || c.Style != "" || c.Width != 0 {
		t.Fatalf("the default file was layered in: %+v %v", c, err)
	}
	if c.Bookmarks != filepath.Join(dir, "b.md") || c.History != Off || c.BonBon != filepath.Join(filepath.Dir(dir), "bb.opml") {
		t.Errorf("%+v", c)
	}
}

// oldDir is where cmarkbrowser v0.0.7 kept its files.
func oldDir(t *testing.T) string {
	t.Helper()
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(base, "cmarkbrowser")
}

func notes(t *testing.T) string {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(Notes(c), "\n")
}

func TestNoNotesWhenThereIsNothingToSay(t *testing.T) {
	isolate(t)
	if got := notes(t); got != "" {
		t.Errorf("%q", got)
	}
}

func TestALooseFileIsNoted(t *testing.T) {
	isolate(t)
	os.WriteFile("bookmarks.md", nil, 0o644)
	os.WriteFile("history.md", nil, 0o644)
	got := notes(t)
	if !strings.Contains(got, "bookmarks.md") || !strings.Contains(got, "history.md") || !strings.Contains(got, ".cmarkbrowser") {
		t.Errorf("%q", got)
	}
}

func TestALooseFileThatIsInUseIsNotNoted(t *testing.T) {
	home := filepath.Dir(home(t))
	wd, _ := os.Getwd()
	write(t, filepath.Join(home, FileName), "bookmarks: "+filepath.Join(wd, "bookmarks.md")+"\n")
	os.WriteFile("bookmarks.md", nil, 0o644)
	if got := notes(t); got != "" {
		t.Errorf("named by the key: %q", got)
	}
	t.Setenv("CMARKBROWSER_DIR", wd)
	if got := notes(t); got != "" {
		t.Errorf("the working directory is the chosen one: %q", got)
	}
}

func TestOldFilesAreNamedAndNeitherReadNorMoved(t *testing.T) {
	def := filepath.Dir(home(t))
	old := oldDir(t)
	if old == def {
		t.Skip("one directory for configuration and data, as on macOS")
	}
	write(t, filepath.Join(old, FileName), "style: light\n")
	write(t, filepath.Join(old, "bookmarks.md"), "# Bookmarks\n")
	c, err := Load()
	if err != nil || c.Style != "" {
		t.Fatalf("the old file was read: %+v %v", c, err)
	}
	got := notes(t)
	for _, want := range []string{filepath.Join(old, FileName), filepath.Join(old, "bookmarks.md"), def} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if strings.Contains(got, "history.md") {
		t.Errorf("a file that is not there: %q", got)
	}
	write(t, filepath.Join(def, "bookmarks.md"), "")
	write(t, filepath.Join(def, FileName), "")
	if got := notes(t); got != "" {
		t.Errorf("both are in the new directory: %q", got)
	}
}

func TestAWorkspaceSaysNothingOfOldFiles(t *testing.T) {
	isolate(t)
	write(t, filepath.Join(oldDir(t), "bookmarks.md"), "")
	os.Mkdir(".cmarkbrowser", 0o755)
	if got := notes(t); got != "" {
		t.Errorf("%q", got)
	}
}

func TestInWorkspaceMeansADirectoryThatIsNotTheDefault(t *testing.T) {
	def := filepath.Dir(home(t))
	if InWorkspace() {
		t.Error("the default")
	}
	t.Setenv("CMARKBROWSER_DIR", def)
	if InWorkspace() {
		t.Error("CMARKBROWSER_DIR naming the default")
	}
	t.Setenv("CMARKBROWSER_DIR", t.TempDir())
	if !InWorkspace() {
		t.Error("another directory")
	}
	t.Setenv("CMARKBROWSER_DIR", "")
	os.Mkdir(".cmarkbrowser", 0o755)
	if !InWorkspace() {
		t.Error("./.cmarkbrowser")
	}
}
