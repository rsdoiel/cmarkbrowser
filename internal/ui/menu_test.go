package ui

import (
	"github.com/rsdoiel/cmarkfind/corpus"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// The tests of cmarkbrowser DR-0006 (the menu bar, M1 of plans/20261128-menu-plan.md).
// They drive the model with real key messages and read what View draws, and use
// five seams the code must provide: defaultMenus (the table), Model.withMenus
// (a model with another table, for the mechanics), Model.menuOpen,
// Model.reasonFor (why an item is greyed, "" when it is not), and the menuDef
// and menuItem types (menuDef: Name, Mnemonic rune, Items; menuItem: Label,
// Mnemonic rune, Key string, Sep bool, Sub []menuItem, Enabled func(Model)
// string returning the reason, Run func(Model) (tea.Model, tea.Cmd), which a
// nil Run replaces by pressing Key).
//
// What View draws, which the tests rely on: the title line becomes the bar,
// "File  Edit  View  History ..." with the open menu in square brackets; the open
// menu's rows follow, one per line; the active row starts with "› ", the parent
// row of an open submenu with "» "; a row is its label, then its key, then,
// when it is greyed, its reason; a separator is a line of "─".

var ansi = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]")

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

// keyOf builds a real key message from the name tests use.
func keyOf(s string) tea.KeyPressMsg {
	switch s {
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "delete":
		return tea.KeyPressMsg{Code: tea.KeyDelete}
	case "ctrl+u":
		return tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}
	}
	if strings.HasPrefix(s, "alt+") {
		return tea.KeyPressMsg{Code: []rune(s[4:])[0], Mod: tea.ModAlt}
	}
	return tea.KeyPressMsg{Code: []rune(s)[0], Text: s}
}

// pk presses each key in turn, feeding every command's message back, and says
// whether the program asked to quit.
func pk(t *testing.T, m Model, keys ...string) (Model, bool) {
	t.Helper()
	quit := false
	for _, k := range keys {
		next, cmd := m.Update(keyOf(k))
		m = next.(Model)
		for cmd != nil {
			msg := cmd()
			if _, ok := msg.(tea.QuitMsg); ok {
				quit = true
				break
			}
			next, cmd = m.Update(msg)
			m = next.(Model)
		}
	}
	return m, quit
}

func lines(m Model) []string {
	return strings.Split(strings.TrimRight(plain(m.View().Content), "\n"), "\n")
}

func bar(m Model) string { return lines(m)[0] }

// active returns the label of the row that starts with "› ", "" for none.
func active(m Model) string {
	n, got := 0, ""
	for _, l := range lines(m) {
		if i := strings.Index(l, "› "); i >= 0 {
			n++
			got = rowLabel(l[i+len("› "):])
		}
	}
	if n > 1 {
		return "MORE THAN ONE ACTIVE ROW"
	}
	return got
}

// rowLabel cuts a row at the first run of two spaces, which ends the label.
func rowLabel(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "  "); i >= 0 {
		s = s[:i]
	}
	return s
}

func rowOf(m Model, label string) string {
	for _, l := range lines(m) {
		if strings.Contains(l, label) {
			return l
		}
	}
	return ""
}

func narrow(m Model, w, h int) Model {
	next, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model)
}

// snapshot is what two paths to the same command must agree on.
type snapshot struct {
	addr                          string
	idx, hist                     int
	status                        string
	busy                          bool
	findPrompt, addrPrompt, prmpt bool
	num                           string
	open                          bool
}

func snap(m Model) snapshot {
	s := snapshot{idx: m.idx, hist: len(m.hist), status: m.status, busy: m.busy, findPrompt: m.findPrompt,
		addrPrompt: m.addrPrompt, prmpt: m.prompt, num: m.num, open: m.menuOpen()}
	if m.view != nil {
		s.addr = m.view.Page.URL
	}
	return s
}

func midHistory(t *testing.T) Model { return midHistoryAt(t, site(t)) }

func midHistoryAt(t *testing.T, srv *httptest.Server) Model {
	t.Helper()
	m := New(srv.URL+"/a.md", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	m = narrow(m, 100, 30)
	m = press(t, m, "1", "enter") // b.md
	m = press(t, m, "1", "enter") // a.md
	m = press(t, m, "b")          // back to b.md: idx 1 of 3
	if m.idx != 1 || len(m.hist) != 3 {
		t.Fatalf("history: idx %d of %d", m.idx, len(m.hist))
	}
	return m
}

func localPage(t *testing.T) Model {
	t.Helper()
	f := filepath.Join(t.TempDir(), "a.md")
	if err := os.WriteFile(f, []byte("# local\n\n[x](other.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(f, render.Glamour{Style: "notty"}).WithLocalStart()
	m = drive(t, m, m.Init())
	return narrow(m, 100, 30)
}

// ---- opening and closing ----

func TestColonOpensTheBarOnFileAndEscClosesItLeavingThePageAsItWas(t *testing.T) {
	m := midHistory(t)
	before := snap(m)
	off := m.vp.YOffset()
	m, _ = pk(t, m, ":")
	if !m.menuOpen() || !strings.Contains(bar(m), "[File]") {
		t.Fatalf("not open on File: open=%v bar=%q", m.menuOpen(), bar(m))
	}
	for _, name := range []string{"File", "Edit", "View", "History", "Bookmarks", "Search", "Help"} {
		if !strings.Contains(bar(m), name) {
			t.Errorf("the bar lacks %s: %q", name, bar(m))
		}
	}
	if !(strings.Index(bar(m), "File") < strings.Index(bar(m), "Edit") &&
		strings.Index(bar(m), "Edit") < strings.Index(bar(m), "View") &&
		strings.Index(bar(m), "History") < strings.Index(bar(m), "Bookmarks") &&
		strings.Index(bar(m), "Search") < strings.Index(bar(m), "Help")) {
		t.Errorf("the menus are out of order: %q", bar(m))
	}
	m, _ = pk(t, m, "esc")
	if m.menuOpen() {
		t.Fatal("Esc did not close the menu")
	}
	if got := snap(m); got != before || m.vp.YOffset() != off {
		t.Errorf("the page changed: %+v then %+v", before, got)
	}
	if strings.Contains(bar(m), "[File]") {
		t.Errorf("the bar is still drawn: %q", bar(m))
	}
}

func TestAltLetterOpensThatMenu(t *testing.T) {
	for letter, name := range map[string]string{"f": "File", "e": "Edit", "v": "View", "h": "History", "b": "Bookmarks", "s": "Search", "p": "Help"} {
		m := midHistory(t)
		m, _ = pk(t, m, "alt+"+letter)
		if !m.menuOpen() || !strings.Contains(bar(m), "["+name+"]") {
			t.Errorf("alt+%s: open=%v bar=%q", letter, m.menuOpen(), bar(m))
		}
	}
}

func TestColonDoesNotOpenWhileTypingOrWithANumberPending(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, "o", ":", "x")
	if m.menuOpen() || !strings.Contains(m.addr, ":x") {
		t.Errorf("in the address prompt: open=%v addr=%q", m.menuOpen(), m.addr)
	}
	m, _ = pk(t, m, "esc")
	m, _ = pk(t, m, "/", ":")
	if m.menuOpen() || !strings.Contains(m.query, ":") {
		t.Errorf("in the page search prompt: open=%v query=%q", m.menuOpen(), m.query)
	}
	m, _ = pk(t, m, "esc")
	m, _ = pk(t, m, "1", ":")
	if m.menuOpen() || m.num != "1" {
		t.Errorf("with a number pending: open=%v num=%q", m.menuOpen(), m.num)
	}
}

func TestWithTheMenuClosedTabStillMovesTheLinkFocus(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, "tab")
	if m.focus == 0 {
		t.Fatal("Tab did not focus a link")
	}
	m, _ = pk(t, m, "enter")
	if !strings.Contains(m.view.Page.URL, "a.md") {
		t.Errorf("Tab and Enter did not follow the link: %q", m.view.Page.URL)
	}
}

func TestWithAMenuOpenTabMovesBetweenMenusAndNotTheLinks(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, ":")
	f := m.focus
	m, _ = pk(t, m, "tab")
	if m.focus != f || !strings.Contains(bar(m), "[Edit]") {
		t.Errorf("focus %d (was %d), bar %q", m.focus, f, bar(m))
	}
}

// ---- moving ----

func TestUpAndDownMoveTheSelectionAndWrapAndSkipGreyedRowsAndSeparators(t *testing.T) {
	m := midHistory(t) // no corpus and no bookmarks file: Build is greyed
	m, _ = pk(t, m, "alt+b")
	if a := active(m); a != "Add Bookmark" {
		t.Fatalf("first row %q", a)
	}
	var seen []string
	for i := 0; i < 8; i++ {
		m, _ = pk(t, m, "down")
		seen = append(seen, active(m))
	}
	joined := strings.Join(seen, "|")
	if strings.Contains(joined, "Build") {
		t.Errorf("the selection landed on a greyed row: %s", joined)
	}
	for _, want := range []string{"Show Bookmarks", "Sync with BonBon", "Add Bookmark"} {
		if !strings.Contains(joined, want) {
			t.Errorf("did not visit and wrap: %s", joined)
		}
	}
	m, _ = pk(t, m, "home")
	if active(m) != "Add Bookmark" {
		t.Errorf("home: %q", active(m))
	}
	m, _ = pk(t, m, "up")
	if active(m) != "Sync with BonBon" {
		t.Errorf("up from the first row should wrap to the last enabled row, got %q", active(m))
	}
	m, _ = pk(t, m, "end")
	if active(m) != "Sync with BonBon" {
		t.Errorf("end: %q", active(m))
	}
}

func TestTabShiftTabLeftAndRightMoveBetweenMenusAndWrap(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, ":")
	for _, step := range []struct{ key, name string }{
		{"tab", "Edit"}, {"tab", "View"}, {"right", "History"}, {"tab", "Bookmarks"}, {"tab", "Search"},
		{"tab", "Help"}, {"tab", "File"}, // wraps
		{"shift+tab", "Help"}, // wraps back
		{"left", "Search"}, {"shift+tab", "Bookmarks"},
	} {
		m, _ = pk(t, m, step.key)
		if !strings.Contains(bar(m), "["+step.name+"]") {
			t.Fatalf("%s: expected [%s], bar %q", step.key, step.name, bar(m))
		}
	}
}

func TestEnterRunsTheSelectedItemAndClosesTheMenu(t *testing.T) {
	var ran []string
	run := func(name string) func(Model) (tea.Model, tea.Cmd) {
		return func(m Model) (tea.Model, tea.Cmd) { ran = append(ran, name); return m, nil }
	}
	table := []menuDef{{Name: "One", Mnemonic: 'o', Items: []menuItem{
		{Label: "Alpha", Mnemonic: 'a', Run: run("alpha")},
		{Label: "Beta", Mnemonic: 'b', Run: run("beta")},
	}}}
	m := midHistory(t).withMenus(table)
	m, _ = pk(t, m, ":", "down", "enter")
	if len(ran) != 1 || ran[0] != "beta" || m.menuOpen() {
		t.Errorf("ran %v, open=%v", ran, m.menuOpen())
	}
}

// ---- every item is its key ----

func TestEveryMenuItemRunsTheSameCommandAsItsKey(t *testing.T) {
	menus := defaultMenus()
	srv, corpusFile := site(t), filepath.Join(t.TempDir(), "c.db")
	fresh := func() Model { return withCorpus(midHistoryAt(t, srv), corpusFile) }
	count := 0
	for _, md := range menus {
		for _, it := range md.Items {
			if it.Sep || it.Key == "" || it.Key == "q" || it.Key == "e" || it.Key == "m" || it.Key == "B" || len(it.Sub) > 0 {
				continue // q quits (tested apart); e, m and B write files or start an editor
			}
			if fresh().reasonFor(it) != "" {
				continue // a greyed item says why instead; tested apart
			}
			count++
			viaKey, _ := pk(t, fresh(), it.Key)
			viaMenu, _ := pk(t, fresh(), "alt+"+string(md.Mnemonic), string(it.Mnemonic))
			// the menu closes after running; the key has no menu to close
			a, b := snap(viaKey), snap(viaMenu)
			b.open = a.open
			if a != b {
				t.Errorf("%s ▸ %s (key %q):\n by key  %+v\n by menu %+v", md.Name, it.Label, it.Key, a, b)
			}
			if viaMenu.menuOpen() {
				t.Errorf("%s ▸ %s left the menu open", md.Name, it.Label)
			}
		}
	}
	if count < 8 {
		t.Errorf("only %d items were compared", count)
	}
}

func TestQuitFromTheMenuQuits(t *testing.T) {
	m := midHistory(t)
	m, quit := pk(t, m, "alt+f", "q")
	if !quit {
		t.Error("q in File did not quit")
	}
	m = midHistory(t)
	_, quit = pk(t, m, ":", "end", "enter")
	if !quit {
		t.Error("Enter on Quit did not quit")
	}
}

// ---- greyed rows ----

func TestGreyedRowsShowTheirReasonAndDoNothing(t *testing.T) {
	cases := []struct {
		name  string
		model func() Model
		open  string // keys that open the menu
		label string
		why   string
		keys  string // the mnemonic that must do nothing but say why
	}{
		{"back at the start", func() Model { return openAt(t, site(t).URL+"/a.md") }, "alt+h", "Back", "nothing to go back to", "b"},
		{"forward at the end", func() Model { return openAt(t, site(t).URL+"/a.md") }, "alt+h", "Forward", "nothing to go forward to", "f"},
		{"previous in a local file", func() Model { return localPage(t) }, "alt+h", "Previous Page", "no previous page", "p"},
		{"next in a local file", func() Model { return localPage(t) }, "alt+h", "Next Page", "no next page", "n"},
		{"next match before a search", func() Model { return midHistory(t) }, "alt+e", "Next Match", "no search yet", "n"},
		{"index sets with no corpus", func() Model { return midHistory(t) }, "alt+s", "Indexer", "no index sets", "i"},
		{"history turned off", func() Model { return midHistory(t) }, "alt+h", "Full History", "history is off", "h"},
		{"bookmark a local file", func() Model { return localPage(t) }, "alt+b", "Add Bookmark", "a local file is not bookmarked", "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := c.model()
			before := snap(m)
			m, _ = pk(t, m, c.open)
			row := rowOf(m, c.label)
			if row == "" || !strings.Contains(row, c.why) {
				t.Fatalf("row %q does not show the reason %q", row, c.why)
			}
			if strings.Contains(row, "› ") {
				t.Errorf("a greyed row is the active row: %q", row)
			}
			m, _ = pk(t, m, c.keys)
			if !strings.Contains(m.status, c.why) {
				t.Errorf("the mnemonic did not say why: status %q", m.status)
			}
			after := snap(m)
			after.status, before.status, after.open = "", "", false
			if after != before {
				t.Errorf("a greyed item did something: %+v then %+v", before, after)
			}
		})
	}
}

func TestRowsBecomeAvailableWhenTheirReasonGoes(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, "alt+h")
	if r := rowOf(m, "Back"); strings.Contains(r, "nothing to go back to") {
		t.Errorf("Back is greyed with a history behind it: %q", r)
	}
	if r := rowOf(m, "Forward"); strings.Contains(r, "nothing to go forward to") {
		t.Errorf("Forward is greyed with a history ahead: %q", r)
	}
	m, _ = pk(t, m, "esc")
	m = m.WithCorpus(corpus.Config{IndexFile: filepath.Join(t.TempDir(), "c.db")}, "t")
	m, _ = pk(t, m, "alt+s", "i")
	if r := rowOf(m, "Build Index Set"); strings.Contains(r, "no corpus") {
		t.Errorf("Fill is greyed with a corpus: %q", r)
	}
}

// ---- mnemonics ----

func TestMnemonicsAreUniqueInEachMenuAndAMenusLetterIsItsFirst(t *testing.T) {
	var check func(where string, items []menuItem)
	check = func(where string, items []menuItem) {
		seen := map[rune]string{}
		for _, it := range items {
			if it.Sep {
				continue
			}
			if it.Mnemonic == 0 {
				t.Errorf("%s ▸ %s has no mnemonic", where, it.Label)
				continue
			}
			if !strings.ContainsRune(strings.ToLower(it.Label), unicode.ToLower(it.Mnemonic)) {
				t.Errorf("%s ▸ %s: the letter %q is not in its label", where, it.Label, it.Mnemonic)
			}
			k := unicode.ToLower(it.Mnemonic)
			if prev, dup := seen[k]; dup {
				t.Errorf("%s: %q is the mnemonic of both %s and %s", where, string(k), prev, it.Label)
			}
			seen[k] = it.Label
			if len(it.Sub) > 0 {
				check(where+" ▸ "+it.Label, it.Sub)
			}
		}
	}
	letters := map[rune]string{}
	for _, md := range defaultMenus() {
		// Help gives H to History, which takes Go's place (DR-0009 item 1)
		if md.Name != "Help" && string(unicode.ToLower(md.Mnemonic)) != strings.ToLower(md.Name[:1]) {
			t.Errorf("the menu %s has the letter %q, not its first", md.Name, string(md.Mnemonic))
		}
		if prev, dup := letters[unicode.ToLower(md.Mnemonic)]; dup {
			t.Errorf("%s and %s share a letter", prev, md.Name)
		}
		letters[unicode.ToLower(md.Mnemonic)] = md.Name
		check(md.Name, md.Items)
	}
}

func TestAnItemsLetterRunsItWithNoEnterInEitherCase(t *testing.T) {
	for _, k := range []string{"o", "O"} {
		m := midHistory(t)
		m, _ = pk(t, m, ":", k)
		if m.menuOpen() || !m.addrPrompt {
			t.Errorf("%q in File: open=%v addrPrompt=%v", k, m.menuOpen(), m.addrPrompt)
		}
	}
}

func TestALetterThatIsNoMnemonicDoesNothingAndNothingLeaksToThePage(t *testing.T) {
	m := midHistory(t)
	before := snap(m)
	m, _ = pk(t, m, ":", "z", "1", "x", "/", "n", "[", "]")
	if !m.menuOpen() {
		t.Fatal("a stray key closed the menu")
	}
	after := snap(m)
	after.open, before.open = false, false
	after.status, before.status = "", ""
	if after != before {
		t.Errorf("a key leaked to the page: %+v then %+v", before, after)
	}
	if m.num != "" {
		t.Errorf("a digit leaked: %q", m.num)
	}
}

func TestQRunsQuitOnlyInFile(t *testing.T) {
	m := midHistory(t)
	_, quit := pk(t, m, "alt+e", "q")
	if quit {
		t.Error("q quit from the Edit menu")
	}
	_, quit = pk(t, midHistory(t), "alt+h", "q")
	if quit {
		t.Error("q quit from the History menu")
	}
}

// ---- drawing ----

func TestTheOpenMenuShowsLabelsKeysAndSeparators(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, "alt+h")
	for _, want := range []string{"Back", "Forward", "Previous Page", "Next Page", "Full History"} {
		if rowOf(m, want) == "" {
			t.Errorf("History lacks %q", want)
		}
	}
	back := rowOf(m, "Back")
	if !strings.Contains(back, "b") || strings.Index(back, "Back") > strings.Index(back, " b") {
		t.Errorf("the key is not after the label: %q", back)
	}
	sep := 0
	for _, l := range lines(m) {
		if strings.Contains(l, "──") {
			sep++
		}
	}
	if sep < 1 {
		t.Error("no separator between the groups of History")
	}
	m, _ = pk(t, m, "tab", "tab") // to another menu; File has the ellipsis items
	m, _ = pk(t, m, "alt+f")
	if r := rowOf(m, "Open URL"); !strings.Contains(r, "Open URL…") {
		t.Errorf("an item that opens a prompt ends in an ellipsis: %q", r)
	}
}

func TestMenuLinesNeverExceedTheWidth(t *testing.T) {
	for _, w := range []int{40, 60, 80} {
		m := narrow(midHistory(t), w, 24)
		for _, open := range []string{"alt+f", "alt+e", "alt+v", "alt+h", "alt+b", "alt+s", "alt+p"} {
			mm, _ := pk(t, m, open)
			for i, l := range lines(mm) {
				if n := len([]rune(l)); n > w {
					t.Errorf("width %d, %s, line %d is %d wide: %q", w, open, i, n, l)
				}
			}
		}
	}
}

func TestThePageBelowIsLeftAloneWhileTheMenuIsOpen(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, ":", "down", "up", "tab", "shift+tab")
	if !strings.Contains(m.view.Page.URL, "b.md") || m.idx != 1 {
		t.Errorf("navigating the menu moved the page: %s %d", m.view.Page.URL, m.idx)
	}
}

// ---- submenus (mechanics, on a table of the test's own) ----

func subTable(ran *[]string) []menuDef {
	run := func(n string) func(Model) (tea.Model, tea.Cmd) {
		return func(m Model) (tea.Model, tea.Cmd) { *ran = append(*ran, n); return m, nil }
	}
	off := func(Model) string { return "not today" }
	return []menuDef{
		{Name: "Search", Mnemonic: 's', Items: []menuItem{
			{Label: "Find", Mnemonic: 'f', Run: run("find")},
			{Label: "Refresh", Mnemonic: 'r', Run: run("refresh")},
			{Sep: true},
			{Label: "Library", Mnemonic: 'l', Sub: []menuItem{
				{Label: "Download", Mnemonic: 'd', Run: run("download")},
				{Label: "Add as Reference", Mnemonic: 'r', Run: run("reference")},
				{Label: "Remove", Mnemonic: 'v', Enabled: off, Run: run("remove")},
				{Sep: true},
				{Label: "Contents", Mnemonic: 'c', Run: run("contents")},
			}},
		}},
		{Name: "Go", Mnemonic: 'g', Items: []menuItem{{Label: "Back", Mnemonic: 'b', Run: run("back")}}},
	}
}

func TestRightAndEnterOpenASubmenuBesideItsParent(t *testing.T) {
	for _, k := range []string{"right", "enter"} {
		var ran []string
		m := midHistory(t).withMenus(subTable(&ran))
		m, _ = pk(t, m, "alt+s", "end", k)
		if strings.Contains(rowOf(m, "Library"), "▸") == false {
			t.Errorf("the submenu row does not end in ▸: %q", rowOf(m, "Library"))
		}
		if active(m) != "Download" {
			t.Errorf("%s: the first enabled submenu row should be active, got %q", k, active(m))
		}
		if !strings.Contains(rowOf(m, "Library"), "» ") {
			t.Errorf("%s: the parent row should be marked »: %q", k, rowOf(m, "Library"))
		}
		if len(ran) != 0 {
			t.Errorf("%s ran %v on opening", k, ran)
		}
		if !strings.Contains(strings.Join(lines(m), "\n"), "Contents") {
			t.Errorf("%s: the submenu is not drawn", k)
		}
	}
}

func TestLeftAndEscCloseOnlyTheSubmenuAndEscAgainClosesTheMenu(t *testing.T) {
	for _, k := range []string{"left", "esc"} {
		var ran []string
		m := midHistory(t).withMenus(subTable(&ran))
		m, _ = pk(t, m, "alt+s", "end", "right", k)
		if !m.menuOpen() || active(m) != "Library" {
			t.Errorf("%s: open=%v active=%q (the Search menu should stay open on Library)", k, m.menuOpen(), active(m))
		}
		if strings.Contains(strings.Join(lines(m), "\n"), "Contents") {
			t.Errorf("%s: the submenu is still drawn", k)
		}
	}
	var ran []string
	m := midHistory(t).withMenus(subTable(&ran))
	m, _ = pk(t, m, "alt+s", "end", "right", "esc", "esc")
	if m.menuOpen() {
		t.Error("a second Esc should close the menu")
	}
}

func TestInASubmenuUpAndDownSkipGreyedRowsAndLetterRunsTheRow(t *testing.T) {
	var ran []string
	m := midHistory(t).withMenus(subTable(&ran))
	m, _ = pk(t, m, "alt+s", "end", "right", "down", "down")
	if active(m) != "Contents" {
		t.Errorf("down should skip the greyed Remove and the separator: %q", active(m))
	}
	m, _ = pk(t, m, "up", "up")
	if active(m) != "Download" {
		t.Errorf("up: %q", active(m))
	}
	m, _ = pk(t, m, "r")
	if len(ran) != 1 || ran[0] != "reference" || m.menuOpen() {
		t.Errorf("r in the submenu ran %v (open=%v); it is Add as Reference", ran, m.menuOpen())
	}
	// the same letter in the parent is the parent's own row
	ran = nil
	m = midHistory(t).withMenus(subTable(&ran))
	m, _ = pk(t, m, "alt+s", "r")
	if len(ran) != 1 || ran[0] != "refresh" {
		t.Errorf("r in the parent ran %v; it is Refresh", ran)
	}
	// a greyed submenu row says why
	ran = nil
	m = midHistory(t).withMenus(subTable(&ran))
	m, _ = pk(t, m, "alt+s", "end", "right", "v")
	if len(ran) != 0 || !strings.Contains(m.status, "not today") {
		t.Errorf("a greyed row ran %v, status %q", ran, m.status)
	}
}

func TestTabInASubmenuGoesToTheNextMenuAndClosesTheSubmenu(t *testing.T) {
	var ran []string
	m := midHistory(t).withMenus(subTable(&ran))
	m, _ = pk(t, m, "alt+s", "end", "right", "tab")
	if !strings.Contains(bar(m), "[Go]") || strings.Contains(strings.Join(lines(m), "\n"), "Contents") {
		t.Errorf("bar %q", bar(m))
	}
}

func TestMenusOpenOnTheirFirstEnabledRow(t *testing.T) {
	var ran []string
	tab := subTable(&ran)
	tab[0].Items[0].Enabled = func(Model) string { return "off" }
	m := midHistory(t).withMenus(tab)
	m, _ = pk(t, m, "alt+s")
	if active(m) != "Refresh" {
		t.Errorf("the first enabled row should be active: %q", active(m))
	}
}

// DR-0006 item 5 and the mnemonics paragraph: a greyed row is dimmed, the active
// row is reversed, and each row's mnemonic is underlined.
func TestGreyedRowsAreDimmedTheActiveRowReversedAndMnemonicsUnderlined(t *testing.T) {
	m, _ := pk(t, midHistory(t), "alt+h") // history is off: Full History is greyed
	raw := strings.Split(m.View().Content, "\n")
	var fill, openAddr, quit string
	for _, l := range raw {
		switch {
		case strings.Contains(plain(l), "Full History"):
			fill = l
		case strings.Contains(plain(l), "Back"):
			openAddr = l
		case strings.Contains(plain(l), "Forward"):
			quit = l
		}
	}
	if !strings.Contains(fill, "\x1b[2m") {
		t.Errorf("a greyed row is not dimmed: %q", fill)
	}
	if !strings.Contains(openAddr, "\x1b[7m") {
		t.Errorf("the active row is not reversed: %q", openAddr)
	}
	if !strings.Contains(quit, "\x1b[4mF") {
		t.Errorf("the mnemonic of Forward is not underlined: %q", quit)
	}
	if !strings.Contains(openAddr, "\x1b[4mB") {
		t.Errorf("the mnemonic of Back is not underlined: %q", openAddr)
	}
	// styled or not, the text is the same
	if !strings.Contains(plain(quit), "Forward") {
		t.Errorf("plain text lost: %q", plain(quit))
	}
}

// The page shows right under an open menu, so the menu is closed off with a
// line the whole width of the window.
func TestTheOpenMenuEndsInALineAcrossTheWindow(t *testing.T) {
	edge := strings.Repeat("─", 80)
	m := narrow(withCorpus(midHistory(t), corpusFile(t)), 80, 40)
	if s := strings.Join(lines(m), "\n"); strings.Contains(s, edge) {
		t.Fatalf("an edge with no menu open:\n%s", s)
	}
	for name, keys := range map[string][]string{"File": {":"}, "Search": {"alt+s"}, "submenu": {"alt+s", "i"}} {
		o, _ := pk(t, m, keys...)
		ls := lines(o)
		at := -1
		for i, l := range ls {
			if l == edge {
				if at >= 0 {
					t.Errorf("%s: two edges", name)
				}
				at = i
			}
		}
		if want := len(o.dropdown(80)); at != want {
			t.Errorf("%s: edge at line %d, want %d:\n%s", name, at, want, strings.Join(ls, "\n"))
			continue
		}
		last := "Quit"
		if name != "File" {
			last = "Indexer"
		}
		if name == "submenu" {
			last = "Index Sets"
		}
		if !strings.Contains(strings.Join(ls[:at], "\n"), last) || strings.Contains(strings.Join(ls[at:], "\n"), "Quit") {
			t.Errorf("%s: the edge is not under the last row:\n%s", name, strings.Join(ls, "\n"))
		}
	}
	n := narrow(m, 30, 40)
	n, _ = pk(t, n, ":")
	if !strings.Contains("\n"+strings.Join(lines(n), "\n")+"\n", "\n"+strings.Repeat("─", 30)+"\n") {
		t.Errorf("no edge at 30 columns:\n%s", strings.Join(lines(n), "\n"))
	}
}
