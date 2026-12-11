package ui

import (
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

// The menu bar (cmarkbrowser DR-0006): a second way to every command. An item
// runs by pressing the key it shows, so a command has one implementation, and
// an item that does not apply is greyed with its reason.

/** menuItem is one row of a menu: a command, a separator or a submenu.
 *
 * Fields:
 *   Label    (string)   — what the row says, in title case; an item that opens a prompt ends in "…"
 *   Mnemonic (rune)     — the letter that runs the row while its menu is open; unique in the menu
 *   Key      (string)   — the key the row runs, shown beside it ("" for none)
 *   Sep      (bool)     — a separator line, not a row
 *   Sub      ([]menuItem) — the rows of a submenu this row opens; they may open further submenus
 *   Enabled  (func(Model) string) — why the row does not apply, "" when it does; nil means always
 *   Run      (func(Model) (tea.Model, tea.Cmd)) — what the row does; nil means press Key
 *   KeepsSource (bool)  — the row runs with the source view still up; any other closes it first
 *
 * Example:
 *   it := menuItem{Label: "Open Address…", Mnemonic: 'o', Key: "o"}
 */
type menuItem struct {
	Label    string
	Mnemonic rune
	Key      string
	Sep      bool
	Sub      []menuItem
	Enabled  func(Model) string
	Run      func(Model) (tea.Model, tea.Cmd)

	KeepsSource bool
}

/** menuDef is one menu of the bar.
 *
 * Fields:
 *   Name     (string)     — the name on the bar
 *   Mnemonic (rune)       — the letter after Alt that opens it; the first letter of its name
 *   Items    ([]menuItem) — its rows, top to bottom
 *
 * Example:
 *   md := menuDef{Name: "File", Mnemonic: 'f', Items: []menuItem{{Label: "Quit", Mnemonic: 'q', Key: "q"}}}
 */
type menuDef struct {
	Name     string
	Mnemonic rune
	Items    []menuItem
}

/** defaultMenus is the table of the menu bar (cmarkbrowser DR-0009): File,
 * Edit, View, History, Bookmarks, Search and Help.
 *
 * Returns:
 *   []menuDef — the menus in the order of the bar
 *
 * Example:
 *   for _, md := range defaultMenus() { fmt.Println(md.Name) }
 */
func defaultMenus() []menuDef {
	pageNeeded := func(m Model) string {
		if m.view == nil {
			return "no page"
		}
		return ""
	}
	neighbour := func(key, none string) func(Model) string {
		return func(m Model) string {
			if m.view == nil {
				return none
			}
			if v, ok := m.view.Page.Meta[key]; ok && v != nil && strings.TrimSpace(fmtAny(v)) != "" {
				return ""
			}
			if m.canLookUpTOC() {
				return ""
			}
			return none
		}
	}
	noMatches := func(m Model) string {
		if len(m.matches) == 0 {
			return "no search yet"
		}
		return ""
	}
	return []menuDef{
		{Name: "File", Mnemonic: 'f', Items: []menuItem{
			{Label: "Open URL…", Mnemonic: 'o', Key: "o"},
			{Label: "Open Local File…", Mnemonic: 'l', Run: func(m Model) (tea.Model, tea.Cmd) { return m.openPathPrompt(pathOpen), nil }},
			{Label: "Open Recent", Mnemonic: 'r', Sub: []menuItem{{Label: "History", Mnemonic: 'h', Key: "H"}}},
			{Label: "Save As…", Mnemonic: 's', Enabled: func(m Model) string { return m.saveReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.openPathPrompt(pathSave), nil }},
			{Label: "Import Bookmarks…", Mnemonic: 'i', Run: func(m Model) (tea.Model, tea.Cmd) { return m.openPathPrompt(pathImport), nil }},
			{Label: "Export Bookmarks…", Mnemonic: 'e', Enabled: func(m Model) string { return m.exportReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.openPathPrompt(pathExport), nil }},
			{Label: "Quit", Mnemonic: 'q', Key: "q"},
		}},
		{Name: "Edit", Mnemonic: 'e', Items: []menuItem{
			{Label: "Edit This Page", Mnemonic: 'e', Key: "e", Enabled: func(m Model) string {
				if m.view == nil {
					return "no page to edit"
				}
				if m.view.Page.Reader {
					return "a reader view has no Markdown source"
				}
				if m.isWelcome() {
					return noWelcomeEdit
				}
				return ""
			}},
			{Label: "Find in This Page…", Mnemonic: 'f', Key: "/"},
			{Label: "Next Match", Mnemonic: 'n', Key: "n", Enabled: noMatches},
			{Label: "Previous Match", Mnemonic: 'p', Key: "N", Enabled: noMatches},
		}},
		{Name: "View", Mnemonic: 'v', Items: []menuItem{
			{Label: "Reload", Mnemonic: 'r', Enabled: func(m Model) string { return m.reloadReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.reload() }},
			{Label: "View Source", Mnemonic: 's', KeepsSource: true, Enabled: func(m Model) string { return m.sourceReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.toggleSource() }},
		}},
		{Name: "History", Mnemonic: 'h', Items: []menuItem{
			{Label: "Back", Mnemonic: 'b', Key: "b", Enabled: func(m Model) string {
				if m.idx <= 0 {
					return "nothing to go back to"
				}
				return ""
			}},
			{Label: "Forward", Mnemonic: 'f', Key: "f", Enabled: func(m Model) string {
				if m.idx >= len(m.hist)-1 {
					return "nothing to go forward to"
				}
				return ""
			}},
			{Label: "Previous Page", Mnemonic: 'p', Key: "[", Enabled: neighbour("urlPrev", "no previous page")},
			{Label: "Next Page", Mnemonic: 'n', Key: "]", Enabled: neighbour("urlNext", "no next page")},
			{Sep: true},
			{Label: "Full History", Mnemonic: 'h', Key: "H", Enabled: func(m Model) string {
				if m.histPath == "" {
					return "history is off"
				}
				if _, err := os.Stat(m.histPath); err != nil {
					return "no history yet"
				}
				return ""
			}},
		}},
		{Name: "Bookmarks", Mnemonic: 'b', Items: []menuItem{
			{Label: "Add Bookmark", Mnemonic: 'a', Key: "m", Enabled: func(m Model) string {
				if r := pageNeeded(m); r != "" {
					return r
				}
				if m.isWelcome() {
					return "the welcome page is not bookmarked"
				}
				if isFileAddr(m.view.Page.URL) {
					return "a local file is not bookmarked"
				}
				return ""
			}},
			{Label: "Show Bookmarks", Mnemonic: 's', Key: "B"},
			{Label: "Edit This Bookmark", Mnemonic: 't', Enabled: func(m Model) string { return m.thisBookmarkReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.openDialog(), nil }},
			{Label: "Edit Bookmarks", Mnemonic: 'e', Enabled: func(m Model) string { return m.editBookmarksReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.editBookmarks() }},
			{Sep: true},
			{Label: "Sync with BonBon", Mnemonic: 'c', Enabled: func(m Model) string {
				if m.bonbonPath == "" && config.InWorkspace() {
					return "no bonbon-bookmarks here"
				}
				return ""
			}, Run: func(m Model) (tea.Model, tea.Cmd) { return m.openSync() }},
			{Label: "Build Bookmarks Index Set", Mnemonic: 'i', Enabled: func(m Model) string { return m.bookmarksIndexReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.buildBookmarks() }},
		}},
		{Name: "Search", Mnemonic: 's', Items: []menuItem{
			{Label: "Search…", Mnemonic: 's', Key: "S"},
			{Label: "Indexer", Mnemonic: 'i', Enabled: func(m Model) string { return m.noCorpus() }, Sub: []menuItem{
				{Label: "Build Index Set from This Site", Mnemonic: 'b', Key: "F"},
				{Sep: true},
				{Label: "Download Index Set…", Mnemonic: 'd', Enabled: func(m Model) string { return m.siteIndexReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.askDownload() }},
				{Label: "Reference Index Set…", Mnemonic: 'r', Enabled: func(m Model) string { return m.siteIndexReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.askReference() }},
				{Label: "Refresh Index Set", Mnemonic: 'e', Enabled: func(m Model) string { return m.refreshSiteReason() }, Run: func(m Model) (tea.Model, tea.Cmd) {
					m.busy, m.status = true, "checking the site's index"
					return m, m.checkRefresh([]string{siteSetName(m.pageOrigin())}, false)
				}},
				{Label: "Refresh All Index Sets", Mnemonic: 'a', Enabled: func(m Model) string { return m.refreshAllReason() }, Run: func(m Model) (tea.Model, tea.Cmd) {
					names := m.lib.refreshable()
					sort.Strings(names)
					m.busy, m.status = true, "checking the index sets"
					return m, m.checkRefresh(names, true)
				}},
				{Label: "Replace Index Set…", Mnemonic: 'p', Enabled: func(m Model) string { return m.refreshSiteReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.askReplace() }},
				{Label: "Delete Index Set…", Mnemonic: 'l', Enabled: func(m Model) string { return m.removeReason() }, Run: func(m Model) (tea.Model, tea.Cmd) { return m.askRemove() }},
				{Sep: true},
				{Label: "Index Sets", Mnemonic: 'i', Run: func(m Model) (tea.Model, tea.Cmd) { return m.openInfo(infoLibrary), nil }},
			}},
		}},
		{Name: "Help", Mnemonic: 'p', Items: []menuItem{
			{Label: "Keys", Mnemonic: 'k', Key: "?"},
			{Label: "License", Mnemonic: 'l', Run: func(m Model) (tea.Model, tea.Cmd) { return m.openInfo(infoLicense), nil }},
			{Label: "About cmarkbrowser", Mnemonic: 'a', Run: func(m Model) (tea.Model, tea.Cmd) { return m.openInfo(infoAbout), nil }},
		}},
	}
}

func fmtAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// menuState is where the open menu is: which menu, and the row selected at each
// level, the menu's own first and then one for each submenu open below it.
type menuState struct {
	up  bool
	cur int
	sel []int
}

// subUp reports whether a submenu is open.
func (s menuState) subUp() bool { return len(s.sel) > 1 }

// withRow is s with the selection of its deepest level on row.
func (s menuState) withRow(row int) menuState {
	s.sel = slices.Clone(s.sel)
	s.sel[len(s.sel)-1] = row
	return s
}

// closeSub is s with its deepest submenu closed.
func (s menuState) closeSub() menuState {
	s.sel = s.sel[:len(s.sel)-1]
	return s
}

func (m Model) menuList() []menuDef {
	if m.menus != nil {
		return m.menus
	}
	menus := defaultMenus()
	// Open Recent holds the places of the history, and is absent without any.
	file := menus[0].Items
	for i := range file {
		if file[i].Label != "Open Recent" {
			continue
		}
		if len(m.recent) == 0 {
			menus[0].Items = append(file[:i], file[i+1:]...)
		} else {
			file[i].Sub = append(file[i].Sub, recentItems(m.recent)...)
		}
		break
	}
	// the bookmarks stand after Add and Show Bookmarks and their separator
	for i := range menus {
		if menus[i].Name != "Bookmarks" || len(m.bmRows) == 0 {
			continue
		}
		items := menus[i].Items
		at := slices.IndexFunc(items, func(it menuItem) bool { return it.Sep }) + 1
		menus[i].Items = slices.Concat(items[:at], m.bmRows, []menuItem{{Sep: true}}, items[at:])
	}
	return menus
}

/** withMenus returns the browser with another menu table, for tests of the mechanics.
 *
 * Parameters:
 *   menus ([]menuDef) — the table
 *
 * Returns:
 *   Model — the browser using it
 *
 * Example:
 *   m = m.withMenus([]menuDef{{Name: "One", Mnemonic: 'o'}})
 */
func (m Model) withMenus(menus []menuDef) Model {
	m.menus = menus
	return m
}

// menuOpen reports whether the menu bar is open.
func (m Model) menuOpen() bool { return m.menu.up }

// reasonFor says why an item does not apply to the browser as it is now, "" when it does.
func (m Model) reasonFor(it menuItem) string {
	if it.Enabled != nil {
		return it.Enabled(m)
	}
	return ""
}

// levels are the lists of rows that are open, the menu's own first.
func (m Model) levels() [][]menuItem {
	ms := m.menuList()
	if m.menu.cur < 0 || m.menu.cur >= len(ms) || len(m.menu.sel) == 0 {
		return nil
	}
	out := [][]menuItem{ms[m.menu.cur].Items}
	for _, row := range m.menu.sel[:len(m.menu.sel)-1] {
		items := out[len(out)-1]
		if row < 0 || row >= len(items) {
			break
		}
		out = append(out, items[row].Sub)
	}
	return out
}

// activeItems are the rows the selection is in: the deepest open list.
func (m Model) activeItems() []menuItem {
	lv := m.levels()
	if len(lv) == 0 {
		return nil
	}
	return lv[len(lv)-1]
}

// activeRow is the selected row of the deepest open list.
func (m Model) activeRow() int {
	if len(m.menu.sel) == 0 {
		return -1
	}
	return m.menu.sel[len(m.menu.sel)-1]
}

// selected is the row the selection is on, if it is on one.
func (m Model) selectedItem() (menuItem, bool) {
	items, row := m.activeItems(), m.activeRow()
	if row < 0 || row >= len(items) {
		return menuItem{}, false
	}
	return items[row], true
}

// selectable reports whether a row can be the selection: a real row that applies.
func (m Model) selectable(it menuItem) bool { return !it.Sep && m.reasonFor(it) == "" }

// firstEnabled is the index of the first row that can be selected, 0 for none.
func (m Model) firstEnabled(items []menuItem) int {
	for i, it := range items {
		if m.selectable(it) {
			return i
		}
	}
	return 0
}

// openMenu opens the menu at index i with its first enabled row selected.
func (m Model) openMenu(i int) Model {
	m.recent, m.bmRows = m.recentPlaces(), m.bookmarkRows()
	ms := m.menuList()
	if i < 0 || i >= len(ms) {
		return m
	}
	m.lib = m.snapLibrary()
	m.menu = menuState{up: true, cur: i, sel: []int{m.firstEnabled(ms[i].Items)}}
	m.status = ""
	return m
}

// menuName is the name of the open menu.
func (m Model) menuName() string {
	ms := m.menuList()
	if !m.menu.up || m.menu.cur >= len(ms) {
		return ""
	}
	return ms[m.menu.cur].Name
}

// moveRow moves the selection by dir (1 or -1), wrapping and skipping rows that
// cannot be selected.
func (m Model) moveRow(dir int) Model {
	items := m.activeItems()
	if len(items) == 0 {
		return m
	}
	row := m.activeRow()
	for n := 0; n < len(items); n++ {
		row = ((row+dir)%len(items) + len(items)) % len(items)
		if m.selectable(items[row]) {
			break
		}
	}
	m.menu = m.menu.withRow(row)
	return m
}

// edgeRow selects the first (end false) or last (end true) row that can be.
func (m Model) edgeRow(end bool) Model {
	items := m.activeItems()
	pick := -1
	for i, it := range items {
		if m.selectable(it) {
			pick = i
			if !end {
				break
			}
		}
	}
	if pick < 0 {
		return m
	}
	m.menu = m.menu.withRow(pick)
	return m
}

// otherMenu moves to the next (1) or previous (-1) menu, closing a submenu.
func (m Model) otherMenu(dir int) Model {
	n := len(m.menuList())
	if n == 0 {
		return m
	}
	return m.openMenu(((m.menu.cur+dir)%n + n) % n)
}

// openSub opens the submenu of the selected row.
func (m Model) openSub() Model {
	it, ok := m.selectedItem()
	if !ok || len(it.Sub) == 0 {
		return m
	}
	m.menu.sel = append(slices.Clone(m.menu.sel), m.firstEnabled(it.Sub))
	return m
}

// runItem runs a row: the menu closes first, then the row's own action or the
// key it shows is pressed, so the menu and the key cannot differ.
func (m Model) runItem(it menuItem) (tea.Model, tea.Cmd) {
	m.menu = menuState{}
	if m.sourceOpen() && !it.KeepsSource {
		m.info = infoState{} // the row acts on the page
	}
	if it.Run != nil {
		return it.Run(m)
	}
	if it.Key == "" {
		return m, nil
	}
	r := []rune(it.Key)[0]
	return m.key(tea.KeyPressMsg{Code: r, Text: it.Key})
}

// chooseRow acts on the selected row: it opens a submenu, says why a greyed row
// does nothing, or runs the row.
func (m Model) chooseRow(it menuItem) (tea.Model, tea.Cmd) {
	switch {
	case it.Sep:
		return m, nil
	case len(it.Sub) > 0:
		if r := m.reasonFor(it); r != "" {
			m.status = r
			return m, nil
		}
		return m.openSub(), nil
	}
	if r := m.reasonFor(it); r != "" {
		m.status = r
		return m, nil
	}
	return m.runItem(it)
}

// menuKey handles a key while the menu is open. It takes every key: nothing
// reaches the page.
func (m Model) menuKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	m.status = ""
	switch {
	case s == "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case s == "esc":
		if m.menu.subUp() {
			m.menu = m.menu.closeSub()
			return m, nil
		}
		m.menu = menuState{}
		return m, nil
	case strings.HasPrefix(s, "alt+") && len([]rune(s)) == 5:
		for i, md := range m.menuList() {
			if unicode.ToLower(md.Mnemonic) == unicode.ToLower([]rune(s)[4]) {
				return m.openMenu(i), nil
			}
		}
		return m, nil
	case s == "q" && m.menu.subUp():
		m.menu = m.menu.closeSub()
		return m, nil
	case s == "q" && m.menuName() != "File": // in File q is the letter of Quit
		m.menu = menuState{}
		return m, nil
	case s == "?":
		return m.openInfo(infoKeys), nil
	case s == "tab":
		return m.otherMenu(1), nil
	case s == "shift+tab":
		return m.otherMenu(-1), nil
	case s == "right":
		if it, ok := m.selectedItem(); ok && len(it.Sub) > 0 && m.reasonFor(it) == "" {
			return m.openSub(), nil
		}
		if m.menu.subUp() {
			return m, nil
		}
		return m.otherMenu(1), nil
	case s == "left":
		if m.menu.subUp() {
			m.menu = m.menu.closeSub()
			return m, nil
		}
		return m.otherMenu(-1), nil
	case s == "down":
		return m.moveRow(1), nil
	case s == "up":
		return m.moveRow(-1), nil
	case s == "home":
		return m.edgeRow(false), nil
	case s == "end":
		return m.edgeRow(true), nil
	case s == "enter":
		if it, ok := m.selectedItem(); ok {
			return m.chooseRow(it)
		}
	case msg.Text != "" && len([]rune(msg.Text)) == 1:
		want := unicode.ToLower([]rune(msg.Text)[0])
		for i, it := range m.activeItems() {
			if !it.Sep && unicode.ToLower(it.Mnemonic) == want {
				m.menu = m.menu.withRow(i) // so a submenu opens from the row the letter names
				return m.chooseRow(it)
			}
		}
	}
	return m, nil
}

// altMenu opens the menu whose Alt letter s names ("alt+f"), if there is one.
func (m Model) altMenu(s string) (Model, bool) {
	if !strings.HasPrefix(s, "alt+") || len([]rune(s)) != 5 {
		return m, false
	}
	for i, md := range m.menuList() {
		if unicode.ToLower(md.Mnemonic) == unicode.ToLower([]rune(s)[4]) {
			return m.openMenu(i), true
		}
	}
	return m, false
}

// ---- drawing ----

const (
	reverse   = "\x1b[7m"
	dim       = "\x1b[2m"
	underline = "\x1b[4m"
	reset     = "\x1b[0m"
)

// barLine is the title line while the menu is open: the menus, the open one in
// brackets. In a window too narrow for all of them it starts late enough to show
// the open one, with … where menus are left out.
func (m Model) barLine() string {
	var names []string
	for i, md := range m.menuList() {
		if i == m.menu.cur {
			names = append(names, "["+md.Name+"]")
		} else {
			names = append(names, " "+md.Name+" ")
		}
	}
	from := 0
	line := func() string {
		s := strings.Join(names[from:], " ")
		if from > 0 {
			s = "…" + s
		}
		return s
	}
	// the open menu ends within the width, with room for the … that follows it
	through := func() int {
		n := len([]rune(strings.Join(names[from:m.menu.cur+1], " ")))
		if from > 0 {
			n++
		}
		if m.menu.cur < len(names)-1 {
			n++
		}
		return n
	}
	for from < m.menu.cur && m.w > 0 && through() > m.w {
		from++
	}
	return strings.TrimRight(line(), " ")
}

// styledRow is a row as plain text and as the same text with the terminal's
// styles: the active row reversed, a greyed row dimmed, the mnemonic underlined.
type styledRow struct{ plain, styled string }

// rows lays out a list of items: marker, label, key, reason. mark is the marker
// of the row at sel. Labels are cut to keep the keys and ▸ inside the window.
func (m Model) rows(items []menuItem, sel int, mark string) []styledRow {
	lw, kw := 0, 0
	keyOf := func(it menuItem) string {
		if len(it.Sub) > 0 {
			return "▸"
		}
		return it.Key
	}
	for _, it := range items {
		if it.Sep {
			continue
		}
		if n := lipgloss.Width(it.Label); n > lw {
			lw = n
		}
		if n := len([]rune(keyOf(it))); n > kw {
			kw = n
		}
	}
	if m.w > 0 {
		lw = min(lw, max(m.w-kw-4, 8))
	}
	var out []styledRow
	for i, it := range items {
		if it.Sep {
			l := "  " + strings.Repeat("─", lw+kw+2)
			out = append(out, styledRow{l, l})
			continue
		}
		prefix := "  "
		if i == sel {
			prefix = mark + " "
		}
		reason := m.reasonFor(it)
		tail := "  " + pad(keyOf(it), kw)
		if reason != "" {
			tail += "  " + reason
		}
		label := pad(xansi.Truncate(it.Label, lw, "…"), lw)
		plain := strings.TrimRight(prefix+label+tail, " ")
		if at := strings.IndexRune(strings.ToLower(label), unicode.ToLower(it.Mnemonic)); at >= 0 && it.Mnemonic != 0 {
			rs := []rune(label)
			label = string(rs[:at]) + underline + string(rs[at]) + reset + string(rs[at+1:])
			if i == sel || reason != "" {
				label = string(rs[:at]) + underline + string(rs[at]) + "\x1b[24m" + string(rs[at+1:])
			}
		}
		styled := strings.TrimRight(prefix+label+tail, " ")
		switch {
		case reason != "":
			styled = dim + styled + reset
		case i == sel:
			styled = reverse + styled + reset
		}
		out = append(out, styledRow{plain, styled})
	}
	return out
}

// scroll is the rows of a list that show in a window of room rows, with the
// selected one near the middle, and the index of the first. The rows cut off
// above and below are said on the line they take.
func scroll(rows []styledRow, sel, room int) ([]styledRow, int) {
	if len(rows) <= room {
		return rows, 0
	}
	off := min(max(sel-room/2, 0), len(rows)-room)
	out := slices.Clone(rows[off : off+room])
	more := func(at int, arrow string, n int) {
		l := fmt.Sprintf("  %s %d more", arrow, n)
		out[at] = styledRow{l, l}
	}
	if off > 0 {
		more(0, "↑", off+1)
	}
	if below := len(rows) - off - room; below > 0 {
		more(room-1, "↓", below+1)
	}
	return out, off
}

// dropdown is the lines of the open menu, its submenus beside it, each at most
// width cells, and under them a line across the window: the page shows below,
// and its lines must not read as rows. A line that would be cut is returned
// plain, so a style is never cut in half.
func (m Model) dropdown(width int) []string {
	lv := m.levels()
	if !m.menu.up || len(lv) == 0 {
		return nil
	}
	// the rows there is room for: the window less the bar, the footer and the
	// closing line, and never so few that the selection has no row of its own
	room := max(m.h-3, 3)
	var canvas []styledRow
	top, start, prevW := 0, 0, 0
	for k, items := range lv {
		mark := "»"
		if k == len(lv)-1 {
			mark = "›"
		}
		rows, off := scroll(m.rows(items, m.menu.sel[k], mark), m.menu.sel[k], room)
		w := 0
		for _, r := range rows {
			w = max(w, lipgloss.Width(r.plain))
		}
		if k > 0 {
			// beside the parent when there is room, else over its right end, as
			// graphical menus do, so a submenu's rows are never cut off
			next := start + prevW + 2
			if next+w > width {
				next = max(width-w, start+4*min(k, 3))
			}
			start = next
			top = max(0, min(top, room-len(rows)))
		}
		for i, r := range rows {
			at := top + i
			for len(canvas) <= at {
				canvas = append(canvas, styledRow{})
			}
			if k == 0 {
				canvas[at] = r
				continue
			}
			plain, styled := canvas[at].plain, canvas[at].styled
			if lipgloss.Width(plain) > start-1 {
				plain = xansi.Truncate(plain, start-1, "")
				styled = plain // a cut row is shown plain, so no style is cut in half
			}
			gap := strings.Repeat(" ", max(start-lipgloss.Width(plain), 0))
			canvas[at] = styledRow{plain + gap + r.plain, styled + gap + r.styled}
		}
		top, prevW = top+m.menu.sel[k]-off, w // the next level opens beside the selected row
	}
	out := make([]string, 0, len(canvas)+1)
	for _, r := range canvas {
		if lipgloss.Width(r.plain) > width {
			out = append(out, xansi.Truncate(r.plain, width, "…")) // cut without trimming: the leading spaces place a submenu
			continue
		}
		out = append(out, r.styled)
	}
	return append(out, strings.Repeat("─", max(width, 0)))
}

func pad(s string, n int) string {
	if d := n - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// overlay lays the dropdown over the first lines of the page's view.
func overlay(view string, drop []string, width int) string {
	ls := strings.Split(view, "\n")
	for i, d := range drop {
		if i >= len(ls) {
			break
		}
		ls[i] = d
	}
	return strings.Join(ls, "\n")
}

// menuFooter says what the keys do while the menu is open.
func (m Model) menuFooter() string {
	switch {
	case m.menu.subUp():
		return "Up/Down select  Enter run  Left or q back  Esc close"
	case m.menuName() == "File":
		return "Up/Down select  Tab menu  Enter run  q quit  Esc close"
	}
	return "Up/Down select  Tab menu  Enter run  q or Esc close"
}
