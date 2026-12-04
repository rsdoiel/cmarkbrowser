package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// configDir is the program's configuration directory under a fresh home.
func configDir(t *testing.T) string {
	t.Helper()
	return filepath.Dir(home(t))
}

func TestTheConfiguredFileComesFirst(t *testing.T) {
	configDir(t)
	t.Chdir(t.TempDir())
	os.WriteFile("bookmarks.md", nil, 0o644)
	if got := File("/elsewhere/mine.md", "bookmarks.md"); got != "/elsewhere/mine.md" {
		t.Errorf("got %q", got)
	}
}

func TestAFileInTheWorkingDirectoryComesNext(t *testing.T) {
	configDir(t)
	t.Chdir(t.TempDir())
	os.WriteFile("history.md", nil, 0o644)
	if got := File("", "history.md"); got != "history.md" {
		t.Errorf("got %q", got)
	}
}

func TestOtherwiseTheFileIsInTheConfigurationDirectoryAndNothingIsMade(t *testing.T) {
	dir := configDir(t)
	t.Chdir(t.TempDir())
	if got, want := File("", "bookmarks.md"), filepath.Join(dir, "bookmarks.md"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("asking where the file is made the directory")
	}
}

func TestADirectoryNamedLikeTheFileIsNotTheFile(t *testing.T) {
	dir := configDir(t)
	t.Chdir(t.TempDir())
	os.Mkdir("bookmarks.md", 0o755)
	if got, want := File("", "bookmarks.md"), filepath.Join(dir, "bookmarks.md"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMakeParentMakesTheConfigurationDirectoryForThePersonOnly(t *testing.T) {
	dir := configDir(t)
	if err := MakeParent(filepath.Join(dir, "bookmarks.md")); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(dir)
	if err != nil || !fi.IsDir() {
		t.Fatalf("no directory: %v", err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
		t.Errorf("mode %v, want 0700", fi.Mode().Perm())
	}
}

func TestMakeParentLeavesAnExistingDirectoryAsItIs(t *testing.T) {
	dir := configDir(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	os.Chmod(dir, 0o755)
	if err := MakeParent(filepath.Join(dir, "history.md")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(dir); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 {
		t.Errorf("mode changed to %v", fi.Mode().Perm())
	}
}

func TestMakeParentMakesNoOtherDirectory(t *testing.T) {
	configDir(t)
	other := filepath.Join(t.TempDir(), "no", "such")
	if err := MakeParent(filepath.Join(other, "b.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(other); err == nil {
		t.Error("a directory the person named was made")
	}
}
