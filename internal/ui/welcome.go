package ui

import (
	_ "embed"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
)

// The page of a first start (cmarkbrowser DR-0009 item 14). It is built into
// the program, nothing is asked of any site to show it, and it is not written to
// the history file.

//go:embed welcome.md
var welcomeText string

// welcomeAddr is the welcome page's address in the session history.
const welcomeAddr = "welcome:"

// noWelcomeEdit is why the welcome page is not edited.
const noWelcomeEdit = "the welcome page is built in; Save As keeps a copy"

/** WithWelcome makes m start on the welcome page in place of its start
 * address.
 *
 * Returns:
 *   Model — the same browser, starting from the welcome page
 *
 * Example:
 *   m := ui.New("", r).WithWelcome()
 */
func (m Model) WithWelcome() Model {
	m.start = welcomeAddr
	return m
}

// isWelcome reports whether the page on screen is the welcome page.
func (m Model) isWelcome() bool { return m.view != nil && m.view.Page.URL == welcomeAddr }

// welcomePage builds the welcome page, as history index idx or a new entry.
func (m Model) welcomePage(idx int) tea.Cmd {
	r, width, log := m.r, m.width(), m.log
	return func() tea.Msg {
		t0 := time.Now()
		v, err := browse.OpenMarkdown(contextWith(log), welcomeAddr, welcomeText, r, width)
		return loadMsg{v: v, err: err, addr: welcomeAddr, idx: idx, took: time.Since(t0)}
	}
}
