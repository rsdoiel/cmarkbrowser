package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	xansi "github.com/charmbracelet/x/ansi"
)

// P5 of plans/20261204-v008-plan.md: the bookmarks on the Bookmarks menu, nested
// lists as submenus, a menu taller than the window scrolls (cmarkbrowser
// DR-0009 items 7, 15 and 19).

// bmModel is a browser on a web page with the given bookmarks; %s in them is the
// test site's address.
func bmModel(t *testing.T, w, h int, marks string) (Model, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "bookmarks.md")
	m := midHistory(t)
	base := strings.TrimSuffix(m.view.Page.URL, "/"+filepath.Base(m.view.Page.URL))
	write(t, file, strings.ReplaceAll(marks, "%s", base))
	return narrow(m.WithBookmarks(file), w, h), file
}

func numbered(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "- [Mark %02d](%%s/c.md?n=%d)\n", i, i)
	}
	return b.String()
}

const nested = `- [Top](%s/c.md?n=top)
- Reading
  - [Inner](%s/c.md?n=inner)
  - Deeper
    - [Deepest](%s/c.md?n=deepest)
- [Last](%s/c.md?n=last)
`

func at(m Model, q string) bool { return strings.HasSuffix(m.view.Page.URL, "n="+q) }

func TestBookmarksMenuListsTheBookmarksBetweenItsCommands(t *testing.T) {
	m, _ := bmModel(t, 100, 30, nested)
	o, _ := pk(t, m, "alt+b")
	s := screen(o)
	last := -1
	for _, want := range []string{"Add Bookmark", "Show Bookmarks", "1  Top", "2  Reading", "3  Last", "Sync with BonBon", "Build Bookmarks Index Set"} {
		i := strings.Index(s, want)
		if i <= last {
			t.Fatalf("%q missing or out of order:\n%s", want, s)
		}
		last = i
	}
	if strings.Contains(s, "Inner") || !strings.Contains(rowOf(o, "Reading"), "▸") {
		t.Errorf("the folder is not a closed submenu:\n%s", s)
	}
}

func TestABookmarkRunsByNumberOrEnterAndFoldersNest(t *testing.T) {
	m, _ := bmModel(t, 100, 30, nested)
	for q, keys := range map[string][]string{
		"top":     {"alt+b", "1"},
		"last":    {"alt+b", "3"},
		"inner":   {"alt+b", "2", "1"},
		"deepest": {"alt+b", "2", "2", "enter"},
	} {
		g, _ := pk(t, m, keys...)
		if g.menuOpen() || !at(g, q) {
			t.Errorf("%v: %s %q", keys, g.view.Page.URL, g.status)
		}
	}
	// a model of its own: the cases above share m's history, so a key that
	// moved through history would open one of their pages
	m, _ = bmModel(t, 100, 30, nested)
	// down to Reading, past Add, Show, Edit Bookmarks and Top, then into
	// Deeper; the greyed Edit This Bookmark is passed over
	g, _ := pk(t, m, "alt+b", "down", "down", "down", "down", "right", "down", "right", "enter")
	if g.menuOpen() || !at(g, "deepest") {
		t.Errorf("arrows: %s %q", g.view.Page.URL, g.status)
	}
}

func TestEachLevelOfAFolderClosesInTurn(t *testing.T) {
	m, _ := bmModel(t, 100, 30, nested)
	for _, back := range []string{"left", "q", "esc"} {
		o, _ := pk(t, m, "alt+b", "2", "2")
		if rowOf(o, "Deepest") == "" || rowOf(o, "Inner") == "" {
			t.Fatalf("both levels do not show:\n%s", screen(o))
		}
		o, _ = pk(t, o, back)
		if rowOf(o, "Deepest") != "" || rowOf(o, "Inner") == "" || !o.menuOpen() {
			t.Errorf("%s once:\n%s", back, screen(o))
		}
		o, _ = pk(t, o, back)
		if rowOf(o, "Inner") != "" || !o.menuOpen() {
			t.Errorf("%s twice:\n%s", back, screen(o))
		}
	}
}

func TestOnlyTheFirstTenRowsOfAListTakeNumbers(t *testing.T) {
	m, _ := bmModel(t, 100, 40, numbered(12))
	o, _ := pk(t, m, "alt+b")
	s := screen(o)
	if !strings.Contains(s, "9  Mark 09") || !strings.Contains(s, "0  Mark 10") || strings.Contains(s, "1  Mark 11") {
		t.Errorf("numbers:\n%s", s)
	}
	g, _ := pk(t, o, "0")
	if !at(g, "10") {
		t.Errorf("0: %s", g.view.Page.URL)
	}
	// Add, Show, Edit Bookmarks, then eleven bookmarks down
	keys := []string{}
	for range 13 {
		keys = append(keys, "down")
	}
	g, _ = pk(t, o, append(keys, "enter")...)
	if !at(g, "11") && !at(g, "12") {
		t.Errorf("past the tenth: %s", g.view.Page.URL)
	}
}

// selected is the row of the screen the selection is on.
func selected(m Model) string {
	for _, l := range lines(m) {
		if strings.Contains(l, "› ") {
			return l
		}
	}
	return ""
}

func TestAMenuTallerThanTheWindowScrolls(t *testing.T) {
	for _, h := range []int{6, 12, 20} {
		m, _ := bmModel(t, 80, h, numbered(40))
		o, _ := pk(t, m, "alt+b")
		seen := map[string]bool{}
		for range 60 {
			row := selected(o)
			if row == "" {
				t.Fatalf("h=%d: the selection scrolled out of sight:\n%s", h, screen(o))
			}
			if n := len(strings.Split(o.View().Content, "\n")); n > h {
				t.Fatalf("h=%d: %d lines", h, n)
			}
			seen[strings.TrimSpace(row)] = true
			o, _ = pk(t, o, "down")
		}
		all := fmt.Sprint(seen)
		for _, want := range []string{"Add Bookmark", "Mark 01", "Mark 40", "Sync with BonBon"} {
			if !strings.Contains(all, want) {
				t.Errorf("h=%d: never reached %q", h, want)
			}
		}
		o, _ = pk(t, m, "alt+b", "end") // the last row that applies; greyed ones below it show
		if !strings.Contains(selected(o), "Sync") && !strings.Contains(selected(o), "Build") || !strings.Contains(screen(o), "↑") || !strings.Contains(screen(o), "Build") {
			t.Errorf("h=%d: End:\n%s", h, screen(o))
		}
	}
}

func TestATallSubmenuStaysInTheWindow(t *testing.T) {
	m, _ := bmModel(t, 80, 12, "- [Top](%s/c.md)\n- Folder\n"+strings.ReplaceAll(numbered(30), "- [", "  - ["))
	o, _ := pk(t, m, "alt+b", "2", "end")
	if !strings.Contains(selected(o), "Mark 30") {
		t.Errorf("%q\n%s", selected(o), screen(o))
	}
	g, _ := pk(t, o, "enter")
	if !at(g, "30") {
		t.Errorf("%s", g.view.Page.URL)
	}
}

func TestBookmarkRowsFitTheWindowAndCannotSteerIt(t *testing.T) {
	marks := "- [" + strings.Repeat("漢字", 60) + "](%s/c.md?n=1)\n- [Bad\x07\u009b5m](%s/c.md?n=2)\n- " + strings.Repeat("長", 60) + "\n  - Deep " + strings.Repeat("x", 90) + "\n    - [In](%s/c.md?n=3)\n"
	for _, w := range []int{24, 40, 80} {
		m, _ := bmModel(t, w, 20, marks)
		for _, keys := range [][]string{{"alt+b"}, {"alt+b", "3"}, {"alt+b", "3", "1"}} {
			o, _ := pk(t, m, keys...)
			for _, l := range lines(o)[1:] {
				if xansi.StringWidth(l) > w {
					t.Errorf("w=%d %v: %d wide: %q", w, keys, xansi.StringWidth(l), l)
				}
			}
			if c := o.View().Content; strings.Contains(c, "Bad\x07") || strings.Contains(c, "\u009b") {
				t.Errorf("w=%d: control characters reached the screen", w)
			}
		}
		o, _ := pk(t, m, "alt+b")
		if !strings.Contains(rowOf(o, "長"), "▸") {
			t.Errorf("w=%d: a long folder lost its ▸:\n%s", w, screen(o))
		}
	}
}

func TestAnAddedBookmarkIsOnTheMenuAndNoFileMeansNoRows(t *testing.T) {
	m := midHistory(t).WithBookmarks(filepath.Join(t.TempDir(), "none.md"))
	o, _ := pk(t, m, "alt+b")
	rules := 0
	for _, l := range lines(o) {
		if strings.HasPrefix(strings.TrimSpace(l), "──") && len([]rune(strings.TrimSpace(l))) < 60 {
			rules++
		}
	}
	if rules != 1 || strings.Contains(screen(o), "1  ") {
		t.Errorf("%d separators:\n%s", rules, screen(o))
	}
	m = narrow(m, 100, 30)
	m, _ = pk(t, m, "m", "alt+b")
	if rowOf(m, "1  ") == "" {
		t.Errorf("not listed: %q\n%s", m.status, screen(m))
	}
}
