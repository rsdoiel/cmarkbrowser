package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// cleanHome gives the test its own configuration and working directories and
// returns the program's configuration directory, which does not exist yet.
func cleanHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	t.Setenv("LocalAppData", filepath.Join(dir, "data"))
	t.Setenv("CMARKBROWSER_DIR", "")
	t.Setenv("AppData", dir)
	t.Chdir(t.TempDir())
	p, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(p)
}

func openDefault(t *testing.T, addr string, with func(Model) Model) Model {
	t.Helper()
	m := with(New(addr, render.Glamour{Style: "notty"}))
	m = drive(t, m, m.Init())
	next, _ := m.Update(tea.WindowSizeMsg{Width: 200, Height: 24})
	return next.(Model)
}

func same(m Model) Model { return m }

func TestMWithNoFileMakesOneInTheConfigurationDirectory(t *testing.T) {
	dir := cleanHome(t)
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", same)
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the configuration directory was made before it was needed")
	}
	m = press(t, m, "m")
	b, err := os.ReadFile(filepath.Join(dir, "bookmarks.md"))
	if err != nil || !strings.Contains(string(b), "/page.md)") {
		t.Fatalf("file %q err %v, status %q", b, err, m.status)
	}
	if fi, _ := os.Stat(dir); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700 {
		t.Errorf("directory mode %v, want 0700", fi.Mode().Perm())
	}
	if _, err := os.Stat("bookmarks.md"); err == nil {
		t.Error("a file was written in the working directory")
	}
	m = press(t, m, "B")
	if !strings.Contains(m.View().Content, "A Good Page") || !strings.Contains(m.View().Content, "Bookmarks") {
		t.Errorf("B did not open it:\n%s", m.View().Content)
	}
}

func TestMAndBLeaveALooseBookmarksFileAlone(t *testing.T) {
	dir := cleanHome(t)
	os.WriteFile("bookmarks.md", []byte("# Local list\n"), 0o644)
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", same)
	m = press(t, m, "m")
	if got := mustRead(t, "bookmarks.md"); got != "# Local list\n" {
		t.Errorf("loose file written: %q", got)
	}
	if got := mustRead(t, filepath.Join(dir, "bookmarks.md")); !strings.Contains(got, "/page.md)") {
		t.Errorf("the directory's file: %q", got)
	}
}

func TestMAndBUseTheWorkspaceDirectory(t *testing.T) {
	cleanHome(t)
	os.Mkdir(".cmarkbrowser", 0o755)
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", same)
	m = press(t, m, "m")
	if got := mustRead(t, filepath.Join(".cmarkbrowser", "bookmarks.md")); !strings.Contains(got, "/page.md)") {
		t.Errorf("workspace file: %q", got)
	}
	if m = press(t, m, "B"); !strings.Contains(m.View().Content, "A Good Page") {
		t.Errorf("view:\n%s", m.View().Content)
	}
}

func TestBWithNoFileNamesTheOneInTheConfigurationDirectory(t *testing.T) {
	dir := cleanHome(t)
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", same)
	m = press(t, m, "B")
	if want := filepath.Join(dir, "bookmarks.md"); !strings.Contains(m.status, want) {
		t.Errorf("status %q, want %q in it", m.status, want)
	}
}

func TestTheFirstVisitMakesTheHistoryInTheConfigurationDirectory(t *testing.T) {
	dir := cleanHome(t)
	hist := config.File("", "history.md")
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", func(m Model) Model { return m.WithHistory(hist) })
	b, err := os.ReadFile(filepath.Join(dir, "history.md"))
	if err != nil || !strings.Contains(string(b), "/page.md)") {
		t.Fatalf("history %q err %v, status %q", b, err, m.status)
	}
	m = press(t, m, "H")
	if !strings.Contains(m.View().Content, "Pages visited") {
		t.Errorf("H did not open it:\n%s", m.View().Content)
	}
}
