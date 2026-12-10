package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const oneVisit = "# History\n\n- [A](https://x.org/a) (2026-11-20 14:03)\n"

// With no terminal a run that finds a start page stops with "needs a terminal".

func TestWithNoURLTheBrowserStartsFromTheHistoryInTheConfigurationDirectory(t *testing.T) {
	dir := filepath.Dir(configHome(t))
	t.Chdir(t.TempDir())
	hist := filepath.Join(dir, "history.md")
	if code, _, errs := run(); code != ExitUsage || !strings.Contains(errs, "no history yet in "+hist) {
		t.Errorf("no history: exit %d (%s)", code, errs)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("a run that did nothing made the configuration directory")
	}
	os.MkdirAll(dir, 0o700)
	os.WriteFile(hist, []byte(oneVisit), 0o644)
	for _, args := range [][]string{{}, {"open"}} {
		if code, _, errs := run(args...); code != ExitUsage || !strings.Contains(errs, "terminal") {
			t.Errorf("%v: exit %d (%s)", args, code, errs)
		}
	}
}

func TestALooseHistoryIsNotTheStartPage(t *testing.T) {
	configHome(t)
	t.Chdir(t.TempDir())
	os.WriteFile("history.md", []byte(oneVisit), 0o644)
	if code, _, errs := run(); code != ExitUsage || !strings.Contains(errs, "no history yet") || !strings.Contains(errs, "note:") {
		t.Errorf("exit %d (%s)", code, errs)
	}
}

func TestTheHistoryKeyComesBeforeTheDirectorysFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "mine.md")
	writeConfig(t, "history: "+missing+"\n")
	t.Chdir(t.TempDir())
	os.WriteFile("history.md", []byte(oneVisit), 0o644)
	if code, _, errs := run(); code != ExitUsage || !strings.Contains(errs, "no history yet in "+missing) {
		t.Errorf("exit %d (%s)", code, errs)
	}
}

func TestHelpSaysWhereTheBookmarksAndHistoryFilesAre(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"help", "bookmarks"}, {"help", "config"}} {
		_, out, _ := run(args...)
		if flat := strings.Join(strings.Fields(out), " "); !strings.Contains(flat, "in the working directory") || !strings.Contains(flat, "in the configuration directory") {
			t.Errorf("%v does not say where the files are", args)
		}
	}
}
