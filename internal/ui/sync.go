package ui

import (
	"net/url"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
)

// Sync Bookmarks with BonBon (cmarkbrowser DR-0008, items 6 to 9 and 12): the
// preview takes the page's place and the question is on the footer. The work is
// bbsync's, as for the sync-bookmarks verb.

// bonbonSync is a sync waiting for its answer.
type bonbonSync struct {
	session   *bbsync.Session
	plan      *bookmarks.Plan
	overwrite bool // first ask what to do about BonBon having saved over
	blocked   bool // BonBon runs and its file needs a change
	question  string
}

/** WithBonBon names BonBon's bookmarks file, which Sync Bookmarks with BonBon
 * works with.
 *
 * Parameters:
 *   path (string) — the file; "" means BonBon/bookmarks.opml under the system's
 *     configuration directory
 *
 * Returns:
 *   Model — the same browser with the file set
 *
 * Example:
 *   m := ui.New(addr, r).WithBonBon(cfg.BonBon)
 */
func (m Model) WithBonBon(path string) Model {
	m.bonbonPath = path
	return m
}

// withDetect replaces the look for a running BonBon, for tests.
func (m Model) withDetect(f func() bbsync.State) Model {
	m.detect = f
	return m
}

func (m Model) bonbonRuns() bbsync.State {
	if m.detect != nil {
		return m.detect()
	}
	return bbsync.Detect()
}

// openSync reads both files and shows what would change; with nothing to do it
// says so and asks nothing.
func (m Model) openSync() (tea.Model, tea.Cmd) {
	stop := func(err error) (tea.Model, tea.Cmd) {
		m.log.Event("sync", "ok", false, "err", err)
		m.status = "sync: " + firstLine(err.Error())
		return m, nil
	}
	pair, err := bbsync.PairFor(config.Config{Bookmarks: m.bmPath, BonBon: m.bonbonPath})
	if err != nil {
		return stop(err)
	}
	s, err := bbsync.Open(pair)
	if err != nil {
		return stop(err)
	}
	plan, err := s.Compare(time.Now(), false)
	if err != nil {
		return stop(err)
	}
	if len(plan.Changes) == 0 {
		// What both hold is remembered, so that a later removal is a deletion.
		if err := s.Write(plan, time.Now(), m.bonbonRuns); err != nil {
			return stop(err)
		}
		m.status = "nothing to do: the bookmarks match BonBon's"
		return m, nil
	}
	m.bs = &bonbonSync{session: s, plan: plan, overwrite: plan.Overwritten}
	m = m.askSync()
	return m.openInfo(infoSync), nil
}

// askSync sets the question for the plan as it stands.
func (m Model) askSync() Model {
	s := *m.bs
	s.question, s.blocked = "apply these changes? (y/n)", false
	_, bonbon := s.session.Changed(s.plan)
	switch {
	case s.overwrite:
		s.question = "BonBon saved over the last sync? r restore, d delete, Esc cancel"
	case !bonbon:
	default:
		switch m.bonbonRuns() {
		case bbsync.Running:
			s.blocked, s.question = true, "BonBon is running and its file needs a change: quit BonBon, then sync again (Esc closes)"
		case bbsync.Unknown:
			s.question = "is BonBon closed? apply these changes? (y/n)"
		}
	}
	m.bs = &s
	return m
}

// syncKey handles the keys of the preview that answer its question; ok is
// false for a key that is left to the view.
func (m Model) syncKey(key string) (_ tea.Model, _ tea.Cmd, ok bool) {
	s := *m.bs
	closed := func(status string) (tea.Model, tea.Cmd, bool) {
		m.bs, m.info, m.status = nil, infoState{}, status
		return m, nil, true
	}
	switch {
	case key == "esc", key == "n", key == "N", key == "q":
		return closed("nothing was changed")
	case s.overwrite && (key == "r" || key == "d"):
		if key == "r" {
			plan, err := s.session.Compare(time.Now(), true)
			if err != nil {
				return closed("sync: " + firstLine(err.Error()))
			}
			s.plan = plan
		}
		s.overwrite = false
		m.bs = &s
		m = m.askSync()
		return m.openInfo(infoSync), nil, true
	case (key == "y" || key == "Y") && !s.overwrite && !s.blocked:
		if err := s.session.Write(s.plan, time.Now(), m.bonbonRuns); err != nil {
			m.log.Event("sync", "ok", false, "err", err)
			return closed("sync: " + firstLine(err.Error()))
		}
		n := len(s.plan.Changes)
		m.log.Event("sync", "ok", true, "changes", n)
		done := "synchronized with BonBon: " + count(n, "change", "changes")
		m.bs, m.info, m.status = nil, infoState{}, done
		if m.showsFile(m.bookmarksFile()) { // read it again, where it was left
			m.busy, m.after = true, done
			return m, m.loadFile(m.bookmarksFile(), m.idx, "sync"), true
		}
		return m, nil, true
	}
	return m, nil, false
}

// showsFile reports whether the page on screen is the local file at path.
func (m Model) showsFile(path string) bool {
	if m.view == nil || !isFileAddr(m.view.Page.URL) {
		return false
	}
	u, err := url.Parse(m.view.Page.URL)
	abs, aerr := filepath.Abs(path)
	return err == nil && aerr == nil && u.Path == (&url.URL{Path: abs}).Path
}

// syncText is the preview, wrapped to the window: addresses are long.
func (m Model) syncText() string {
	text := ""
	if m.bs.overwrite { // no change is listed before the answer
		text = m.bs.session.SavedOver()
	} else {
		text = m.bs.session.Preview(m.bs.plan)
	}
	return wrapText(text, m.w)
}

// wrapText breaks the lines of a list of changes to width cells, a continued
// line indented as the one it came from. Titles come from files, so nothing in
// them reaches the terminal.
func wrapText(text string, width int) string {
	var out []string
	w := max(width, 10)
	text = safe.Text(text)
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		indent := min(len(line)-len(strings.TrimLeft(line, " ")), w/2)
		pad := strings.Repeat(" ", indent)
		for _, l := range strings.Split(xansi.Wrap(line[indent:], w-indent, " "), "\n") {
			out = append(out, pad+strings.TrimSpace(l))
		}
	}
	return strings.Join(out, "\n")
}
