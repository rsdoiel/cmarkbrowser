package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

// initHome isolates the person's directories and returns an empty folder to
// work in, which is also the working directory.
func initHome(t *testing.T) string {
	t.Helper()
	configHome(t)
	work := t.TempDir()
	t.Chdir(work)
	return work
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestInitWithAFolderMakesItsWorkspaceEvenWhenTheVariableIsSet(t *testing.T) {
	work := initHome(t)
	other := filepath.Join(t.TempDir(), "other")
	t.Setenv("CMARKBROWSER_DIR", other)
	code, out, errs := run("init", "research")
	p := filepath.Join(work, "research", config.LocalDirName, config.FileName)
	if code != 0 || errs != "" || !exists(p) || exists(other) || !strings.Contains(out, "wrote "+p) {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if !strings.Contains(out, "CMARKBROWSER_DIR="+filepath.Dir(p)) || !strings.Contains(out, "cmarkfind init") {
		t.Errorf("no word on how to use the workspace: %q", out)
	}
}

func TestInitWithNoFolderUsesTheVariableAsItIs(t *testing.T) {
	initHome(t)
	dir := filepath.Join(t.TempDir(), "mine")
	t.Setenv("CMARKBROWSER_DIR", dir)
	code, out, errs := run("init")
	if code != 0 || errs != "" || !exists(filepath.Join(dir, config.FileName)) {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestInitWithNeitherUsesTheLocalFolderElseTheDefault(t *testing.T) {
	work := initHome(t)
	def, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	code, out, errs := run("init")
	if code != 0 || errs != "" || !exists(def) || exists(filepath.Join(work, config.LocalDirName)) {
		t.Errorf("default: code %d, stdout %q, stderr %q", code, out, errs)
	}
	if strings.Contains(out, "cmarkfind init") {
		t.Errorf("the default directory is not a workspace: %q", out)
	}
	os.Mkdir(config.LocalDirName, 0o700)
	if code, _, errs := run("init"); code != 0 || !exists(filepath.Join(work, config.LocalDirName, config.FileName)) {
		t.Errorf("local: code %d, stderr %q", code, errs)
	}
}

func TestInitTwiceSaysTheFileIsThereAndLeavesIt(t *testing.T) {
	work := initHome(t)
	p := filepath.Join(work, config.LocalDirName, config.FileName)
	run("init", ".")
	os.WriteFile(p, []byte("width: [\n"), 0o644)
	code, out, errs := run("init", ".")
	b, _ := os.ReadFile(p)
	if code != 0 || errs != "" || !strings.Contains(out, "already there") || string(b) != "width: [\n" {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestInitRefusesBadArgumentsAndPlaces(t *testing.T) {
	initHome(t)
	for _, args := range [][]string{{"init", "a", "b"}, {"init", ""}, {"init", "-width", "3"}} {
		if code, _, _ := run(args...); code != ExitUsage {
			t.Errorf("%q: exit %d", args, code)
		}
	}
	os.WriteFile("plain", nil, 0o644)
	if code, _, errs := run("init", "plain"); code != ExitCantCreate {
		t.Errorf("a file for a folder: exit %d, %q", code, errs)
	}
}
