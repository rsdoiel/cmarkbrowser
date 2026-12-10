package ui

import (
	"errors"
	"os"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
)

// The dialog for one bookmark (cmarkbrowser DR-0009 items 9 and 16): its label
// and its address, for the link focused on the bookmarks page.

// field is one line of text and where the cursor is in it.
type field struct {
	text []rune
	at   int
}

type dlgState struct {
	up     bool
	file   string
	was    []byte // the bookmarks file as the dialog read it
	index  int    // of the bookmark, as Document.Bookmarks counts
	fields [2]field
	start  [2]string
	cur    int // the field being typed in
}

// focused is the bookmark the focused link of the bookmarks page stands for.
func (m Model) focused() (src []byte, mark bookmarks.Bookmark, index int, reason string) {
	if !m.showsFile(m.bookmarksFile()) {
		return nil, mark, 0, "show your bookmarks first (B)"
	}
	if m.focus == 0 {
		return nil, mark, 0, "focus a bookmark with Tab first"
	}
	src, err := os.ReadFile(m.bookmarksFile())
	if err != nil {
		return nil, mark, 0, "no bookmarks file"
	}
	address := func(s string) string {
		if a, err := bookmarks.Normalize(s); err == nil {
			return a
		}
		return s
	}
	want := ""
	for _, l := range m.view.Links {
		if l.N == m.focus {
			want = address(l.URL)
		}
	}
	marks := bookmarks.Parse(src).Bookmarks()
	var same []int
	for i, b := range marks {
		if address(b.Address) == want {
			same = append(same, i)
		}
	}
	// of several copies, the link's place among the page's links to that
	// address says which
	nth, links := 0, 0
	for _, l := range m.view.Links {
		if address(l.URL) != want {
			continue
		}
		if l.N < m.focus {
			nth++
		}
		links++
	}
	switch {
	case len(same) == 0:
		return nil, mark, 0, "that link is not a bookmark"
	case len(same) > 1 && len(same) != links:
		return nil, mark, 0, "cannot tell which bookmark that is; use Edit Bookmarks"
	case len(same) == 1:
		nth = 0
	}
	return src, marks[same[nth]], same[nth], ""
}

func (m Model) thisBookmarkReason() string {
	_, _, _, reason := m.focused()
	return reason
}

// openDialog starts editing the focused bookmark.
func (m Model) openDialog() Model {
	src, mark, index, reason := m.focused()
	if reason != "" {
		m.status = reason
		return m
	}
	d := dlgState{up: true, file: m.bookmarksFile(), was: src, index: index}
	for i, s := range []string{mark.Title, mark.Address} {
		r := []rune(oneLine(s))
		d.fields[i], d.start[i] = field{r, len(r)}, string(r)
	}
	m.dlg, m.status = d, ""
	return m
}

// oneLine is s without control characters.
func oneLine(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			return -1
		}
		return r
	}, s)
}

func (f field) insert(s string) field {
	r := []rune(oneLine(s))
	f.text = slices.Insert(slices.Clone(f.text), f.at, r...)
	f.at += len(r)
	return f
}

// dialogKey handles a key while the dialog is open. Every key goes to it.
func (m Model) dialogKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	d := m.dlg
	f := d.fields[d.cur]
	m.status = ""
	switch s := msg.String(); s {
	case "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case "esc":
		m.dlg = dlgState{}
		return m, nil
	case "enter":
		return m.saveDialog()
	case "tab", "shift+tab", "up", "down":
		d.cur = 1 - d.cur
		m.dlg = d
		return m, nil
	case "left":
		f.at = max(f.at-1, 0)
	case "right":
		f.at = min(f.at+1, len(f.text))
	case "home", "ctrl+a":
		f.at = 0
	case "end", "ctrl+e":
		f.at = len(f.text)
	case "backspace":
		if f.at > 0 {
			f.text = slices.Delete(slices.Clone(f.text), f.at-1, f.at)
			f.at--
		}
	case "delete":
		if f.at < len(f.text) {
			f.text = slices.Delete(slices.Clone(f.text), f.at, f.at+1)
		}
	case "ctrl+u":
		f = field{}
	default:
		if msg.Text != "" {
			f = f.insert(msg.Text)
		}
	}
	d.fields[d.cur] = f
	m.dlg = d
	return m, nil
}

// dialogPaste adds pasted text to the field: a line break is a space in a label
// and nothing in an address, which may have been wrapped.
func (m Model) dialogPaste(text string) Model {
	text = strings.Trim(text, "\r\n\t  ")
	if m.dlg.cur == 0 {
		text = breaks.Replace(text)
	}
	m.dlg.fields[m.dlg.cur] = m.dlg.fields[m.dlg.cur].insert(text)
	m.log.Event("paste", "n", len([]rune(text)))
	return m
}

// saveDialog writes the bookmark's line, unless nothing changed or the file did.
// An address that cannot be bookmarked leaves the dialog open.
func (m Model) saveDialog() (tea.Model, tea.Cmd) {
	d := m.dlg
	title, address := string(d.fields[0].text), strings.TrimSpace(string(d.fields[1].text))
	c := bookmarks.Changes{}
	if title != d.start[0] {
		// a label that only repeated the address follows it
		if title != d.start[1] || address == d.start[1] {
			c.Retitle = map[int]string{d.index: title}
		}
	} else if d.start[0] == d.start[1] && address != d.start[1] {
		c.Retitle = map[int]string{d.index: ""}
	}
	if address != d.start[1] {
		c.Readdress = map[int]string{d.index: address}
	}
	if c.Retitle == nil && c.Readdress == nil {
		m.dlg, m.status = dlgState{}, "no changes to the bookmark"
		return m, nil
	}
	if changedSince(d.file, d.was) {
		m.dlg, m.status = dlgState{}, "not saved: the bookmarks file changed meanwhile"
		return m, nil
	}
	out, err := bookmarks.Parse(d.was).Apply(c)
	if errors.Is(err, bookmarks.ErrNotWeb) {
		m.status = "not saved: " + err.Error()
		return m, nil
	}
	if err == nil {
		err = writeByRename(d.file, string(out))
	}
	m.log.Event("bookmarks.save", "file", d.file, "ok", err == nil, "err", err)
	m.dlg = dlgState{}
	if err != nil {
		m.status = "not saved: " + err.Error()
		return m, nil
	}
	return m.bookmarksSaved(d.file, "bookmark saved", "bookmark-saved")
}

// dialogBox is the lines of the dialog, laid over the top of the page.
func (m Model) dialogBox() []string {
	w := max(m.w, 12)
	out := []string{"Edit bookmark"}
	for i, name := range []string{"Label  ", "URL    "} {
		f := m.dlg.fields[i]
		mark := "  "
		if i == m.dlg.cur {
			mark = "› "
		}
		out = append(out, mark+name+window(f, i == m.dlg.cur, w-len(mark)-len(name)))
	}
	return append(out, strings.Repeat("─", max(m.w, 0)))
}

// window is the part of a field that fits width cells, the cursor in sight.
func window(f field, cursor bool, width int) string {
	before, after := safe.Line(string(f.text[:f.at])), safe.Line(string(f.text[f.at:]))
	if !cursor {
		return xansi.Truncate(before+after, width, "…")
	}
	room := max(width-1, 1) // the cursor
	// text before the cursor takes what it needs, less a third kept for after it
	keep := max(room-min(xansi.StringWidth(after), room/3), 1)
	if n := xansi.StringWidth(before); n > keep {
		before = xansi.TruncateLeft(before, n-keep+1, "…")
	}
	return before + "▏" + xansi.Truncate(after, max(room-xansi.StringWidth(before), 0), "…")
}
