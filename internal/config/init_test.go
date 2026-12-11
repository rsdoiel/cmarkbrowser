package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteStarterMakesTheDirectoryAndAFileThatSetsNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", LocalDirName)
	p, written, err := WriteStarter(dir)
	if err != nil || !written || p != filepath.Join(dir, FileName) {
		t.Fatalf("%q, %v, %v", p, written, err)
	}
	if fi, err := os.Stat(dir); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700) {
		t.Errorf("directory: %v, %v", fi, err)
	}
	t.Setenv("CMARKBROWSER_DIR", dir)
	if c, err := Load(); err != nil || c != (Config{}) {
		t.Errorf("the starting file sets something: %+v, %v", c, err)
	}
}

func TestWriteStarterNeverChangesAFileThatIsThere(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, FileName)
	os.WriteFile(p, []byte("width: [\n"), 0o644) // even a wrong one
	_, written, err := WriteStarter(dir)
	b, _ := os.ReadFile(p)
	if err != nil || written || string(b) != "width: [\n" {
		t.Errorf("written %v, err %v, content %q", written, err, b)
	}
}

func TestWriteStarterRefusesADirectoryWhereTheFileGoes(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, FileName), 0o755)
	if _, written, err := WriteStarter(dir); err == nil || written {
		t.Errorf("written %v, err %v", written, err)
	}
}
