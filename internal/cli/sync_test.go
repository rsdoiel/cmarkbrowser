package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

const syncMD = "# Bookmarks\n\n- [A](https://a.example/)\n"
const syncBB = `<?xml version="1.0"?>
<opml version="2.0"><head><title>Bookmarks</title></head><body><outline text="B" url="https://b.example/" type="bookmark"/></body></opml>`

// syncHome gives a fresh configuration directory holding a BonBon file, a
// working directory holding bookmarks.md, a terminal answering with input, and
// BonBon in the given state.
func syncHome(t *testing.T, input string, state bbsync.State) (md, bb string) {
	t.Helper()
	conf := configHome(t)
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	bb = filepath.Join(dir, "BonBon", "bookmarks.opml")
	os.MkdirAll(filepath.Dir(bb), 0o700)
	os.WriteFile(bb, []byte(syncBB), 0o600)
	t.Chdir(t.TempDir())
	md = "bookmarks.md"
	os.WriteFile(md, []byte(syncMD), 0o644)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, conf, "bookmarks: "+filepath.Join(wd, md)+"\n")
	terminal(t, input, true)
	was := bonbonState
	bonbonState = func() bbsync.State { return state }
	t.Cleanup(func() { bonbonState = was })
	return md, bb
}

func terminal(t *testing.T, input string, is bool) {
	t.Helper()
	wasIn, wasIs := stdin, interactive
	stdin, interactive = strings.NewReader(input), func(io.Writer) bool { return is }
	t.Cleanup(func() { stdin, interactive = wasIn, wasIs })
}

func content(path string) string { b, _ := os.ReadFile(path); return string(b) }

func untouched(t *testing.T, md, bb string) {
	t.Helper()
	if content(md) != syncMD || content(bb) != syncBB {
		t.Errorf("written:\n%s\n%s", content(md), content(bb))
	}
}

func TestSyncAsksAndApplies(t *testing.T) {
	md, bb := syncHome(t, "y\n", bbsync.NotRunning)
	code, out, errs := run("sync-bookmarks")
	if code != 0 || errs != "" || !strings.Contains(out, "not the default") || !strings.Contains(out, "[y/N]") || strings.Contains(out, "BonBon is closed") {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if !strings.Contains(content(md), "b.example") || !strings.Contains(content(bb), "a.example") {
		t.Error("not applied")
	}
	terminal(t, "", true)
	if code, out, _ := run("sync-bookmarks"); code != 0 || !strings.Contains(out, "Nothing to do") || strings.Contains(out, "[y/N]") {
		t.Errorf("second: %d %q", code, out)
	}
}

func TestSyncDeclinedWritesNothing(t *testing.T) {
	for _, answer := range []string{"n\n", "\n", "", "maybe\n"} {
		md, bb := syncHome(t, answer, bbsync.NotRunning)
		if code, out, errs := run("sync-bookmarks"); code != 0 || errs != "" || !strings.Contains(out, "Nothing was changed") {
			t.Errorf("%q: %d %q %q", answer, code, out, errs)
		}
		untouched(t, md, bb)
	}
}

func TestSyncWithoutATerminalPrintsAndWritesNothing(t *testing.T) {
	for _, state := range []bbsync.State{bbsync.NotRunning, bbsync.Running} {
		md, bb := syncHome(t, "y\n", state)
		terminal(t, "y\n", false)
		if code, out, errs := run("sync-bookmarks"); code != 0 || errs != "" || !strings.Contains(out, "https://b.example/") || strings.Contains(out, "[y/N]") {
			t.Errorf("%d %q %q", code, out, errs)
		}
		untouched(t, md, bb)
		if _, err := os.Stat(filepath.Join(filepath.Dir(mustConfig(t)), "sync")); err == nil {
			t.Error("state was written")
		}
	}
}

func TestSyncWithBonBonRunning(t *testing.T) {
	md, bb := syncHome(t, "y\n", bbsync.Running)
	code, out, errs := run("sync-bookmarks")
	if code != ExitTempFail || !strings.Contains(errs, "quit BonBon") || strings.Contains(out, "[y/N]") {
		t.Errorf("%d %q %q", code, out, errs)
	}
	untouched(t, md, bb)
	// only the Markdown file needs a change
	os.WriteFile(md, []byte("# Bookmarks\n"), 0o644)
	terminal(t, "y\n", true)
	if code, _, errs := run("sync-bookmarks"); code != 0 || !strings.Contains(content(md), "b.example") || content(bb) != syncBB {
		t.Errorf("%d %q", code, errs)
	}
}

func TestSyncAsksAboutBonBonWhenItCannotTell(t *testing.T) {
	syncHome(t, "n\n", bbsync.Unknown)
	if _, out, _ := run("sync-bookmarks"); !strings.Contains(out, "Is BonBon closed") {
		t.Errorf("%q", out)
	}
}

func TestSyncExitStatuses(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(t *testing.T, md, bb string)
		code  int
	}{
		{"no BonBon file", func(t *testing.T, md, bb string) { os.Remove(bb) }, ExitNoInput},
		{"BonBon file not OPML", func(t *testing.T, md, bb string) { os.WriteFile(bb, []byte("x"), 0o600) }, ExitData},
		{"wrong configuration", func(t *testing.T, md, bb string) { writeAt(t, mustConfig(t), "style: nope\n") }, ExitConfig},
		{"a write fails", func(t *testing.T, md, bb string) {
			writeAt(t, filepath.Join(filepath.Dir(mustConfig(t)), "sync"), "a file where the folder goes")
		}, ExitIO},
		{"a file changes after the preview", func(t *testing.T, md, bb string) {
			stdin = &changing{path: md, answer: strings.NewReader("y\n")}
		}, ExitTempFail},
	} {
		t.Run(c.name, func(t *testing.T) {
			md, bb := syncHome(t, "y\n", bbsync.NotRunning)
			c.spoil(t, md, bb)
			code, _, errs := run("sync-bookmarks")
			if code != c.code || strings.Count(errs, "\n") != 1 {
				t.Errorf("exit %d (%q), want %d", code, errs, c.code)
			}
		})
	}
	syncHome(t, "", bbsync.NotRunning)
	if code, _, _ := run("sync-bookmarks", "extra"); code != ExitUsage {
		t.Errorf("an argument: %d", code)
	}
}

func TestSyncUsesTheConfiguredFiles(t *testing.T) {
	_, bb := syncHome(t, "y\n", bbsync.NotRunning)
	other := filepath.Join(t.TempDir(), "other.opml")
	mine := filepath.Join(t.TempDir(), "mine.md")
	os.Rename(bb, other)
	os.WriteFile(mine, []byte(syncMD), 0o644)
	writeAt(t, mustConfig(t), "bookmarks: "+mine+"\nbonbon-bookmarks: "+other+"\n")
	if code, out, errs := run("sync-bookmarks"); code != 0 || !strings.Contains(out, mine) || !strings.Contains(content(mine), "b.example") || !strings.Contains(content(other), "a.example") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestSyncAfterBonBonSavedOver(t *testing.T) {
	for answer, check := range map[string]func(md, bb string) bool{
		"r\ny\n": func(md, bb string) bool {
			return strings.Contains(bb, "a.example") && strings.Contains(md, "a.example")
		},
		"d\ny\n": func(md, bb string) bool {
			return !strings.Contains(bb, "a.example") && !strings.Contains(md, "a.example")
		},
		"c\n": func(md, bb string) bool {
			return !strings.Contains(bb, "a.example") && strings.Contains(md, "a.example")
		},
		"\n":     func(md, bb string) bool { return strings.Contains(md, "a.example") },
		"d\nn\n": func(md, bb string) bool { return strings.Contains(md, "a.example") },
	} {
		md, bb := syncHome(t, "y\n", bbsync.NotRunning)
		if code, _, errs := run("sync-bookmarks"); code != 0 {
			t.Fatal(errs)
		}
		os.WriteFile(bb, []byte(syncBB), 0o600)
		terminal(t, answer, true)
		code, out, errs := run("sync-bookmarks")
		before, _, _ := strings.Cut(out, "[r/d/C]")
		if !strings.Contains(before, "Gone from BonBon's file") || strings.Contains(before, "Changes to") {
			t.Errorf("%q: before the question:\n%s", answer, before)
		}
		if (answer[0] == 'r' || answer[0] == 'd') && !strings.Contains(out[len(before):], "Changes to") {
			t.Errorf("%q: no changes after the question:\n%s", answer, out)
		}
		if code != 0 || !strings.Contains(out, "saved over") || !check(content(md), content(bb)) {
			t.Errorf("%q: %d %q %q\n%s", answer, code, out, errs, content(md))
		}
	}
}

// changing changes a file when the first answer is read.
type changing struct {
	path   string
	answer io.Reader
}

func (c *changing) Read(p []byte) (int, error) {
	if c.path != "" {
		os.WriteFile(c.path, []byte(syncMD+"typed meanwhile\n"), 0o644)
		c.path = ""
	}
	return c.answer.Read(p)
}

func mustConfig(t *testing.T) string {
	t.Helper()
	p, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func writeAt(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o700)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheBonBonFileIsFoundWhereTheSystemKeepsIt(t *testing.T) {
	configHome(t)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	p, err := bbsync.PairFor(config.Config{})
	if want := filepath.Join(base, "BonBon", "bookmarks.opml"); err != nil || p.BonBon != want {
		t.Errorf("%q %v, want %q", p.BonBon, err, want)
	}
	if want := filepath.Join(filepath.Dir(mustConfig(t)), "sync"); p.StateDir != want || !p.Default {
		t.Errorf("state %q default %v, want %q", p.StateDir, p.Default, want)
	}
}

func TestVerbsThatUseThePersonsFilesSayWhatWasLeftBehind(t *testing.T) {
	for _, args := range [][]string{{"open"}, {"sync-bookmarks"}} {
		configHome(t)
		t.Chdir(t.TempDir())
		os.WriteFile("bookmarks.md", nil, 0o644)
		if _, _, errs := run(args...); !strings.Contains(errs, "note:") || !strings.Contains(errs, "bookmarks.md") {
			t.Errorf("%v: %q", args, errs)
		}
	}
	configHome(t)
	os.WriteFile("bookmarks.md", nil, 0o644)
	srv := pageSite(t, "# Hi\n")
	if _, _, errs := run("dump", srv.URL+"/p.md"); errs != "" {
		t.Errorf("dump uses no such file: %q", errs)
	}
}

// A moved bookmarks file is a new pair: what was deleted on one side only comes
// back, so the old files' note has to say to sync before moving.
func TestAMovedBookmarksFileSyncsAsANewPair(t *testing.T) {
	md, bb := syncHome(t, "y\n", bbsync.NotRunning)
	run("sync-bookmarks")
	os.WriteFile(bb, []byte(syncBB), 0o600) // A is gone from BonBon again
	moved := filepath.Join(t.TempDir(), "bookmarks.md")
	os.Rename(md, moved)
	writeAt(t, mustConfig(t), "bookmarks: "+moved+"\n")
	terminal(t, "y\n", true)
	if code, _, errs := run("sync-bookmarks"); code != 0 || !strings.Contains(content(bb), "a.example") {
		t.Errorf("code %d %q\n%s", code, errs, content(bb))
	}
}

func TestAWorkspaceSyncsOnlyWhenItsFileNamesBonBons(t *testing.T) {
	_, bb := syncHome(t, "y\n", bbsync.NotRunning)
	os.Mkdir(".cmarkbrowser", 0o755)
	md := filepath.Join(".cmarkbrowser", "bookmarks.md")
	os.WriteFile(md, []byte(syncMD), 0o644)
	code, out, errs := run("sync-bookmarks")
	if code != ExitConfig || out != "" || !strings.Contains(errs, "bonbon-bookmarks") || !strings.Contains(errs, "./.cmarkbrowser") {
		t.Errorf("exit %d out %q err %q", code, out, errs)
	}
	if content(md) != syncMD || content(bb) != syncBB {
		t.Error("something was written")
	}
	os.WriteFile(filepath.Join(".cmarkbrowser", config.FileName), []byte("bonbon-bookmarks: "+bb+"\n"), 0o644)
	terminal(t, "y\n", true)
	if code, out, errs := run("sync-bookmarks"); code != 0 || !strings.Contains(content(md), "b.example") {
		t.Errorf("named: %d %q %q", code, out, errs)
	}
}
