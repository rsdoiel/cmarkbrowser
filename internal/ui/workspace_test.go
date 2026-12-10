package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkfind/corpus"
)

// workspaceBrowser is a page open in a working directory that has its own
// .cmarkbrowser with one bookmark.
func workspaceBrowser(t *testing.T, with func(Model) Model) Model {
	t.Helper()
	cleanHome(t)
	os.Mkdir(".cmarkbrowser", 0o755)
	os.WriteFile(filepath.Join(".cmarkbrowser", "bookmarks.md"), []byte("# Bookmarks\n\n- [A](https://a.example/)\n"), 0o644)
	srv := bookmarkSite(t, "")
	return openDefault(t, srv.URL+"/page.md", with)
}

func TestInAWorkspaceSyncSaysItNeedsBonBonsFileNamed(t *testing.T) {
	m := workspaceBrowser(t, same)
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "bonbon-bookmarks")
	if m.bs != nil {
		t.Error("a sync was started")
	}
}

func TestInAWorkspaceSyncRunsWhenBonBonsFileIsNamed(t *testing.T) {
	bb := filepath.Join(t.TempDir(), "bookmarks.opml")
	os.WriteFile(bb, []byte(bonbonB), 0o600)
	m := workspaceBrowser(t, func(m Model) Model {
		return m.WithBonBon(bb).withDetect(func() bbsync.State { return bbsync.NotRunning })
	})
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "apply these changes? (y/n)")
}

// personal is cmarkfind's configuration from its default directory; apart is
// one of a workspace.
func personal() corpus.Config {
	dir := filepath.Dir(corpus.DefaultPath())
	return corpus.Config{File: filepath.Join(dir, corpus.ConfigName), IndexFile: corpus.DefaultPath()}
}

func apart(dir string) corpus.Config {
	return corpus.Config{File: filepath.Join(dir, corpus.ConfigName), IndexFile: filepath.Join(dir, "index.db")}
}

func TestAWorkspacesBookmarksDoNotReplaceThePersonalIndexSet(t *testing.T) {
	m := workspaceBrowser(t, func(m Model) Model { return m.WithCorpus(personal(), "t") })
	if got := m.bookmarksIndexReason(); !strings.Contains(got, ".cmarkfind") {
		t.Errorf("reason %q", got)
	}
	if got := m.WithCorpus(apart(t.TempDir()), "t").bookmarksIndexReason(); got != "" {
		t.Errorf("with cmarkfind's own workspace: %q", got)
	}
}

func TestOutsideAWorkspaceThePersonalIndexSetCanBeBuilt(t *testing.T) {
	dir := cleanHome(t)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "bookmarks.md"), nil, 0o644)
	if got := New("x", nil).WithCorpus(personal(), "t").bookmarksIndexReason(); got != "" {
		t.Errorf("reason %q", got)
	}
}

func TestBSaysWhereTheBookmarksFileCameFrom(t *testing.T) {
	m := workspaceBrowser(t, same)
	m = press(t, m, "B")
	if !strings.Contains(m.status, "from ./.cmarkbrowser") {
		t.Errorf("workspace: %q", m.status)
	}
	t.Setenv("CMARKBROWSER_DIR", ".cmarkbrowser")
	if m = press(t, m, "B"); !strings.Contains(m.status, "from CMARKBROWSER_DIR") {
		t.Errorf("variable: %q", m.status)
	}
	if m = press(t, m.WithBookmarks(filepath.Join(".cmarkbrowser", "bookmarks.md")), "B"); !strings.Contains(m.status, "from the bookmarks key") {
		t.Errorf("key: %q", m.status)
	}
}

func TestBInTheDefaultDirectorySaysSo(t *testing.T) {
	dir := cleanHome(t)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "bookmarks.md"), []byte("# Mine\n"), 0o644)
	srv := bookmarkSite(t, "")
	m := openDefault(t, srv.URL+"/page.md", same)
	if m = press(t, m, "B"); !strings.Contains(m.status, "from the default directory") {
		t.Errorf("%q", m.status)
	}
}
