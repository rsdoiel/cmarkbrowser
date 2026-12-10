package ui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

// The View menu (cmarkbrowser DR-0009 item 11): Reload and View Source.

// reload fetches the page shown again, into the same history entry. The load
// keeps the scroll position, and a failure keeps the page.
func (m Model) reload() (tea.Model, tea.Cmd) {
	if m.view == nil {
		return m, nil
	}
	addr := m.view.Page.URL
	m.busy, m.status = true, "reloading "+shown(addr)
	return m, m.load(addr, m.idx, "reload")
}

func (m Model) reloadReason() string {
	switch {
	case m.view == nil:
		return "no page"
	case m.busy:
		return "a page is loading"
	}
	return ""
}

func (m Model) sourceReason() string {
	switch {
	case m.view == nil:
		return "no page"
	case m.view.Page.Reader:
		return "a reader view has no Markdown source"
	case m.view.Page.Raw == "":
		return "no source to show"
	}
	return ""
}

// sourceOpen reports whether the page's source is showing in place of it.
func (m Model) sourceOpen() bool { return m.info.up && m.info.kind == infoSource }

// toggleSource shows the page's Markdown, front matter included, in place of
// the page, or the page again. It is not recorded in history.
func (m Model) toggleSource() (tea.Model, tea.Cmd) {
	if m.sourceOpen() {
		m.info = infoState{}
		return m, nil
	}
	m.log.Event("source", "url", m.view.Page.URL)
	return m.openInfo(infoSource), nil
}

// visible makes source text safe for a terminal and keeps it readable: a
// control character is written as ^X, and an invisible format character, such
// as one that reverses the direction of text, as its code point.
func visible(s string) string {
	var b strings.Builder
	for _, r := range strings.ReplaceAll(s, "\r\n", "\n") {
		switch {
		case r == '\n':
			b.WriteRune(r)
		case r == '\t':
			b.WriteString("    ")
		case r < 0x20 || r == 0x7f:
			b.WriteString("^" + string(r^0x40))
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029':
			fmt.Fprintf(&b, "<U+%04X>", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
