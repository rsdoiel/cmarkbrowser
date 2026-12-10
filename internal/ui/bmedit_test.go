package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
)

// P6 of plans/20261204-v008-plan.md: Edit Bookmarks on a copy and the dialog
// for one bookmark (cmarkbrowser DR-0009 items 8 to 10, 16 and 20).

const twoMarks = "- [First](%s/c.md?n=1) (2026-01-02)\n- [Second](%s/c.md?n=2)\n"

// editorDoes stands in for the editor: change makes the new text of the file
// the editor was given. seen is those files.
func editorDoes(t *testing.T, change func(string) string, failing ...error) (seen *[]string) {
	t.Helper()
	t.Setenv("VISUAL", "stand-in")
	var files []string
	old := runEditor
	runEditor = func(c *exec.Cmd, fn tea.ExecCallback) tea.Cmd {
		return func() tea.Msg {
			file := c.Args[len(c.Args)-1]
			files = append(files, file)
			write(t, file, change(read(file)))
			if len(failing) > 0 {
				return fn(failing[0])
			}
			return fn(nil)
		}
	}
	t.Cleanup(func() { runEditor = old })
	return &files
}

func swap(old, new string) func(string) string {
	return func(s string) string { return strings.Replace(s, old, new, 1) }
}

// others are the files beside the bookmarks file.
func others(t *testing.T, file string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.Name() != filepath.Base(file) {
			out = append(out, e.Name())
		}
	}
	return out
}

func TestEditBookmarksListsTheChangesAndYesTakesThem(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	before := read(file)
	seen := editorDoes(t, func(s string) string {
		s = strings.Replace(s, "[First]", "[Renamed]", 1)
		s = strings.Replace(s, "- [Second]", "- [Third](https://x.org/3)\n- [Gone]", 1)
		return strings.Replace(s, "- [Gone](", "gone (", 1)
	})
	o, _ := pk(t, m, "alt+b", "e")
	if len(*seen) != 1 || (*seen)[0] == file {
		t.Fatalf("the editor got %v, not a copy", *seen)
	}
	if read(file) != before {
		t.Fatal("changed before the answer")
	}
	wantScreen(t, o, "Added (1)", "Third", "https://x.org/3", "Retitled (1)", "First", "Renamed", "Removed (1)", "Second", "(y/n)")
	edited := read((*seen)[0])
	o, _ = pk(t, o, "y")
	if read(file) != edited || o.infoOpen() || !strings.Contains(o.status, "saved") {
		t.Errorf("%q %q", o.status, read(file))
	}
	if left := others(t, file); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestDecliningKeepsTheCopyAndNamesIt(t *testing.T) {
	for _, no := range []string{"n", "esc", "q"} {
		m, file := bmModel(t, 100, 30, twoMarks)
		before := read(file)
		seen := editorDoes(t, swap("First", "Renamed"))
		o, quit := pk(t, m, "alt+b", "e", no)
		copied := (*seen)[0]
		if quit || o.infoOpen() || read(file) != before {
			t.Errorf("%s: quit=%v %q", no, quit, read(file))
		}
		if !strings.Contains(read(copied), "Renamed") || filepath.Dir(copied) != filepath.Dir(file) {
			t.Errorf("%s: the copy %s: %q", no, copied, read(copied))
		}
		if !strings.Contains(strings.ReplaceAll(screen(o), "\n", ""), filepath.Base(copied)) || !strings.Contains(o.status, copied) {
			t.Errorf("%s: the copy is not named: %q", no, o.status)
		}
	}
}

func TestAnEarlierKeptCopyIsNotReplaced(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	seen := editorDoes(t, swap("First", "Renamed"))
	pk(t, m, "alt+b", "e", "n")
	pk(t, m, "alt+b", "e", "n")
	if len(*seen) != 2 || (*seen)[0] == (*seen)[1] || len(others(t, file)) != 2 {
		t.Errorf("%v %v", *seen, others(t, file))
	}
}

func TestNoChangeAsksNothing(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	editorDoes(t, func(s string) string { return s })
	o, _ := pk(t, m, "alt+b", "e")
	if o.infoOpen() || strings.Contains(screen(o), "(y/n)") || !strings.Contains(o.status, "no changes") || len(others(t, file)) != 0 {
		t.Errorf("%q %v", o.status, others(t, file))
	}
}

func TestAChangeThatIsNoBookmarkIsStillAsked(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	editorDoes(t, func(s string) string { return "# Reading\n\n" + s })
	o, _ := pk(t, m, "alt+b", "e")
	wantScreen(t, o, "No bookmark was added, retitled or removed", "(y/n)")
	pk(t, o, "y")
	if !strings.HasPrefix(read(file), "# Reading") {
		t.Errorf("%q", read(file))
	}
}

func TestAFileChangedMeanwhileIsNotOverwritten(t *testing.T) {
	for _, when := range []string{"while editing", "while asked"} {
		m, file := bmModel(t, 100, 30, twoMarks)
		other := "- [Other](https://x.org/o)\n"
		seen := editorDoes(t, func(s string) string {
			if when == "while editing" {
				write(t, file, other)
			}
			return strings.Replace(s, "First", "Renamed", 1)
		})
		o, _ := pk(t, m, "alt+b", "e")
		if when == "while asked" {
			write(t, file, other)
			o, _ = pk(t, o, "y")
		}
		if read(file) != other || o.infoOpen() || !strings.Contains(o.status, "changed") || !strings.Contains(o.status, (*seen)[0]) {
			t.Errorf("%s: %q %q", when, o.status, read(file))
		}
		if !strings.Contains(read((*seen)[0]), "Renamed") {
			t.Errorf("%s: the copy is lost", when)
		}
	}
}

func TestAFailedEditorTakesNothingIn(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	before := read(file)
	seen := editorDoes(t, swap("First", "Renamed"), os.ErrInvalid)
	o, _ := pk(t, m, "alt+b", "e")
	if read(file) != before || o.infoOpen() || !strings.Contains(o.status, "editor") || !strings.Contains(o.status, (*seen)[0]) {
		t.Errorf("%q", o.status)
	}
}

func TestNoEditorLeavesNoCopy(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	o, _ := pk(t, m, "alt+b", "e")
	if !strings.Contains(o.status, "$EDITOR") || len(others(t, file)) != 0 {
		t.Errorf("%q %v", o.status, others(t, file))
	}
}

func TestEOnTheBookmarksPageEditsACopyAndShowsTheResult(t *testing.T) {
	for _, keys := range [][]string{{"e"}, {"alt+e", "e"}} {
		m, file := bmModel(t, 100, 30, twoMarks)
		seen := editorDoes(t, swap("First", "Renamed"))
		m, _ = pk(t, m, "B")
		idx := m.idx
		o, _ := pk(t, m, keys...)
		if len(*seen) != 1 || (*seen)[0] == file {
			t.Fatalf("%v: the editor got %v", keys, *seen)
		}
		o, _ = pk(t, o, "y")
		if !strings.Contains(screen(o), "Renamed") || o.idx != idx {
			t.Errorf("%v: idx %d\n%s", keys, o.idx, screen(o))
		}
	}
}

func TestEditRowsAreGreyedWithAReason(t *testing.T) {
	m := midHistory(t).WithBookmarks(filepath.Join(t.TempDir(), "none.md"))
	o, _ := pk(t, m, "alt+b", "e")
	if !strings.Contains(o.status, "no bookmarks") {
		t.Errorf("%q", o.status)
	}
	m, _ = bmModel(t, 100, 30, twoMarks)
	o, _ = pk(t, m, "alt+b", "t")
	if !strings.Contains(o.status, "show your bookmarks") {
		t.Errorf("on a web page: %q", o.status)
	}
	o, _ = pk(t, m, "B", "alt+b", "t")
	if !strings.Contains(o.status, "Tab") {
		t.Errorf("no focus: %q", o.status)
	}
	m, _ = bmModel(t, 100, 30, "See [this](https://x.org/prose).\n\n"+twoMarks)
	o, _ = pk(t, m, "B", "tab", "alt+b", "t")
	if !strings.Contains(o.status, "not a bookmark") {
		t.Errorf("a link in prose: %q", o.status)
	}
}

// dialog opens Edit This Bookmark on the nth link of the bookmarks page.
func dialog(t *testing.T, m Model, n int) Model {
	t.Helper()
	m, _ = pk(t, m, "B")
	for range n {
		m, _ = pk(t, m, "tab")
	}
	m, _ = pk(t, m, "alt+b", "t")
	return m
}

func typeIn(t *testing.T, m Model, text string) Model {
	t.Helper()
	for _, r := range text {
		m, _ = pk(t, m, string(r))
	}
	return m
}

func TestTheDialogRetitles(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	o := dialog(t, m, 2)
	wantScreen(t, o, "Edit bookmark", "Second", "c.md?n=2", "Enter save")
	o = typeIn(t, o, " q?")
	o, quit := pk(t, o, "enter")
	if quit || !strings.Contains(read(file), "- [Second q?](") || !strings.Contains(read(file), "- [First](") {
		t.Errorf("%q %q", o.status, read(file))
	}
	if !strings.Contains(screen(o), "Second q?") || strings.Contains(screen(o), "Enter save") {
		t.Errorf("not shown again:\n%s", screen(o))
	}
}

func TestTheDialogMovesInAFieldAndTabsToTheAddress(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	o := dialog(t, m, 1)
	o, _ = pk(t, o, "home", "delete", "X", "right", "right", "left", "backspace", "Y", "end", "!", "tab", "backspace", "7", "enter")
	got := read(file)
	if !strings.Contains(got, "- [XYrst!](") || !strings.Contains(got, "c.md?n=7) (2026-01-02)") {
		t.Errorf("%q %q", o.status, got)
	}
}

func TestTheDialogTakesAPaste(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	o := dialog(t, m, 1)
	o, _ = pk(t, o, "ctrl+u")
	o = paste(t, o, "A\npasted\x1b label\n")
	o, _ = pk(t, o, "tab", "ctrl+u")
	o = paste(t, o, "https://x.org/wr\napped\n")
	pk(t, o, "enter")
	if !strings.Contains(read(file), "- [A pasted label](https://x.org/wrapped)") {
		t.Errorf("%q", read(file))
	}
}

func TestTheDialogAbandonsAndSavesNothingUnchanged(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	before := read(file)
	o := typeIn(t, dialog(t, m, 1), "zzz")
	o, quit := pk(t, o, "esc")
	if quit || read(file) != before || strings.Contains(screen(o), "Enter save") {
		t.Errorf("esc: %q", read(file))
	}
	o, _ = pk(t, dialog(t, m, 1), "enter")
	if read(file) != before || !strings.Contains(o.status, "no changes") {
		t.Errorf("enter: %q", o.status)
	}
}

func TestTheDialogStaysOpenOnABadAddress(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	before := read(file)
	o, _ := pk(t, dialog(t, m, 1), "tab", "ctrl+u")
	o = typeIn(t, o, "file:///etc/passwd")
	o, _ = pk(t, o, "enter")
	if read(file) != before || !strings.Contains(screen(o), "Enter save") && !strings.Contains(screen(o), "Edit bookmark") || !strings.Contains(o.status, "http") {
		t.Errorf("%q\n%s", o.status, screen(o))
	}
}

func TestTheDialogDoesNotOverwriteAFileChangedMeanwhile(t *testing.T) {
	m, file := bmModel(t, 100, 30, twoMarks)
	o := typeIn(t, dialog(t, m, 1), "!")
	write(t, file, "- [Other](https://x.org/o)\n")
	o, _ = pk(t, o, "enter")
	if read(file) != "- [Other](https://x.org/o)\n" || !strings.Contains(o.status, "changed") {
		t.Errorf("%q %q", o.status, read(file))
	}
}

func TestTheDialogEditsTheFocusedOneOfTwoCopies(t *testing.T) {
	m, file := bmModel(t, 100, 30, "- [Same](%s/c.md?n=1)\n- F\n  - [Same](%s/c.md?n=1)\n")
	typeInThen := typeIn(t, dialog(t, m, 2), "2")
	pk(t, typeInThen, "enter")
	got := read(file)
	if !strings.HasPrefix(got, "- [Same](") || !strings.Contains(got, "  - [Same2](") {
		t.Errorf("%q", got)
	}
}

func TestTheDialogAndTheListFitANarrowWindow(t *testing.T) {
	marks := "- [" + strings.Repeat("漢字", 60) + "](%s/c.md?n=1&" + strings.Repeat("x", 90) + ")\n"
	for _, w := range []int{24, 40, 80} {
		m, _ := bmModel(t, w, 20, marks)
		o := dialog(t, m, 1)
		check := func(o Model) {
			t.Helper()
			ls := strings.Split(o.View().Content, "\n")
			if len(ls) > 20 {
				t.Errorf("w=%d: %d lines", w, len(ls))
			}
			for _, l := range lines(o)[1:] {
				if xansi.StringWidth(l) > w {
					t.Errorf("w=%d: %d wide: %q", w, xansi.StringWidth(l), l)
				}
			}
		}
		for _, keys := range [][]string{nil, {"home"}, {"tab"}, {"tab", "home"}} {
			g, _ := pk(t, o, keys...)
			check(g)
		}
		editorDoes(t, swap("漢字", "字漢"))
		g, _ := pk(t, m, "alt+b", "e")
		check(g)
	}
}
