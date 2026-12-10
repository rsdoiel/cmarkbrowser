package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
)

// footerLeft is the left end of the footer in every ordinary state (DR-0006 item
// 7, DR-0009 item 13): how to reach the menu and the help, and what q does,
// which a clipped footer never loses.
func (m Model) footerLeft() string {
	does := "quit"
	if m.qGoesBack() {
		does = "back"
	}
	return `menu ":"  help "?"  ` + does + ` "q"`
}

// qGoesBack reports whether q leaves this page for the one before it rather than
// quitting: on the bookmarks and history pages, when there is one.
func (m Model) qGoesBack() bool {
	return m.idx > 0 && (m.showsFile(m.bookmarksFile()) || m.histPath != "" && m.showsFile(m.histPath))
}

/** keyHelpRow is a key, or a group of keys, that does something outside the menus.
 *
 * Fields:
 *   Keys     (string)   — how the keys are named in the help
 *   Does     (string)   — what they do
 *   Literals ([]string) — the key names the key handler compares against, so a test can
 *                         tell that every key it handles is in a menu or here
 *
 * Example:
 *   r := keyHelpRow{Keys: "Enter", Does: "follow the focused link", Literals: []string{"enter"}}
 */
type keyHelpRow struct {
	Keys     string
	Does     string
	Literals []string
}

// keyHelp is every key that is not a menu item. The help and a test that reads
// the key handler's source both use it.
var keyHelp = []keyHelpRow{
	{"Tab, Shift+Tab", "move the focus from link to link (between menus while a menu is open)", []string{"tab", "shift+tab"}},
	{"Enter", "follow the focused link", []string{"enter"}},
	{"1 to 9, then Enter", "follow a link by its number; Backspace edits the number", []string{"backspace"}},
	{"Esc", "undo one thing: a typed number, a page load, the focus, the search matches, or a download or build; close a menu or a view", []string{"esc"}},
	{"Left, Right", "go back and forward in history, as b and f do", []string{"left", "right"}},
	{"Up, Down, PgUp, PgDn, Space", "scroll the page", nil},
	{": or Alt+letter", "open the menu bar (Alt+F, E, V, H, B, S or P opens that menu)", []string{":"}},
	{"Ctrl+C", "quit from anywhere", []string{"ctrl+c"}},
}

// infoKind names the views that replace the page: help, About and License.
const (
	infoKeys    = "keys"
	infoAbout   = "about"
	infoLicense = "license"
	infoLibrary = "library"
	infoSync    = "sync"
	infoSource  = "source"
	infoBmEdit  = "bookmark changes"
)

// infoOpen reports whether the help, About or License is showing.
func (m Model) infoOpen() bool { return m.info.up }

// infoState is the open view: which, and its scrolling text.
type infoState struct {
	up    bool
	kind  string
	title string
	vp    viewport.Model
}

// helpMarkdown is the help: every menu and its items with their keys, then the
// keys outside the menus. It is made from the same table the menu bar draws.
func (m Model) helpMarkdown() string {
	var b strings.Builder
	b.WriteString("# cmarkbrowser keys\n\n")
	b.WriteString("Press `:` for the menus, `?` for this help, `Esc` to close either. `q` closes a menu or a view, goes back from the bookmarks and history pages, and else quits.\n")
	menus := m.menus
	if menus == nil {
		menus = defaultMenus() // the table, not the places Open Recent holds today
	}
	for _, md := range menus {
		fmt.Fprintf(&b, "\n## %s  (Alt+%s)\n\n", md.Name, strings.ToUpper(string(md.Mnemonic)))
		for _, it := range md.Items {
			switch {
			case it.Sep:
			case len(it.Sub) > 0:
				fmt.Fprintf(&b, "- **%s**\n", it.Label)
				for _, s := range it.Sub {
					if !s.Sep {
						fmt.Fprintf(&b, "  - %s  %s\n", s.Label, keyOrNothing(s.Key))
					}
				}
			default:
				fmt.Fprintf(&b, "- **%s**  %s\n", it.Label, keyOrNothing(it.Key))
			}
		}
	}
	b.WriteString("\n## Elsewhere\n\n")
	for _, kh := range keyHelp {
		fmt.Fprintf(&b, "- `%s`: %s\n", kh.Keys, kh.Does)
	}
	return b.String()
}

func keyOrNothing(k string) string {
	if k == "" {
		return ""
	}
	return "`" + k + "`"
}

// infoText is the text of a view, ready to show at the current width.
func (m Model) infoText(kind string) (title, text string) {
	switch kind {
	case infoSource:
		return "Source: " + shown(m.view.Page.URL), visible(m.view.Page.Raw)
	case infoBmEdit:
		return "Edit Bookmarks", wrapText(m.review.text, m.w)
	case infoSync:
		return "Sync Bookmarks with BonBon", m.syncText()
	case infoLibrary:
		return "Index sets", m.renderInfo("library:contents", m.libraryMarkdown())
	case infoLicense:
		return "License", cmarkbrowser.LicenseText
	case infoAbout:
		return "About cmarkbrowser", m.renderInfo("about:cmarkbrowser", cmarkbrowser.AboutText)
	}
	return "Help: keys", m.renderInfo("help:keys", m.helpMarkdown())
}

// renderInfo renders Markdown the way a page is, with no links to follow.
func (m Model) renderInfo(addr, src string) string {
	v, err := browse.OpenMarkdown(context.Background(), addr, src, m.r, m.width())
	if err != nil {
		return src
	}
	return v.Display(0)
}

// openInfo shows the help, About or License in place of the page, closing a menu.
// It does not touch the history.
func (m Model) openInfo(kind string) Model {
	title, text := m.infoText(kind)
	vp := viewport.New(viewport.WithWidth(m.w), viewport.WithHeight(max(m.h-2, 1)))
	vp.SoftWrap = kind == infoSource // source lines are as long as they were written
	vp.SetContent(text)
	m.info = infoState{up: true, kind: kind, title: title, vp: vp}
	m.menu = menuState{}
	m.status = ""
	return m
}

// reflowInfo draws the open view again after a resize, at the same place.
func (m Model) reflowInfo() Model {
	off := m.info.vp.YOffset()
	m = m.openInfo(m.info.kind)
	m.info.vp.SetYOffset(off)
	return m
}

// infoKey handles a key while the help, About or License is showing: Esc and q
// close it, ctrl+c quits, the scroll keys scroll it, and nothing reaches
// the page.
func (m Model) infoKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.info.kind == infoBmEdit && m.review != nil {
		if next, cmd, ok := m.reviewKey(msg.String()); ok {
			return next, cmd
		}
	}
	if m.info.kind == infoSync && m.bs != nil {
		if next, cmd, ok := m.syncKey(msg.String()); ok {
			return next, cmd
		}
	}
	if s := msg.String(); m.info.kind == infoSource {
		// the menus open over the source, so View Source can be run again
		if s == ":" {
			return m.openMenu(0), nil
		}
		if nm, ok := m.altMenu(s); ok {
			return nm, nil
		}
	}
	switch s := msg.String(); s {
	case "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case "esc", "q":
		m.info = infoState{}
	case "home":
		m.info.vp.GotoTop()
	case "end":
		m.info.vp.GotoBottom()
	case "?", ":", "enter", "tab", "shift+tab", "backspace":
	default:
		if strings.HasPrefix(s, "alt+") {
			return m, nil
		}
		var cmd tea.Cmd
		m.info.vp, cmd = m.info.vp.Update(msg)
		return m, cmd
	}
	return m, nil
}
