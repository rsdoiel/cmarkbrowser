package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// P2 of plans/20261204-v008-plan.md: the menu table of cmarkbrowser DR-0009,
// q in menus and views (item 13), the footer, and the bar in a narrow window.

func TestTheMenusOfDR0009(t *testing.T) {
	type row struct{ label, key string }
	rowsOf := func(items []menuItem) []row {
		var out []row
		for _, it := range items {
			if !it.Sep {
				out = append(out, row{it.Label, it.Key})
			}
		}
		return out
	}
	want := []struct {
		name   string
		letter rune
		rows   []row
	}{
		{"File", 'f', []row{{"Open URL…", "o"}, {"Open Local File…", ""}, {"Open Recent", ""}, {"Save As…", ""}, {"Import Bookmarks…", ""}, {"Export Bookmarks…", ""}, {"Quit", "q"}}},
		{"Edit", 'e', []row{{"Edit This Page", "e"}, {"Find in This Page…", "/"}, {"Next Match", "n"}, {"Previous Match", "N"}}},
		{"View", 'v', []row{{"Reload", ""}, {"View Source", ""}}},
		{"History", 'h', []row{{"Back", "b"}, {"Forward", "f"}, {"Previous Page", "["}, {"Next Page", "]"}, {"Full History", "H"}}},
		{"Bookmarks", 'b', []row{{"Add Bookmark", "m"}, {"Show Bookmarks", "B"}, {"Edit This Bookmark", ""}, {"Edit Bookmarks", ""}, {"Sync with BonBon", ""}, {"Build Bookmarks Index Set", ""}}},
		{"Search", 's', []row{{"Search…", "S"}, {"Indexer", ""}}},
		{"Help", 'p', []row{{"Keys", "?"}, {"License", ""}, {"About cmarkbrowser", ""}}},
	}
	got := defaultMenus()
	if len(got) != len(want) {
		t.Fatalf("%d menus, want %d", len(got), len(want))
	}
	for i, w := range want {
		md := got[i]
		if md.Name != w.name || md.Mnemonic != w.letter {
			t.Errorf("menu %d is %s (%c), want %s (%c)", i, md.Name, md.Mnemonic, w.name, w.letter)
		}
		if g := rowsOf(md.Items); !slices.Equal(g, w.rows) {
			t.Errorf("%s: %v, want %v", w.name, g, w.rows)
		}
		for _, it := range md.Items {
			if md.Name != "File" && !it.Sep && it.Mnemonic == 'q' {
				t.Errorf("%s ▸ %s takes q, which closes the menu", md.Name, it.Label)
			}
		}
	}
	sub := got[5].Items[len(got[5].Items)-1].Sub
	if len(sub) == 0 || sub[0].Label != "Build Index Set from This Site" || sub[0].Key != "F" {
		t.Errorf("the Indexer does not begin with Build Index Set: %+v", sub)
	}
}

func TestQClosesAMenuAndASubmenuAndQuitsOnlyFromFile(t *testing.T) {
	for _, letter := range []string{"e", "v", "h", "b", "s", "p"} {
		m, quit := pk(t, midHistory(t), "alt+"+letter, "q")
		if quit || m.menuOpen() {
			t.Errorf("alt+%s q: quit=%v open=%v", letter, quit, m.menuOpen())
		}
	}
	m := withCorpus(midHistory(t), corpusFile(t))
	m, quit := pk(t, m, "alt+s", "i", "q")
	if quit || !m.menuOpen() || active(m) != "Indexer" {
		t.Errorf("q in a submenu: quit=%v open=%v active=%q", quit, m.menuOpen(), active(m))
	}
	if _, quit := pk(t, midHistory(t), ":", "q"); !quit {
		t.Error("q in File did not quit")
	}
}

func TestQClosesAViewAndCtrlCStillQuits(t *testing.T) {
	for name, kind := range map[string]string{"help": infoKeys, "About": infoAbout, "License": infoLicense, "Index Sets": infoLibrary} {
		m := midHistory(t)
		before := snap(m)
		o := m.openInfo(kind)
		if f := footer(o); !strings.Contains(f, "q or Esc close") {
			t.Errorf("%s: footer %q", name, f)
		}
		c, quit := pk(t, o, "q")
		if quit || c.infoOpen() || snap(c) != before {
			t.Errorf("%s: quit=%v open=%v", name, quit, c.infoOpen())
		}
		next, cmd := o.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		_ = next
		if cmd == nil {
			t.Errorf("%s: Ctrl+C did not quit", name)
		}
	}
}

func TestTheFooterSaysWhatTheKeysDo(t *testing.T) {
	m := midHistory(t)
	if f := footer(m); !strings.HasPrefix(f, `menu ":"  help "?"  quit "q"`) {
		t.Errorf("on a page: %q", f)
	}
	for keys, want := range map[string]string{"alt+f": "q quit", "alt+e": "q or Esc close"} {
		o, _ := pk(t, m, keys)
		if f := footer(o); !strings.Contains(f, want) {
			t.Errorf("%s: footer %q lacks %q", keys, f, want)
		}
	}
	o, _ := pk(t, withCorpus(m, corpusFile(t)), "alt+s", "i")
	if f := footer(o); !strings.Contains(f, "q back") && !strings.Contains(f, "Left or q back") {
		t.Errorf("in a submenu: %q", f)
	}
}

// On the bookmarks and history pages q goes back, and quits when there is
// nowhere to go.
func TestQGoesBackFromTheBookmarksAndHistoryPages(t *testing.T) {
	dir := t.TempDir()
	marks, hist := filepath.Join(dir, "bookmarks.md"), filepath.Join(dir, "history.md")
	for _, f := range []string{marks, hist} {
		if err := os.WriteFile(f, []byte("# list\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{"B", "H"} {
		m := midHistory(t).WithBookmarks(marks).WithHistory(hist)
		at := m.view.Page.URL
		m, _ = pk(t, m, key)
		if f := footer(narrow(m, 100, 30)); !strings.Contains(f, `back "q"`) && !strings.Contains(m.status, "from ") {
			t.Errorf("%s: footer %q", key, f)
		}
		m.status = ""
		if f := footer(m); !strings.Contains(f, `back "q"`) {
			t.Errorf("%s: footer %q", key, f)
		}
		m, quit := pk(t, m, "q")
		if quit || m.view.Page.URL != at {
			t.Errorf("%s then q: quit=%v at %s, want %s", key, quit, m.view.Page.URL, at)
		}
	}
	// a start on the history page has nowhere to go back to
	m := New(hist, render.Glamour{Style: "notty"}).WithLocalStart().WithHistory(hist)
	m = narrow(drive(t, m, m.Init()), 100, 30)
	if f := footer(m); !strings.Contains(f, `quit "q"`) {
		t.Errorf("footer %q", f)
	}
	if _, quit := pk(t, m, "q"); !quit {
		t.Error("q did not quit from the first page")
	}
}

// Seven names do not fit 40 columns, so the bar keeps the open menu in view.
func TestTheBarKeepsTheOpenMenuInViewAtFortyColumns(t *testing.T) {
	m := narrow(midHistory(t), 40, 24)
	for _, md := range defaultMenus() {
		o, _ := pk(t, m, "alt+"+string(md.Mnemonic))
		if b := bar(o); !strings.Contains(b, "["+md.Name+"]") || len([]rune(b)) > 40 {
			t.Errorf("%s: bar %q", md.Name, b)
		}
	}
	o, _ := pk(t, m, "alt+f")
	if !strings.Contains(bar(o), "…") {
		t.Errorf("nothing says there are more menus: %q", bar(o))
	}
	o, _ = pk(t, narrow(m, 80, 24), "alt+p")
	for _, md := range defaultMenus() {
		if !strings.Contains(bar(o), md.Name) {
			t.Errorf("at 80 columns the bar lacks %s: %q", md.Name, bar(o))
		}
	}
}
