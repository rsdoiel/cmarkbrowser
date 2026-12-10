package ui

import (
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
)

// The bookmarks on the Bookmarks menu (cmarkbrowser DR-0009 items 7, 15 and
// 19): every one of them, in the order of the file, a nested list as a submenu.

// bmFolder is a list of bookmarks being gathered: its rows in file order, and
// where each folder among them is.
type bmFolder struct {
	rows    []*bmRow
	folders map[string]*bmFolder
}

// bmRow is a bookmark, or a folder when sub is set.
type bmRow struct {
	title, address string
	sub            *bmFolder
}

// bookmarkRows reads the bookmarks file as menu rows; nil when there is none.
func (m Model) bookmarkRows() []menuItem {
	src, err := os.ReadFile(m.bookmarksFile())
	if err != nil {
		return nil
	}
	top := &bmFolder{}
	for _, b := range bookmarks.Parse(src).Bookmarks() {
		at := top
		for _, name := range b.Folder {
			next := at.folders[name]
			if next == nil {
				next = &bmFolder{}
				if at.folders == nil {
					at.folders = map[string]*bmFolder{}
				}
				at.folders[name] = next
				at.rows = append(at.rows, &bmRow{title: name, sub: next})
			}
			at = next
		}
		at.rows = append(at.rows, &bmRow{title: b.Title, address: b.Address})
	}
	// a title is cut so that its row, with number, ▸ and margins, fits the window
	return top.items(min(48, max(m.w-12, 8)))
}

// items are the rows of a list: the first ten run by 1 to 9 and 0, and the rest
// by Up and Down.
func (f *bmFolder) items(width int) []menuItem {
	var out []menuItem
	for i, r := range f.rows {
		it := menuItem{Label: "   "}
		if i < 10 {
			n := strconv.Itoa((i + 1) % 10)
			it.Label, it.Mnemonic = n+"  ", rune(n[0])
		}
		it.Label += xansi.Truncate(safe.Line(r.title), width, "…")
		if r.sub != nil {
			it.Sub = r.sub.items(width)
		} else {
			addr := r.address
			it.Run = func(m Model) (tea.Model, tea.Cmd) {
				m.busy, m.status = true, "loading "+strings.TrimSpace(safe.Line(addr))
				return m, m.load(addr, -1, "bookmark")
			}
		}
		out = append(out, it)
	}
	return out
}
