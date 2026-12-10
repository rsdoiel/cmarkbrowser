package ui

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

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
 *   Sub      ([]menuItem) — the rows of a submenu this row opens; a submenu has none of its own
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
				if isFileAddr(m.view.Page.URL) {
					return "a local file is not bookmarked"
				}
				return ""
			}},
			{Label: "Show Bookmarks", Mnemonic: 's', Key: "B"},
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

// menuState is where the open menu is: which menu, which row, and the row of
// the submenu when one is open.
type menuState struct {
	up     bool
	cur    int
	row    int
	subUp  bool
	subRow int
	subOf  int // the row the submenu belongs to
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

// activeItems are the rows the selection is in: the submenu's when one is open.
func (m Model) activeItems() []menuItem {
	ms := m.menuList()
	if m.menu.cur < 0 || m.menu.cur >= len(ms) {
		return nil
	}
	items := ms[m.menu.cur].Items
	if m.menu.subUp {
		return items[m.menu.subOf].Sub
	}
	return items
}

func (m Model) activeRow() *int {
	if m.menu.subUp {
		return &m.menu.subRow
	}
	return &m.menu.row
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
	m.recent = m.recentPlaces()
	ms := m.menuList()
	if i < 0 || i >= len(ms) {
		return m
	}
	m.menu = menuState{up: true, cur: i}
	m.lib = m.snapLibrary()
	m.menu.row = m.firstEnabled(ms[i].Items)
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
		*row = ((*row+dir)%len(items) + len(items)) % len(items)
		if m.selectable(items[*row]) {
			break
		}
	}
	if m.menu.subUp {
		m.menu.subRow = *row
	} else {
		m.menu.row = *row
	}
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
	if m.menu.subUp {
		m.menu.subRow = pick
	} else {
		m.menu.row = pick
	}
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
	items := m.activeItems()
	if m.menu.subUp || m.menu.row >= len(items) || len(items[m.menu.row].Sub) == 0 {
		return m
	}
	sub := items[m.menu.row].Sub
	m.menu.subUp, m.menu.subOf = true, m.menu.row
	m.menu.subRow = m.firstEnabled(sub)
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
		if m.menu.subUp {
			m.menu.subUp = false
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
	case s == "q" && m.menu.subUp:
		m.menu.subUp = false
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
		if !m.menu.subUp && m.menu.row < len(m.activeItems()) && len(m.activeItems()[m.menu.row].Sub) > 0 && m.reasonFor(m.activeItems()[m.menu.row]) == "" {
			return m.openSub(), nil
		}
		if m.menu.subUp {
			return m, nil
		}
		return m.otherMenu(1), nil
	case s == "left":
		if m.menu.subUp {
			m.menu.subUp = false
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
		items := m.activeItems()
		row := *m.activeRow()
		if row < 0 || row >= len(items) {
			return m, nil
		}
		return m.chooseRow(items[row])
	case msg.Text != "" && len([]rune(msg.Text)) == 1:
		want := unicode.ToLower([]rune(msg.Text)[0])
		for i, it := range m.activeItems() {
			if !it.Sep && unicode.ToLower(it.Mnemonic) == want {
				if m.menu.subUp { // the selection goes to the row the letter names, so a submenu opens from it
					m.menu.subRow = i
				} else {
					m.menu.row = i
				}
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
// of the row at sel.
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
		if n := len([]rune(it.Label)); n > lw {
			lw = n
		}
		if n := len([]rune(keyOf(it))); n > kw {
			kw = n
		}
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
		plain := strings.TrimRight(prefix+pad(it.Label, lw)+tail, " ")
		label := pad(it.Label, lw)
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

// dropdown is the lines of the open menu, and its submenu beside it, each at
// most width runes, and under them a line across the window: the page shows
// below, and its lines must not read as rows. A line that would be cut is
// returned plain, so a style is never cut in half.
func (m Model) dropdown(width int) []string {
	ms := m.menuList()
	if !m.menu.up || m.menu.cur >= len(ms) {
		return nil
	}
	items := ms[m.menu.cur].Items
	mark := "›"
	if m.menu.subUp {
		mark = "»"
	}
	left := m.rows(items, m.menu.row, mark)
	var sub []styledRow
	if m.menu.subUp {
		sub = m.rows(items[m.menu.subOf].Sub, m.menu.subRow, "›")
	}
	lw := 0
	for _, l := range left {
		if n := len([]rune(l.plain)); n > lw {
			lw = n
		}
	}
	var out []string
	sw := 0
	for _, r := range sub {
		if n := len([]rune(r.plain)); n > sw {
			sw = n
		}
	}
	// where the submenu starts: beside the parent when there is room, else over its right
	// end, as graphical menus do, so the submenu's rows are never cut off
	start := lw + 2
	if start+sw > width {
		start = max(width-sw, 12)
	}
	emit := func(l styledRow, r *styledRow) {
		plain, styled := l.plain, l.styled
		if r != nil {
			if len([]rune(plain)) > start-1 {
				plain = string([]rune(plain)[:start-1])
				styled = plain // a cut row is shown plain, so no style is cut in half
			}
			gap := strings.Repeat(" ", start-len([]rune(plain)))
			plain, styled = plain+gap+r.plain, styled+gap+r.styled
		}
		if r := []rune(plain); len(r) > width {
			out = append(out, string(r[:width-1])+"…") // cut without trimming: the leading spaces place a submenu
			return
		}
		out = append(out, styled)
	}
	for i, l := range left {
		if m.menu.subUp && i >= m.menu.subOf && i-m.menu.subOf < len(sub) {
			emit(l, &sub[i-m.menu.subOf])
			continue
		}
		emit(l, nil)
	}
	for j := len(left) - m.menu.subOf; m.menu.subUp && j < len(sub); j++ {
		if j >= 0 {
			emit(styledRow{"", ""}, &sub[j])
		}
	}
	return append(out, strings.Repeat("─", max(width, 0)))
}

func pad(s string, n int) string {
	if d := n - len([]rune(s)); d > 0 {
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
	case m.menu.subUp:
		return "Up/Down select  Enter run  Left or q back  Esc close"
	case m.menuName() == "File":
		return "Up/Down select  Tab menu  Enter run  q quit  Esc close"
	}
	return "Up/Down select  Tab menu  Enter run  q or Esc close"
}
