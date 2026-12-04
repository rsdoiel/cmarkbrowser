package bbsync

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

const mdA = "# Bookmarks\n\n- [A](https://a.example/)\n"

func opmlOf(outlines string) string {
	return `<?xml version="1.0"?>` + "\n" + `<opml version="2.0"><head><title>Bookmarks</title></head><body>` + outlines + `</body></opml>`
}

const bbB = `<outline text="B" url="https://b.example/" type="bookmark" created="Tue, 01 Dec 2026 15:16:53 GMT"/>`

func put(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func pair(t *testing.T) Pair {
	d := t.TempDir()
	p := Pair{Markdown: filepath.Join(d, "bookmarks.md"), BonBon: filepath.Join(d, "bookmarks.opml"), StateDir: filepath.Join(d, "config", "sync")}
	put(t, p.Markdown, mdA, 0o640)
	put(t, p.BonBon, opmlOf(bbB), 0o600)
	return p
}

func stopped() State { return NotRunning }

// once runs a whole sync.
func once(t *testing.T, p Pair) error {
	t.Helper()
	s, err := Open(p)
	if err != nil {
		return err
	}
	plan, err := s.Compare(now, false)
	if err != nil {
		return err
	}
	return s.Write(plan, now, stopped)
}

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func backups(t *testing.T, p Pair, name string) []string {
	m, err := filepath.Glob(filepath.Join(p.StateDir, "backups", "*", name+".*"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestASyncWritesBothAndRemembers(t *testing.T) {
	p := pair(t)
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get(t, p.Markdown), "https://b.example/") || !strings.Contains(get(t, p.BonBon), "https://a.example/") {
		t.Fatalf("not combined:\n%s\n%s", get(t, p.Markdown), get(t, p.BonBon))
	}
	if mode(t, p.Markdown) != 0o640 || mode(t, p.BonBon) != 0o600 {
		t.Errorf("modes %o %o", mode(t, p.Markdown), mode(t, p.BonBon))
	}
	md, bb := backups(t, p, "bookmarks.md"), backups(t, p, "bookmarks.opml")
	if len(md) != 1 || len(bb) != 1 || get(t, md[0]) != mdA || get(t, bb[0]) != opmlOf(bbB) {
		t.Errorf("backups %v %v", md, bb)
	}
	snaps, _ := filepath.Glob(filepath.Join(p.StateDir, "*.json"))
	if len(snaps) != 1 || mode(t, snaps[0]) != 0o600 || mode(t, md[0]) != 0o600 || mode(t, p.StateDir) != 0o700 || mode(t, filepath.Dir(md[0])) != 0o700 {
		t.Errorf("state %v", snaps)
	}
	// the snapshot makes a removal a deletion
	put(t, p.Markdown, mdA, 0o640)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s.Compare(now, false)
	if err != nil || len(plan.Changes) != 1 || !strings.Contains(s.Preview(plan), "delete") {
		t.Fatalf("%v\n%s", err, s.Preview(plan))
	}
	// nothing is left beside the files
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(p.Markdown), "*"))
	if len(left) != 3 {
		t.Errorf("in the folder: %v", left)
	}
}

func TestAMovedFileHasNoSnapshot(t *testing.T) {
	p := pair(t)
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	moved := p
	moved.Markdown = filepath.Join(t.TempDir(), "other.md")
	put(t, moved.Markdown, mdA, 0o644)
	s, _ := Open(moved)
	plan, err := s.Compare(now, false)
	if err != nil || strings.Contains(s.Preview(plan), "delete") {
		t.Errorf("%v\n%s", err, s.Preview(plan))
	}
}

func TestWhatStopsASync(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(t *testing.T, p *Pair)
		want  error
		says  string
	}{
		{"no BonBon file", func(t *testing.T, p *Pair) { os.Remove(p.BonBon) }, ErrMissing, "bookmarks.opml"},
		{"BonBon file unreadable as OPML", func(t *testing.T, p *Pair) { put(t, p.BonBon, "<opml", 0o600) }, ErrData, "bookmarks.opml"},
		{"no bookmarks file", func(t *testing.T, p *Pair) { os.Remove(p.Markdown) }, ErrMissing, "bookmarks.md"},
		{"gone after a sync", func(t *testing.T, p *Pair) { once(t, *p); os.Remove(p.Markdown); p.Default = true }, ErrMissing, "bookmarks.md"},
		{"empty after a sync", func(t *testing.T, p *Pair) { once(t, *p); put(t, p.Markdown, " \n", 0o644) }, ErrData, "empty"},
		{"not text", func(t *testing.T, p *Pair) { put(t, p.Markdown, "a\x00b", 0o644) }, ErrData, "bookmarks.md"},
		{"a spoiled snapshot", func(t *testing.T, p *Pair) {
			once(t, *p)
			m, _ := filepath.Glob(filepath.Join(p.StateDir, "*.json"))
			put(t, m[0], "{", 0o600)
		}, ErrData, ".json"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := pair(t)
			c.spoil(t, &p)
			_, err := Open(p)
			if !errors.Is(err, c.want) || !strings.Contains(err.Error(), c.says) {
				t.Errorf("%v", err)
			}
		})
	}
}

func TestTheDefaultFileIsMadeByTheFirstSync(t *testing.T) {
	p := pair(t)
	os.Remove(p.Markdown)
	p.Markdown = filepath.Join(filepath.Dir(p.StateDir), "bookmarks.md")
	p.Default = true
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	if got := get(t, p.Markdown); !strings.HasPrefix(got, "# Bookmarks\n") || !strings.Contains(got, "https://b.example/") {
		t.Errorf("%q", got)
	}
	if mode(t, filepath.Dir(p.Markdown)) != 0o700 {
		t.Errorf("directory %o", mode(t, filepath.Dir(p.Markdown)))
	}
}

func TestASymbolicLinkStaysOne(t *testing.T) {
	p := pair(t)
	real := p.BonBon + ".real"
	os.Rename(p.BonBon, real)
	if err := os.Symlink(real, p.BonBon); err != nil {
		t.Skip(err)
	}
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(p.BonBon); fi.Mode()&os.ModeSymlink == 0 || !strings.Contains(get(t, real), "a.example") {
		t.Error("the link was replaced")
	}
}

func TestAFileChangedAfterThePreviewStops(t *testing.T) {
	for _, which := range []string{"markdown", "bonbon"} {
		p := pair(t)
		s, _ := Open(p)
		plan, err := s.Compare(now, false)
		if err != nil {
			t.Fatal(err)
		}
		if which == "markdown" {
			put(t, p.Markdown, mdA+"more\n", 0o640)
		} else {
			put(t, p.BonBon, opmlOf(""), 0o600)
		}
		md, bb := get(t, p.Markdown), get(t, p.BonBon)
		err = s.Write(plan, now, stopped)
		if !errors.Is(err, ErrChanged) || get(t, p.Markdown) != md || get(t, p.BonBon) != bb {
			t.Errorf("%s: %v", which, err)
		}
	}
}

func TestAFailedSecondWriteLeavesBothAsTheyWere(t *testing.T) {
	for _, fresh := range []bool{false, true} {
		p := pair(t)
		if fresh {
			os.Remove(p.Markdown)
			p.Default = true
		}
		s, _ := Open(p)
		plan, err := s.Compare(now, false)
		if err != nil {
			t.Fatal(err)
		}
		if fresh { // something to write on both sides
			plan.BonBon = append([]byte(nil), plan.BonBon...)
			plan.BonBon = append(plan.BonBon, '\n')
		}
		real := s.rename
		s.rename = func(from, to string) error {
			if strings.HasSuffix(to, ".opml") {
				return errors.New("disk full")
			}
			return real(from, to)
		}
		err = s.Write(plan, now, stopped)
		if !errors.Is(err, ErrWrite) || get(t, p.BonBon) != opmlOf(bbB) {
			t.Errorf("%v", err)
		}
		if fresh {
			if _, err := os.Stat(p.Markdown); err == nil {
				t.Error("a new file was left")
			}
		} else if get(t, p.Markdown) != mdA || mode(t, p.Markdown) != 0o640 {
			t.Errorf("not restored: %q", get(t, p.Markdown))
		}
		if m, _ := filepath.Glob(filepath.Join(p.StateDir, "*.json*")); len(m) != 0 {
			t.Errorf("remembered: %v", m)
		}
		if left, _ := filepath.Glob(filepath.Join(filepath.Dir(p.BonBon), ".*")); len(left) != 0 {
			t.Errorf("left: %v", left)
		}
	}
}

func TestARunningBonBonStopsOnlyAChangeToItsFile(t *testing.T) {
	running := func() State { return Running }
	p := pair(t)
	s, _ := Open(p)
	plan, err := s.Compare(now, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(plan, now, running); !errors.Is(err, ErrRunning) || get(t, p.Markdown) != mdA {
		t.Errorf("%v", err)
	}
	// only the Markdown file changes
	put(t, p.Markdown, "# Bookmarks\n", 0o644)
	s, _ = Open(p)
	plan, err = s.Compare(now, false)
	if err != nil {
		t.Fatal(err)
	}
	if md, bb := s.Changed(plan); !md || bb {
		t.Fatalf("changes %v %v", md, bb)
	}
	if err := s.Write(plan, now, running); err != nil || !strings.Contains(get(t, p.Markdown), "b.example") || get(t, p.BonBon) != opmlOf(bbB) {
		t.Errorf("%v", err)
	}
}

func TestTenBackupsAreKept(t *testing.T) {
	p := pair(t)
	for i := range 13 {
		put(t, p.Markdown, get(t, p.Markdown)+"- [N](https://n"+strconv.Itoa(i)+".example/)\n", 0o640)
		s, err := Open(p)
		if err != nil {
			t.Fatal(err)
		}
		at := now.Add(time.Duration(i) * time.Second)
		plan, err := s.Compare(at, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Write(plan, at, stopped); err != nil {
			t.Fatal(err)
		}
	}
	bb := backups(t, p, "bookmarks.opml")
	if len(bb) != 10 || strings.Contains(strings.Join(bb, " "), "T120000.") {
		t.Errorf("%d: %v", len(bb), bb)
	}
}

func TestNothingToDoStillRemembers(t *testing.T) {
	p := pair(t)
	put(t, p.Markdown, "- [B](https://b.example/)\n", 0o644)
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	if m, _ := filepath.Glob(filepath.Join(p.StateDir, "*.json")); len(m) != 1 || len(backups(t, p, "bookmarks.opml")) != 0 {
		t.Errorf("%v", m)
	}
}

func TestThePreviewNamesFilesAndEveryChange(t *testing.T) {
	p := pair(t)
	put(t, p.Markdown, "- Tools\n  - [Mine \u009b31m‮](https://a.example/)\n- [Other](https://b.example/)\n", 0o644)
	s, _ := Open(p)
	plan, err := s.Compare(now, false)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Preview(plan)
	for _, want := range []string{p.Markdown, p.BonBon, "not the default", "add", "Tools", "https://a.example/", "rename", `"Other"`, `"B"`, "BonBon's title"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.ContainsAny(got, "\u009b\u202e") {
		t.Errorf("a control character: %q", got)
	}
}

func TestFindingBonBon(t *testing.T) {
	proc := func(procs ...[]string) string {
		d := t.TempDir()
		for i, p := range procs {
			dir := filepath.Join(d, strconv.Itoa(100+i))
			os.MkdirAll(dir, 0o755)
			put(t, filepath.Join(dir, "comm"), p[0]+"\n", 0o644)
			put(t, filepath.Join(dir, "cmdline"), strings.Join(p[1:], "\x00")+"\x00", 0o644)
		}
		return d
	}
	for _, c := range []struct {
		name string
		dir  string
		want State
	}{
		{"nothing", proc([]string{"bash", "bash"}), NotRunning},
		{"packaged", proc([]string{"BonBon", "/home/x/BonBon/BonBon"}), Running},
		{"a helper only", proc([]string{"BonBon", "/home/x/BonBon/BonBon", "--type=renderer"}), Running},
		{"from source", proc([]string{"electron", "/home/x/BonBon/node_modules/electron/dist/electron", "."}), Running},
		{"another electron", proc([]string{"electron", "/usr/lib/electron/electron", "/opt/other"}), Unknown},
		{"our own name is not it", proc([]string{"cmarkbrowser", "cmarkbrowser", "sync-bookmarks"}), NotRunning},
		{"no process list", filepath.Join(t.TempDir(), "none"), Unknown},
		{"an empty process list", t.TempDir(), Unknown},
	} {
		if got := find(c.dir); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// ps -axo comm= on macOS gives each program's path.
func TestFindingBonBonOnMacOS(t *testing.T) {
	const app = "/private/var/folders/x/AppTranslocation/1/d/BonBon.app/Contents"
	for _, c := range []struct {
		name, list string
		err        error
		want       State
	}{
		{"nothing", "/sbin/launchd\n/bin/bash\n", nil, NotRunning},
		{"the program", "/sbin/launchd\n" + app + "/MacOS/BonBon\n", nil, Running},
		{"in Applications", "/Users/x/Applications/BonBon.app/Contents/MacOS/BonBon  \n", nil, Running},
		{"from source", "/sbin/launchd\n/x/node_modules/electron/dist/Electron.app/Contents/MacOS/Electron\n", nil, Unknown},
		{"our own name is not it", "/Users/x/Laboratory/cmarkbrowser/bin/cmarkbrowser\n/x/NotBonBon\n", nil, NotRunning},
		{"ps failed", "/sbin/launchd\n", errors.New("no ps"), Unknown},
		{"an empty list", "\n", nil, Unknown},
	} {
		if got := findPS([]byte(c.list), c.err); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// Before the question about a save over, nothing is listed as a change.
func TestSavedOverListsWhatIsGoneAndNoChanges(t *testing.T) {
	p := pair(t)
	if err := once(t, p); err != nil {
		t.Fatal(err)
	}
	put(t, p.BonBon, opmlOf(bbB), 0o600)
	s, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s.Compare(now, false)
	if err != nil || !plan.Overwritten {
		t.Fatal(plan, err)
	}
	got := s.SavedOver()
	for _, w := range []string{p.Markdown, p.BonBon, "saved over", "Gone from BonBon's file", `"A"`, "https://a.example/", "r  restore", "d  delete", "before anything is written"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	if strings.Contains(got, "Changes to") || strings.Contains(got, "  delete  \"") {
		t.Errorf("changes listed:\n%s", got)
	}
}
