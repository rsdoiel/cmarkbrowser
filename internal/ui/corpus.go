package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/toc"
)

// corpusScheme starts the address of a search results page (cmarkbrowser
// DR-0003 4); nothing fetches it, the page is made from the corpus.
const corpusScheme = "index:search?q="

// maxHits is the most hits a results page shows.
const maxHits = 50

// fillTimeout bounds one F: a whole site at the fill's pause.
const fillTimeout = 3 * time.Hour

func isCorpusAddr(addr string) bool { return strings.HasPrefix(addr, "index:") }

/** WithCorpus returns the browser with a corpus to search (S) and fill (F).
 * Without it both keys say search is off.
 *
 * Parameters:
 *   index (corpus.Config) — cmarkfind's index file and index directory; a
 *     search never creates the file, a fill does
 *   userAgent (string) — the User-Agent a fill sends
 *
 * Returns:
 *   Model — the browser
 *
 * Example:
 *   index, err := corpus.LoadConfig()
 *   m := ui.New(start, r).WithCorpus(index, "cmarkbrowser/0.0.8")
 */
func (m Model) WithCorpus(index corpus.Config, userAgent string) Model {
	m.corpusPath, m.corpusDir, m.corpusUA = index.IndexFile, index.IndexDir, userAgent
	m.fillPause = time.Second
	m.corpusPersonal = index.File != "" && filepath.Dir(index.File) == filepath.Dir(corpus.DefaultPath())
	return m
}

// searchOff is what S and F say when no corpus is configured.
const searchOff = "search is off (db is off)"

// openFindPrompt starts typing a query, when there is a corpus to search.
func (m Model) openFindPrompt() Model {
	if m.corpusPath == "" {
		m.status = searchOff
		return m
	}
	if _, err := os.Stat(m.corpusPath); err != nil {
		m.status = "no index sets at " + m.corpusPath + "; F builds one from the site being read"
		return m
	}
	m.findPrompt, m.find, m.status = true, "", ""
	return m
}

// findKey handles a key while a query is being typed.
func (m Model) findKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	switch {
	case s == "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case s == "esc":
		m.findPrompt, m.find, m.status = false, "", ""
	case s == "tab":
		return m.cycleTarget(1), nil
	case s == "shift+tab":
		return m.cycleTarget(-1), nil
	case s == "enter":
		q := strings.TrimSpace(m.find)
		m.findPrompt, m.find = false, ""
		if q == "" {
			return m, nil
		}
		m.lastTarget = targetLibrary
		m.log.Event("search.corpus", "query", q)
		m.busy, m.status = true, "searching"
		origin := ""
		if m.siteIndexKnown() {
			origin = m.pageOrigin()
		}
		return m, m.load(searchAddr(libScheme, q, origin), -1, "search")
	case s == "backspace":
		if m.find == "" {
			m.findPrompt = false
			return m, nil
		}
		_, size := utf8.DecodeLastRuneInString(m.find)
		m.find = m.find[:len(m.find)-size]
	case s == "ctrl+u":
		m.find = ""
	case msg.Text != "":
		m.find += msg.Text
	}
	return m, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// fillMsg is the answer of a fill started with F.
type fillMsg struct {
	rep   *corpus.FillReport
	err   error
	where string // the site filled, for the status line
	local bool
	id    int
	stop  bool // the reader cancelled it
}

// startFill builds the index set of the site being read: every page the table
// of contents that lists the page names, or the whole local site.
func (m Model) startFill() (tea.Model, tea.Cmd) {
	switch {
	case m.corpusPath == "":
		m.status = searchOff
		return m, nil
	case m.filling:
		m.status = "a build is already running"
		return m, nil
	case m.view == nil:
		m.status = "no page to build from"
		return m, nil
	}
	ix, path, ua, pause, log := m.index(), m.corpusPath, m.corpusUA, m.fillPause, m.log
	addr, finder, site := m.view.Page.URL, m.toc, m.view.Site
	if site == nil && (isFileAddr(addr) || isCorpusAddr(addr) || addr == welcomeAddr) {
		m.status = "nothing to build from this page"
		return m, nil
	}
	m.filling, m.status = true, "building the index set…"
	parent, id := m.tasks.start(false, "build")
	tell := buildProgress(m.notify, id, "building")
	fill := func(ctx context.Context) fillMsg {
		ctx, cancel := context.WithTimeout(ctx, fillTimeout)
		defer cancel()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fillMsg{err: err}
		}
		db, err := corpus.OpenConfig(ix)
		if err != nil {
			return fillMsg{err: err}
		}
		defer db.Close()
		db.SetBuildProgress(tell)
		if site != nil {
			rep, err := db.FillLocal(ctx, site.Root, toc.Limits{})
			return fillMsg{rep: rep, err: err, where: site.Root, local: true}
		}
		res := finder.Lookup(ctx, addr)
		if res.Err != nil {
			return fillMsg{err: fmt.Errorf("the table of contents could not be looked up: %w", res.Err)}
		}
		if !res.Found || res.TOC == "" {
			return fillMsg{err: fmt.Errorf("no table of contents lists this page, so there is no site to build from")}
		}
		f := fetch.New(fetch.Options{UserAgent: ua, Pause: pause, Robots: true, StrictRobots: true})
		rep, err := db.FillRemote(ctx, f, res.TOC, toc.Limits{})
		return fillMsg{rep: rep, err: err, where: res.TOC}
	}
	return m, func() tea.Msg {
		ctx := debuglog.WithContext(parent, log)
		msg := fill(ctx)
		msg.id, msg.stop = id, cancelled(ctx, msg.err)
		return msg
	}
}

// fillDone says what a build did.
func (m Model) fillDone(msg fillMsg) Model {
	m.filling = false
	m.tasks.finish(msg.id)
	if msg.stop {
		m.status = "build cancelled, nothing written"
		return m
	}
	if msg.rep == nil {
		m.status = "build: " + msg.err.Error()
		return m
	}
	r := msg.rep
	switch {
	case r.Stopped:
		m.status = fmt.Sprintf("build stopped, nothing written: %v", msg.err)
		return m
	case r.Failed > 0 && !msg.local: // a web build with a failure keeps what was held
		m.status = fmt.Sprintf("not built from %s: %d failed; %v", msg.where, r.Failed, msg.err)
		return m
	}
	done := r.Added + r.Updated + r.Unchanged
	s := fmt.Sprintf("built %d %s from %s", done, plural(done, "page", "pages"), msg.where)
	if r.Failed > 0 {
		s += fmt.Sprintf("; %d failed", r.Failed)
	}
	if msg.err != nil {
		s += "; " + msg.err.Error()
	}
	m.status = s
	return m
}

// index is what opens the index file: the file, and the directory of its
// indexes, which cmarkfind.yaml may keep apart.
func (m Model) index() corpus.Config {
	return corpus.Config{IndexFile: m.corpusPath, IndexDir: m.corpusDir}
}
